// Package version holds the version of the game that a program was built
// as. A release sets it when it builds:
//
//	go build -ldflags "-X github.com/TysonLabs/emberkeep/internal/version.Version=0.4.2"
package version

// Version is three numbers with dots between. A program built by hand, not
// by a release, is 0.0.0.
var Version = "0.0.0"
