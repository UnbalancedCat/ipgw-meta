package updater

import (
	"crypto/rand"
	"path/filepath"

	"golang.org/x/sys/windows"
)

func directoryWritable(dir string) bool {
	name, err := windows.UTF16PtrFromString(filepath.Join(dir, ".ipgw-meta-write-check-"+rand.Text()))
	if err != nil {
		return false
	}

	// Arrange cleanup at creation, even if the inherited ACL denies deletion
	// through any subsequent handle.
	const share = windows.FILE_SHARE_WRITE | windows.FILE_SHARE_DELETE
	probe, err := windows.CreateFile(name, windows.GENERIC_WRITE|windows.DELETE, share, nil,
		windows.CREATE_NEW, windows.FILE_FLAG_DELETE_ON_CLOSE, 0)
	if err != nil {
		return false
	}

	// A new file can grant its creator more access than a later rename or
	// deletion would get. Check DELETE again against the inherited ACL.
	reopened, checkErr := windows.CreateFile(name, windows.DELETE, share, nil,
		windows.OPEN_EXISTING, windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if checkErr == nil {
		checkErr = windows.CloseHandle(reopened)
	}
	closeErr := windows.CloseHandle(probe)
	return checkErr == nil && closeErr == nil
}
