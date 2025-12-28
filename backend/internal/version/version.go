package version

const (
	// Version is replaced at build time via -ldflags, if needed.
	Version = "0.0.0-dev"
)

func String() string { return Version }
