// Package version exposes build information.
package version

import "runtime/debug"

// Version is the release version injected at build time, e.g.
//
//	-ldflags "-X github.com/burgdev/testorama/internal/version.Version=v1.2.3"
//
// goreleaser (release builds) and the Dockerfile (release images) set it
// from the git tag. It is empty in local builds — String() then falls back
// to VCS build info, and finally to "dev".
var Version string

// String returns the semantic version: the ldflags-injected Version when
// set (release builds win), then VCS build info (go build -vcs), then "dev".
func String() string {
	if Version != "" {
		return Version
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, s := range info.Settings {
			if s.Key == "vcs.revision" && len(s.Value) >= 12 {
				return "dev-" + s.Value[:12]
			}
		}
		if info.Main.Version != "" && info.Main.Version != "(devel)" {
			return info.Main.Version
		}
	}
	return "dev"
}
