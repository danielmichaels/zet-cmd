package version

import (
	"fmt"
	"runtime/debug"
)

const development = "development"

func Get() string {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return development
	}
	return fromBuildInfo(bi)
}

func fromBuildInfo(bi *debug.BuildInfo) string {
	if v := bi.Main.Version; v != "" && v != "(devel)" {
		return v
	}

	var revision string
	var modified bool
	for _, s := range bi.Settings {
		switch s.Key {
		case "vcs.revision":
			revision = s.Value
		case "vcs.modified":
			modified = s.Value == "true"
		}
	}
	if revision == "" {
		return development
	}
	if modified {
		return fmt.Sprintf("%s-dirty", revision)
	}
	return revision
}
