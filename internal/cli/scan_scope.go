package cli

import (
	"fmt"
	"strings"
)

func parseScanScope(args []string) (string, error) {
	if len(args) == 0 {
		return "all", nil
	}
	var scope string
	switch {
	case len(args) == 2 && args[0] == "--scope":
		scope = args[1]
	case len(args) == 1 && strings.HasPrefix(args[0], "--scope="):
		scope = strings.TrimPrefix(args[0], "--scope=")
	default:
		return "", fmt.Errorf("scan accepts one --scope all|bound")
	}
	if scope != "all" && scope != "bound" {
		return "", fmt.Errorf("invalid scan scope")
	}
	return scope, nil
}
