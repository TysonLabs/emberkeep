package main

import (
	"crypto/ed25519"
	"encoding/base64"
)

// releaseKeys are the public halves of the keys that sign releases, as
// mkrelease -newkey prints them. A release signed by any one of them is
// trusted. To change the key: add the new one here, ship a launcher, and
// only then sign with it.
//
// There is none yet: no release has been made.
var releaseKeys = []string{}

// buildKey is one more key, given when the launcher is built, to try the
// launcher against a release made by hand:
//
//	go build -ldflags "-X main.buildKey=<public key>" ./cmd/launcher
//
// A launcher of a release is built without it.
var buildKey string

// keys reads the release keys. One that is not a key is left out.
func keys(texts []string) []ed25519.PublicKey {
	var out []ed25519.PublicKey
	for _, t := range texts {
		if k, err := base64.StdEncoding.DecodeString(t); err == nil && len(k) == ed25519.PublicKeySize {
			out = append(out, ed25519.PublicKey(k))
		}
	}
	return out
}
