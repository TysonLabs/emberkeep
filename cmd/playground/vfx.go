package main

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Switches for reviewing effects without a server (issue #207, spec
// vfx_destruction_v1.md section 12): -vfx NAME and -move NAME pick what to
// show by the design's names, -material the ground, -cam the camera, and
// -seed, -quality and -noshake how the effects play. They only set what
// the other options set, so they work with -out sheets, -snap, -frames-out
// and the window alike. See "Reviewing effects" in docs/playground.md.

// effect is one effect -vfx can show: the movement that makes it, and how
// the playground shows it.
type effect struct {
	name      string
	model     string // a creature's name, or "" for the character -model picks
	motion    string
	effects   bool       // the hit preview (-effects)
	telegraph bool       // the creature's ground telegraph (-telegraph)
	defeat    bool       // the creature's defeat, played again and again
	regrow    bool       // the carved ground growing back (-carved)
	carves    bool       // the stage is carved ground (-carved 0 if not given), so its carve shows
	build     buildShown // a Build Mode place or break (#280)
	ability   string     // an ability effect of abilities.json (#355, abilityfx.go)
	about     string
}

// effects are the effects that exist today, in the order -vfx lists them.
// A lane that builds a new effect registers it here (registerEffect) and
// takes its name off comingEffects.
var effects = []effect{
	{name: "swing", motion: "slash", effects: true,
		about: "the basic attack: the blade tip's chip in the ground (8 pieces and the ground's extras), a light hit on the dummy, its flash, rock and dust, the hold and the shake"},
	{name: "slam", motion: "slam", effects: true,
		about: "the shield slam: a heavy hit, felt in the ground: 30 pieces, the ground's extras, the flash and the crack ring over its shape"},
	{name: "lunge", model: "Cinderhound", motion: "attack", telegraph: true, carves: true,
		about: "the Cinderhound's Ember Lunge with its ground telegraph, the scorch along its strip, the furrow its skid carves, growing from its hit to 300 ms later, the 12 pieces of its skid and its embers"},
	{name: "sproutling-land", model: "Sproutling", motion: "attack", telegraph: true,
		about: "the Sproutling's hop and landing with its ground telegraph, the 10 pieces of its landing and 8 puffs round the circle's edge"},
}

func init() {
	registerEffect(effect{name: "dodge", motion: "roll", effects: true,
		about: "the dodge roll: 3 puffs behind the feet at its start, 2 at its feet at its end, in the ground's colour"})
	registerEffect(effect{name: "defeat", model: "Sproutling", motion: "stand", defeat: true,
		about: "a creature's defeat: it shrinks away over 200 ms, and 8 soft puffs and 6 pale blue sparkles rise where it was; it plays again every 1.5 s"})
	registerEffect(effect{name: "regrow", motion: "stand", regrow: true,
		about: "carved ground growing back: what -carved slams carved (1 if not given) rises over 800 ms, the lower layer first, under the sky mend shimmer"})
	registerEffect(effect{name: "build-break", motion: pose.BuildSwing, effects: true, build: buildBreak,
		about: "a break in Build Mode: the swing, and a puff of 8 bits of the -material's block from the 2x2x2 cube in front of the character as the swing starts"})
	registerEffect(effect{name: "build-place", motion: pose.BuildSwing, effects: true, carves: true, build: buildPlace,
		about: "a place in Build Mode: the swing, and a 2x2x2 cube of the -material's block in front of the character popping in from 85% of its size to its whole size over 60 ms as the swing starts"})
}

// comingEffects are effects the design names (spec section 12) that are
// not built yet. -vfx refuses them, saying so.
var comingEffects = []string{"dodge", "roll", "defeat", "break-crate", "break-barrel", "break-fence", "break-crystal", "break-wall", "regrow"}

// registerEffect adds an effect -vfx can show. A name already known is a
// mistake in the program.
func registerEffect(e effect) {
	if _, err := effectNamed(e.name); err == nil {
		panic("playground: the effect " + e.name + " is registered twice")
	}
	effects = append(effects, e)
	comingEffects = slices.DeleteFunc(comingEffects, func(n string) bool { return n == e.name })
}

// effectNames lists the effects -vfx can show.
func effectNames() string {
	n := make([]string, len(effects))
	for i, e := range effects {
		n[i] = e.name
	}
	return strings.Join(n, ", ")
}

// effectNamed gives an effect by its name.
func effectNamed(name string) (effect, error) {
	for _, e := range effects {
		if strings.EqualFold(e.name, name) {
			return e, nil
		}
	}
	if slices.Contains(comingEffects, strings.ToLower(name)) {
		return effect{}, fmt.Errorf("-vfx %s is not built yet; the effects are %s", name, effectNames())
	}
	return effect{}, fmt.Errorf("there is no effect called %q; the effects are %s", name, effectNames())
}

// moves are the design's names for the movements -move takes, and what
// each plays.
var moves = []effect{
	{name: "swing", motion: "slash"},
	{name: "slam", motion: "slam"},
	{name: "dodge", motion: "roll"},
	{name: "lunge", model: "Cinderhound", motion: "attack"},
}

func moveNames() string {
	n := make([]string, len(moves))
	for i, m := range moves {
		n[i] = m.name
	}
	return strings.Join(n, ", ")
}

// picked is what the options pick to show.
type picked struct {
	model, motion              string
	effects, telegraph, defeat bool
	regrow, carves             bool
	build                      buildShown
	ability                    string
}

// pickEffect works out what -vfx and -move ask for, on top of what the
// other options picked. given says whether an option was given. -vfx and
// -move pick the movement, so -motion does not go with them; a creature's
// effect picks the creature, so -model may only name the same one.
func pickEffect(vfx, move string, given func(string) bool, p picked) (picked, error) {
	if vfx == "" && move == "" {
		return p, nil
	}
	var e effect
	switch {
	case vfx != "":
		var err error
		if e, err = effectNamed(vfx); err != nil {
			return p, err
		}
		if move != "" {
			m, err := moveNamed(move)
			if err != nil {
				return p, err
			}
			if m.model != e.model || m.motion != e.motion {
				return p, fmt.Errorf("-vfx %s plays its own movement: -move %s does not go with it", vfx, move)
			}
		}
	default:
		var err error
		if e, err = moveNamed(move); err != nil {
			return p, err
		}
	}
	which := "-vfx " + vfx
	if vfx == "" {
		which = "-move " + move
	}
	if given("motion") {
		return p, fmt.Errorf("%s picks the movement: leave out -motion", which)
	}
	if e.model != "" {
		if given("model") && !strings.EqualFold(p.model, e.model) {
			return p, fmt.Errorf("%s is the %s's: -model %s does not go with it", which, e.model, p.model)
		}
		p.model = e.model
	}
	p.motion = e.motion
	p.effects = p.effects || e.effects
	p.telegraph = p.telegraph || e.telegraph
	p.defeat = p.defeat || e.defeat
	p.regrow = p.regrow || e.regrow
	p.carves = p.carves || e.carves
	p.build = e.build
	p.ability = e.ability
	return p, nil
}

// moveNamed gives a move by its name.
func moveNamed(name string) (effect, error) {
	for _, m := range moves {
		if strings.EqualFold(m.name, name) {
			return m, nil
		}
	}
	return effect{}, fmt.Errorf("there is no move called %q; the moves are %s", name, moveNames())
}

// materials are the design's ground materials, as -material takes them,
// and the block each is. A material with no block yet is refused.
var materials = []struct {
	name  string
	block world.BlockID
	built bool
}{
	{"sand", world.Sand, true},
	{"grass", world.Grass, true},
	{"stone", world.Stone, true},
	{"dirt", world.Dirt, true},
	{"snow", 0, false},
	{"brick", world.Brick, true},
	{"planks", world.Planks, true},
}

// materialNamed gives the block of a ground material by its name.
func materialNamed(name string) (world.BlockID, error) {
	for _, m := range materials {
		if !strings.EqualFold(m.name, name) {
			continue
		}
		if !m.built {
			return 0, fmt.Errorf("-material %s: the game has no %s block yet; the materials are %s", name, m.name, groundNames())
		}
		return m.block, nil
	}
	return 0, fmt.Errorf("there is no material called %q; the materials are %s", name, groundNames())
}

// pickGround works out the ground from -material and -ground, which are
// the same option: given both, they must agree.
func pickGround(material, ground string, materialGiven, groundGiven bool) (world.BlockID, error) {
	if !materialGiven {
		b, known := groundNamed(ground)
		if !known {
			return 0, fmt.Errorf("there is no ground called %q; the grounds are %s", ground, groundNames())
		}
		return b, nil
	}
	b, err := materialNamed(material)
	if err != nil {
		return 0, err
	}
	if groundGiven {
		if g, known := groundNamed(ground); !known || g != b {
			return 0, fmt.Errorf("-material %s and -ground %s say different grounds: give one", material, ground)
		}
	}
	return b, nil
}

// camSpec is what -cam asks for: the first-person view, or where the
// third-person camera stands.
type camSpec struct {
	name  string
	first bool
	cam   camera
}

// The camera presets' heights, in degrees above level.
const (
	topPitch = 80.0
	maxPitch = 85.0 // the highest -cam yaw,pitch,dist and the mouse go
	minPitch = -10.0
)

// camPresets are the cameras -cam names, besides first.
var camPresets = []camSpec{
	{name: "third", cam: homeCamera},
	{name: "top", cam: pitched(90, topPitch, homeCamera.zoom)},
	{name: "low", cam: camera{angle: 40, rise: -0.05, zoom: homeCamera.zoom}},
	{name: "side", cam: camera{angle: 90, rise: 0.05, zoom: homeCamera.zoom}},
}

// pitched gives a camera at an angle round the character and a pitch
// above level, as far from what it looks at as an unpitched one at zoom.
func pitched(angle, pitch, zoom float64) camera {
	p := pitch * math.Pi / 180
	return camera{angle: angle, rise: math.Tan(p), zoom: zoom * math.Cos(p)}
}

// camNames lists what -cam takes.
func camNames() string {
	n := []string{"first"}
	for _, c := range camPresets {
		n = append(n, c.name)
	}
	return strings.Join(n, ", ")
}

// parseCam reads -cam: a preset's name, or yaw,pitch,dist: degrees round
// the character (0 in front, 90 on its right), degrees above level, and
// blocks from the middle of what it looks at.
func parseCam(s string) (camSpec, error) {
	if strings.EqualFold(s, "first") {
		return camSpec{name: "first", first: true}, nil
	}
	for _, c := range camPresets {
		if strings.EqualFold(c.name, s) {
			return c, nil
		}
	}
	parts := strings.Split(s, ",")
	if len(parts) != 3 {
		return camSpec{}, fmt.Errorf("-cam %q: one of %s, or yaw,pitch,dist in degrees, degrees and blocks", s, camNames())
	}
	var v [3]float64
	for i, p := range parts {
		f, err := strconv.ParseFloat(strings.TrimSpace(p), 64)
		if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
			return camSpec{}, fmt.Errorf("-cam %q: %q is not a number", s, p)
		}
		v[i] = f
	}
	yaw, pitch, dist := v[0], v[1], v[2]
	if pitch < minPitch || pitch > maxPitch {
		return camSpec{}, fmt.Errorf("-cam %q: the pitch is from %v to %v degrees", s, minPitch, maxPitch)
	}
	if dist < minDist || dist > maxDist {
		return camSpec{}, fmt.Errorf("-cam %q: the distance is from %v to %v blocks", s, minDist, maxDist)
	}
	yaw = math.Mod(yaw, 360)
	if yaw < 0 {
		yaw += 360
	}
	p := pitch * math.Pi / 180
	return camSpec{name: s, cam: camera{angle: yaw, rise: math.Tan(p), zoom: 1, dist: dist}}, nil
}

// checkCam checks -cam against -view and -angle, which also say where the
// camera is, and against a sheet, which has no first-person view.
func checkCam(c camSpec, given func(string) bool, view string, sheet bool) error {
	switch {
	case given("angle"):
		return errors.New("-cam and -angle both say where the camera stands: give one")
	case c.first && sheet:
		return errors.New("-cam first: a sheet of views or a line-up (-out with no -motion) draws from outside; with -motion, -out -cam first makes a first-person sheet")
	case c.first && given("view") && view != "first":
		return fmt.Errorf("-cam first and -view %s say different views: give one", view)
	case !c.first && given("view") && view == "first":
		return fmt.Errorf("-cam %s places the third-person camera, and -view first shows none", c.name)
	}
	return nil
}
