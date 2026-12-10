package webui

import "strings"

// DefaultCoreVersion is the single fallback version for the embedded IPGW-Meta
// core SDK/CLI when main.coreVersion is not injected via -ldflags at build time.
const DefaultCoreVersion = "v1.8.1"

// NormalizeCoreVersion returns a trimmed core version string, falling back to
// DefaultCoreVersion when empty or set to the development placeholder "dev".
func NormalizeCoreVersion(v string) string {
	v = strings.TrimSpace(v)
	if v == "" || v == "dev" {
		return DefaultCoreVersion
	}
	return v
}
