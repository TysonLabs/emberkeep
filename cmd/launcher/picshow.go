package main

import (
	"runtime"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/worldmap"
)

// worldPic is the picture a world shows, as the window holds it.
type worldPic struct {
	key    string       // the land drawn in tex; "" for the dusk art
	tex    rl.Texture2D // its texture, once loaded
	save   saveStamp    // the save as it was last read
	gen    int          // a look asked for with another gen is not used
	asking bool         // a look is on its way
	looked time.Time    // when the last look was asked for
}

// pictures holds every world's picture. Looks are made one at a time on
// a goroutine of its own, so the window never waits for one.
type pictures struct {
	by    map[string]*worldPic
	gen   int
	asks  chan picAsk
	found chan picFound
}

// worker makes the looks, one at a time, until asks is closed.
func (p *pictures) worker() {
	for a := range p.asks {
		p.found <- lookPicture(a, llog.Printf)
	}
}

// texture gives the texture of a world's picture, or one with ID 0 when
// the world shows the dusk art. It asks for a look when one is due.
func (p *pictures) texture(dir, id, home string) rl.Texture2D {
	if p.by == nil {
		p.by = map[string]*worldPic{}
		p.asks = make(chan picAsk, worldsMax)
		p.found = make(chan picFound, worldsMax)
		go p.worker()
	}
	w := p.by[id]
	if w == nil {
		p.gen++
		w = &worldPic{gen: p.gen}
		p.by[id] = w
	}
	if !w.asking && time.Since(w.looked) >= pictureLook {
		select {
		case p.asks <- picAsk{dir: dir, id: id, home: home, gen: w.gen, was: w.save, key: w.key}:
			w.asking, w.looked = true, time.Now()
		default: // asked again next frame
		}
	}
	return w.tex
}

// take puts in place what the looks found. It is called once a frame,
// before anything is drawn.
func (p *pictures) take() {
	for {
		select {
		case f := <-p.found:
			p.use(f)
		default:
			return
		}
	}
}

func (p *pictures) use(f picFound) {
	w := p.by[f.id]
	if w == nil || w.gen != f.gen {
		return // the world was removed while it was looked at
	}
	w.asking, w.save = false, f.save
	switch f.kind {
	case picNone:
		w.drop()
	case picPicture:
		w.drop()
		img := rl.NewImage(f.img.Pix, worldmap.Width, worldmap.Height, 1, rl.UncompressedR8g8b8a8)
		w.tex = rl.LoadTextureFromImage(img)
		runtime.KeepAlive(f.img)
		if w.tex.ID == 0 {
			w.save = saveStamp{} // try again at the next look
			break
		}
		rl.SetTextureFilter(w.tex, rl.FilterBilinear)
		w.key = f.key
	}
}

// drop goes back to the dusk art.
func (w *worldPic) drop() {
	if w.tex.ID != 0 {
		rl.UnloadTexture(w.tex)
	}
	w.tex, w.key = rl.Texture2D{}, ""
}

// forget drops a world's picture and its kept files: the world is taken
// off the list, and a new world may get its id.
func (p *pictures) forget(dir, id string) {
	if w := p.by[id]; w != nil {
		w.drop()
		delete(p.by, id)
	}
	forgetPictures(dir, id, "")
}

// busy says whether a look is on its way.
func (p *pictures) busy() bool {
	for _, w := range p.by {
		if w.asking {
			return true
		}
	}
	return false
}

// unload frees every texture, before the window closes.
func (p *pictures) unload() {
	for _, w := range p.by {
		w.drop()
	}
}
