package update

import (
	"crypto/ed25519"
	"encoding/base64"
)

// ReleaseKeys are the public halves of the keys that sign releases, as
// mkrelease -newkey prints them. A release signed by any one of them is
// trusted. The secret half of each is a secret of the "release"
// environment of the repository on GitHub, and is nowhere else.
//
// To change the key: add the new one here, release a launcher, wait until
// players have it, then sign with the new key and take the old one out.
var ReleaseKeys = []string{
	"Jyx5pOZrB+wkdE+0WVmzlvisRajr65YBzlo+CdwwXlE=",
}

// Keys reads public keys from their text. One that is not a key is left
// out.
func Keys(texts []string) []ed25519.PublicKey {
	var out []ed25519.PublicKey
	for _, t := range texts {
		if k, err := base64.StdEncoding.DecodeString(t); err == nil && len(k) == ed25519.PublicKeySize {
			out = append(out, ed25519.PublicKey(k))
		}
	}
	return out
}
