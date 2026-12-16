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
	Version int   `json:"$schema_version"`
	Right   Place `json:"right"`
	Left    Place `json:"left"`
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
	var s Settings
	if err := strictjson.Decode(b, &s); err != nil {
		return Settings{}, fmt.Errorf("%s: %w", name, err)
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
	}{{"right", &s.Right}, {"left", &s.Left}} {
		for _, f := range Fields {
			if v := *f.Of(side.p); math.IsNaN(v) || v < f.Lo || v > f.Hi {
				return fmt.Errorf("%s.%s is %v: it is from %v to %v", side.name, f.Name, v, f.Lo, f.Hi)
			}
		}
	}
	return nil
}

// Write writes viewmodel settings the same way every time.
func Write(s Settings) []byte {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		panic(err) // Settings holds only numbers
	}
	return append(b, '\n')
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
