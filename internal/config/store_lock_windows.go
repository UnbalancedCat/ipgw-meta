//go:build windows

package config

import (
	"errors"
	"fmt"
	"os"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

type windowsStoreMutationLock struct {
	handle    windows.Handle
	directory windows.Handle
}

func acquireStoreMutationLock(configPath string) (*windowsStoreMutationLock, error) {
	if err := ensureWindowsStoreDirectory(configPath); err != nil {
		return nil, err
	}
	directory, err := openVerifiedWindowsStoreDirectory(
		configPath,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE,
	)
	if err != nil {
		return nil, err
	}
	closeDirectory := true
	defer func() {
		if closeDirectory {
			_ = windows.CloseHandle(directory)
		}
	}()

	lockPath := configPath + ".lock"
	var handle windows.Handle
	for {
		name, encodeErr := windows.UTF16PtrFromString(lockPath)
		if encodeErr != nil {
			return nil, fmt.Errorf("encode fixed config lock path: %w", encodeErr)
		}
		handle, err = windows.CreateFile(
			name,
			windows.GENERIC_READ|windows.GENERIC_WRITE|windows.READ_CONTROL|windows.WRITE_DAC,
			0,
			nil,
			windows.OPEN_ALWAYS,
			windows.FILE_ATTRIBUTE_NORMAL|windows.FILE_FLAG_OPEN_REPARSE_POINT,
			0,
		)
		if !errors.Is(err, windows.ERROR_SHARING_VIOLATION) && !errors.Is(err, windows.ERROR_LOCK_VIOLATION) {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err != nil {
		return nil, fmt.Errorf("open fixed config lock exclusively: %w", err)
	}
	closeHandle := true
	defer func() {
		if closeHandle {
			_ = windows.CloseHandle(handle)
		}
	}()
	if err := validateWindowsStoreHandle(handle, false, "config lock"); err != nil {
		return nil, err
	}
	if err := restrictPrivateFile(lockPath, 0o600); err != nil {
		return nil, fmt.Errorf("protect fixed config lock: %w", err)
	}
	if err := validateRestrictedPasswordDACL(handle); err != nil {
		return nil, fmt.Errorf("validate config lock DACL: %w", err)
	}

	closeHandle = false
	closeDirectory = false
	return &windowsStoreMutationLock{handle: handle, directory: directory}, nil
}

func (lock *windowsStoreMutationLock) Close() error {
	if lock == nil {
		return nil
	}
	var first error
	if lock.handle != 0 && lock.handle != windows.InvalidHandle {
		first = windows.CloseHandle(lock.handle)
		lock.handle = windows.InvalidHandle
	}
	if lock.directory != 0 && lock.directory != windows.InvalidHandle {
		if err := windows.CloseHandle(lock.directory); first == nil {
			first = err
		}
		lock.directory = windows.InvalidHandle
	}
	return first
}

// OpenPrivateLockFile opens a shared lock handle without taking a lock.
func OpenPrivateLockFile(path string) (*os.File, error) {
	const share = windows.FILE_SHARE_READ | windows.FILE_SHARE_WRITE
	dir, err := openVerifiedWindowsStoreDirectory(path, share)
	if err != nil {
		return nil, err
	}
	defer windows.CloseHandle(dir)
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, err
	}
	// An elevated token may default to Administrators as owner. Set the
	// user and a protected, user-only DACL in the create operation itself.
	// OPEN_ALWAYS ignores these attributes when opening an existing lock.
	sid := user.User.Sid.String()
	sd, err := windows.SecurityDescriptorFromString("O:" + sid + "D:P(A;;FA;;;" + sid + ")")
	if err != nil {
		return nil, err
	}
	sa := windows.SecurityAttributes{Length: uint32(unsafe.Sizeof(windows.SecurityAttributes{})), SecurityDescriptor: sd}
	h, err := windows.CreateFile(name,
		windows.GENERIC_READ|windows.GENERIC_WRITE|windows.READ_CONTROL|windows.WRITE_DAC,
		share, &sa, windows.OPEN_ALWAYS, windows.FILE_ATTRIBUTE_NORMAL|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return nil, err
	}
	if err := verifySharedLock(h, user.User.Sid); err != nil {
		windows.CloseHandle(h)
		return nil, err
	}
	return os.NewFile(uintptr(h), path), nil
}

func verifySharedLock(h windows.Handle, user *windows.SID) error {
	if err := validateWindowsStoreHandle(h, false, "shared lock"); err != nil {
		return err
	}
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(h, &info); err != nil {
		return err
	}
	if info.NumberOfLinks != 1 {
		return os.ErrPermission
	}
	sd, err := windows.GetSecurityInfo(h, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return err
	}
	control, _, err := sd.Control()
	if err != nil {
		return err
	}
	owner, _, err := sd.Owner()
	if err != nil || owner == nil {
		return os.ErrPermission
	}
	if control&windows.SE_DACL_PROTECTED != 0 && owner.Equals(user) {
		return validateRestrictedPasswordDACL(h)
	}
	// Only accept legacy inherited or Administrators-owned files with
	// the exact user-only grant inherited from our verified directory.
	// Never rewrite an unfamiliar DACL to make it pass validation.
	if !legacyPrivateLock(sd, user) {
		return os.ErrPermission
	}
	if control&windows.SE_DACL_PROTECTED == 0 {
		acl, err := userOnlyACL(user, windows.NO_INHERITANCE)
		if err != nil {
			return err
		}
		if err := windows.SetSecurityInfo(h, windows.SE_FILE_OBJECT,
			windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, acl, nil); err != nil {
			return err
		}
	}
	return validateRestrictedPasswordDACL(h)
}

func legacyPrivateLock(sd *windows.SECURITY_DESCRIPTOR, user *windows.SID) bool {
	owner, _, err := sd.Owner()
	if err != nil || owner == nil || !(owner.Equals(user) || owner.IsWellKnown(windows.WinBuiltinAdministratorsSid)) {
		return false
	}
	dacl, defaulted, err := sd.DACL()
	if err != nil || dacl == nil || defaulted || dacl.AceCount != 1 {
		return false
	}
	var ace *windows.ACCESS_ALLOWED_ACE
	if windows.GetAce(dacl, 0, &ace) != nil || ace == nil || ace.Header.AceType != windows.ACCESS_ALLOWED_ACE_TYPE ||
		ace.Header.AceFlags & ^uint8(windows.INHERITED_ACE) != 0 ||
		int(ace.Header.AceSize) != int(unsafe.Offsetof(ace.SidStart))+user.Len() {
		return false
	}
	const fileAll windows.ACCESS_MASK = windows.STANDARD_RIGHTS_REQUIRED | windows.SYNCHRONIZE | 0x1ff
	sid := (*windows.SID)(unsafe.Pointer(&ace.SidStart))
	return (ace.Mask == fileAll || ace.Mask == windows.GENERIC_ALL) && sid.IsValid() && sid.Equals(user)
}
