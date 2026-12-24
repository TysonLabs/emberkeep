package quest

import (
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
)

// ScenesDir is where the set pieces are, in Dir: one file for each.
const ScenesDir = "scenes"

// Limits of a set piece: it is made anew for each party that goes in.
const (
	MaxSceneSide   = 160 // blocks across
	MaxSceneHeight = 160 // the Spire's inside, and a sky of stars
	maxBoxes       = 400
	maxUnder       = 16
)

// Stage is a set piece's file (#462): the world a scene step, or a step with
// in, takes place in. It is a copy of a box of the world that is there, or
// empty, with boxes of blocks laid over it. A quest's own things are in the
// quest's file, with places in "scene".
type Stage struct {
	Version int    `json:"$schema_version"`
	Note    string `json:"note,omitempty"`
	ID      string `json:"id"`
	// Copy is the part of the world it starts as; none is an empty one of
	// Size.
	Copy *StageCopy `json:"copy,omitempty"`
	// Size is how big it is, in blocks. With a copy it is the copy's size.
	Size [3]int `json:"size"`
	// Under is how many blocks it goes on below its lowest corner: the floor
	// under a place at height 0, and a cellar. Places are from the corner all
	// the same; At gives where one is among the blocks.
	Under int `json:"under,omitempty"`
	// Boxes are laid over it, one after the other. "air" takes blocks away.
	Boxes []StageBox `json:"boxes,omitempty"`
	// Start is where keepers come in.
	Start StageSpot `json:"start"`
	// Starts are where keepers come in instead, from a step of their quest on:
	// nobody climbs the Spire twice because the game was closed.
	Starts []StageStart `json:"starts,omitempty"`
	// Cast are those who are in it, besides the ones a step moves.
	Cast []StageCast `json:"cast,omitempty"`
	// Foes are where its foes come up, in turn. None is a ring round the
	// middle.
	Foes [][3]float64 `json:"foes,omitempty"`
	// Seconds is how long a scene step with no foes plays: 0 is over as the
	// keeper is in, for a step whose talk is all there is.
	Seconds float64 `json:"seconds,omitempty"`
	// Hour is the time of day in it, 0 to 24; none is the server's.
	Hour *float64 `json:"hour,omitempty"`
	// Doors open and Links lead on as a keeper goes (more_scenes.go).
	Doors []StageDoor `json:"doors,omitempty"`
	Links []StageLink `json:"links,omitempty"`
	// Bounces and Slides are what a body does by itself (more_trail.go).
	Bounces []StageBounce `json:"bounces,omitempty"`
	Slides  []StageSlide  `json:"slides,omitempty"`
	// Seats says that its giants sit at supper: of its cast with a seat in the
	// Great Hall only those the keeper has helped are there, sitting. In a
	// scene step whoever is in the quest's rewards.seats comes in and sits
	// down.
	Seats bool `json:"seats,omitempty"`
	// Told is for a step in it that tells the whole server.
	Told *StageTold `json:"told,omitempty"`
	// Dragon is the dragon asleep in it, and Stays how long keepers are still
	// there after the last step that is in it (more_feast.go).
	Dragon *StageDragon `json:"dragon,omitempty"`
	Stays  float64      `json:"stays,omitempty"`
}

// At gives where a place of the set piece is among its blocks.
func (s *Stage) At(p [3]float64) [3]float64 {
	p[1] += float64(s.Under)
	return p
}

// raise puts everything of a set piece's file where it is among its blocks,
// which start at height 0.
func (s *Stage) raise() {
	u := s.Under
	if u == 0 {
		return
	}
	if s.Copy != nil {
		s.Copy.From[1] -= u
	}
	s.Size[1] += u
	for i := range s.Boxes {
		s.Boxes[i].From[1] += u
		s.Boxes[i].To[1] += u
	}
	s.Start.At = s.At(s.Start.At)
	for i := range s.Starts {
		s.Starts[i].At = s.At(s.Starts[i].At)
	}
	for i := range s.Cast {
		s.Cast[i].At = s.At(s.Cast[i].At)
	}
	for i := range s.Foes {
		s.Foes[i] = s.At(s.Foes[i])
	}
	for i := range s.Doors {
		s.Doors[i].From[1] += u
		s.Doors[i].To[1] += u
	}
	for i := range s.Links {
		s.Links[i].In[0][1] += u
		s.Links[i].In[1][1] += u
		s.Links[i].To = s.At(s.Links[i].To)
	}
	s.raiseTrail(u)
	if s.Dragon != nil {
		s.Dragon.At = s.At(s.Dragon.At)
	}
}

// StartFor gives where a keeper whose quest is on a step comes in.
func (s *Stage) StartFor(q *Quest, step int) StageSpot {
	at := s.Start
	for _, o := range s.Starts {
		if i := q.Step(o.Step); i >= 0 && step >= i {
			at = StageSpot{At: o.At, Yaw: o.Yaw}
		}
	}
	return at
}

// StageCopy is a box of a world: From is its lowest corner, in the
// coordinates of a Place in "keep" or "grounds".
type StageCopy struct {
	Of   string `json:"of"`
	From [3]int `json:"from"`
}

// StageBox fills From to To, both in it, with a block by its name.
type StageBox struct {
	Block string `json:"block"`
	From  [3]int `json:"from"`
	To    [3]int `json:"to"`
	// Shape is "" for all of the box, or what of it is filled: Round or Dome
	// (more_feast.go).
	Shape string `json:"shape,omitempty"`
}

// StageSpot is a point and a way to look, in degrees.
type StageSpot struct {
	At  [3]float64 `json:"at"`
	Yaw float64    `json:"yaw"`
}

// StageCast is where one of the cast is.
type StageCast struct {
	Who string     `json:"who"`
	At  [3]float64 `json:"at"`
	Yaw float64    `json:"yaw"`
	// After is how many seconds a keeper is in it before this one comes; 0
	// is there from the start.
	After float64 `json:"after,omitempty"`
}

// ComeStandFor is how long delayed seated cast stay on their feet after
// arriving. The server uses it to give everybody in a shared scene the same
// posture, and the game uses it for the arrival animation.
const ComeStandFor = 3.2

// Comes gives the first of the cast who comes to a set piece while a keeper
// is in it, or false.
func (s *Stage) Comes() (StageCast, bool) {
	for _, c := range s.Cast {
		if c.After > 0 {
			return c, true
		}
	}
	return StageCast{}, false
}

// ReadStage reads a set piece's file. name is the file's name, for messages:
// its id must be the file's.
func ReadStage(name string, b []byte) (*Stage, error) {
	s := new(Stage)
	err := decode(b, s)
	if err == nil && (s.Under < 0 || s.Under > maxUnder) {
		err = fmt.Errorf("under: %d is not from 0 to %d", s.Under, maxUnder)
	}
	if err == nil {
		s.raise()
		err = s.check()
	}
	if want := strings.TrimSuffix(path.Base(name), ".json"); err == nil && s.ID != want {
		err = fmt.Errorf("id %q is not the file's name", s.ID)
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return s, nil
}

func (s *Stage) check() error {
	f := &faults{}
	f.id("id", s.ID)
	f.count("size[1]", s.Size[0], 4, MaxSceneSide)
	f.count("size[2]", s.Size[1], 4, MaxSceneHeight)
	f.count("size[3]", s.Size[2], 4, MaxSceneSide)
	if s.Copy != nil && s.Copy.Of != InKeep && s.Copy.Of != InGrounds {
		f.bad("copy.of", "%q is not keep or grounds", s.Copy.Of)
	}
	if s.Copy != nil {
		for i, v := range s.Copy.From {
			f.count(fmt.Sprintf("copy.from[%d]", i+1), v, -4096, 4096)
		}
	}
	f.count("boxes", len(s.Boxes), 0, maxBoxes)
	for i, b := range s.Boxes {
		at := fmt.Sprintf("boxes[%d]", i+1)
		f.id(at+".block", b.Block)
		for k := range 3 {
			f.count(fmt.Sprintf("%s.from[%d]", at, k+1), b.From[k], 0, s.Size[k]-1)
			f.count(fmt.Sprintf("%s.to[%d]", at, k+1), b.To[k], b.From[k], s.Size[k]-1)
		}
	}
	in := func(at string, p [3]float64) {
		if !s.Holds(p) {
			f.bad(at, "%v is outside the scene", p)
		}
	}
	turn := func(at string, yaw float64) {
		if !(yaw >= -360 && yaw <= 360) {
			f.bad(at, "%v is not from -360 to 360 degrees", yaw)
		}
	}
	in("start.at", s.Start.At)
	turn("start.yaw", s.Start.Yaw)
	for i, o := range s.Starts {
		at := fmt.Sprintf("starts[%d]", i+1)
		f.id(at+".step", o.Step)
		in(at+".at", o.At)
		turn(at+".yaw", o.Yaw)
	}
	f.count("cast", len(s.Cast), 0, MaxMet)
	seen := map[string]bool{}
	for i, c := range s.Cast {
		at := fmt.Sprintf("cast[%d]", i+1)
		f.id(at+".who", c.Who)
		if seen[c.Who] {
			f.bad(at, "%q is there twice", c.Who)
		}
		seen[c.Who] = true
		in(at+".at", c.At)
		turn(at+".yaw", c.Yaw)
		if !(c.After >= 0 && c.After <= 60) {
			f.bad(at+".after", "%v is not from 0 to 60", c.After)
		}
	}
	f.count("foes", len(s.Foes), 0, 64)
	for i, p := range s.Foes {
		in(fmt.Sprintf("foes[%d]", i+1), p)
	}
	if !(s.Seconds >= 0 && s.Seconds <= 120) {
		f.bad("seconds", "%v is not from 0 to 120", s.Seconds)
	}
	s.checkMore(f)
	s.checkTrail(f)
	s.checkFeast(f)
	return f.err
}

// Stage gives a set piece by its id, or nil.
func (b *Book) Stage(id string) *Stage {
	for _, s := range b.Stages {
		if s.ID == id {
			return s
		}
	}
	return nil
}

// loadStages reads the set pieces of a folder.
func loadStages(files fs.FS, dir string) (out []*Stage, errs []error) {
	names, err := fs.Glob(files, path.Join(dir, ScenesDir, "*.json"))
	if err != nil {
		return nil, []error{err}
	}
	for _, name := range names {
		b, err := fs.ReadFile(files, name)
		if err == nil {
			var s *Stage
			if s, err = ReadStage(name, b); err == nil {
				out = append(out, s)
				continue
			}
		}
		errs = append(errs, err)
	}
	return out, errs
}

// Plain is the set piece in place of one that has no file: a floor, a wall
// round it, and room to do a step. A quest must never stop for a file that
// is not there. CheckStages, and a test, stop it from reaching a player.
func Plain(id string) *Stage {
	const side, wall = 40, 6
	return &Stage{Version: version, ID: id, Size: [3]int{side, 24, side}, Boxes: []StageBox{
		{Block: "stone", To: [3]int{side - 1, wall, side - 1}},
		{Block: "air", From: [3]int{1, 1, 1}, To: [3]int{side - 2, wall, side - 2}},
	}, Start: StageSpot{At: [3]float64{side / 2, 1, side - 6}}}
}

// CheckStages checks the set pieces against the cast and the quests: each
// that a quest names has its file, and a step with a set piece has all its
// places in it, as nobody can carry a thing from one world to another.
func (b *Book) CheckStages(dir string) (errs []error) {
	for _, s := range b.Stages {
		for _, c := range s.Cast {
			if _, ok := b.Cast.Member(c.Who); !ok {
				errs = append(errs, fmt.Errorf("%s/%s/%s.json: %q is not in the cast", dir, ScenesDir, s.ID, c.Who))
			}
		}
	}
	for _, q := range b.Quests {
		for i := range q.Steps {
			bad := func(f string, a ...any) {
				errs = append(errs, fmt.Errorf("%s/%s.json: steps[%d]: %s", dir, q.ID, i+1, fmt.Sprintf(f, a...)))
			}
			id := q.SceneOf(i)
			stage := b.Stage(id)
			if s := q.Steps[i]; s.AnyOrder != "" && i > 0 && q.Steps[i-1].AnyOrder == s.AnyOrder && q.SceneOf(i-1) != id {
				bad("any_order: a step of %q is in another world", s.AnyOrder)
			}
			if stage != nil {
				for _, d := range stage.Doors {
					if d.Turn > 0 {
						if !slices.ContainsFunc(q.Steps, func(s Step) bool { return s.Scene != nil && s.Scene.ID == id && len(s.Scene.Turns()) >= d.Turn }) {
							bad("the scene %s has a door that opens after turn %d, and the quest has fewer", id, d.Turn)
						}
						continue
					}
					if p, ok := q.Prop(d.Prop); !ok || d.Spot > len(p.Spots) {
						bad("the scene %s has a door that opens by %s_%d, and the quest has none", id, d.Prop, d.Spot)
					}
				}
			}
			if q.Steps[i].TellAll && (stage == nil || stage.Told == nil) {
				bad("tell_all: its scene has no told, which is what everybody hears")
			}
			if id != "" && stage == nil {
				bad("there is no scene %s/%s.json", ScenesDir, id)
			}
			q.stepPlaces(&q.Steps[i], func(p Place) {
				switch {
				case p.In == InScene && id == "":
					bad("a place is in a scene, and no step has one")
				case p.In != InScene && p.Near == "" && id != "":
					bad("a place is in %q, and the step is in the scene %s", p.In, id)
				case p.In == InScene && stage != nil && !stage.Holds(stage.At(*p.At)):
					bad("%v is outside the scene %s", *p.At, id)
				}
			})
		}
	}
	return errs
}

// Holds says whether a point is in the set piece.
func (s *Stage) Holds(p [3]float64) bool {
	for k, v := range p {
		if !(v >= 0 && v <= float64(s.Size[k])) {
			return false
		}
	}
	return true
}
