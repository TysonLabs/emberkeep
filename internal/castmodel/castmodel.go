// Package castmodel is the bodies of those who talk (#463): Pip, the
// giants of the household and the Old Keeper (#485). It reads their
// skeletons, their figures and their movement from data/castmodel, sculpts
// the figures out of voxels, and works out how a body stands at a moment.
//
// It knows nothing of quests, of who is where, or of what they say: that is
// the cast file's (#461), which names a figure by its id. See docs/cast.md.
//
// It does not use the graphics library.
package castmodel

import (
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// Dir is where the files are, in the data folder.
const Dir = "castmodel"

const version = 1

// The faces a figure has: one pair of eyes and one mouth shows at a time.
// Every other shape of a figure always shows, unless its Show names an
// extra (Figure.Extras) or something it carries (Figure.Carries).
const (
	EyesOpen  = "eyes_open"
	EyesShut  = "eyes_shut" // a happy blink, and asleep
	MouthShut = "mouth_smile"
	MouthOpen = "mouth_open"
)

var faces = []string{EyesOpen, EyesShut, MouthShut, MouthOpen}

// The clips and postures the game itself asks for: every skeleton has them.
const (
	Stand = "stand"
	Kneel = "kneel"
	Sit   = "sit"
	Seat  = "seat" // on a bench or a throne; not every skeleton has it
	Ease  = "ease" // leaning back in a chair
	Lie   = "lie"  // flat on the ground, chin on the hands

	Idle = "idle"
	Wake = "wake"
)

// needClips are the clips of the issue: a quest may ask any of them of
// anyone.
var needClips = []string{Idle, Wake, "talk", "laugh", "think", "point", "wave"}

// Skeleton is the bones that figures share. Places are in voxels from the
// middle of the ground between the feet: x to the figure's own left, y up
// and z ahead.
type Skeleton struct {
	ID    string `json:"id"`
	Bones []Bone `json:"bones"`
	// Contacts are what may touch the ground: the lowest one rests on it.
	Contacts []Contact `json:"contacts"`
	// Gaze is the bone that looks at someone, and GazeFrom the middle of
	// the eyes, from that bone's joint.
	Gaze     string     `json:"gaze"`
	GazeFrom [3]float64 `json:"gaze_from"`
	// Turn and Nod are how far the gaze turns, in degrees each way.
	Turn float64 `json:"gaze_turn_deg"`
	Nod  float64 `json:"gaze_nod_deg"`

	index map[string]int
}

// Bone is one joint and what hangs from it. A parent comes before its
// children; the first bone is the root.
type Bone struct {
	Name   string     `json:"name"`
	Parent string     `json:"parent,omitempty"`
	At     [3]float64 `json:"at"`
}

// Contact is a ball at a place from a bone's joint.
type Contact struct {
	Bone string     `json:"bone"`
	From [3]float64 `json:"from"`
	R    float64    `json:"r"`
}

// Figure is one body.
type Figure struct {
	Version  int    `json:"$schema_version"`
	ID       string `json:"id"`
	Name     string `json:"name"`
	Note     string `json:"note"`
	Skeleton string `json:"skeleton"`
	// PerBlock is how many voxels a block is.
	PerBlock float64 `json:"voxels_per_block"`
	// Solid says someone is really there. The others are memories: light
	// that is seen through a little, with embers rising from it.
	Solid bool `json:"solid"`
	// Extras are the shapes that show only when they are asked for, by
	// their Show, for example the Old Keeper's shield.
	Extras []string `json:"extras,omitempty"`
	// Carries are shapes it has with it, by their Show, for example the
	// Captain's drum. They show in every posture but Ease: nobody rests with
	// their work in their hands.
	Carries []string `json:"carries,omitempty"`
	// Level are the bones that stay upright whatever the hand does: a
	// lantern, a full tray.
	Level  []string              `json:"level,omitempty"`
	Joints map[string][3]float64 `json:"joints,omitempty"` // where this body's joints are, when not the skeleton's
	// Sizes makes a bone and what hangs from it larger about its joint: a
	// kind face is a large one.
	Sizes   map[string]float64 `json:"sizes,omitempty"`
	Palette map[string]string  `json:"palette"`
	// Glow is how much of a colour is light of its own, 0 to 1.
	Glow   map[string]float64 `json:"glow,omitempty"`
	Shapes []Shape            `json:"shapes"`

	Bones *Skeleton `json:"-"` // with this body's own joints
	// Top is the highest voxel of the figure standing, in blocks.
	Top float64 `json:"-"`
}

// Shape is one stroke of the sculptor. Later shapes paint over earlier ones
// of the same bone, and the colour "none" cuts away.
type Shape struct {
	Bone string `json:"bone"`
	// Kind is box, ball (an ellipsoid), tube_x, tube_y or tube_z, pebble (a
	// box with every edge rounded) or pillar (one with its upright edges
	// rounded).
	Kind string `json:"kind"`
	// At is the low corner and the high corner, in voxels as the
	// skeleton's: a box from 0 to 2 is two voxels wide.
	At     [6]float64 `json:"at"`
	Colour string     `json:"colour"`
	// Taper is how wide the top is next to the bottom, 1 when left out.
	Taper float64 `json:"taper,omitempty"`
	// Lean moves the top this far along x and z.
	Lean [2]float64 `json:"lean,omitempty"`
	// Mirror makes it on the other side too, on the _r bone for an _l one.
	Mirror bool   `json:"mirror,omitempty"`
	Show   string `json:"show,omitempty"`
}

// Movement is what a skeleton's figures can do.
type Movement struct {
	Version  int       `json:"$schema_version"`
	Skeleton string    `json:"skeleton"`
	Postures []Posture `json:"postures"`
	// PostureS is how long it takes to change from one to another.
	PostureS float64 `json:"posture_s"`
	Clips    []Clip  `json:"clips"`
}

// Posture is how a body rests: every clip plays on top of any posture.
// Turns are in degrees about x (a bow ahead), y (to the figure's left) and z.
type Posture struct {
	ID    string                `json:"id"`
	Bones map[string][3]float64 `json:"bones"`
	// Seconds is how long it takes to come into it, 0 for as long as any.
	Seconds float64 `json:"seconds,omitempty"`
}

// Clip is one movement of the body.
type Clip struct {
	ID      string  `json:"id"`
	Seconds float64 `json:"seconds"`
	Loop    bool    `json:"loop"`
	// FadeS is how long it takes to come in, and to go again.
	FadeS float64 `json:"fade_s"`
	// Adds are the bones whose turns add to the posture's. The others are
	// taken over by the clip.
	Adds []string `json:"adds"`
	Keys []Key    `json:"keys"`

	tracks []track
}

// Key is what some bones do at a moment. A bone goes smoothly from one key
// that names it to the next.
type Key struct {
	At    float64               `json:"at"`
	Bones map[string][3]float64 `json:"bones,omitempty"`
	// Size stretches bones: [1, 1, 1] is as they are.
	Size map[string][3]float64 `json:"size,omitempty"`
	// Move lifts the whole body, in voxels.
	Move *[3]float64 `json:"move,omitempty"`
	// Glow is how bright the body is, 1 as it is.
	Glow *float64 `json:"glow,omitempty"`
	// Face holds from this key on: eyes_open or eyes_shut, and mouth_smile
	// or mouth_open.
	Face []string `json:"face,omitempty"`
}

// Cast is every figure and what each can do.
type Cast struct {
	Figures   []*Figure // by id
	Skeletons []*Skeleton
	Movements map[string]*Movement // by skeleton
}

type skeletonFile struct {
	Version   int         `json:"$schema_version"`
	Note      string      `json:"note"`
	Skeletons []*Skeleton `json:"skeletons"`
}

// Figure gives a figure by its id, or nil.
func (c *Cast) Figure(id string) *Figure {
	for _, f := range c.Figures {
		if f.ID == id {
			return f
		}
	}
	return nil
}

// Shipped is the cast built into the game.
var Shipped = sync.OnceValues(func() (*Cast, error) { return Read(data.CastModels) })

// Read reads the castmodel folder of a data folder.
func Read(files fs.FS) (*Cast, error) {
	c := &Cast{Movements: map[string]*Movement{}}
	var s skeletonFile
	if err := decode(files, Dir+"/skeletons.json", &s); err != nil {
		return nil, err
	}
	for _, k := range s.Skeletons {
		if err := k.check(); err != nil {
			return nil, fmt.Errorf("%s/skeletons.json: %s: %w", Dir, k.ID, err)
		}
		if c.skeleton(k.ID) != nil {
			return nil, fmt.Errorf("%s/skeletons.json: %s is there twice", Dir, k.ID)
		}
		c.Skeletons = append(c.Skeletons, k)
		p := Dir + "/clips/" + k.ID + ".json"
		m := &Movement{}
		if err := decode(files, p, m); err != nil {
			return nil, err
		}
		if m.Skeleton != k.ID {
			return nil, fmt.Errorf("%s: skeleton: want %q, as the file's name", p, k.ID)
		}
		if err := m.check(k); err != nil {
			return nil, fmt.Errorf("%s: %w", p, err)
		}
		c.Movements[k.ID] = m
	}
	names, err := fs.Glob(files, Dir+"/figures/*.json")
	if err != nil || len(names) == 0 {
		return nil, fmt.Errorf("%s/figures: no figures", Dir)
	}
	for _, p := range names {
		f := &Figure{}
		if err := decode(files, p, f); err != nil {
			return nil, err
		}
		if f.ID+".json" != path.Base(p) {
			return nil, fmt.Errorf("%s: id: want %q, as the file's name", p, strings.TrimSuffix(path.Base(p), ".json"))
		}
		if err := f.check(c.skeleton(f.Skeleton)); err != nil {
			return nil, fmt.Errorf("%s: %w", p, err)
		}
		c.Figures = append(c.Figures, f)
	}
	return c, nil
}

func decode(files fs.FS, p string, v any) error {
	b, err := fs.ReadFile(files, p)
	if err != nil {
		return err
	}
	if _, err := strictjson.Version(b, version); err != nil {
		return fmt.Errorf("%s: %w", p, err)
	}
	if err := strictjson.Decode(b, v); err != nil {
		return fmt.Errorf("%s: %w", p, err)
	}
	return nil
}

func (c *Cast) skeleton(id string) *Skeleton {
	for _, s := range c.Skeletons {
		if s.ID == id {
			return s
		}
	}
	return nil
}

func (s *Skeleton) check() error {
	s.index = map[string]int{}
	for i, b := range s.Bones {
		if _, twice := s.index[b.Name]; twice || b.Name == "" {
			return fmt.Errorf("bone %q: a name of its own is needed", b.Name)
		}
		if _, ok := s.index[b.Parent]; !ok && i > 0 {
			return fmt.Errorf("bone %q: its parent %q is not before it", b.Name, b.Parent)
		}
		if i == 0 && b.Parent != "" {
			return fmt.Errorf("bone %q: the first bone has no parent", b.Name)
		}
		s.index[b.Name] = i
	}
	if len(s.Contacts) == 0 {
		return fmt.Errorf("no contacts: nothing to stand on")
	}
	for _, c := range s.Contacts {
		if !s.has(c.Bone) || c.R < 0 {
			return fmt.Errorf("a contact of %q: no such bone, or a radius below 0", c.Bone)
		}
	}
	if !s.has(s.Gaze) {
		return fmt.Errorf("gaze: no bone %q", s.Gaze)
	}
	if !(s.Turn >= 0 && s.Turn <= 90 && s.Nod >= 0 && s.Nod <= 90) {
		return fmt.Errorf("gaze_turn_deg and gaze_nod_deg are from 0 to 90")
	}
	return nil
}

func (s *Skeleton) has(bone string) bool { _, ok := s.index[bone]; return ok }

var hexColour = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

// kinds are the shapes there are.
var kinds = []string{"box", "ball", "tube_x", "tube_y", "tube_z", "pebble", "pillar"}

// none is the colour that cuts away.
const none = "none"

func (f *Figure) check(s *Skeleton) error {
	if s == nil {
		return fmt.Errorf("skeleton: there is no %q", f.Skeleton)
	}
	if f.Name == "" || f.Note == "" {
		return fmt.Errorf("name and note: say who this is")
	}
	if !(f.PerBlock >= 1 && f.PerBlock <= 64) {
		return fmt.Errorf("voxels_per_block: from 1 to 64")
	}
	own := *s
	own.Bones = slices.Clone(s.Bones)
	for name, at := range f.Joints {
		if !s.has(name) {
			return fmt.Errorf("joints: no bone %q", name)
		}
		own.Bones[s.index[name]].At = at
	}
	f.Bones = &own
	for b, k := range f.Sizes {
		if !s.has(b) || !(k > 0.1 && k <= 4) {
			return fmt.Errorf("sizes: %q: no such bone, or not from 0.1 to 4", b)
		}
	}
	for _, b := range f.Level {
		if !s.has(b) {
			return fmt.Errorf("level: no bone %q", b)
		}
	}
	for n, c := range f.Palette {
		if n == none || !hexColour.MatchString(c) {
			return fmt.Errorf("palette %q: want a colour as #FFF4DC, and a name that is not %q", n, none)
		}
	}
	for n, g := range f.Glow {
		if f.Palette[n] == "" || !(g >= 0 && g <= 1) {
			return fmt.Errorf("glow %q: want a colour of the palette, from 0 to 1", n)
		}
	}
	for _, e := range f.Extras {
		if slices.Contains(faces, e) {
			return fmt.Errorf("extras: %q is a face", e)
		}
	}
	for _, e := range f.Carries {
		if slices.Contains(faces, e) || slices.Contains(f.Extras, e) {
			return fmt.Errorf("carries: %q is a face or an extra", e)
		}
	}
	shows, used := map[string]bool{}, map[string]bool{}
	for i, p := range f.Shapes {
		bad := func(what string, v ...any) error {
			return fmt.Errorf("shapes[%d] (%s): %s", i, p.Bone, fmt.Sprintf(what, v...))
		}
		if !s.has(p.Bone) {
			return bad("no such bone")
		}
		if !slices.Contains(kinds, p.Kind) {
			return bad("kind %q: want one of %s", p.Kind, strings.Join(kinds, ", "))
		}
		for a := range 3 {
			if d := p.At[a+3] - p.At[a]; !(d > 0 && d <= 128) {
				return bad("at: the high corner is not over the low one, or too far")
			}
		}
		if p.Colour != none && f.Palette[p.Colour] == "" {
			return bad("colour %q is not in the palette", p.Colour)
		}
		if p.Taper < 0 || p.Taper > 4 {
			return bad("taper: from 0 to 4")
		}
		if p.Show != "" && !slices.Contains(faces, p.Show) && !slices.Contains(f.Extras, p.Show) && !slices.Contains(f.Carries, p.Show) {
			return bad("show %q: want a face, an extra or something it carries", p.Show)
		}
		if p.Mirror && strings.HasSuffix(p.Bone, "_r") {
			return bad("mirror: name the _l bone")
		}
		if p.Colour != none {
			shows[p.Show], used[p.Colour] = true, true
			if p.Show == "" || !slices.Contains(f.Extras, p.Show) {
				f.Top = max(f.Top, f.standing(p.Bone, p.At[4])/f.PerBlock)
			}
		}
	}
	for _, n := range slices.Concat(faces, f.Extras, f.Carries) {
		if !shows[n] {
			return fmt.Errorf("no shape shows %q", n)
		}
	}
	for n := range f.Palette {
		if !used[n] {
			return fmt.Errorf("palette %q: nothing uses it", n)
		}
	}
	return nil
}

// standing gives how high a height of a bone's shape comes, with the sizes.
func (f *Figure) standing(bone string, y float64) float64 {
	for bone != "" {
		b := f.Bones.Bones[f.Bones.index[bone]]
		if k := f.Sizes[bone]; k != 0 {
			y = b.At[1] + (y-b.At[1])*k
		}
		bone = b.Parent
	}
	return y
}

func (m *Movement) check(s *Skeleton) error {
	if !(m.PostureS > 0 && m.PostureS <= 10) {
		return fmt.Errorf("posture_s: from 0 to 10")
	}
	bones := func(where string, of map[string][3]float64) error {
		for b := range of {
			if !s.has(b) {
				return fmt.Errorf("%s: no bone %q", where, b)
			}
		}
		return nil
	}
	for _, p := range m.Postures {
		if err := bones("posture "+p.ID, p.Bones); err != nil {
			return err
		}
		if !(p.Seconds >= 0 && p.Seconds <= 30) {
			return fmt.Errorf("posture %s: seconds: from 0 to 30", p.ID)
		}
	}
	for _, id := range []string{Stand, Kneel, Sit} {
		if m.Posture(id) == nil {
			return fmt.Errorf("postures: no %q", id)
		}
	}
	for i := range m.Clips {
		c := &m.Clips[i]
		where := "clip " + c.ID
		if !(c.Seconds > 0) || c.FadeS < 0 || len(c.Keys) == 0 || c.Keys[0].At != 0 {
			return fmt.Errorf("%s: want seconds over 0, fade_s of 0 or more and a first key at 0", where)
		}
		for _, b := range c.Adds {
			if !s.has(b) {
				return fmt.Errorf("%s: adds: no bone %q", where, b)
			}
		}
		was := -1.0
		for _, k := range c.Keys {
			if !(k.At > was && k.At <= c.Seconds) {
				return fmt.Errorf("%s: the key at %g is not after the one before, or after the end", where, k.At)
			}
			was = k.At
			if err := bones(where, k.Bones); err != nil {
				return err
			}
			if err := bones(where, k.Size); err != nil {
				return err
			}
			if _, ok := k.Bones[s.Gaze]; ok && !slices.Contains(c.Adds, s.Gaze) {
				// Else the clip would fight with whom the figure looks at.
				return fmt.Errorf("%s: %q must be one of its adds", where, s.Gaze)
			}
			for _, f := range k.Face {
				if !slices.Contains(faces, f) {
					return fmt.Errorf("%s: face %q: want one of %s", where, f, strings.Join(faces, ", "))
				}
			}
		}
		c.makeTracks(s)
	}
	for _, id := range needClips {
		if m.Clip(id) == nil {
			return fmt.Errorf("clips: no %q", id)
		}
	}
	return nil
}

// Posture gives a posture by its id, or nil.
func (m *Movement) Posture(id string) *Posture {
	for i := range m.Postures {
		if m.Postures[i].ID == id {
			return &m.Postures[i]
		}
	}
	return nil
}

// Clip gives a clip by its id, or nil.
func (m *Movement) Clip(id string) *Clip {
	for i := range m.Clips {
		if m.Clips[i].ID == id {
			return &m.Clips[i]
		}
	}
	return nil
}

// RGB reads a palette's colour.
func RGB(s string) (c [3]uint8) {
	v, _ := strconv.ParseUint(strings.TrimPrefix(s, "#"), 16, 32)
	return [3]uint8{uint8(v >> 16), uint8(v >> 8), uint8(v)}
}
