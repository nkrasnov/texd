package app

// Version is the texd build version. It is injected at build time via:
//
//	go build -ldflags "-X github.com/nkrasnov/texd/internal/app.Version=v1.2.3"
//
// It defaults to "dev" for local builds.
var Version = "dev"
