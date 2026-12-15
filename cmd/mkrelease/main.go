// mkrelease makes the signed list of a release's files. The release
// workflow runs it; a person seldom does.
//
//	mkrelease -version 0.4.2 -dir dist     # writes dist/manifest.json and dist/manifest.json.sig
//	mkrelease -verify -dir dist            # checks it as a launcher will
//	mkrelease -newkey                      # prints a new key pair
//
// The key that signs is read from the environment, EMBERKEEP_RELEASE_KEY,
// so that it is never in a command line or a file of the repository.
//
// A file's name says what it is: emberkeep-windows-amd64.exe is the game,
// emberkeep-server-linux-amd64 the server, emberkeep-launcher-darwin-arm64
// the launcher.
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/update"
)

// KeyEnv is the name of the environment variable that holds the key.
const KeyEnv = "EMBERKEEP_RELEASE_KEY"

var fileForm = regexp.MustCompile(`^emberkeep(-server|-launcher)?-([a-z0-9]+)-([a-z0-9]+)(\.exe)?$`)

// describe says what a file of a release is, from its name.
func describe(name string) (update.File, bool) {
	p := fileForm.FindStringSubmatch(name)
	if p == nil {
		return update.File{}, false
	}
	kind := map[string]string{"": update.Client, "-server": update.Server, "-launcher": update.Launcher}[p[1]]
	return update.File{Name: name, Kind: kind, OS: p[2], Arch: p[3]}, true
}

// manifest lists the files of a release that are in a folder.
func manifest(version, dir string) ([]byte, error) {
	if _, err := update.Compare(version, version); err != nil {
		return nil, fmt.Errorf("%q is not a version: use three numbers, as in 0.4.2", version)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	m := update.Manifest{Version: version}
	for _, e := range entries {
		f, ok := describe(e.Name())
		if !ok || !e.Type().IsRegular() {
			continue
		}
		in, err := os.Open(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		h := sha256.New()
		f.Size, err = io.Copy(h, in)
		in.Close()
		if err != nil {
			return nil, err
		}
		f.SHA256 = hex.EncodeToString(h.Sum(nil))
		m.Files = append(m.Files, f)
	}
	if len(m.Files) == 0 {
		return nil, fmt.Errorf("there are no files of a release in %s", dir)
	}
	sort.Slice(m.Files, func(i, j int) bool { return m.Files[i].Name < m.Files[j].Name })
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

// readKey reads the key that signs, as -newkey printed it.
func readKey(text string) (ed25519.PrivateKey, error) {
	seed, err := base64.StdEncoding.DecodeString(strings.TrimSpace(text))
	if err != nil || len(seed) != ed25519.SeedSize {
		return nil, errors.New(KeyEnv + " does not hold a key: make one with mkrelease -newkey")
	}
	return ed25519.NewKeyFromSeed(seed), nil
}

// verify reads a release in a folder as a launcher will: the list must be
// signed by one of the keys, and every file it lists must be there with
// the size and the hash it gives.
func verify(dir string, keys []ed25519.PublicKey) (*update.Manifest, error) {
	data, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return nil, err
	}
	sig, err := os.ReadFile(filepath.Join(dir, "manifest.json.sig"))
	if err != nil {
		return nil, err
	}
	m, err := update.Parse(data, sig, keys)
	if err != nil {
		return nil, err
	}
	for _, f := range m.Files {
		in, err := os.Open(filepath.Join(dir, f.Name))
		if err != nil {
			return nil, err
		}
		h := sha256.New()
		size, err := io.Copy(h, in)
		in.Close()
		if err != nil {
			return nil, err
		}
		if size != f.Size || hex.EncodeToString(h.Sum(nil)) != f.SHA256 {
			return nil, fmt.Errorf("%s is not the file the list gives", f.Name)
		}
	}
	return m, nil
}

func run() error {
	version := flag.String("version", "", "the version of the release, as in 0.4.2")
	dir := flag.String("dir", "dist", "the folder that holds the release's files")
	newKey := flag.Bool("newkey", false, "print a new key pair and exit")
	check := flag.Bool("verify", false, "check the release in -dir as a launcher will, with the keys launchers hold, and exit")
	flag.Parse()
	if *check {
		m, err := verify(*dir, update.Keys(update.ReleaseKeys))
		if err != nil {
			return err
		}
		fmt.Printf("release %s: %d files, as a launcher will take them\n", m.Version, len(m.Files))
		return nil
	}
	if *newKey {
		pub, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			return err
		}
		fmt.Println("The key that signs. Keep it secret: put it in the repository's secret", KeyEnv)
		fmt.Println(base64.StdEncoding.EncodeToString(priv.Seed()))
		fmt.Println("The key the launcher checks with. Put it in internal/update/keys.go:")
		fmt.Println(base64.StdEncoding.EncodeToString(pub))
		return nil
	}
	key, err := readKey(os.Getenv(KeyEnv))
	if err != nil {
		return err
	}
	data, err := manifest(*version, *dir)
	if err != nil {
		return err
	}
	sig := update.Sign(data, key)
	// Read it back as a launcher will, so a release that a launcher would
	// refuse is never published.
	m, err := update.Parse(data, sig, []ed25519.PublicKey{key.Public().(ed25519.PublicKey)})
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(*dir, "manifest.json"), data, 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(*dir, "manifest.json.sig"), sig, 0o644); err != nil {
		return err
	}
	fmt.Printf("release %s: %d files, signed\n", m.Version, len(m.Files))
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "mkrelease:", err)
		os.Exit(1)
	}
}
