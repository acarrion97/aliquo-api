package version

// These values are overridden at build time via -ldflags (see Makefile and Dockerfile).
var (
	Version = "dev"
	Commit  = "none"
	BuiltAt = "unknown"
)
