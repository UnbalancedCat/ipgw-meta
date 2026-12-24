package updater

import (
	"errors"
	"os"
)

// LocalError keeps the underlying OS error for classification, never for display.
type LocalError struct {
	stage string
	cause error
}

func localFailure(stage string, err error) error { return &LocalError{stage, err} }
func (e *LocalError) Unwrap() error              { return e.cause }
func (e *LocalError) Error() string              { return e.Hint() }
func (e *LocalError) Hint() string {
	if errors.Is(e.cause, os.ErrPermission) {
		return "Update permission denied (" + e.stage + "). Use the original installation paths with an authorized installer. -y does not elevate privileges."
	}
	return "Local update failed (" + e.stage + "). Check the installation paths, write permissions and free space."
}

// Probe as the invoking user, including ACLs and read-only mounts. This does
// not replace error handling around the actual install or atomic replacement.
func probeDirectory(stage, dir string) error {
	if dir == "" {
		return localFailure(stage, os.ErrInvalid)
	}
	f, err := os.CreateTemp(dir, ".ipgw-write-check-*")
	if err != nil {
		return localFailure(stage, err)
	}
	if err = errors.Join(f.Close(), os.Remove(f.Name())); err != nil {
		return localFailure(stage, err)
	}
	return nil
}
