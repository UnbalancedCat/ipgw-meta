package exepath

import (
	"os"
	"os/exec"
	"path/filepath"
)

const LauncherBinEnvironment = "IPGW_LAUNCH_BIN_DIR"

// InvokedDir finds a path supplied by the caller only if it refers to the
// running executable. It is a hint for resolving the installation's bin dir.
func InvokedDir(executable, argument string) string {
	if argument == "" {
		return ""
	}
	if filepath.Base(argument) == argument {
		var err error
		argument, err = exec.LookPath(argument)
		if err != nil || !filepath.IsAbs(argument) {
			return ""
		}
	}
	absolute, err := filepath.Abs(argument)
	if err != nil {
		return ""
	}
	caller, callerErr := os.Stat(absolute)
	loaded, loadedErr := os.Stat(executable)
	if callerErr != nil || loadedErr != nil || !caller.Mode().IsRegular() || !os.SameFile(caller, loaded) {
		return ""
	}
	return filepath.Dir(absolute)
}
