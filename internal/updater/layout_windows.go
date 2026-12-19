package updater

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	kernel32      = windows.NewLazySystemDLL("kernel32.dll")
	findFirstLink = kernel32.NewProc("FindFirstFileNameW")
	findNextLink  = kernel32.NewProc("FindNextFileNameW")
)

func isManagedActiveLink(path string) bool {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return false
	}
	var data windows.Win32finddata
	handle, err := windows.FindFirstFile(name, &data)
	if err != nil {
		return false
	}
	_ = windows.FindClose(handle)
	return data.FileAttributes&windows.FILE_ATTRIBUTE_DIRECTORY != 0 &&
		data.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 &&
		data.Reserved0 == windows.IO_REPARSE_TAG_MOUNT_POINT
}

func installedHardLinks(path string) ([]string, error) {
	file, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !file.Mode().IsRegular() {
		return nil, nil
	}
	volume := filepath.VolumeName(path)
	if len(volume) != 2 || volume[1] != ':' {
		return nil, nil
	}
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}

	// Win32 reports link names relative to the drive. The buffer is bounded
	// by the maximum long Windows path; no tree scan is needed.
	names := make([]uint16, 32768)
	length := uint32(len(names))
	handle, _, callErr := findFirstLink.Call(uintptr(unsafe.Pointer(name)), 0,
		uintptr(unsafe.Pointer(&length)), uintptr(unsafe.Pointer(&names[0])))
	runtime.KeepAlive(name)
	runtime.KeepAlive(names)
	if handle == uintptr(windows.InvalidHandle) {
		if errors.Is(callErr, windows.ERROR_INVALID_FUNCTION) || errors.Is(callErr, windows.ERROR_NOT_SUPPORTED) {
			return nil, nil
		}
		return nil, callErr
	}
	defer windows.FindClose(windows.Handle(handle))
	var links []string
	for len(links) < 1024 {
		links = append(links, volume+windows.UTF16ToString(names))
		length = uint32(len(names))
		ok, _, callErr := findNextLink.Call(handle, uintptr(unsafe.Pointer(&length)), uintptr(unsafe.Pointer(&names[0])))
		runtime.KeepAlive(names)
		if ok == 0 {
			if errors.Is(callErr, windows.ERROR_HANDLE_EOF) {
				return links, nil
			}
			return nil, callErr
		}
	}
	return nil, errors.New("too many hard links to verify")
}

func windowsRootCandidates(bin string) []string {
	local := os.Getenv("LOCALAPPDATA")
	systemLocal, _ := windows.KnownFolderPath(windows.FOLDERID_LocalAppData, 0)
	if !filepath.IsAbs(local) {
		local = systemLocal
	}
	configuredBin, configuredRoot := os.Getenv("IPGW_BIN_DIR"), os.Getenv("IPGW_INSTALL_ROOT")
	if configuredBin == "" && filepath.IsAbs(local) {
		configuredBin = filepath.Join(local, "IPGW-Meta", "bin")
	}
	if configuredRoot == "" && filepath.IsAbs(local) {
		configuredRoot = filepath.Join(local, "Programs", "IPGW-Meta")
	}
	var roots []string
	for _, base := range []string{local, systemLocal} {
		if filepath.IsAbs(base) && samePath(bin, filepath.Join(base, "IPGW-Meta", "bin"), "windows") {
			roots = append(roots, filepath.Join(base, "Programs", "IPGW-Meta"))
		}
	}
	if filepath.IsAbs(configuredRoot) && filepath.IsAbs(configuredBin) && samePath(bin, configuredBin, "windows") {
		roots = append(roots, filepath.Clean(configuredRoot))
	}
	return roots
}
