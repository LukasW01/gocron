package version

import "runtime/debug"

var (
	Version   = "v1.4.2"
	Build     = "dev"
	BuildType = "unknown"
)

func init() {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return
	}
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			if len(s.Value) >= 7 {
				Build = s.Value[:7]
			}
		case "CGO_ENABLED":
			if s.Value == "0" {
				BuildType = "static"
			} else {
				BuildType = "dynamic"
			}
		}
	}
}
