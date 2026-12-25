package impact

import (
	"embed"
	"fmt"
	"image"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/carve"
	"github.com/TysonLabs/emberkeep/internal/footing"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// What a hit throws up, for the eye only: pieces of the ground, puffs of
// dust, grass blades, sparks and splinters (particles.go, from
// emitters.json) and a flash over the shape. The ground itself carves:
// the server does that (internal/carve, cmd/internal/carving).

//go:embed effects/dust_0.png effects/dust_1.png effects/dust_2.png effects/dust_3.png
//go:embed effects/crack_1.png effects/crack_2.png
var pictures embed.FS

// Set from the effect settings (settings.go).
var (
	flashShare  float64 // how opaque the flash over the shape is at its start
	flashColour rl.Color
	flashLift   float32 // how far above the ground the flash lies, from vfx.json
	decalLift   float32 // how far above the ground the crack ring and scorch lie, from vfx.json
)

// Throws gives how long the flash over the shape of each kind of hit
// lasts (0 for none).
var Throws [Kinds]Throw

// Throw is what one kind of hit shows on the ground besides what it
// throws up.
type Throw struct {
	Flash float64 // seconds
}

// flash is the pale flash over a shape on the ground.
type flash struct {
	shape     *Shape
	age, last float64
	share     float64 // of its strength: less with Reduced motion
}

// Effects is everything thrown up that is still in the air. The zero
// value has nothing.
type Effects struct {
	parts    [pools][]particle
	flashes  []flash
	rings    []crackRing
	ripples  []ripple
	scorches []scorch
	sources  []emberSource
	runs     map[AbilityKey]*abilityRun // the ability effects running (abilityfx.go)
	motes    []mote                     // what they made
	ribbons  map[ribbonKey]*ribbon      // the bands they lay (#354)
	// ribbonPoints is how many points the ribbons have, for the cap.
	ribbonPoints int
	// Surface, if set, gives the ground's top at (x, z) under a flat top
	// at y, and whether the ground is carved there: a slam's crack ring
	// lies in its crater and stays as long as the crater (#203).
	Surface func(x, y, z float64) (top float64, carved bool)
	// Lay, if set, gives the ground within reach of a place, or nil where
	// it is flat at the place's own height (#506): what lies on the ground
	// follows its slopes and steps.
	Lay func(at [3]float64, reach float64) *footing.Patch
	// Ground, if set, gives the block whose top is under (x, z) near a
	// height: the colour and the manner of the cubes a skill's hit throws
	// (#479). Danger, if set, says whether an enemy's telegraph shows
	// there now: less is thrown there.
	Ground func(x, y, z float64) world.BlockID
	Danger func(x, z float64) bool
	// clock is the seconds passed, and gate the bright flashes in the last
	// of them. friendMotes is how many motes and ribbon points are
	// friends', for their share of the cap.
	clock       float64
	gate        flashGate
	friendMotes int
}

// Clone gives a copy that shares nothing with e, so a tool can keep a
// moment and go on from it later. The shapes the flashes are over are
// shared: nothing changes a shape once it is thrown.
func (e *Effects) Clone() Effects {
	c := Effects{
		flashes: append([]flash(nil), e.flashes...),
		Surface: e.Surface, Lay: e.Lay,
		Ground: e.Ground, Danger: e.Danger,
		clock: e.clock, gate: flashGate{at: append([]float64(nil), e.gate.at...)}, friendMotes: e.friendMotes,
		// The marks' own slices are never changed in place, only
		// replaced, so a copy of the list is a copy of them.
		rings:    append([]crackRing(nil), e.rings...),
		ripples:  append([]ripple(nil), e.ripples...),
		scorches: append([]scorch(nil), e.scorches...),
		sources:  append([]emberSource(nil), e.sources...),
		motes:    append([]mote(nil), e.motes...),
	}
	if e.runs != nil {
		c.runs = make(map[AbilityKey]*abilityRun, len(e.runs))
		for k, r := range e.runs {
			run := *r
			run.owed = append([]float64(nil), r.owed...)
			c.runs[k] = &run
		}
	}
	if e.ribbons != nil {
		c.ribbons = make(map[ribbonKey]*ribbon, len(e.ribbons))
		for k, r := range e.ribbons {
			c.ribbons[k] = &ribbon{em: r.em, grown: r.grown, friend: r.friend, points: append([]ribbonPoint(nil), r.points...)}
		}
		c.ribbonPoints = e.ribbonPoints
	}
	for k := range e.parts {
		c.parts[k] = append([]particle(nil), e.parts[k]...)
	}
	return c
}

// Counts gives how many pieces of the ground, puffs and flashes there are.
func (e *Effects) Counts() (pieces, puffs, flashes int) {
	return len(e.parts[poolDebris]), len(e.parts[poolPuffs]), len(e.flashes)
}

// Flash gives how old the flash at a place is, and how long it lasts.
func (e *Effects) Flash(i int) (age, last float64) {
	return e.flashes[i].age, e.flashes[i].last
}

// FlashOver flashes a shape for a time. The squares where danger says an
// enemy's telegraph shows are left out, unless in_telegraph.ground_flash
// in emitters.json allows them.
func (e *Effects) FlashOver(s *Shape, last float64, danger func(x, z float64) bool) {
	if s == nil || len(s.Squares) == 0 || last <= 0 {
		return
	}
	if danger != nil && !tunedEmitters.InTelegraph.GroundFlash {
		kept := &Shape{Side: s.Side, Colour: s.Colour, Pale: s.Pale, On: s.On}
		for _, q := range s.Squares {
			if !danger(float64(q[0]+s.Side/2), float64(q[2]+s.Side/2)) {
				kept.Squares = append(kept.Squares, q)
			}
		}
		if len(kept.Squares) == 0 {
			return
		}
		s = kept
	}
	e.flashes = append(e.flashes, flash{shape: s, last: last, share: FlashShare()})
}

// Slam throws up what a shield slam in the ground throws: its emitters
// and its material's extras, and the flash over its shape.
func (e *Effects) Slam(h Hit) {
	e.Emit(h)
	if h.Shape == nil || len(h.Shape.Squares) == 0 {
		return
	}
	if (!h.Friend || tunedBeats.Friend.Flash) && e.MayFlash(false) {
		e.FlashOver(h.Shape, Throws[Ground].Flash, h.Danger)
	}
	e.Ring(h.Seed, h.At)
	if !reducedMotion || !tunedBeats.Calm.Still {
		e.Ripple(h.Shape, h.At, h.Ground)
	}
	// The slam is the Sword & Shield's: its plates of light stand up at
	// the hit as the weapon grows (#479).
	e.weaponShapes("sword_shield", h.Seed, Anchor{At: h.At, Dir: [3]float64{math.Cos(h.Facing), 0, math.Sin(h.Facing)}, Level: h.Level, Friend: h.Friend}, h.At)
}

// Pass moves everything on by dt seconds, and lets go of what is over.
func (e *Effects) Pass(dt float64) {
	if !(dt > 0) {
		return
	}
	e.clock += dt
	e.passParts(dt)
	flashes := e.flashes[:0]
	for _, f := range e.flashes {
		if f.age += dt; f.age < f.last {
			flashes = append(flashes, f)
		}
	}
	e.flashes = flashes
	e.passMarks(dt)
	e.passAbilities(dt)
}

// Frames are the pictures of a puff of dust and of the two kinds of crack
// in a slam's crack ring. Loading them needs the window open.
type Frames struct {
	dust   [4]rl.Texture2D
	cracks [2]rl.Texture2D
	atlas  rl.Texture2D // the blocks' pictures, for the ripple's lifted tops
	// sprites and glow are the ability effects' pictures (#354,
	// sprites.go): the pixel-art sheet, drawn sharp, and the soft glow,
	// drawn smooth.
	sprites, glow rl.Texture2D
}

// LoadFrames puts the pictures on the graphics card.
func LoadFrames() (f Frames, err error) {
	load := func(name string) (rl.Texture2D, error) {
		b, err := pictures.ReadFile(name)
		if err != nil {
			return rl.Texture2D{}, err
		}
		img := rl.LoadImageFromMemory(".png", b, int32(len(b)))
		t := rl.LoadTextureFromImage(img)
		rl.UnloadImage(img)
		return t, nil
	}
	for i := range f.dust {
		if f.dust[i], err = load(fmt.Sprintf("effects/dust_%d.png", i)); err != nil {
			f.Unload()
			return Frames{}, err
		}
	}
	for i := range f.cracks {
		if f.cracks[i], err = load(fmt.Sprintf("effects/crack_%d.png", i+1)); err != nil {
			f.Unload()
			return Frames{}, err
		}
	}
	img := rl.NewImageFromImage(atlas.Image(carve.Tuned().ExposedShares()))
	f.atlas = rl.LoadTextureFromImage(img)
	rl.UnloadImage(img)
	rl.SetTextureFilter(f.atlas, rl.FilterPoint)
	f.sprites = textureOf(SpriteSheet())
	rl.SetTextureFilter(f.sprites, rl.FilterPoint)
	f.glow = LoadGlow().glow
	return f, nil
}

// LoadGlow puts only the soft glow on the graphics card: all DrawHalos
// needs.
func LoadGlow() Frames {
	f := Frames{glow: textureOf(GlowPicture())}
	rl.SetTextureFilter(f.glow, rl.FilterBilinear)
	return f
}

// Unload takes the pictures off the graphics card.
func (f *Frames) Unload() {
	for _, t := range append(append(f.dust[:], f.cracks[:]...), f.atlas, f.sprites, f.glow) {
		if t.ID != 0 {
			rl.UnloadTexture(t)
		}
	}
	*f = Frames{}
}

// Draw draws everything, in the design's order: the decals, the flash,
// then what is thrown up. A caller that draws the shapes on the ground
// draws the layers itself, with the shapes between the flash and what is
// thrown up (DrawDecals, DrawFlashes, DrawThrown). It must be called
// inside the 3D view. With no frames, the dust is left out.
func (e *Effects) Draw(lens rl.Camera3D, f *Frames) {
	e.DrawDecals(f)
	e.DrawFlashes()
	e.DrawThrown(lens, f)
}

// DrawDecals draws what lies on the ground: the crack rings, the lifted
// ground of a ripple and the scorches. It comes first, after the world
// and the figures. The cracks that stood in for chips went when the
// ground really carved (#203).
func (e *Effects) DrawDecals(f *Frames) {
	e.drawMarks(f) // with no pictures, the scorch alone
}

// DrawCreatureEffects draws what a creature's attack makes that shows
// over the telegraphs (spec section 4): its embers. Draw it after the
// telegraphs.
func (e *Effects) DrawCreatureEffects(lens rl.Camera3D) { e.drawEmbers(lens) }

// DrawFlashes draws the pale flash over a slam's shape, with the gold
// shapes on the ground.
func (e *Effects) DrawFlashes() {
	for _, fl := range e.flashes {
		c := WithShare(flashColour, flashShare*fl.share*(1-fl.age/fl.last))
		for _, q := range fl.shape.Squares {
			lift := float32(e.LiftAt(float64(q[0]+fl.shape.Side/2), float64(q[2]+fl.shape.Side/2)))
			fl.shape.flat([4]float32{q[0], q[2], q[0] + fl.shape.Side, q[2] + fl.shape.Side}, q[1], flashLift+lift, c)
		}
	}
}

// DrawThrown draws what is thrown up: the pieces, the blades, the
// splinters, the puffs and the sparks. It comes after the shapes on the
// ground and before the enemies' telegraphs, and writes no depth, so a
// telegraph always shows over it (spec section 4).
func (e *Effects) DrawThrown(lens rl.Camera3D, f *Frames) { e.drawParts(lens, f) }

// shaded gives a colour lightened or darkened by a share of its
// brightness, never past white.
func shaded(c rl.Color, share float64) rl.Color {
	f := func(v uint8) uint8 { return uint8(math.Min(255, math.Round(float64(v)*share))) }
	return rl.NewColor(f(c.R), f(c.G), f(c.B), c.A)
}

// textureOf puts a picture on the graphics card. Its bytes go as they
// are: straight alpha, as raylib draws it. (rl.NewImageFromImage reads
// colours premultiplied, which made a white sprite's soft edge grey,
// seen once the motes were drawn see-through, #355.)
func textureOf(img *image.NRGBA) rl.Texture2D {
	b := img.Bounds()
	pix := img.Pix
	if img.Stride != 4*b.Dx() || b.Min != (image.Point{}) {
		pix = image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy())).Pix
		for y := range b.Dy() {
			copy(pix[y*4*b.Dx():(y+1)*4*b.Dx()], img.Pix[img.PixOffset(b.Min.X, b.Min.Y+y):])
		}
	}
	im := rl.NewImage(pix, int32(b.Dx()), int32(b.Dy()), 1, rl.UncompressedR8g8b8a8)
	return rl.LoadTextureFromImage(im) // the bytes are Go's: nothing to unload
}

// ground gives the ground within reach of a place, or nil for flat ground
// at its own height.
func (e *Effects) ground(at [3]float64, reach float64) *footing.Patch {
	if e.Lay == nil {
		return nil
	}
	return e.Lay(at, reach)
}
