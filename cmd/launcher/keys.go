package main

// buildKey is one more key, besides update.ReleaseKeys, given when the
// launcher is built, to try the launcher against a release made by hand:
//
//	go build -ldflags "-X main.buildKey=<public key>" ./cmd/launcher
//
// A launcher of a release is built without it.
var buildKey string
