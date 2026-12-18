package version

import (
	"runtime/debug"
	"testing"
)

func TestFromBuildInfo(t *testing.T) {
	vcs := func(modified string) []debug.BuildSetting {
		return []debug.BuildSetting{{Key: "vcs.revision", Value: "abc123"}, {Key: "vcs.modified", Value: modified}}
	}
	for name, tc := range map[string]struct {
		module   string
		settings []debug.BuildSetting
		want     string
	}{
		"release":           {"v1.2.3", vcs("false"), "v1.2.3"},
		"untagged":          {"(devel)", vcs("false"), "abc123"},
		"untagged modified": {"", vcs("true"), "abc123-dirty"},
		"no information":    {"(devel)", nil, "development"},
	} {
		t.Run(name, func(t *testing.T) {
			bi := &debug.BuildInfo{Main: debug.Module{Version: tc.module}, Settings: tc.settings}
			if got := fromBuildInfo(bi); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
