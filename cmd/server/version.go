package main

// Build metadata. Defaults are used for local `go build`; release builds
// override them with `-ldflags "-X main.Version=... -X main.Commit=... -X main.BuildDate=..."`.
var (
	Version   = "1.6.0"
	Commit    = "dev"
	BuildDate = ""
)
