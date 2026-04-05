package platform

import "fmt"

const (
	AppName = "DockDrop"
	Tagline = "Share your Mac files across the room, not the cloud."
)

var (
	Version   = "dev"
	Commit    = "none"
	BuildDate = "unknown"
)

type BuildInfo struct {
	Version   string
	Commit    string
	BuildDate string
}

func CurrentBuildInfo() BuildInfo {
	return BuildInfo{
		Version:   Version,
		Commit:    Commit,
		BuildDate: BuildDate,
	}
}

func (b BuildInfo) ShortCommit() string {
	if b.Commit == "" || b.Commit == "none" {
		return "local"
	}
	if len(b.Commit) <= 7 {
		return b.Commit
	}
	return b.Commit[:7]
}

func (b BuildInfo) VersionLabel() string {
	if b.Version == "" {
		return "dev"
	}
	return b.Version
}

func (b BuildInfo) FooterLabel() string {
	return fmt.Sprintf("Version %s • %s • %s", b.VersionLabel(), b.ShortCommit(), b.BuildDate)
}
