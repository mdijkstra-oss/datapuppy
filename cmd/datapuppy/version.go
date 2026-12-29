package main

import "runtime/debug"

// version is the git tag the program was built from. Go records it in the
// binary, both for a release and for go install.
func version() string {
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Version == "" {
		return "(devel)"
	}
	return info.Main.Version
}
