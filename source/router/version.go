package router

import "runtime/debug"

const (
	developmentVersion = "dev"
	moduleDevelopment  = "(devel)"
)

var Version = ""

func versionText() string {
	if Version != "" {
		return Version
	}

	info, ok := debug.ReadBuildInfo()
	if !ok {
		return developmentVersion
	}

	if info.Main.Version == moduleDevelopment {
		return developmentVersion
	}

	return info.Main.Version
}
