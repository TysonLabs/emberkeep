package quest

import (
	"fmt"
	"slices"
)

// What a quest file says about the song, the dragon and the feast since 2.5
// (#473): group C of docs/quests/needs-2.5.md owns this file.

// feastLacks is what group C has still to build.
var feastLacks = []lack{}

func (q *Quest) checkFeast(f *faults, at string, s *Step) {
	if g := s.Go; g != nil && g.Quiet && (g.Jumps > 0 || s.Lend != "") {
		f.bad(at+".go.quiet", "nobody jumps or holds a weapon on tiptoe")
	}
}

// Hushed says whether everybody goes softly in one of a quest's set pieces: a
// step in it is walked on tiptoe, so nobody has a weapon out in all of it.
func (q *Quest) Hushed(scene string) bool {
	for i := range q.Steps {
		if g := q.Steps[i].Go; g != nil && g.Quiet && q.SceneOf(i) == scene {
			return true
		}
	}
	return false
}

// The shapes of a StageBox that is not all of its box.
const (
	Round = "round" // as wide as the box, and as high: a room with no corners
	Dome  = "dome"  // the upper half of a ball: a roof, or a rock
)

// Has says whether a cell between From and To is filled.
func (b StageBox) Has(x, y, z int) bool {
	if b.Shape != Round && b.Shape != Dome {
		return true
	}
	out := func(v, from, to int) float64 { // from the middle, 1 at the side
		half := float64(to-from+1) / 2
		d := (float64(v-from) + 0.5 - half) / half
		return d * d
	}
	far := out(x, b.From[0], b.To[0]) + out(z, b.From[2], b.To[2])
	if b.Shape == Dome {
		up := (float64(y-b.From[1]) + 0.5) / float64(b.To[1]-b.From[1]+1)
		far += up * up
	}
	return far <= 1
}

// StageDragon is the dragon in a set piece, asleep round the Heartfire
// (docs/dragon.md). The game draws it: the set piece has rock where its body
// is, and nothing in it is a foe.
type StageDragon struct {
	// At is the floor in the middle of its curl, and Yaw the way its face
	// looks, in degrees.
	At  [3]float64 `json:"at"`
	Yaw float64    `json:"yaw"`
	// Egg is the prop that is its egg, and Corner that of the blanket that
	// has slipped: the game draws both with the dragon.
	Egg    string `json:"egg,omitempty"`
	Corner string `json:"corner,omitempty"`
	// Moves say how it is from a step of the quest on.
	Moves []DragonMove `json:"moves"`
}

// DragonMove is a movement of the dragon (internal/dragon) from a step on, and
// Done the one as that step is done.
type DragonMove struct {
	Step string `json:"step"`
	Move string `json:"move"`
	Done string `json:"done,omitempty"`
}

// For gives how the dragon is at a step of a quest.
func (d *StageDragon) For(q *Quest, step int) (out DragonMove) {
	for i, m := range d.Moves {
		if k := q.Step(m.Step); i == 0 || k >= 0 && step >= k {
			out = m
		}
	}
	return out
}

func (s *Stage) checkFeast(f *faults) {
	for i, b := range s.Boxes {
		if !slices.Contains([]string{"", Round, Dome}, b.Shape) {
			f.bad(fmt.Sprintf("boxes[%d].shape", i+1), "%q is not round or dome", b.Shape)
		}
	}
	if !(s.Stays >= 0 && s.Stays <= 20) {
		f.bad("stays", "%v is not from 0 to 20", s.Stays)
	}
	d := s.Dragon
	if d == nil {
		return
	}
	if !s.Holds(d.At) {
		f.bad("dragon.at", "%v is outside the scene", d.At)
	}
	if !(d.Yaw >= -360 && d.Yaw <= 360) {
		f.bad("dragon.yaw", "%v is not from -360 to 360 degrees", d.Yaw)
	}
	for _, x := range [...]struct{ name, id string }{{"egg", d.Egg}, {"corner", d.Corner}} {
		if x.id != "" {
			f.id("dragon."+x.name, x.id)
		}
	}
	f.count("dragon.moves", len(d.Moves), 1, MaxMet)
	for i, m := range d.Moves {
		at := fmt.Sprintf("dragon.moves[%d]", i+1)
		f.id(at+".step", m.Step)
		f.id(at+".move", m.Move)
		if m.Done != "" {
			f.id(at+".done", m.Done)
		}
	}
}
