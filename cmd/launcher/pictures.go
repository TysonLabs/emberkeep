package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/TysonLabs/emberkeep/internal/bog"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/server"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
	"github.com/TysonLabs/emberkeep/internal/worldmap"
)

// World pictures (issue #196). Each world card and the Continue card show
// a picture of the world's land, drawn from the seed in its save. A
// picture is drawn once, on a goroutine of its own, and kept in
//
//	Emberkeep/pictures/<world id>-<seed>-<hexagons>[-bog<q>_<r>...][-land<sum>]-v<version>.png
//
// so a picture of another seed, or one drawn the old way, is never shown:
// its name does not match. A world with no save yet, and a world whose
// picture cannot be read or made, shows the dusk art.

const (
	picturesDir = "pictures"
	saveFile    = "world.emberkeep" // the server's save in a world's folder
	// pictureMaxBytes is the most a kept picture may be. A picture of the
	// right size is far less; a bigger file is not read.
	pictureMaxBytes = 4 << 20
	// pictureLook is how often a world's save is looked at again, for a
	// new world's first save or a copy put back.
	pictureLook = 3 * time.Second
)

// saveStamp is what a save looked like: when it was written, and its
// size. An unchanged save is not read again.
type saveStamp struct {
	at   time.Time
	size int64
}

// picAsk asks for the picture of one world.
type picAsk struct {
	dir, id, home string
	gen           int
	was           saveStamp // the save as it was last read
	key           string    // the picture shown now, "" for the dusk art
}

// picKind is what a look at a world's picture found.
type picKind int

const (
	picSame    picKind = iota // nothing to change: what is shown is right, or nothing can be told now
	picNone                   // the world has no save: show the dusk art
	picPicture                // a picture to show, in img
)

// picFound is what a look at a world's picture found.
type picFound struct {
	id   string
	gen  int
	kind picKind
	key  string
	img  *image.RGBA
	save saveStamp
}

// pictureKey names a land's picture: it changes when the seed, the land's
// size, its layout, where any of its zones is (#599) or the way pictures are
// drawn changes. The stage of its Home Keep is not in it: the picture is of the
// land, and shows no building. What a land has not got is not
// in it, so a world keeps its key, and its kept picture, when the game gets a
// new zone or layout. The key is part of a file's name, so all but the bog,
// which was there first, is a short sum.
func pictureKey(l worldgen.Land) string {
	bogs, more := "", ""
	for _, z := range l.Zones() {
		for _, h := range z.Hexes {
			if z.ID == bog.ZoneID {
				bogs += fmt.Sprintf("-bog%d_%d", h[0], h[1])
			} else {
				more += fmt.Sprintf(" %s %d %d", z.ID, h[0], h[1])
			}
		}
	}
	if l.Layout != hexgrid.Old {
		more += fmt.Sprintf(" layout %d", l.Layout)
	}
	if more != "" {
		sum := sha256.Sum256([]byte(more))
		more = fmt.Sprintf("-land%x", sum[:8])
	}
	return fmt.Sprintf("%d-%d%s%s-v%d", l.Seed, l.Players, bogs, more, worldmap.Version)
}

// picturePath gives where a world's picture of one land is kept.
func picturePath(dir, id, key string) string {
	return filepath.Join(dir, picturesDir, id+"-"+key+".png")
}

// lookPicture finds the picture a world should show. It reads the world's
// save only if it changed since the last look, reads a kept picture if
// there is one, and draws and keeps one if not. It is slow, so it runs on
// a goroutine of its own.
func lookPicture(a picAsk, logf func(string, ...any)) picFound {
	out := picFound{id: a.id, gen: a.gen, save: a.was}
	path := filepath.Join(worldDir(a.home), saveFile)
	info, err := os.Stat(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		// A save stopped half way leaves only the save before; the
		// world is still there.
		if _, err := os.Stat(path + ".bak"); errors.Is(err, fs.ErrNotExist) {
			out.kind, out.save = picNone, saveStamp{}
		}
		return out
	case err != nil:
		return out
	}
	stamp := saveStamp{info.ModTime(), info.Size()}
	if stamp == a.was {
		return out
	}
	f, err := os.Open(path)
	if err != nil {
		return out
	}
	land, err := server.ReadLand(f)
	f.Close()
	if err != nil {
		// A save being written, or one the server cannot read either:
		// keep what is shown, and look again later.
		return out
	}
	out.save = stamp
	key := pictureKey(land)
	if key == a.key {
		return out
	}
	kept := picturePath(a.dir, a.id, key)
	img, err := readPicture(kept)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			logf("the picture of world %s in %s cannot be read, so it is drawn again: %v", a.id, kept, err)
		}
		img = worldmap.Draw(land)
		if err := keepPicture(a.dir, a.id, kept, img); err != nil {
			logf("the picture of world %s could not be kept: %v", a.id, err)
		}
	}
	out.kind, out.key, out.img = picPicture, key, img
	return out
}

// readPicture reads a kept picture. The file is checked as if anyone
// could have written it: it must be a PNG no bigger than pictureMaxBytes,
// exactly the size of a picture.
func readPicture(path string) (*image.RGBA, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, pictureMaxBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > pictureMaxBytes {
		return nil, fmt.Errorf("it is more than %d bytes", pictureMaxBytes)
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if cfg.Width != worldmap.Width || cfg.Height != worldmap.Height {
		return nil, fmt.Errorf("it is %dx%d, not %dx%d", cfg.Width, cfg.Height, worldmap.Width, worldmap.Height)
	}
	decoded, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	img := image.NewRGBA(image.Rect(0, 0, worldmap.Width, worldmap.Height))
	draw.Draw(img, img.Bounds(), decoded, decoded.Bounds().Min, draw.Src)
	return img, nil
}

// keepPicture writes a world's picture where it is kept, under another
// name first so a half-written file is never read, and removes the
// world's pictures of other lands.
func keepPicture(dir, id, path string, img image.Image) error {
	folder := filepath.Join(dir, picturesDir)
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(folder, id+"-*.part")
	if err != nil {
		return err
	}
	err = png.Encode(tmp, img)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), path)
	}
	if err != nil {
		os.Remove(tmp.Name())
		return err
	}
	forgetPictures(dir, id, path)
	return nil
}

// forgetPictures removes a world's kept pictures, all but keep.
func forgetPictures(dir, id, keep string) {
	folder := filepath.Join(dir, picturesDir)
	entries, _ := os.ReadDir(folder)
	for _, e := range entries {
		name := e.Name()
		path := filepath.Join(folder, name)
		if path == keep || e.IsDir() || !strings.HasPrefix(name, id+"-") {
			continue
		}
		if strings.HasSuffix(name, ".png") || strings.HasSuffix(name, ".part") {
			os.Remove(path)
		}
	}
}
