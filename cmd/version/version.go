package version

import (
	"runtime"
	"runtime/debug"
)

var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func Get() string {
	if version != "dev" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, setting := range info.Settings {
			if setting.Key == "vcs.revision" {
				commit = setting.Value
				if len(commit) > 7 {
					commit = commit[:7]
				}
			}
			if setting.Key == "vcs.time" {
				date = setting.Value
			}
		}
	}
	return version + " (" + commit + ", " + date + ", " + runtime.GOOS + "/" + runtime.GOARCH + ")"
}

func Set(v, c, d string) {
	version = v
	commit = c
	date = d
}