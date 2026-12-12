//go:build linux || darwin

package keepalive

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

func openLock(path string) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0600)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 {
		f.Close()
		return nil, os.ErrPermission
	}
	return f, nil
}
func flock(f *os.File, op int) error {
	for {
		err := unix.Flock(int(f.Fd()), op)
		if errors.Is(err, unix.EINTR) {
			continue
		}
		if errors.Is(err, unix.EWOULDBLOCK) {
			return ErrBusy
		}
		return err
	}
}
func lockFile(f *os.File, exclusive, wait bool) error {
	op := unix.LOCK_SH
	if exclusive {
		op = unix.LOCK_EX
	}
	if !wait {
		op |= unix.LOCK_NB
	}
	return flock(f, op)
}
func unlockFile(f *os.File) error { return flock(f, unix.LOCK_UN) }
