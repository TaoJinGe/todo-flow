// Package buildinfo carries the build version reported by /api/health.
package buildinfo

// Version is overwritten at build time with:
//
//	-ldflags "-X github.com/TaoJinGe/todo-flow/server/internal/buildinfo.Version=1.2.3"
var Version = "dev"

// String returns the effective runtime version.
func String() string {
	if Version == "" {
		return "dev"
	}
	return Version
}
