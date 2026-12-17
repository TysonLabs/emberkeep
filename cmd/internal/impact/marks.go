package impact

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// The marks a hit leaves and the effects that follow it (issue #204, spec
// vfx_destruction_v1.md section 9), in data/effects/marks.json: the
// swing's trail, the slam's crack ring and ground ripple, the
// Cinderhound's scorch and embers, and a creature's defeat. Each name
// ends in its unit. Design changes the file, not the code. See "Effect
// settings" in docs/animation.md.

// marksVersion is the version of marks.json this code reads.
const marksVersion = 1

// MarksFile is the file data/effects/marks.json.
type MarksFile struct {
	Version   int              `json:"$schema_version"`
	Trail     TrailFile        `json:"trail"`
	CrackRing CrackRingFile    `json:"crack_ring"`
	Ripple    RippleFile       `json:"ripple"`
	Scorch    ScorchFile       `json:"scorch"`
	Embers    EmbersFile       `json:"embers"`
	Defeat    DefeatFile       `json:"defeat"`
	Quality   MarksQualityFile `json:"quality"`
}

// TrailFile is the ribbon that follows the swing's blade.
type TrailFile struct {
	// FromMS and ToMS are when it is laid, from the start of the swing.
	FromMS float64 `json:"from_ms"`
	ToMS   float64 `json:"to_ms"`
	// SegmentMS is how long each piece of it lasts, fading to nothing.
	SegmentMS float64 `json:"segment_ms"`
	// TipWidthBlocks is how wide it is at the tip, along the blade
	// towards the hand; never more than BladeShare of the blade.
	TipWidthBlocks float64 `json:"tip_width_blocks"`
	BladeShare     float64 `json:"blade_share"`
	// The inner edge, nearer the hand, and the outer edge at the tip.
	InnerColour  string  `json:"inner_colour"`
	InnerOpacity float64 `json:"inner_opacity"`
	OuterColour  string  `json:"outer_colour"`
	OuterOpacity float64 `json:"outer_opacity"`
}

// CrackRingFile is the ring of cracks a slam leaves round the middle of
// its shape.
type CrackRingFile struct {
	// GrowMS is when it grows from nothing to its whole radius, from the
	// hit.
	GrowMS       [2]float64 `json:"grow_ms"`
	RadiusBlocks float64    `json:"radius_blocks"`
	// Stage2WithinBlocks: cracks nearer the middle than this show the
	// second crack picture, the rest the first.
	Stage2WithinBlocks float64 `json:"stage_2_within_blocks"`
	// Rings are the cracks, laid round the middle in rings.
	Rings  []CrackRingRingFile `json:"rings"`
	StayMS float64             `json:"stay_ms"` // how long it stays from the hit
	FadeMS float64             `json:"fade_ms"` // the end of its stay it fades over
}

// CrackRingRingFile is one ring of cracks.
type CrackRingRingFile struct {
	RadiusBlocks float64 `json:"radius_blocks"`
	Count        int     `json:"count"`
	SizeBlocks   float64 `json:"size_blocks"` // the side of each crack picture
}

// RippleFile is the slam's ground lift: the top of each square of its
// shape lifts and drops back as a ripple moves out from the middle. It
// is drawn only; nothing in the world moves.
type RippleFile struct {
	LiftBlocks   float64 `json:"lift_blocks"`
	SpeedBlocksS float64 `json:"speed_blocks_s"`
	UpMS         float64 `json:"up_ms"`   // ease-out to the lift
	DownMS       float64 `json:"down_ms"` // ease-in back down
	BounceBlocks float64 `json:"bounce_blocks"`
	BounceMS     float64 `json:"bounce_ms"`
	// EndMS is the latest the last square finishes, from the hit: its up,
	// down and bounce come after the wave reaches it, so a wave that would
	// reach the farthest square too late goes out faster than
	// SpeedBlocksS (#204).
	EndMS float64 `json:"end_ms"`
}

// ScorchFile is the streak the Cinderhound's lunge burns on the ground
// behind it as it travels.
type ScorchFile struct {
	Colour      string  `json:"colour"`
	Opacity     float64 `json:"opacity"`
	WidthBlocks float64 `json:"width_blocks"`
	// Speckles are embers lying in the streak, laid as it grows, that
	// cool to its colour over CoolMS.
	Speckles      int     `json:"speckles"`
	SpeckleBlocks float64 `json:"speckle_blocks"`
	SpeckleColour string  `json:"speckle_colour"`
	CoolMS        float64 `json:"cool_ms"`
	// Each part of the streak stays StayMS at full strength from when it
	// is laid, and then fades over FadeMS: the fade comes after the stay,
	// not in it (#204). Unlike the crack ring's, whose fade is the end of
	// its stay.
	StayMS float64 `json:"stay_ms"`
	FadeMS float64 `json:"fade_ms"`
}

// EmbersFile is the embers that rise from the Cinderhound's paws during
// its skid.
type EmbersFile struct {
	// FromMS and ToMS are when they rise, from the hit.
	FromMS  float64 `json:"from_ms"`
	ToMS    float64 `json:"to_ms"`
	EveryMS float64 `json:"every_ms"`
	// Emitter is what rises each time: kind ember.
	Emitter EmitterFile `json:"emitter"`
}

// DefeatFile is how a creature goes when it is defeated: it shrinks to
// nothing, and puffs and sparkles rise where it was.
type DefeatFile struct {
	ShrinkMS   float64       `json:"shrink_ms"`
	LiftBlocks float64       `json:"lift_blocks"` // how far above its feet the puffs start
	Emitters   []EmitterFile `json:"emitters"`
}

// MarksQualityFile is what each effects quality keeps of the marks.
type MarksQualityFile struct {
	High MarksCapsFile `json:"high"`
	Low  MarksCapsFile `json:"low"`
	Off  MarksCapsFile `json:"off"`
}

// MarksCapsFile is what one effects quality keeps.
type MarksCapsFile struct {
	TrailShare     float64 `json:"trail_share"` // the share of the trail's pieces drawn: 1 all, 0.5 half, 0 none
	Ripple         bool    `json:"ripple"`
	EmbersOnScreen int     `json:"embers_on_screen"`
}

// ReadMarks reads a marks.json file. name is for messages.
func ReadMarks(name string, b []byte) (MarksFile, error) {
	var f MarksFile
	if err := strictjson.Decode(b, &f); err != nil {
		return MarksFile{}, fmt.Errorf("%s: %w", name, err)
	}
	if err := f.check(); err != nil {
		return MarksFile{}, fmt.Errorf("%s: %w", name, err)
	}
	return f, nil
}

// WriteMarks writes a marks.json file the same way every time.
func WriteMarks(f MarksFile) []byte {
	b, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		panic(err) // the file holds only numbers, strings and lists
	}
	return append(b, '\n')
}

func (f *MarksFile) check() error {
	if f.Version != marksVersion {
		return fmt.Errorf("$schema_version %d: this game reads version %d", f.Version, marksVersion)
	}
	var problems []string
	say := func(format string, a ...any) { problems = append(problems, fmt.Sprintf(format, a...)) }
	amount := func(name string, v, least, most float64) {
		if !(v >= least && v <= most) {
			say("%s is %v: from %v to %v", name, v, least, most)
		}
	}
	colour := func(name, c string) {
		if _, err := HexColour(c); err != nil {
			say("%s: %v", name, err)
		}
	}
	t := f.Trail
	amount("trail.from_ms", t.FromMS, 0, 10000)
	amount("trail.to_ms", t.ToMS, t.FromMS, 10000)
	amount("trail.segment_ms", t.SegmentMS, 1, 10000)
	amount("trail.tip_width_blocks", t.TipWidthBlocks, 0, 4)
	amount("trail.blade_share", t.BladeShare, 0, 1)
	colour("trail.inner_colour", t.InnerColour)
	colour("trail.outer_colour", t.OuterColour)
	amount("trail.inner_opacity", t.InnerOpacity, 0, 1)
	amount("trail.outer_opacity", t.OuterOpacity, 0, 1)

	c := f.CrackRing
	amount("crack_ring.grow_ms[0]", c.GrowMS[0], 0, 10000)
	amount("crack_ring.grow_ms[1]", c.GrowMS[1], c.GrowMS[0], 10000)
	amount("crack_ring.radius_blocks", c.RadiusBlocks, 0, 16)
	amount("crack_ring.stage_2_within_blocks", c.Stage2WithinBlocks, 0, 16)
	if len(c.Rings) > 16 {
		say("crack_ring.rings has %d: at most 16", len(c.Rings))
	}
	for i, r := range c.Rings {
		n := fmt.Sprintf("crack_ring.rings[%d]", i+1)
		amount(n+".radius_blocks", r.RadiusBlocks, 0, c.RadiusBlocks)
		amount(n+".size_blocks", r.SizeBlocks, 0, 4)
		if r.Count < 0 || r.Count > 64 {
			say("%s.count is %d: from 0 to 64", n, r.Count)
		}
	}
	amount("crack_ring.stay_ms", c.StayMS, c.GrowMS[1], 600000)
	amount("crack_ring.fade_ms", c.FadeMS, 0, c.StayMS)

	r := f.Ripple
	amount("ripple.lift_blocks", r.LiftBlocks, 0, 1)
	amount("ripple.speed_blocks_s", r.SpeedBlocksS, 0.1, 1000)
	amount("ripple.up_ms", r.UpMS, 1, 10000)
	amount("ripple.down_ms", r.DownMS, 1, 10000)
	amount("ripple.bounce_blocks", r.BounceBlocks, 0, r.LiftBlocks)
	amount("ripple.bounce_ms", r.BounceMS, 0, 10000)
	amount("ripple.end_ms", r.EndMS, r.UpMS+r.DownMS+r.BounceMS+1, 20000)

	s := f.Scorch
	colour("scorch.colour", s.Colour)
	colour("scorch.speckle_colour", s.SpeckleColour)
	amount("scorch.opacity", s.Opacity, 0, 1)
	amount("scorch.width_blocks", s.WidthBlocks, 0, 16)
	if s.Speckles < 0 || s.Speckles > 256 {
		say("scorch.speckles is %d: from 0 to 256", s.Speckles)
	}
	amount("scorch.speckle_blocks", s.SpeckleBlocks, 0, 1)
	amount("scorch.cool_ms", s.CoolMS, 0, 60000)
	amount("scorch.stay_ms", s.StayMS, 1, 600000)
	amount("scorch.fade_ms", s.FadeMS, 0, 60000)

	e := f.Embers
	amount("embers.from_ms", e.FromMS, 0, 10000)
	amount("embers.to_ms", e.ToMS, e.FromMS, 10000)
	amount("embers.every_ms", e.EveryMS, 10, 10000)
	if e.Emitter.Kind != kindEmber {
		say("embers.emitter.kind is %q: ember", e.Emitter.Kind)
	}
	problems = append(problems, e.Emitter.check("embers.emitter")...)

	d := f.Defeat
	amount("defeat.shrink_ms", d.ShrinkMS, 1, 10000)
	amount("defeat.lift_blocks", d.LiftBlocks, 0, 16)
	for i := range d.Emitters {
		n := fmt.Sprintf("defeat.emitters[%d]", i+1)
		if d.Emitters[i].Kind == kindEmber {
			say("%s.kind: an ember rises only with the Cinderhound's skid", n)
		}
		problems = append(problems, d.Emitters[i].check(n)...)
	}

	q := f.Quality
	for _, c := range []struct {
		name string
		c    MarksCapsFile
	}{{"high", q.High}, {"low", q.Low}, {"off", q.Off}} {
		amount("quality."+c.name+".trail_share", c.c.TrailShare, 0, 1)
		if c.c.EmbersOnScreen < 0 || c.c.EmbersOnScreen > 10000 {
			say("quality.%s.embers_on_screen is %d: from 0 to 10000", c.name, c.c.EmbersOnScreen)
		}
	}
	if q.Low.TrailShare > q.High.TrailShare || q.Off.TrailShare > q.Low.TrailShare ||
		q.Low.EmbersOnScreen > q.High.EmbersOnScreen || q.Off.EmbersOnScreen > q.Low.EmbersOnScreen ||
		(q.Low.Ripple && !q.High.Ripple) || (q.Off.Ripple && !q.Low.Ripple) {
		say("quality: low keeps more than high, or off more than low")
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return errors.New(strings.Join(problems, "; "))
	}
	return nil
}

// Set from marks.json (UseMarks).
var (
	tunedMarks    MarksFile
	emberEmitter  emitter
	defeatEmitter []emitter
)

// TunedMarks gives the marks.json in use.
func TunedMarks() MarksFile { return tunedMarks }

// UseMarks puts a marks.json in use. It must have been read with
// ReadMarks. It is not safe to call while effects are drawn or passed on
// another goroutine.
func UseMarks(f MarksFile) {
	tunedMarks = f
	emberEmitter = readyEmitter(f.Embers.Emitter)
	defeatEmitter = make([]emitter, len(f.Defeat.Emitters))
	for i, e := range f.Defeat.Emitters {
		defeatEmitter[i] = readyEmitter(e)
	}
}

// marksCaps gives what the effects quality in use keeps of the marks.
func marksCaps() MarksCapsFile {
	switch quality {
	case Low:
		return tunedMarks.Quality.Low
	case EffectsOff:
		return tunedMarks.Quality.Off
	}
	return tunedMarks.Quality.High
}

// BuiltInMarks reads the marks.json built into the program.
func BuiltInMarks() (MarksFile, error) {
	b, err := data.Effects.ReadFile("effects/marks.json")
	if err != nil {
		return MarksFile{}, err
	}
	return ReadMarks("marks.json", b)
}
