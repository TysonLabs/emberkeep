package combat

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/pose"
)

// The shapes that two or more of the later weapons share (#469,
// docs/weapons.md, "Shapes"), built once: each is data of a weapon's file,
// checked here and done by the server (internal/server/weaponshapes.go). A shape
// that only one weapon needs is its own part (own.go).

// Fan is a sector from the body the way the blow faces: Reach blocks long
// and Arc wide in all (degrees in the file; radians once read).
type Fan struct {
	Reach float64 `json:"reach_blocks"`
	Arc   float64 `json:"arc_deg"`
}

func (f *Fan) check(at string) error {
	return first(within(at, "reach_blocks", f.Reach, 1.5, 16), within(at, "arc_deg", f.Arc, 20, 360))
}

func (f *Fan) read() *Fan {
	if f == nil {
		return nil
	}
	return &Fan{Reach: f.Reach, Arc: f.Arc * math.Pi / 180}
}

// Mark is left on each enemy a skill hits and does not beat, and goes off
// once: after Seconds, or sooner when its keeper lands a skill that
// sets_off, or with FriendHit when another keeper hits the enemy. It takes
// Harm from the enemy, and from every enemy within Radius when it has one.
type Mark struct {
	Seconds   float64 `json:"seconds"`
	Harm      int     `json:"harm,omitempty"`
	Radius    float64 `json:"radius_blocks,omitempty"`
	Knock     float64 `json:"knock_blocks,omitempty"`
	Stop      float64 `json:"stop_s,omitempty"`
	FriendHit bool    `json:"friend_hit,omitempty"`
}

// Skips is a chain of circles, one after another along a line from the
// body: Count of them, Apart from each other, the first Apart from the
// body at the hit and the next every Every seconds. Each takes the skill's
// harm from the enemies in it. It stops at a wall. With Seeks each next one
// is on the nearest enemy it has not landed on, within twice Apart.
type Skips struct {
	Count  int     `json:"count"`
	Apart  float64 `json:"apart_blocks"`
	Every  float64 `json:"every_s"`
	Radius float64 `json:"radius_blocks"`
	Seeks  bool    `json:"seeks,omitempty"`
}

// Held is a skill that goes on while its button is held: its blow or its
// circle hits at the clip's hit and again every Every seconds, until the
// button is let go or Most seconds have gone by. The body walks at Walk of
// its speed meanwhile. With Grow the circle or the fan is that much bigger
// after each hit, up to GrowTo. Shots meets the enemies' thrown shots all
// the while, all round the body.
type Held struct {
	Most   float64 `json:"most_s"`
	Every  float64 `json:"every_s"`
	Walk   float64 `json:"walk_share"`
	Grow   float64 `json:"grow_blocks,omitempty"`
	GrowTo float64 `json:"grow_to_blocks,omitempty"`
	Shots  *Shots  `json:"shots,omitempty"`
}

// Turns gives how many times a held skill hits at the most.
func (h *Held) Turns() int { return 1 + int(math.Floor(h.Most/h.Every+1e-9)) }

// Again is a second press: within Within seconds of the first press's hit
// the skill's key does Skill once, with no aim and no wait of its own.
type Again struct {
	Within float64
	Skill  *Skill
}

// againFile is Again as the file has it: what changes of the skill, as a
// Twist's change (twists.go).
type againFile struct {
	Within float64         `json:"within_s"`
	Change json.RawMessage `json:"change"`
}

// Where a move that is not simply forward or back goes (Move.To): to the
// reticule, or home to where the skill's first press began.
const (
	ToAim  = "aim"
	ToHome = "home"
)

// Toward gives a move from one place to another, no farther than its
// Blocks, and the way it faces. It is the move itself for one that goes
// the way the blow faces.
func (m *Move) Toward(from, to [3]float64, yaw float64) (*Move, float64) {
	if m == nil || m.To == "" {
		return m, yaw
	}
	c := *m
	dx, dz := to[0]-from[0], to[2]-from[2]
	c.Blocks = min(m.Blocks, math.Hypot(dx, dz))
	if c.Blocks > 1e-6 {
		yaw = math.Atan2(dz, dx)
	}
	return &c, yaw
}

// Walks is a raised wall that goes forward: Speed blocks a second, Blocks
// far. It takes the skill's harm from each enemy it meets once, and pushes
// them before it.
type Walks struct {
	Speed  float64 `json:"blocks_s"`
	Blocks float64 `json:"blocks"`
}

// Shapes are these parts of a skill. See their fields' types.
type Shapes struct {
	Fan *Fan
	// Stop is how long, in seconds, an enemy the skill hits stands still:
	// it neither walks nor attacks, and what it winds up is lost. A rooted
	// creature or a boss is slowed instead (PinBoss). Wander is how long
	// it walks about and forgets whom it was after.
	Stop, Wander float64
	Mark         *Mark
	SetsOff      bool
	Skips        *Skips
	Held         *Held
	Again        *Again
	own          []ownNamed // own.go
}

// Touches says whether a skill leaves something on the enemies it hits.
func (s *Skill) Touches() bool {
	return s.Pull > 0 || s.Toss > 0 || s.Stop > 0 || s.Wander > 0 || s.Mark != nil
}

// Grown gives a held skill as it is at a turn, from 0: s itself for one
// that does not grow.
func (s *Skill) Grown(turn int) *Skill {
	h := s.Held
	if h == nil || h.Grow == 0 || turn <= 0 {
		return s
	}
	c := *s
	more := func(v float64) float64 { return max(v, min(h.GrowTo, v+h.Grow*float64(turn))) }
	if c.Around > 0 {
		c.Around = more(c.Around)
	}
	if c.Fan != nil {
		f := *c.Fan
		f.Reach = more(f.Reach)
		c.Fan = &f
	}
	return &c
}

// shapesFile is Shapes as a file has them.
type shapesFile struct {
	Fan     *Fan                       `json:"fan,omitempty"`
	Stop    float64                    `json:"stop_s,omitempty"`
	Wander  float64                    `json:"wander_s,omitempty"`
	Mark    *Mark                      `json:"mark,omitempty"`
	SetsOff bool                       `json:"sets_off,omitempty"`
	Skips   *Skips                     `json:"skips,omitempty"`
	Held    *Held                      `json:"held,omitempty"`
	Again   *againFile                 `json:"again,omitempty"`
	Own     map[string]json.RawMessage `json:"own,omitempty"`
}

// alone says whether one of these is what the skill does, so that its clip
// need not hit anything.
func (f shapesFile) alone() bool { return f.Fan != nil || f.Skips != nil || len(f.Own) > 0 }

// later checks these parts and puts them on a skill.
func (sf skillFile) later(at string, s *Skill) error {
	f := sf.shapesFile
	if f.Fan != nil {
		if sf.Shot != nil || sf.Spot != nil || sf.Around != nil || sf.Move != nil || sf.Guard != nil || sf.Size != nil || len(sf.alone()) > 0 || sf.Harm < 1 {
			return fmt.Errorf("%s.fan: it is a blow with harm: no shot, spot, around, move, guard, size or whole part (a spot has a fan of its own)", at)
		}
		if err := f.Fan.check(at + ".fan"); err != nil {
			return err
		}
	}
	for _, v := range []struct {
		name string
		v    float64
		most float64
	}{{"stop_s", f.Stop, 4}, {"wander_s", f.Wander, 5}} {
		if !sf.set[v.name] {
			continue
		}
		if err := within(at, v.name, v.v, 0.3, v.most); err != nil {
			return err
		}
	}
	friends := sf.Spot != nil && sf.Spot.Friendly() || sf.Shot != nil && sf.Shot.Mend > 0
	if (f.Stop > 0 || f.Wander > 0 || f.Mark != nil || f.SetsOff) && friends {
		return fmt.Errorf("%s: stop_s, wander_s, mark and sets_off are for enemies, and the skill helps friends (rule 9)", at)
	}
	if m := f.Mark; m != nil {
		at := at + ".mark"
		if m.Harm < 0 || m.Harm > 1000 || m.Harm == 0 && m.Knock == 0 && m.Stop == 0 {
			return fmt.Errorf("%s: harm %d is not from 1 to 1000, and there is no knock_blocks or stop_s either", at, m.Harm)
		}
		if err := within(at, "seconds", m.Seconds, 0.3, 15); err != nil {
			return err
		}
		for _, v := range []struct {
			name      string
			v, lo, hi float64
		}{{"radius_blocks", m.Radius, 1.5, 8}, {"knock_blocks", m.Knock, 0.5, 5}, {"stop_s", m.Stop, 0.3, 4}} {
			if v.v != 0 {
				if err := within(at, v.name, v.v, v.lo, v.hi); err != nil {
					return err
				}
			}
		}
	}
	if k := f.Skips; k != nil {
		at := at + ".skips"
		switch {
		case sf.Shot != nil || sf.Spot != nil || sf.Around != nil || sf.Guard != nil || sf.Size != nil || f.Fan != nil || len(sf.alone()) > 0 || sf.Harm < 1:
			return fmt.Errorf("%s: it needs harm, and goes with no shot, spot, around, guard, size, fan or whole part", at)
		case k.Count < 2 || k.Count > 12:
			return fmt.Errorf("%s: count %d is not from 2 to 12", at, k.Count)
		}
		if err := first(within(at, "apart_blocks", k.Apart, 0.5, 6), within(at, "every_s", k.Every, 0.03, 1), within(at, "radius_blocks", k.Radius, 0.5, 5)); err != nil {
			return err
		}
	}
	if h := f.Held; h != nil {
		at := at + ".held"
		switch {
		case f.Fan == nil && (sf.Around == nil || sf.Around.Turns > 0) || sf.Cast || sf.Move != nil:
			return fmt.Errorf("%s: it is for a fan, or an around with no turns: no move and no cast", at)
		case (h.Grow != 0) != (h.GrowTo != 0):
			return fmt.Errorf("%s: grow_blocks and grow_to_blocks go together", at)
		}
		if err := first(within(at, "every_s", h.Every, 0.2, 2), within(at, "most_s", h.Most, h.Every, 8), within(at, "walk_share", h.Walk, 0, 1)); err != nil {
			return err
		}
		if h.Grow != 0 {
			if err := first(within(at, "grow_blocks", h.Grow, 0.1, 4), within(at, "grow_to_blocks", h.GrowTo, 1.5, 12)); err != nil {
				return err
			}
		}
		if h.Shots != nil {
			if err := h.Shots.check(at + ".shots"); err != nil {
				return err
			}
		}
	}
	s.Shapes = Shapes{Fan: f.Fan.read(), Stop: f.Stop, Wander: f.Wander, Mark: f.Mark, SetsOff: f.SetsOff, Skips: f.Skips, Held: f.Held}
	var err error
	if s.own, err = readOwn(at, f.Own); err != nil {
		return err
	}
	if a := f.Again; a != nil {
		at := at + ".again"
		if err := within(at, "within_s", a.Within, 0.5, 15); err != nil {
			return err
		}
		next, err := twistSkill(sf.raw, at, json.RawMessage(`{"again":null}`), a.Change)
		if err != nil {
			return err
		}
		if next.Again != nil {
			return fmt.Errorf("%s: a second press has no third", at)
		}
		next.Self = true // its key does it at once
		s.Again = &Again{Within: a.Within, Skill: &next}
	}
	return nil
}

// shaped gives a skill's own ground as a clip's shape: its fan, its size,
// or nil for a skill that has its clip's.
func (s *Skill) shaped() *pose.Action {
	if s.Fan != nil {
		return &pose.Action{Name: s.Act.Name, Reach: s.Fan.Reach, Arc: s.Fan.Arc / 2}
	}
	return s.sized()
}

// laterScaled gives the copy c its own of these parts, with their harm and
// heals changed (Skill.scaled).
func (c *Skill) laterScaled(harm, heal func(int) int) {
	if c.Mark != nil {
		m := *c.Mark
		m.Harm = harm(m.Harm)
		c.Mark = &m
	}
	if c.Held != nil && c.Held.Shots != nil {
		h, sh := *c.Held, *c.Held.Shots
		sh.Harm = harm(sh.Harm)
		h.Shots = &sh
		c.Held = &h
	}
	if c.Move != nil && c.Move.Trap != nil && c.Move.Trap.Harm > 0 {
		m, t := *c.Move, *c.Move.Trap
		t.Harm = harm(t.Harm)
		m.Trap = &t
		c.Move = &m
	}
	if c.Shot != nil && c.Shot.Trap != nil && c.Shot.Trap.Harm > 0 {
		sh, t := *c.Shot, *c.Shot.Trap
		t.Harm = harm(t.Harm)
		sh.Trap = &t
		c.Shot = &sh
	}
	if c.own != nil {
		c.own = slices.Clone(c.own)
		for i := range c.own {
			c.own[i].part = c.own[i].part.Scaled(harm, heal)
		}
	}
}

// check checks a parcel.
func (t *Trap) check(at string) error {
	if t.Pin == 0 && t.Harm == 0 {
		return fmt.Errorf("%s: it holds (pin_s) or takes harm, or both", at)
	}
	if t.Harm < 0 || t.Harm > 1000 {
		return fmt.Errorf("%s: harm %d is not from 1 to 1000", at, t.Harm)
	}
	for _, v := range []struct {
		name      string
		v, lo, hi float64
	}{{"pin_s", t.Pin, 0.5, 4}, {"blast_blocks", t.Blast, 1.5, 6}, {"knock_blocks", t.Knock, 0.5, 5}} {
		if v.v != 0 {
			if err := within(at, v.name, v.v, v.lo, v.hi); err != nil {
				return err
			}
		}
	}
	return first(within(at, "radius_blocks", t.Radius, 0.5, 3), within(at, "seconds", t.Seconds, 1, 15))
}

// ComboGap is how long after the end of one blow of a weapon's combo
// (Weapon.Steps) a click still does the next, in seconds.
const ComboGap = 0.6

// again is a second press a Fighter still may do.
type again struct {
	n    int // the skill's place, 0 for none
	left float64
}

// Pressing says whether the next use of a skill, by its place from 1, is
// its second press (Skill.Again), and for how long it still may be.
func (f *Fighter) Pressing(n int) (left float64, ok bool) {
	if f.again.n != n || n == 0 {
		return 0, false
	}
	return f.again.left, true
}

// NextStep gives the blow of the basic attack that starts now: the combo
// step and its skill. since is how long ago the last blow of the basic
// attack ended, in seconds: over ComboGap it starts again from the first.
// Call it once for each basic attack of a weapon that has Steps.
func (f *Fighter) NextStep(since float64) (step int, s *Skill) {
	if f.weapon == nil || len(f.weapon.Steps) == 0 {
		return 0, nil
	}
	if since >= 0 && since <= ComboGap && f.steps <= len(f.weapon.Steps) {
		step = f.steps
	}
	f.steps = step + 1
	if step == 0 {
		return 0, &f.weapon.Basic
	}
	return step, &f.weapon.Steps[step-1]
}
