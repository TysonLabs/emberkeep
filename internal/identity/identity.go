// Package identity is who a player is to a server: a key pair that the
// game makes the first time it runs, and keeps in a file.
//
// A server keeps a player's land and progress under the public half of the
// key. The name a player shows is only a label, and may change. To join,
// the game proves that it holds the secret half: the server sends a number
// it has never sent before, and the game signs it.
//
// The key file is the player. Copy it to another computer to play as the
// same player there. If it is lost, the server no longer knows the player.
//
// It does not use the graphics library.
package identity

import (
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// fileHead is the first line of a key file.
const fileHead = "emberkeep player key 1"

// joinContext goes before what is signed, so that a signature made to join
// a server can be used for nothing else.
const joinContext = "emberkeep join 1\x00"

// Identity is a player's key pair.
type Identity struct {
	key ed25519.PrivateKey
}

// New makes a new identity.
func New() (*Identity, error) {
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	return &Identity{key: key}, nil
}

// Key returns the public half: what a server knows the player by.
func (i *Identity) Key() (k [32]byte) {
	copy(k[:], i.key.Public().(ed25519.PublicKey))
	return k
}

// Sign signs the number a server sent, to prove who the player is.
func (i *Identity) Sign(nonce [32]byte) (sig [64]byte) {
	copy(sig[:], ed25519.Sign(i.key, append([]byte(joinContext), nonce[:]...)))
	return sig
}

// Verify reports whether the holder of a key signed a number.
func Verify(key [32]byte, nonce [32]byte, sig [64]byte) bool {
	return ed25519.Verify(key[:], append([]byte(joinContext), nonce[:]...), sig[:])
}

// Exchange is one side of an ephemeral key exchange used while joining. Its
// private key is never sent or saved.
type Exchange struct {
	private *ecdh.PrivateKey
}

// NewExchange makes one side of a password key exchange.
func NewExchange() (*Exchange, error) {
	private, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	return &Exchange{private: private}, nil
}

// Public gives the half of an exchange that is sent to the other side.
func (x *Exchange) Public() (public [32]byte) {
	copy(public[:], x.private.PublicKey().Bytes())
	return public
}

// Shared gives the secret known to both sides of an exchange. An invalid
// public half is an error.
func (x *Exchange) Shared(peer [32]byte) (secret [32]byte, err error) {
	public, err := ecdh.X25519().NewPublicKey(peer[:])
	if err != nil {
		return secret, err
	}
	shared, err := x.private.ECDH(public)
	if err != nil {
		return secret, err
	}
	copy(secret[:], shared)
	return secret, nil
}

// Proof is what a game sends to show it knows a server's password, without
// sending the password. The shared exchange secret prevents someone who only
// records the connection from checking password guesses offline.
func Proof(password string, nonce, secret [32]byte) (p [32]byte) {
	m := hmac.New(sha256.New, []byte(password))
	m.Write([]byte(joinContext))
	m.Write(nonce[:])
	m.Write(secret[:])
	copy(p[:], m.Sum(nil))
	return p
}

// SameProof compares two proofs in a time that does not depend on them.
func SameProof(a, b [32]byte) bool { return hmac.Equal(a[:], b[:]) }

// Load reads an identity from a key file.
func Load(path string) (*Identity, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 2 || strings.TrimSpace(lines[0]) != fileHead {
		return nil, fmt.Errorf("identity: %s is not a player's key file", path)
	}
	seed, err := base64.StdEncoding.DecodeString(strings.TrimSpace(lines[1]))
	if err != nil || len(seed) != ed25519.SeedSize {
		return nil, fmt.Errorf("identity: %s is not a player's key file", path)
	}
	return &Identity{key: ed25519.NewKeyFromSeed(seed)}, nil
}

// LoadOrCreate reads the identity in a key file, and makes the file with a
// new identity if it is not there. A file that is there and cannot be read
// as a key is an error, and is left as it is: it is never written over.
func LoadOrCreate(path string) (*Identity, error) {
	i, err := Load(path)
	if err == nil || !errors.Is(err, os.ErrNotExist) {
		return i, err
	}
	if i, err = New(); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	// O_EXCL: if another program made the file in this moment, use theirs.
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, os.ErrExist) {
		return Load(path)
	}
	if err != nil {
		return nil, err
	}
	_, werr := fmt.Fprintf(f, "%s\n%s\n", fileHead, base64.StdEncoding.EncodeToString(i.key.Seed()))
	if cerr := f.Close(); werr != nil || cerr != nil {
		os.Remove(path)
		return nil, errors.Join(werr, cerr)
	}
	return i, nil
}

// DefaultPath is where the game keeps the player's key: in the Emberkeep
// folder of the system's folder for settings.
func DefaultPath() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "Emberkeep", "player.key"), nil
}
