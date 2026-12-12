// Package keepalive contains the foreground scheduler and the process locks
// shared by the command-line client and the UI's independent rule manager.
package keepalive

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/UnbalancedCat/ipgw-meta/internal/config"
)

var ErrBusy = errors.New("keepalive exit in use")

// Group owns a set of reservations for one scheduler. The empty binding
// overlaps every address in OTHER groups. A UI may have multiple local rules.
type Group struct {
	mu   sync.Mutex
	dir  string
	gate *os.File
	held map[string]*reservation
}
type reservation struct {
	refs int
	file *os.File
}

func (g *Group) init() error {
	if g.held != nil {
		return nil
	}
	if g.dir == "" {
		base, err := os.UserConfigDir()
		if err != nil {
			return err
		}
		g.dir = filepath.Join(base, "ipgw-meta-locks")
	}
	if err := os.MkdirAll(g.dir, 0700); err != nil {
		return err
	}
	info, err := os.Lstat(g.dir)
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return errors.New("invalid lock directory")
	}
	if err := config.RestrictPrivateDirectory(g.dir); err != nil {
		return err
	}
	g.held = make(map[string]*reservation)
	return nil
}

// Serialize mode changes because converting a shared lock to an exclusive
// one is not atomic on every supported OS. The admission lock is held only
// for local lock operations, never during a network request or timer.
func (g *Group) admission() (*os.File, error) {
	// Never wait indefinitely for a suspended process while holding the UI mutex.
	deadline := time.Now().Add(250 * time.Millisecond)
	for {
		f, err := g.lock("admission", true)
		if !errors.Is(err, ErrBusy) || time.Now().After(deadline) {
			return f, err
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func (g *Group) lock(name string, exclusive bool) (*os.File, error) {
	f, err := openLock(filepath.Join(g.dir, name+".lock"))
	if err != nil {
		return nil, err
	}
	if err = lockFile(f, exclusive, false); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

func (g *Group) Acquire(bind string) (func(), error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if bind != "" {
		addr, err := netip.ParseAddr(bind)
		if err != nil || !addr.Is4() || addr.IsUnspecified() || addr.IsMulticast() {
			return nil, errors.New("invalid keepalive binding")
		}
		bind = addr.String()
	}
	if err := g.init(); err != nil {
		return nil, err
	}
	release := sync.OnceFunc(func() { g.release(bind) })
	if r := g.held[bind]; r != nil {
		r.refs++
		return release, nil
	}
	admission, err := g.admission()
	if err != nil {
		return nil, err
	}
	defer admission.Close()
	if g.gate == nil {
		g.gate, err = g.lock("routes", bind == "")
		if err != nil {
			return nil, err
		}
	} else if bind == "" {
		if err = changeMode(g.gate, true); err != nil {
			return nil, err
		}
	}
	r := &reservation{refs: 1}
	if bind != "" {
		r.file, err = g.lock(fmt.Sprintf("exit-%x", sha256.Sum256([]byte(bind))), true)
		if err != nil {
			if len(g.held) == 0 {
				g.gate.Close()
				g.gate = nil
			}
			return nil, err
		}
	}
	g.held[bind] = r
	return release, nil
}

func (g *Group) release(bind string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	r := g.held[bind]
	r.refs--
	if r.refs > 0 {
		return
	}
	delete(g.held, bind)
	if r.file != nil {
		r.file.Close()
	}
	if len(g.held) == 0 {
		g.gate.Close()
		g.gate = nil
	} else if bind == "" {
		// If the admission file becomes inaccessible retain the stronger lock.
		guard, err := g.admission()
		if err == nil {
			defer guard.Close()
			_ = changeMode(g.gate, false)
		}
	}
}

func changeMode(f *os.File, exclusive bool) error {
	if err := unlockFile(f); err != nil {
		return err
	}
	if err := lockFile(f, exclusive, false); err != nil {
		// Other owners may still have shared reservations. Admission is held,
		// so the previous mode can be restored before another owner can enter.
		return errors.Join(err, lockFile(f, !exclusive, true))
	}
	return nil
}
