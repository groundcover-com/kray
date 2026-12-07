// Package brand holds the product name. It is the rename point: every
// user-visible name (binary help, MCP server name, config and audit paths,
// RBAC object names, User-Agent) derives from Name. A guard test fails when a
// string literal outside this package contains the name.
package brand

import "runtime/debug"

// Name is the product name. Change it here to rename the product.
const Name = "kray"

const devVersion = "dev"

// Version is set at build time with -ldflags "-X .../internal/brand.Version=...".
// Without that flag, it is the main module version from the build info, so
// that `go install module@vX.Y.Z` reports vX.Y.Z.
var Version = devVersion

func init() {
	if info, ok := debug.ReadBuildInfo(); ok {
		Version = resolveVersion(Version, info.Main.Version)
	}
}

// resolveVersion keeps a version set with -ldflags. Otherwise it uses the
// main module version, if the build info has a real one.
func resolveVersion(linked, module string) string {
	if linked != devVersion || module == "" || module == "(devel)" {
		return linked
	}
	return module
}

// UserAgent is the HTTP User-Agent sent to the Kubernetes API server.
func UserAgent() string { return Name + "/" + Version }
