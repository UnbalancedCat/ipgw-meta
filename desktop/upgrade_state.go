//go:build linux || darwin

package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

// This hint only describes the main window. The installer must independently
// verify the running instance and match its start time before trusting it.
type upgradeHint struct {
	cache, name, start string
}

func newUpgradeHint() upgradeHint {
	cache, err := os.UserCacheDir()
	if err != nil || !filepath.IsAbs(cache) {
		return upgradeHint{}
	}
	pid := strconv.Itoa(os.Getpid())
	return upgradeHint{cache: cache, name: "tray-" + pid, start: processStart(pid)}
}

func processStart(pid string) string {
	if runtime.GOOS == "darwin" {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, "/bin/ps", "-p", pid, "-o", "lstart=")
		cmd.Env = append(os.Environ(), "LC_ALL=C")
		if out, err := cmd.Output(); err == nil {
			return strings.TrimSpace(string(out))
		}
		return ""
	}

	stat, err := os.ReadFile("/proc/self/stat")
	if err != nil {
		return ""
	}
	return startTicks(string(stat))
}

func startTicks(stat string) string {
	// Field 2 (comm) can itself contain spaces and ')'. Field 22 is starttime.
	end := strings.LastIndexByte(stat, ')')
	if end < 0 {
		return ""
	}
	fields := strings.Fields(stat[end+1:])
	if len(fields) < 20 {
		return ""
	}
	if _, err := strconv.ParseUint(fields[19], 10, 64); err != nil {
		return ""
	}
	return fields[19]
}

// Open each component relative to its verified parent without following
// symlinks. Refuse unsafe existing directories rather than changing them.
func openHintDir(parent int, name string, create bool) int {
	if create {
		if err := unix.Mkdirat(parent, name, 0700); err != nil && err != unix.EEXIST {
			return -1
		}
	}
	fd, err := unix.Openat(parent, name, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return -1
	}
	var st unix.Stat_t
	if unix.Fstat(fd, &st) != nil || int(st.Uid) != os.Geteuid() || st.Mode&0022 != 0 ||
		(name == "upgrade" && st.Mode&07777 != 0700) {
		_ = unix.Close(fd)
		return -1
	}
	return fd
}

func (h upgradeHint) setTrayOnly(hidden bool) {
	if h.start == "" {
		return
	}
	dir := unix.AT_FDCWD
	for _, part := range []string{h.cache, "ipgw-meta", "upgrade"} {
		next := openHintDir(dir, part, hidden)
		if dir != unix.AT_FDCWD {
			_ = unix.Close(dir)
		}
		if next < 0 {
			return
		}
		dir = next
	}
	defer unix.Close(dir)

	// Remove stale hints from a previous owner of our PID, but never
	// truncate another file, follow a link or remove a non-private entry.
	var st unix.Stat_t
	err := unix.Fstatat(dir, h.name, &st, unix.AT_SYMLINK_NOFOLLOW)
	if err == nil {
		if int(st.Uid) != os.Geteuid() || st.Mode&unix.S_IFMT != unix.S_IFREG ||
			st.Mode&07777 != 0600 || st.Nlink != 1 || unix.Unlinkat(dir, h.name, 0) != nil {
			return
		}
	} else if err != unix.ENOENT {
		return
	}
	if !hidden {
		return
	}

	fd, err := unix.Openat(dir, h.name, unix.O_WRONLY|unix.O_CREAT|unix.O_EXCL|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0600)
	if err != nil {
		return
	}
	value := []byte(h.start + "\n")
	n, err := unix.Write(fd, value)
	if unix.Close(fd) != nil || err != nil || n != len(value) {
		_ = unix.Unlinkat(dir, h.name, 0)
	}
}
