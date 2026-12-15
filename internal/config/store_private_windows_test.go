//go:build windows

package config

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

func TestStoreWindowsLockUsesProtectedCurrentUserDACL(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config", "config.yaml")
	if err := (&Store{Path: path}).Save(Default()); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	assertCurrentUserOnlyACL(t, filepath.Dir(path), true)
	assertCurrentUserOnlyACL(t, path, false)
	assertCurrentUserOnlyACL(t, path+".lock", false)
}

func TestStoreLoadWindowsRejectsConfigReparsePoint(t *testing.T) {
	base := filepath.Join(t.TempDir(), "config")
	targetPath := filepath.Join(base, "target.yaml")
	if err := (&Store{Path: targetPath}).Save(Default()); err != nil {
		t.Fatalf("save target config: %v", err)
	}
	linkPath := filepath.Join(base, "linked.yaml")
	if err := os.Symlink(targetPath, linkPath); err != nil {
		t.Skipf("Windows file symlink creation is unavailable: %v", err)
	}
	if _, _, err := (&Store{Path: linkPath}).Load(); err == nil {
		t.Fatal("Load() accepted a config reparse point")
	}
}

func TestStoreLoadWindowsRejectsDirectoryReparsePoint(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "target")
	path := filepath.Join(target, "config.yaml")
	if err := (&Store{Path: path}).Save(Default()); err != nil {
		t.Fatalf("save target config: %v", err)
	}
	link := filepath.Join(root, "linked")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("Windows directory symlink creation is unavailable: %v", err)
	}
	if _, _, err := (&Store{Path: filepath.Join(link, "config.yaml")}).Load(); err == nil {
		t.Fatal("Load() accepted a directory reparse point")
	}
}

func TestStoreLoadWindowsRejectsDirectoryAsConfig(t *testing.T) {
	base := filepath.Join(t.TempDir(), "config")
	path := filepath.Join(base, "initial.yaml")
	if err := (&Store{Path: path}).Save(Default()); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	directory := filepath.Join(base, "directory.yaml")
	if err := os.Mkdir(directory, 0o700); err != nil {
		t.Fatalf("create directory: %v", err)
	}
	if _, _, err := (&Store{Path: directory}).Load(); err == nil {
		t.Fatal("Load() accepted a directory as config")
	}
}

func TestStoreLoadWindowsRejectsUntrustedDirectoryDACL(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config", "config.yaml")
	store := &Store{Path: path}
	if err := store.Save(Default()); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	setWindowsTestDACLWithWorld(t, filepath.Dir(path))
	if _, _, err := store.Load(); err == nil {
		t.Fatal("Load() accepted an untrusted config directory DACL")
	}
	if err := store.Save(Default()); err == nil {
		t.Fatal("Save() accepted an untrusted config directory DACL")
	}
}

func TestStoreLoadWindowsRejectsUntrustedConfigDACL(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config", "config.yaml")
	store := &Store{Path: path}
	if err := store.Save(Default()); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	setWindowsTestDACLWithWorld(t, path)
	if _, _, err := store.Load(); err == nil {
		t.Fatal("Load() accepted an untrusted config file DACL")
	}
	if err := store.Save(Default()); err == nil {
		t.Fatal("Save() replaced a config with an untrusted DACL")
	}
}

func TestStoreSaveWindowsRejectsLockReparsePoint(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config", "config.yaml")
	store := &Store{Path: path}
	if err := store.Save(Default()); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	lockPath := path + ".lock"
	if err := os.Remove(lockPath); err != nil {
		t.Fatalf("remove persistent lock: %v", err)
	}
	target := filepath.Join(filepath.Dir(path), "lock-target")
	if err := os.WriteFile(target, nil, 0o600); err != nil {
		t.Fatalf("write lock target: %v", err)
	}
	if err := restrictPrivateFile(target, 0o600); err != nil {
		t.Fatalf("protect lock target: %v", err)
	}
	if err := os.Symlink(target, lockPath); err != nil {
		t.Skipf("Windows file symlink creation is unavailable: %v", err)
	}
	if err := store.Save(Default()); err == nil {
		t.Fatal("Save() accepted a lock reparse point")
	}
}

func setWindowsTestDACLWithWorld(t *testing.T, path string) {
	t.Helper()
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		t.Fatalf("read current user: %v", err)
	}
	world, err := windows.CreateWellKnownSid(windows.WinWorldSid)
	if err != nil {
		t.Fatalf("create world SID: %v", err)
	}
	entries := []windows.EXPLICIT_ACCESS{
		{
			AccessPermissions: windows.GENERIC_ALL,
			AccessMode:        windows.GRANT_ACCESS,
			Inheritance:       windows.NO_INHERITANCE,
			Trustee: windows.TRUSTEE{
				TrusteeForm:  windows.TRUSTEE_IS_SID,
				TrusteeType:  windows.TRUSTEE_IS_USER,
				TrusteeValue: windows.TrusteeValueFromSID(user.User.Sid),
			},
		},
		{
			AccessPermissions: windows.GENERIC_READ,
			AccessMode:        windows.GRANT_ACCESS,
			Inheritance:       windows.NO_INHERITANCE,
			Trustee: windows.TRUSTEE{
				TrusteeForm:  windows.TRUSTEE_IS_SID,
				TrusteeType:  windows.TRUSTEE_IS_WELL_KNOWN_GROUP,
				TrusteeValue: windows.TrusteeValueFromSID(world),
			},
		},
	}
	acl, err := windows.ACLFromEntries(entries, nil)
	if err != nil {
		t.Fatalf("build test ACL: %v", err)
	}
	if err := windows.SetNamedSecurityInfo(
		path,
		windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION,
		nil,
		nil,
		acl,
		nil,
	); err != nil {
		t.Fatalf("set untrusted test DACL: %v", err)
	}
}

func TestSharedLockWindowsProtectsInheritedAndRejectsBroadDACL(t *testing.T) {
	dir := t.TempDir()
	if err := RestrictPrivateDirectory(dir); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "routes.lock")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	f, err := OpenPrivateLockFile(path)
	if err != nil {
		t.Fatal(err)
	}
	f.Close()
	assertCurrentUserOnlyACL(t, path, false)
	setWindowsTestDACLWithWorld(t, path)
	if f, err = OpenPrivateLockFile(path); err == nil {
		f.Close()
		t.Fatal("accepted a broad lock DACL")
	}
}

func TestSharedLockWindowsCreationAndReuse(t *testing.T) {
	dir := t.TempDir()
	if err := RestrictPrivateDirectory(dir); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "routes.lock")
	first, err := OpenPrivateLockFile(path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	assertCurrentUserOnlyACL(t, path, false)
	sd, err := windows.GetSecurityInfo(windows.Handle(first.Fd()), windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION)
	if err != nil {
		t.Fatal(err)
	}
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		t.Fatal(err)
	}
	if owner, _, err := sd.Owner(); err != nil || owner == nil || !owner.Equals(user.User.Sid) {
		t.Fatalf("new lock owner is not the current user (elevated=%t)", windows.GetCurrentProcessToken().IsElevated())
	}
	const exclusive = windows.LOCKFILE_EXCLUSIVE_LOCK | windows.LOCKFILE_FAIL_IMMEDIATELY
	if err := windows.LockFileEx(windows.Handle(first.Fd()), exclusive, 0, 1, 0, &windows.Overlapped{}); err != nil {
		t.Fatal(err)
	}
	second, err := OpenPrivateLockFile(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	if err := windows.LockFileEx(windows.Handle(second.Fd()), exclusive, 0, 1, 0, &windows.Overlapped{}); err != windows.ERROR_LOCK_VIOLATION {
		t.Fatalf("second acquisition of live lock = %v", err)
	}
}

func TestLegacyPrivateLockWindows(t *testing.T) {
	u, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		t.Fatal(err)
	}
	user := u.User.Sid
	sid := user.String()
	for _, tc := range []struct {
		name, descriptor string
		want             bool
	}{
		{"user inherited", "O:" + sid + "D:AI(A;ID;FA;;;" + sid + ")", true},
		{"elevated inherited", "O:BAD:AI(A;ID;FA;;;" + sid + ")", true},
		{"elevated protected", "O:BAD:P(A;;FA;;;" + sid + ")", true},
		{"unrelated owner", "O:SYD:P(A;;FA;;;" + sid + ")", false},
		{"group only", "O:BAD:P(A;;FA;;;BA)", false},
		{"partial grant", "O:BAD:P(A;;FR;;;" + sid + ")", false},
		{"inherited broad", "O:" + sid + "D:AI(A;ID;FA;;;" + sid + ")(A;ID;FR;;;WD)", false},
		{"elevated broad", "O:BAD:P(A;;FA;;;" + sid + ")(A;;FR;;;WD)", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sd, err := windows.SecurityDescriptorFromString(tc.descriptor)
			if err != nil {
				t.Fatal(err)
			}
			if got := legacyPrivateLock(sd, user); got != tc.want {
				t.Fatalf("legacyPrivateLock = %t, want %t", got, tc.want)
			}
		})
	}
}

func TestSharedLockWindowsRejectsHardLink(t *testing.T) {
	dir := t.TempDir()
	if err := RestrictPrivateDirectory(dir); err != nil {
		t.Fatal(err)
	}
	target, path := filepath.Join(dir, "other"), filepath.Join(dir, "routes.lock")
	if err := os.WriteFile(target, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(target, path); err != nil {
		t.Skipf("hard links unavailable: %v", err)
	}
	if f, err := OpenPrivateLockFile(path); err == nil {
		f.Close()
		t.Fatal("accepted lock with multiple hard links")
	}
}
