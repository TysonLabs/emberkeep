package audio

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/TysonLabs/emberkeep/internal/synth"
	"github.com/TysonLabs/emberkeep/internal/version"
)

// CacheVersion is in the key of every kept sound. Raise it when the files
// are written otherwise, or when the synth makes a sound another way and
// the kept ones must go (probe finds most such changes by itself).
const CacheVersion = 1

// cacheDays is how long a sound that no game asked for is kept. An older
// or newer game on the same computer keeps its own that way.
const cacheDays = 14

// cache keeps finished sounds in a folder, one file each, so that only the
// first start has to make them. A file that is missing, broken or from
// another version is as if it were not there: its sound is made again.
// Everything in it can be deleted at any time.
//
// A file is a magic number, the flags, the number of samples, the scale,
// the samples as 16-bit numbers (left, then right) and a checksum.
type cache struct {
	dir string
	// base is what the synth, the version and the materials are: a part of
	// each key.
	base []byte
}

const (
	cacheMagic  = "EKsound1"
	cacheHeader = len(cacheMagic) + 12
	cacheExt    = ".sound"
	flagLoop    = 1
	flagStereo  = 2
)

// key names the file of a recipe's variation by everything that the sound
// is made from, with the recipes inside it.
func (c *cache) key(b synth.Bank, recipe string, variation int) string {
	h := sha256.New()
	h.Write(c.base)
	fmt.Fprintf(h, "%d\n", variation)
	var walk func(name string, depth int)
	walk = func(name string, depth int) {
		r := b[name]
		j, _ := json.Marshal(r)
		fmt.Fprintf(h, "%s %s\n", name, j)
		if r == nil || depth > synth.MaxDepth {
			return
		}
		for _, l := range r.Layers {
			if l.Recipe != nil {
				walk(l.Recipe.Name, depth+1)
			}
		}
	}
	walk(recipe, 0)
	return hex.EncodeToString(h.Sum(nil)[:16])
}

func (c *cache) path(key string) string { return filepath.Join(c.dir, key+cacheExt) }

// has says that there is a file, and that it is still wanted. Whether it
// is a good one shows when it is read.
func (c *cache) has(key string) bool {
	i, err := os.Stat(c.path(key))
	if err != nil {
		return false
	}
	if now := time.Now(); now.Sub(i.ModTime()) > 24*time.Hour {
		_ = os.Chtimes(c.path(key), now, now)
	}
	return true
}

func (c *cache) read(key string) (*synth.Sound, error) {
	b, err := os.ReadFile(c.path(key))
	if err != nil {
		return nil, err
	}
	return decodeSound(b)
}

// write puts a sound in the folder. It is written beside its place and
// then moved there, so that a game that stops half way leaves no half.
func (c *cache) write(key string, s *synth.Sound) error {
	f, err := os.CreateTemp(c.dir, "new-*.tmp")
	if err != nil {
		return err
	}
	_, err = f.Write(encodeSound(s))
	if err = errors.Join(err, f.Close()); err == nil {
		err = os.Rename(f.Name(), c.path(key))
	}
	if err != nil {
		_ = os.Remove(f.Name())
	}
	return err
}

// clean deletes the cache's own files that nothing has asked for in
// cacheDays.
func (c *cache) clean() {
	files, _ := os.ReadDir(c.dir)
	for _, f := range files {
		if e := filepath.Ext(f.Name()); e != cacheExt && !(e == ".tmp" && strings.HasPrefix(f.Name(), "new-")) {
			continue
		}
		if i, err := f.Info(); err == nil && i.Mode().IsRegular() && time.Since(i.ModTime()) > cacheDays*24*time.Hour {
			_ = os.Remove(filepath.Join(c.dir, f.Name()))
		}
	}
}

func encodeSound(s *synth.Sound) []byte {
	flags, sides := uint32(0), [][]float32{s.L}
	if s.Loop {
		flags |= flagLoop
	}
	if s.R != nil {
		flags |= flagStereo
		sides = append(sides, s.R)
	}
	var peak float32
	for _, side := range sides {
		for _, x := range side {
			peak = max(peak, abs(x))
		}
	}
	scale := peak / math.MaxInt16
	b := make([]byte, 0, cacheHeader+2*len(s.L)*len(sides)+4)
	b = append(b, cacheMagic...)
	b = binary.LittleEndian.AppendUint32(b, flags)
	b = binary.LittleEndian.AppendUint32(b, uint32(len(s.L)))
	b = binary.LittleEndian.AppendUint32(b, math.Float32bits(scale))
	for _, side := range sides {
		for _, x := range side {
			v := int16(0)
			if scale > 0 {
				v = int16(math.Round(float64(x / scale)))
			}
			b = binary.LittleEndian.AppendUint16(b, uint16(v))
		}
	}
	return binary.LittleEndian.AppendUint32(b, crc32.ChecksumIEEE(b))
}

func decodeSound(b []byte) (*synth.Sound, error) {
	if len(b) < cacheHeader+4 || !bytes.HasPrefix(b, []byte(cacheMagic)) {
		return nil, errors.New("it is not a kept sound")
	}
	body, sum := b[:len(b)-4], binary.LittleEndian.Uint32(b[len(b)-4:])
	if crc32.ChecksumIEEE(body) != sum {
		return nil, errors.New("it is broken")
	}
	at := len(cacheMagic)
	flags, n := binary.LittleEndian.Uint32(b[at:]), int(binary.LittleEndian.Uint32(b[at+4:]))
	scale := math.Float32frombits(binary.LittleEndian.Uint32(b[at+8:]))
	sides := 1
	if flags&flagStereo != 0 {
		sides = 2
	}
	data := body[cacheHeader:]
	if len(data) != 2*n*sides {
		return nil, errors.New("its length is wrong")
	}
	side := func(data []byte) []float32 {
		out := make([]float32, n)
		for i := range out {
			out[i] = float32(int16(binary.LittleEndian.Uint16(data[2*i:]))) * scale
		}
		return out
	}
	s := &synth.Sound{L: side(data[:2*n]), Loop: flags&flagLoop != 0}
	if sides == 2 {
		s.R = side(data[2*n:])
	}
	return s, nil
}

// probe makes a short recipe of each kind of maker and gives what came
// out, so that a synth that makes them another way has other keys: nobody
// has to remember CacheVersion when they work on the synth.
func probe(b synth.Bank, m synth.Maker) []byte {
	h := sha256.New()
	fmt.Fprintf(h, "%d %s\n", CacheVersion, version.Version)
	materials, _ := json.Marshal(synth.Materials)
	h.Write(materials)
	seen := map[string]bool{}
	for _, n := range names(b) {
		r := b[n]
		if r.Loop != nil || r.LengthMS > 3000 {
			continue
		}
		fresh := false
		see := func(kind string, is bool) {
			if is && !seen[kind] {
				seen[kind], fresh = true, true
			}
		}
		see("room", r.Room != nil)
		for _, l := range r.Layers {
			see("noise", l.Noise != nil)
			see("tone", l.Tone != nil)
			see("struck", l.Struck != nil)
			see("string", l.String != nil)
			see("grains", l.Grains != nil)
			see("voice", l.Voice != nil)
			see("recipe", l.Recipe != nil)
		}
		if !fresh {
			continue
		}
		// Variation 1 draws its vary as well.
		if s, err := makeSound(m, n, 1); err == nil {
			h.Write(encodeSound(s))
		}
	}
	return h.Sum(nil)
}
