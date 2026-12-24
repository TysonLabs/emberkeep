package main

import (
	"bytes"
	"embed"
	"image/color"
	"image/jpeg"
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/hints"
)

// The Codex's Mixes and Echoes (#483), after docs/storyboards/art/
// codex-hints.webp: black shapes on parchment and a riddle for what is not
// found, a half in its colours once its skill is seen, and the picture,
// the name and how to do it for what is.

// hintPhotos are the pictures of found mixes and Echoes, by the entry's id:
// cut from the combat storyboards by tools/codex_pictures.py.
//
//go:embed art/codex/*.jpg
var hintPhotos embed.FS

// hintTileH is how tall a mix's or an Echo's tile is: all of them fit on
// the page together, so that a player sees how many there are.
const hintTileH = 104

var (
	parchment = color.RGBA{0xCF, 0xC3, 0xA2, 0xFF} // behind a black shape
	shapeInk  = color.RGBA{0x0C, 0x0A, 0x09, 0xFF} // a shape not found
	halfEdge  = color.RGBA{0x9B, 0x83, 0xC4, 0xFF} // round what is half known
)

// hintArt holds the pictures of these pages, each made when first wanted.
type hintArt struct {
	photos    map[string]rl.Texture2D
	creatures map[string]rl.Texture2D // by the creature's folder; drawn from its own model
}

func (a *hintArt) unload() {
	for _, m := range []map[string]rl.Texture2D{a.photos, a.creatures} {
		for _, t := range m {
			if t.ID != 0 {
				rl.UnloadTexture(t)
			}
		}
	}
	*a = hintArt{}
}

// hasPhoto says whether an entry has a picture of what it does.
func hasPhoto(id string) bool {
	_, err := hintPhotos.Open("art/codex/" + id + ".jpg")
	return err == nil
}

// photo gives an entry's picture. One that does not load is empty.
func (a *hintArt) photo(id string) rl.Texture2D {
	if t, ok := a.photos[id]; ok {
		return t
	}
	var tex rl.Texture2D
	if b, err := hintPhotos.ReadFile("art/codex/" + id + ".jpg"); err == nil {
		if pic, err := jpeg.Decode(bytes.NewReader(b)); err != nil {
			glog.Printf("codex: %s: %v", id, err)
		} else {
			img := rl.NewImageFromImage(pic)
			tex = rl.LoadTextureFromImage(img)
			rl.UnloadImage(img)
			rl.GenTextureMipmaps(&tex)
			rl.SetTextureFilter(tex, rl.FilterTrilinear)
		}
	}
	if a.photos == nil {
		a.photos = map[string]rl.Texture2D{}
	}
	a.photos[id] = tex
	return tex
}

// creatureMoments is the moment of its attack each creature is shown at, in
// seconds: the one its riddle speaks of. The Seedling only stands.
var creatureMoments = map[string]float64{
	"sproutling": 0.9, "cinderhound": 0.3, "brambleback": 0.3, "mire_newt": 0.3, "bloom_spitter": 0.3,
	"drowned_gardener": 0.5, "bloomwarden": 0, "old_rootmother": 0.7, "nature_elemental": 0.7,
}

// prepareHints draws the pictures of the Echoes' creatures while the Codex
// is open, at most most of them in a frame. Call it outside any other
// drawing mode, before the frame's daylight is set: it sets full daylight.
func (s *scene) prepareHints(g *game, most int) {
	if !g.menu.open || g.menu.pane != paneCodex || len(creatureModels) == 0 {
		return
	}
	a := &s.hints
	if a.creatures == nil {
		a.creatures = map[string]rl.Texture2D{}
	}
	for _, c := range codexBook.Categories {
		for _, e := range c.Entries {
			if e.Echo == nil || most == 0 {
				continue
			}
			if _, ok := a.creatures[e.Echo.Creature]; !ok {
				a.creatures[e.Echo.Creature] = creaturePicture(e.Echo.Creature)
				most--
			}
		}
	}
}

// creaturePicture draws a creature alone, on nothing, cut to its shape.
func creaturePicture(folder string) rl.Texture2D {
	k := creature.Named(folder)
	m := modelOf(k)
	if m == nil {
		return rl.Texture2D{}
	}
	at, attacks := creatureMoments[folder]
	an := creature.Animator{Kind: k}
	an.At(creature.Motion{Attack: attacks}, at)
	stance, lift := an.Stance(nil)
	const side = 512
	reach := float32(max(k.Tall, k.Long, k.Wide))
	view := rl.LoadRenderTexture(side, side)
	defer rl.UnloadRenderTexture(view)
	figure.Daylight([3]float32{1, 1, 1}, [3]float32{1, 1, 1})
	rl.BeginTextureMode(view)
	rl.ClearBackground(rl.Blank)
	mid := float32(lift-k.Stand) + float32(k.Tall)/2
	rl.BeginMode3D(rl.Camera3D{
		Position: rl.NewVector3(1.2*reach, mid+0.7*reach, 2.4*reach), Target: rl.NewVector3(0, mid, 0),
		Up: rl.NewVector3(0, 1, 0), Fovy: 2.2 * reach, Projection: rl.CameraOrthographic,
	})
	(&figure.Figure{Model: m, Stance: stance, Lift: lift, Squash: float32(an.Squash()), Sun: 1}).Draw()
	rl.EndMode3D()
	rl.EndTextureMode()
	img := rl.LoadImageFromTexture(view.Texture)
	defer rl.UnloadImage(img)
	rl.ImageFlipVertical(img)
	rl.ImageAlphaCrop(img, 0.1)
	tex := rl.LoadTextureFromImage(img)
	rl.GenTextureMipmaps(&tex)
	rl.SetTextureFilter(tex, rl.FilterTrilinear)
	rl.SetTextureWrap(tex, rl.WrapClamp) // or one side of it shows at the other
	return tex
}

// photoIn draws a picture over all of a box, cut to the box's shape.
func (s *scene) photoIn(t rl.Texture2D, r ui.Rect) {
	if t.ID == 0 || t.Width == 0 || t.Height == 0 {
		return
	}
	w, h := float32(t.Width), float32(t.Height)
	z := min(w/r.W, h/r.H)
	src := rl.NewRectangle((w-r.W*z)/2, (h-r.H*z)/2, r.W*z, r.H*z)
	sc := s.hud.Scale()
	rl.DrawTexturePro(t, src, rl.NewRectangle(r.X*sc, r.Y*sc, r.W*sc, r.H*sc), rl.Vector2{}, 0, ui.White)
}

// pictureIn draws a picture as large as fits in a box, in its own shape.
func (s *scene) pictureIn(t rl.Texture2D, r ui.Rect, tint color.RGBA) {
	if t.ID == 0 || t.Width == 0 || t.Height == 0 {
		return
	}
	w, h := float32(t.Width), float32(t.Height)
	z := min(r.W/w, r.H/h)
	s.picture(t, ui.Rect{X: r.X + (r.W-w*z)/2, Y: r.Y + (r.H-h*z)/2, W: w * z, H: h * z}, tint)
}

// hintBox draws the box of a shape and gives the colour to draw it in:
// black on parchment, or its own colours once it is half known or found.
func (s *scene) hintBox(r ui.Rect, found, seen bool) color.RGBA {
	switch {
	case found:
		s.hud.Box(r, ui.Well, ui.Gold, ui.BorderWidth)
	case seen:
		s.hud.Box(r, ui.Well, halfEdge, 2)
	default:
		s.hud.Box(r, parchment, ui.Border, ui.BorderWidth)
		return shapeInk
	}
	return ui.White
}

// halfShape draws one half of a mix: its skill's picture, from the fighting
// bar, so that a player knows it again there.
func (s *scene) halfShape(r ui.Rect, h codex.Half, found, seen bool) {
	ink := s.hintBox(r, found, seen)
	k := hints.Skill(h)
	if k == nil {
		return
	}
	if draw := s.icons.skill(k.Name); draw != nil {
		sc := s.hud.Scale()
		in := r.Inset(4)
		draw(rl.NewRectangle(in.X*sc, in.Y*sc, in.W*sc, in.H*sc), ink)
	}
}

// drawLeaves draws an Echo's three leaves from x, lit from the left.
func (s *scene) drawLeaves(x, y, tall float32, lit int) {
	for i := range codex.EchoLeaves {
		c := ui.Unknown
		if i < lit {
			c = ui.Gold
		}
		drawLeaf(s.hud.Scale(), x+tall*0.75*float32(i)+tall*0.3, y+tall/2, tall, c)
	}
}

// drawLeaf draws an upright leaf round cx, cy: two arcs that meet in a
// point at each end, and a rib.
func drawLeaf(scale, cx, cy, tall float32, c color.RGBA) {
	const steps = 12
	var strip []rl.Vector2
	for i := range steps + 1 {
		v := float64(i) / steps
		half := tall * 0.27 * float32(math.Sin(math.Pi*v))
		y := cy - tall/2 + tall*float32(v)
		strip = append(strip, rl.NewVector2((cx+half)*scale, y*scale), rl.NewVector2((cx-half)*scale, y*scale))
	}
	rl.DrawTriangleStrip(strip, c)
	rl.DrawLineEx(rl.NewVector2(cx*scale, (cy-tall*0.3)*scale), rl.NewVector2(cx*scale, (cy+tall*0.3)*scale), max(1, tall*0.06*scale), ui.Well)
}

// hintTile gives the drawing of a mix's or an Echo's tile, as codexTile.
func (s *scene) hintTile(g *game) func(ui.Rect, *codex.Entry, bool, bool, bool) bool {
	return func(r ui.Rect, e *codex.Entry, found, selected, focused bool) bool {
		k := s.hud
		used, over := k.Pressed(r, true)
		body, edge, width := ui.PanelRaised, ui.Border, float32(ui.BorderWidth)
		if over || selected {
			body, edge = ui.PanelActive, ui.Gold
		}
		if selected {
			width = ui.SelectWidth
		}
		k.Box(r, body, edge, width)
		art := ui.Rect{X: r.X + 8, Y: r.Y + 8, W: r.W - 16, H: 62}
		if m := e.Mix; m != nil {
			w := (art.W - 8) / 2
			s.halfShape(ui.Rect{X: art.X, Y: art.Y, W: w, H: art.H}, m.First, found, hints.Seen(g.kept.known, m.First))
			s.halfShape(ui.Rect{X: art.X + w + 8, Y: art.Y, W: w, H: art.H}, m.Second, found, hints.Seen(g.kept.known, m.Second))
		} else {
			tries := g.kept.tries(e.ID)
			ink := s.hintBox(art, found, tries > 0)
			s.pictureIn(s.hints.creatures[e.Echo.Creature], art.Inset(4), ink)
			if tries > 0 && !found {
				s.drawLeaves(art.X+art.W-46, art.Y+6, 18, tries)
			}
		}
		name, ink := "???", ui.TextDim
		if found {
			name, ink = e.Name, ui.Text
		}
		name = fitIn(k, name, ui.Body, ui.Strong, r.W-16)
		k.Label(r.X+(r.W-k.Measure(name, ui.Body, ui.Strong))/2, r.Y+r.H-26, name, ui.Body, ui.Strong, ink)
		if focused {
			k.Box(ui.Rect{X: r.X - 3, Y: r.Y - 3, W: r.W + 6, H: r.H + 6}, color.RGBA{}, ui.Gold, ui.SelectWidth)
		}
		return used
	}
}

// drawHintPage draws a mix's or an Echo's page in a box: the pictures at
// the left, the words at the right, large enough to read aloud from.
func (s *scene) drawHintPage(g *game, e *codex.Entry, r ui.Rect) {
	k := s.hud
	found := g.found[e.ID]
	art := ui.Rect{X: r.X, Y: r.Y, W: min(600, r.W*0.58), H: r.H}
	if e.Mix != nil {
		s.drawMixArt(g, e, art, found)
	} else {
		s.drawEchoArt(g, e, art, found)
	}

	x := art.X + art.W + 32
	wide := r.X + r.W - x
	y := r.Y + 4
	if !found {
		k.Label(x, y, "???", ui.Title, ui.Display, ui.Gold)
		y += 48
		k.Chip(x, y, "Not found yet", ui.TextDim)
		y += 48
		y += k.Lines(x, y, wide, "\""+e.LockedHint+"\"", ui.Dialog, ui.Plain, ui.Text) + 20
		way := echoWay
		if e.Mix != nil {
			way = mixWay(e.Mix)
		} else if n := g.kept.tries(e.ID); n > 0 {
			way = bestTry(n)
		}
		k.Rule(x, y, wide)
		k.Lines(x, y+14, wide, way, ui.Heading, ui.Plain, ui.TextDim)
		return
	}
	y += k.Lines(x, y, wide, e.Name, ui.Title, ui.Display, ui.Gold) + 6
	cx := x
	for _, c := range e.Chips {
		if cx > x && cx+k.ChipWidth(c) > x+wide {
			cx, y = x, y+34
		}
		cx += k.Chip(cx, y, c, ui.Gold) + 8
	}
	y += 46
	y += k.Lines(x, y, wide, e.Body, ui.Heading, ui.Plain, ui.Text) + 12
	y += k.Lines(x, y, wide, e.Summary, ui.Body, ui.Plain, ui.TextDim) + 16
	if who := g.kept.first(e.ID); who != "" {
		did := "Found first by "
		if e.Echo != nil {
			did = "Learned first by "
		}
		y += k.Lines(x, y, wide, did+who, ui.Body, ui.Strong, ui.TextDim) + 16
	}
	if e.Echo != nil && k.Choice(ui.Rect{X: x, Y: y, W: min(wide, 200), H: 44}, "Do it now", ui.Positive, false) {
		g.echoNow(e.ID)
	}
}

// drawMixArt draws a mix's two halves with a plus, each with its skill's
// name once it is seen; and for a found one its picture above them.
func (s *scene) drawMixArt(g *game, e *codex.Entry, r ui.Rect, found bool) {
	k := s.hud
	const plus = 40
	tall := min(300, r.H-60)
	top := r.Y
	if found && hasPhoto(e.ID) {
		tall = 96
		photo := ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H - tall - 46}
		k.Box(photo, ui.Well, ui.Gold, 2)
		s.photoIn(s.hints.photo(e.ID), photo.Inset(2))
		top = photo.Y + photo.H + 14
	}
	w := (r.W - plus) / 2
	for i, h := range []codex.Half{e.Mix.First, e.Mix.Second} {
		seen := hints.Seen(g.kept.known, h)
		box := ui.Rect{X: r.X + float32(i)*(w+plus), Y: top, W: w, H: tall}
		s.halfShape(box, h, found, seen)
		word := halfWord(h, seen || found)
		word = fitIn(k, word, ui.Heading, ui.Strong, w)
		k.Label(box.X+(w-k.Measure(word, ui.Heading, ui.Strong))/2, box.Y+box.H+8, word, ui.Heading, ui.Strong, ui.Text)
	}
	mid := ui.Rect{X: r.X + w, Y: top, W: plus, H: tall}
	k.LabelIn(mid, "+", ui.Title, ui.Strong, ui.Gold)
}

// drawEchoArt draws an Echo's creature, or its picture once it is learned,
// over its three leaves.
func (s *scene) drawEchoArt(g *game, e *codex.Entry, r ui.Rect, found bool) {
	k := s.hud
	box := ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H - 60}
	lit := g.kept.tries(e.ID)
	ink := s.hintBox(box, found, lit > 0)
	if found && hasPhoto(e.ID) {
		s.photoIn(s.hints.photo(e.ID), box.Inset(2))
	} else {
		s.pictureIn(s.hints.creatures[e.Echo.Creature], box.Inset(20), ink)
	}
	if found {
		lit = codex.EchoLeaves
	}
	const leaf = 44
	s.drawLeaves(box.X+(box.W-leaf*2.1)/2, box.Y+box.H+10, leaf, lit)
	if lit > 0 || found {
		name := strings.Join(e.Chips[1:], "")
		k.Label(box.X, box.Y+box.H+20, name, ui.Heading, ui.Strong, ui.Text)
	}
}
