package keepalive

import (
	"context"
	"errors"
	"sync"
	"time"
)

// AcquireAuthentication serializes authentication, not the subsequent
// session or its traffic. High-priority (reconnect) waiters hold a shared
// admission lock while queuing; a normal waiter yields between attempts.
// The caller provides a private per-source path containing only digests.
func AcquireAuthentication(ctx context.Context, path string, priority bool) (func(), error) {
	admission, err := openLock(path + ".queue")
	if err != nil {
		return nil, err
	}
	defer admission.Close()
	active, err := openLock(path + ".active")
	if err != nil {
		return nil, err
	}
	success := false
	defer func() {
		if !success {
			active.Close()
		}
	}()
	tick := time.NewTicker(30 * time.Millisecond)
	defer tick.Stop()
	admitted := false
	for {
		if err = ctx.Err(); err != nil {
			return nil, err
		}
		if !admitted {
			err = lockFile(admission, !priority, false)
			admitted = err == nil
		}
		if admitted {
			err = lockFile(active, true, false)
			if err == nil {
				success = true
				return sync.OnceFunc(func() { active.Close() }), nil
			}
			if !priority {
				if e := unlockFile(admission); e != nil {
					return nil, e
				}
				admitted = false
			}
		}
		if !errors.Is(err, ErrBusy) {
			return nil, err
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-tick.C:
		}
	}
}
