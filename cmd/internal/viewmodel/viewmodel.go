// Package viewmodel holds where the player's own arms, and what they hold,
// are placed in the first-person view: data/viewmodel/viewmodel.json,
// read strictly as the clip files are. Each arm hangs from its shoulder,
// as the body's pose bends it; the shoulder is placed and turned in the
// camera's frame, so the arms sit where the view needs them while an
// action's keys still move them. See docs/animation.md.
package viewmodel

import (
	"encoding/json"
	"fmt"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"math"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// version is the version of the file this code reads.
const version = 1

// Settings is the viewmodel file.
type Settings struct {
	Version    int    `json:"$schema_version"`
	Right      Place  `json:"right"`
	Left       Place  `json:"left"`
	ShieldGrip Grip   `json:"shield_grip"`
	Motion     Motion `json:"motion"`
	// HideUpperArms leaves the upper arms, shoulder to elbow, out of the
	// first-person view, so no shoulder piece shows at the screen's edges
	// (#275). Only the forearms, the fists and what they hold are drawn.
	// A file with no "hide_upper_arms" hides them.
	HideUpperArms bool `json:"hide_upper_arms"`
	// BuildHand is where the empty right hand's shoulder is in Build
	// Mode, in place of Right (#280, decision 4): Build Mode shows only
	// that hand, which swings on each place and break. A file with no
	// "build_hand" gets DefaultBuildHand.
	BuildHand Place `json:"build_hand"`
}

// DefaultBuildHand is the empty hand's place for a file without
// "build_hand": the forearm and the fist in from the bottom right.
var DefaultBuildHand = Place{Forward: 0.5, Up: -0.68, Out: 0.95, Yaw: 30, Pitch: -100, Roll: -20, Scale: 0.75}

// Grip moves and turns the shield on the hand that carries it, in first
// person only. Out, Up and Side move it in voxels (1/16 block, before the
// arm's scale) along the shield's own frame: out away from the fist,
// toward the shield's face; up along the shield's face; side across it.
// So the fist can sit behind the shield rather than show through it as a
// lump (#131, gap 6). Yaw, Pitch and Roll then turn the shield, moved,
// about the grip in the fist, in degrees, without turning the arm (#275):
// yaw about the shield's up (180 turns its face the other way), pitch
// about the line across its face (tips the face up), roll about the line
// out of its face (spins it in its own plane). Roll turns first, then
// pitch, then yaw, each about the shield's own axes as the turns before
// it left them. A file with no "shield_grip" moves and turns nothing;
// a "shield_grip" with no yaw, pitch or roll does not turn it that way.
type Grip struct {
	Out   float64 `json:"out"`
	Up    float64 `json:"up"`
	Side  float64 `json:"side"`
	Yaw   float64 `json:"yaw"`
	Pitch float64 `json:"pitch"`
	Roll  float64 `json:"roll"`
}

// fileGrip is "shield_grip" as read: the turns, added by #275, may be
// left out.
type fileGrip struct {
	Out   float64 `json:"out"`
	Up    float64 `json:"up"`
	Side  float64 `json:"side"`
	Yaw   float64 `json:"yaw,omitempty"`
	Pitch float64 `json:"pitch,omitempty"`
	Roll  float64 `json:"roll,omitempty"`
}

// GripField is one number of Grip: its name in the file, its least and
// most, and how to reach it.
type GripField struct {
	Name   string
	Lo, Hi float64
	Of     func(*Grip) *float64
}

// GripFields are the numbers of Grip, in the order of the file.
var GripFields = []GripField{
	{"out", -8, 8, func(g *Grip) *float64 { return &g.Out }},
	{"up", -8, 8, func(g *Grip) *float64 { return &g.Up }},
	{"side", -8, 8, func(g *Grip) *float64 { return &g.Side }},
	{"yaw", -180, 180, func(g *Grip) *float64 { return &g.Yaw }},
	{"pitch", -180, 180, func(g *Grip) *float64 { return &g.Pitch }},
	{"roll", -180, 180, func(g *Grip) *float64 { return &g.Roll }},
}

// Motion is how the arms move on their own in first person: the idle
// sway, the walk bob, and Reduced motion's limits (issue #124, 3.4 and
// 3.5). Movements are in pixels at 1280x720, as the design measures them;
// the game turns them into blocks at the arm's own distance. A file with
// no "motion" gets DefaultMotion.
type Motion struct {
	SwayXPX       float64 `json:"sway_x_px"`      // the idle sway, side to side, at most
	SwayYPX       float64 `json:"sway_y_px"`      // and up and down: a slow figure-eight
	SwayPeriodMS  float64 `json:"sway_period_ms"` // once round the figure-eight
	BobXPX        float64 `json:"bob_x_px"`       // the walk bob, side to side, once a stride
	BobYPX        float64 `json:"bob_y_px"`       // and up and down, once a step
	SprintBob     float64 `json:"sprint_bob"`     // the bob at a sprint, times the bob on foot
	ReducedBobPX  float64 `json:"reduced_bob_px"` // Reduced motion: the bob at most, and no sway
	ReducedTravel float64 `json:"reduced_travel"` // Reduced motion: the share of an action's travel
	ReducedGrowth float64 `json:"reduced_growth"` // Reduced motion: the most an action makes an arm bigger, as a share
}

// DefaultMotion is the spec's: #124, 3.4 and 3.5.
var DefaultMotion = Motion{SwayXPX: 4, SwayYPX: 3, SwayPeriodMS: 4000, BobXPX: 4, BobYPX: 6, SprintBob: 1.5, ReducedBobPX: 2, ReducedTravel: 0.6, ReducedGrowth: 0.1}

// MotionField is one number of Motion: its name in the file, its least
// and most, and how to reach it.
type MotionField struct {
	Name   string
	Lo, Hi float64
	Of     func(*Motion) *float64
}

// MotionFields are the numbers of Motion, in the order of the file.
var MotionFields = []MotionField{
	{"sway_x_px", 0, 20, func(m *Motion) *float64 { return &m.SwayXPX }},
	{"sway_y_px", 0, 20, func(m *Motion) *float64 { return &m.SwayYPX }},
	{"sway_period_ms", 500, 20000, func(m *Motion) *float64 { return &m.SwayPeriodMS }},
	{"bob_x_px", 0, 20, func(m *Motion) *float64 { return &m.BobXPX }},
	{"bob_y_px", 0, 20, func(m *Motion) *float64 { return &m.BobYPX }},
	{"sprint_bob", 1, 3, func(m *Motion) *float64 { return &m.SprintBob }},
	{"reduced_bob_px", 0, 20, func(m *Motion) *float64 { return &m.ReducedBobPX }},
	{"reduced_travel", 0.1, 1, func(m *Motion) *float64 { return &m.ReducedTravel }},
	{"reduced_growth", 0, 1, func(m *Motion) *float64 { return &m.ReducedGrowth }},
}

// file is the viewmodel file as read: "shield_grip", "motion" and
// "hide_upper_arms" may be left out.
type file struct {
	Version       int       `json:"$schema_version"`
	Right         Place     `json:"right"`
	Left          Place     `json:"left"`
	ShieldGrip    *fileGrip `json:"shield_grip,omitempty"`
	Motion        *Motion   `json:"motion,omitempty"`
	HideUpperArms *bool     `json:"hide_upper_arms,omitempty"`
	BuildHand     *Place    `json:"build_hand,omitempty"`
}

// Place is where one arm's shoulder is in the view, and how it is turned.
// Distances are in blocks from the eye: forward along the view, up, and
// out to the arm's own side (the right arm to the right). The turns are
// in degrees, about the shoulder, each mirrored for the left arm: yaw
// turns the arm in toward the middle of the view, pitch tips it down,
// roll rolls its top out to its own side. Scale makes the arm and what
// it holds bigger or smaller.
type Place struct {
	Forward float64 `json:"forward"`
	Up      float64 `json:"up"`
	Out     float64 `json:"out"`
	Yaw     float64 `json:"yaw"`
	Pitch   float64 `json:"pitch"`
	Roll    float64 `json:"roll"`
	Scale   float64 `json:"scale"`
}

// Field is one number of a Place: its name in the file, its least and
// most, and how to reach it.
type Field struct {
	Name   string
	Lo, Hi float64
	Of     func(*Place) *float64
}

// Fields are the numbers of a Place, in the order of the file.
var Fields = []Field{
	{"forward", -1, 3, func(p *Place) *float64 { return &p.Forward }},
	{"up", -3, 3, func(p *Place) *float64 { return &p.Up }},
	{"out", -2, 3, func(p *Place) *float64 { return &p.Out }},
	{"yaw", -180, 180, func(p *Place) *float64 { return &p.Yaw }},
	{"pitch", -180, 180, func(p *Place) *float64 { return &p.Pitch }},
	{"roll", -180, 180, func(p *Place) *float64 { return &p.Roll }},
	{"scale", 0.25, 3, func(p *Place) *float64 { return &p.Scale }},
}

// Read reads a viewmodel file. name is for messages.
func Read(name string, b []byte) (Settings, error) {
	if _, err := strictjson.Version(b, version); err != nil {
		return Settings{}, fmt.Errorf("%s: %w", name, err)
	}
	var f file
	if err := strictjson.Decode(b, &f); err != nil {
		return Settings{}, fmt.Errorf("%s: %w", name, err)
	}
	s := Settings{Version: f.Version, Right: f.Right, Left: f.Left, Motion: DefaultMotion}
	if f.Motion != nil {
		s.Motion = *f.Motion
	}
	if g := f.ShieldGrip; g != nil {
		s.ShieldGrip = Grip{Out: g.Out, Up: g.Up, Side: g.Side, Yaw: g.Yaw, Pitch: g.Pitch, Roll: g.Roll}
	}
	s.HideUpperArms = f.HideUpperArms == nil || *f.HideUpperArms
	s.BuildHand = DefaultBuildHand
	if f.BuildHand != nil {
		s.BuildHand = *f.BuildHand
	}
	if err := s.check(); err != nil {
		return Settings{}, fmt.Errorf("%s: %w", name, err)
	}
	return s, nil
}

func (s *Settings) check() error {
	if s.Version != version {
		return fmt.Errorf("$schema_version %d: this game reads version %d", s.Version, version)
	}
	for _, side := range []struct {
		name string
		p    *Place
	}{{"right", &s.Right}, {"left", &s.Left}, {"build_hand", &s.BuildHand}} {
		for _, f := range Fields {
			if v := *f.Of(side.p); math.IsNaN(v) || v < f.Lo || v > f.Hi {
				return fmt.Errorf("%s.%s is %v: it is from %v to %v", side.name, f.Name, v, f.Lo, f.Hi)
			}
		}
	}
	for _, f := range GripFields {
		if v := *f.Of(&s.ShieldGrip); math.IsNaN(v) || v < f.Lo || v > f.Hi {
			return fmt.Errorf("shield_grip.%s is %v: it is from %v to %v", f.Name, v, f.Lo, f.Hi)
		}
	}
	for _, f := range MotionFields {
		if v := *f.Of(&s.Motion); math.IsNaN(v) || v < f.Lo || v > f.Hi {
			return fmt.Errorf("motion.%s is %v: it is from %v to %v", f.Name, v, f.Lo, f.Hi)
		}
	}
	return nil
}

// Write writes viewmodel settings the same way every time.
func Write(s Settings) []byte {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		panic(err) // Settings holds only numbers and a flag
	}
	return append(b, '\n')
}

// ForBuild gives the settings Build Mode's first person uses: the empty
// right hand placed by BuildHand. The left arm is not drawn there
// (figure.FirstPerson.Build).
func (s Settings) ForBuild() Settings {
	s.Right = s.BuildHand
	return s
}

// Side gives the place of the right arm (0) or the left (1).
func (s *Settings) Side(left bool) *Place {
	if left {
		return &s.Left
	}
	return &s.Right
}

var tuned Settings

// Tuned gives the settings in use.
func Tuned() Settings { return tuned }

// Use puts settings in use. They must have been read with Read.
func Use(s Settings) { tuned = s }

// BuiltIn reads the settings built into the program.
func BuiltIn() (Settings, error) {
	b, err := data.Viewmodel.ReadFile("viewmodel/viewmodel.json")
	if err != nil {
		return Settings{}, err
	}
	return Read("viewmodel.json", b)
}

func init() {
	s, err := BuiltIn()
	if err != nil {
		panic("emberkeep: the built-in viewmodel settings: " + err.Error())
	}
	Use(s)
}

// Moved gives the placement moved by a clip's first-person keys (see
// pose.Offsets): each channel added, and the scale multiplied.
func (s Settings) Moved(o pose.Offsets) Settings {
	for side, p := range []*Place{&s.Right, &s.Left} {
		d := o[side]
		p.Forward += d[0]
		p.Up += d[1]
		p.Out += d[2]
		p.Yaw += d[3]
		p.Pitch += d[4]
		p.Roll += d[5]
		p.Scale *= d[6]
	}
	return s
}

// bobMostPX is the most the bob may move an arm, at any speed: under 10
// pixels at 1280x720 (#124, 3.4).
const bobMostPX = 9.99

// The game's first-person camera sees 70 degrees up and down across the
// 720 pixels the design measures in.
const viewPX, viewDegrees = 720.0, 70.0

// Placed gives where the arms are in the view now: moved by the clips'
// first-person offsets, then by the bob and the sway of a gait. With
// reduced (Reduced motion) there is no sway, the bob is at most
// ReducedBobPX, and an arm grows at most ReducedGrowth. The smaller
// travel of an action is the pose's: see pose.Animator.FirstPersonTravel.
func (s Settings) Placed(o pose.Offsets, g pose.Gait, reduced bool) Settings {
	m := s.Motion
	if reduced {
		for side := range o {
			o[side][len(o[side])-1] = math.Min(o[side][len(o[side])-1], 1+m.ReducedGrowth)
		}
	}
	s = s.Moved(o)
	x, y := m.Bob(g, reduced)
	if !reduced {
		sx, sy := m.Sway(g)
		x, y = x+sx, y+sy
	}
	// A pixel is as many blocks as the view is wide at the arm's own
	// distance, over the pixels across it.
	// Out is to each arm's own side, so the two arms mirror each other.
	for _, p := range []*Place{&s.Right, &s.Left} {
		per := 2 * math.Max(p.Forward, 0.05) * math.Tan(viewDegrees/2*math.Pi/180) / viewPX
		p.Out += x * per
		p.Up += y * per
	}
	return s
}

// Bob gives how far the walk bob moves the arms now, in pixels: x out to
// each arm's own side, y up. It is in step with the stride, a dip each
// step and a sway each stride; bigger at a sprint, up to SprintBob times;
// gone while an action's wind-up and strike play, and back over its
// recovery.
func (m Motion) Bob(g pose.Gait, reduced bool) (x, y float64) {
	const move, sprint = 9.0, 14.0 // the game's speeds on foot and sprinting, blocks a second
	k := 1 + (m.SprintBob-1)*math.Max(0, math.Min(1, (g.Speed-move)/(sprint-move)))
	ax, ay := math.Min(m.BobXPX*k, bobMostPX), math.Min(m.BobYPX*k, bobMostPX)
	if reduced {
		ax, ay = math.Min(ax, m.ReducedBobPX), math.Min(ay, m.ReducedBobPX)
	}
	w := g.Moving * g.Settled
	return ax * math.Sin(g.Phase) * w, -ay * (1 - math.Cos(2*g.Phase)) / 2 * w
}

// Sway gives how far the idle sway moves the arms now, in pixels: a slow
// figure-eight while the body stands, gone as it strides and while an
// action plays.
func (m Motion) Sway(g pose.Gait) (x, y float64) {
	t := 2 * math.Pi * g.Clock * 1000 / m.SwayPeriodMS
	w := (g.Grounded - g.Moving) * g.Settled
	return m.SwayXPX * math.Sin(t) * w, m.SwayYPX * math.Sin(2*t) * w
}
