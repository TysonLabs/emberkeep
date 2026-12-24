package combat

import (
	"fmt"
	"math"

	"github.com/TysonLabs/emberkeep/internal/physics"
)

// The Great Axe's own parts (#469, docs/storyboards/great-axe.md). The
// server's half is internal/server/weapon_great_axe.go. None of them heals
// and harms (rule 9): the harm is the skill's own blow, or a part that
// harms only.

var (
	_ = OwnPart("axe_ground", AxeGround{})
	_ = OwnPart("axe_bites", AxeBites{})
	_ = OwnPart("axe_hook", AxeHook{})
	_ = OwnPart("axe_flies", AxeFlies{})
)

// AxeGround is the ground that jumps under a blow: a wave down each strip of
// a skill with a size, or a ring of a leap's circle. It is a look only: the
// land never changes. With Prongs it is that many strips, Apart from each
// other, and an enemy in two of them takes the blow once (Fork). With Back
// the wave comes home after so many seconds: it takes BackHarm and brings
// what it meets to BackTo blocks from the keeper (Slosh).
type AxeGround struct {
	Prongs   int     `json:"prongs"`
	Apart    float64 `json:"apart_deg,omitempty"`
	Back     float64 `json:"back_after_s,omitempty"`
	BackHarm int     `json:"back_harm,omitempty"`
	BackTo   float64 `json:"back_to_blocks,omitempty"`
}

// Check gives what is wrong with its numbers.
func (g AxeGround) Check(at string) error {
	switch {
	case g.Prongs != 1 && g.Prongs != 3:
		return fmt.Errorf("%s: prongs %d is not 1 or 3", at, g.Prongs)
	case g.Prongs == 1 && g.Apart != 0:
		return fmt.Errorf("%s: apart_deg is for 3 prongs", at)
	case g.Back == 0 && (g.BackHarm != 0 || g.BackTo != 0):
		return fmt.Errorf("%s: back_harm and back_to_blocks are for a wave that comes back: give it back_after_s", at)
	case g.Back != 0 && (g.BackHarm < 1 || g.BackHarm > 1000):
		return fmt.Errorf("%s: back_harm %d is not from 1 to 1000", at, g.BackHarm)
	}
	if g.Prongs == 3 {
		if err := within(at, "apart_deg", g.Apart, 10, 60); err != nil {
			return err
		}
	}
	if g.Back != 0 {
		return first(within(at, "back_after_s", g.Back, 0.2, 2), within(at, "back_to_blocks", g.BackTo, 1, 6))
	}
	return nil
}

// Scaled gives a copy with its harm changed.
func (g AxeGround) Scaled(harm, _ func(int) int) Part {
	g.BackHarm = harm(g.BackHarm)
	return g
}

// Ways gives the way each prong runs, the middle one first.
func (g AxeGround) Ways(yaw float64) []float64 {
	if g.Prongs != 3 {
		return []float64{yaw}
	}
	off := g.Apart * math.Pi / 180
	return []float64{yaw, yaw - off, yaw + off}
}

// AxeBites is what a scoop gives the keeper: Heal health for each enemy the
// skill's fan hits. With Share the friend nearest within Near blocks has
// that share of each bite as well, or the keeper themself when nobody is
// near (Pass the Bowl). With Again a scoop of that many enemies or more
// swings straight back after AgainIn seconds, once (Third Helping).
type AxeBites struct {
	Heal    int     `json:"heal"`
	Share   float64 `json:"share,omitempty"`
	Near    float64 `json:"near_blocks,omitempty"`
	Again   int     `json:"again_from,omitempty"`
	AgainIn float64 `json:"again_in_s,omitempty"`
}

// Check gives what is wrong with its numbers.
func (b AxeBites) Check(at string) error {
	switch {
	case b.Heal < 1 || b.Heal > 100:
		return fmt.Errorf("%s: heal %d is not from 1 to 100", at, b.Heal)
	case (b.Share == 0) != (b.Near == 0):
		return fmt.Errorf("%s: share and near_blocks go together", at)
	case (b.Again == 0) != (b.AgainIn == 0) || b.Again < 0 || b.Again > 10:
		return fmt.Errorf("%s: again_from is 1 to 10, with again_in_s", at)
	}
	if b.Share != 0 {
		if err := first(within(at, "share", b.Share, 0.1, 1), within(at, "near_blocks", b.Near, 2, 32)); err != nil {
			return err
		}
	}
	if b.Again != 0 {
		return within(at, "again_in_s", b.AgainIn, 0.2, 2)
	}
	return nil
}

// Scaled gives a copy with its heal changed.
func (b AxeBites) Scaled(_, heal func(int) int) Part {
	b.Heal = heal(b.Heal)
	return b
}

// Shared gives how much of one bite the friend has.
func (b AxeBites) Shared() int { return int(math.Round(float64(b.Heal) * b.Share)) }

// Back gives a scoop as it swings back: the same, and not once more.
func (b AxeBites) Back(s *Skill) *Skill {
	b.Again, b.AgainIn = 0, 0
	return s.with("axe_bites", b)
}

// AxeHook is what a hauled enemy does besides coming. Behind puts it down
// that far behind the keeper after a flight over them, and everything
// within Land blocks of where it comes down takes LandHarm (Over the
// Shoulder). Reel takes the keeper to what will not come: a steady enemy or
// a wall in the strip (Reel Me In). With neither it is only the rope.
type AxeHook struct {
	Behind   float64 `json:"behind_blocks,omitempty"`
	Land     float64 `json:"land_blocks,omitempty"`
	LandHarm int     `json:"land_harm,omitempty"`
	Reel     bool    `json:"reel,omitempty"`
}

// Check gives what is wrong with its numbers.
func (h AxeHook) Check(at string) error {
	switch over := h.Behind != 0; {
	case over && h.Reel:
		return fmt.Errorf("%s: behind_blocks and reel are two ways: one of them", at)
	case !over && (h.Land != 0 || h.LandHarm != 0):
		return fmt.Errorf("%s: land_blocks and land_harm go with behind_blocks", at)
	case !over:
		return nil
	case h.LandHarm < 1 || h.LandHarm > 1000:
		return fmt.Errorf("%s: land_harm %d is not from 1 to 1000", at, h.LandHarm)
	}
	return first(within(at, "behind_blocks", h.Behind, 1.5, 6), within(at, "land_blocks", h.Land, 1.5, 6))
}

// Scaled gives a copy with its harm changed.
func (h AxeHook) Scaled(harm, _ func(int) int) Part {
	h.LandHarm = harm(h.LandHarm)
	return h
}

// AxeRope is how fast a keeper goes along their own rope, in blocks a
// second, and AxeRopeStop how far from what it holds they stop.
const (
	AxeRope     = 20.0
	AxeRopeStop = 0.4
)

// AxeReel gives how far a keeper goes for something whose near side is so
// many blocks away, or 0 when it is no way at all.
func AxeReel(near float64) float64 {
	if way := near - physics.HalfWidth - AxeRopeStop; way >= 1 {
		return way
	}
	return 0
}

// AxeFlies is an axe let go of as a held spin ends: it flies out and comes
// back, Width wide, and takes Harm from each enemy on each way (Let Go!).
type AxeFlies struct {
	Harm   int     `json:"harm"`
	Blocks float64 `json:"blocks"`
	Speed  float64 `json:"speed_blocks_s"`
	Width  float64 `json:"width_blocks"`
}

// Check gives what is wrong with its numbers.
func (f AxeFlies) Check(at string) error {
	if f.Harm < 1 || f.Harm > 1000 {
		return fmt.Errorf("%s: harm %d is not from 1 to 1000", at, f.Harm)
	}
	return first(within(at, "blocks", f.Blocks, 2, 16), within(at, "speed_blocks_s", f.Speed, 4, 60), within(at, "width_blocks", f.Width, 1, 4))
}

// Scaled gives a copy with its harm changed.
func (f AxeFlies) Scaled(harm, _ func(int) int) Part {
	f.Harm = harm(f.Harm)
	return f
}

// Thrown gives the shot a skill's axe is once it is let go of. It still
// has this part, whose hit lets it fly.
func (f AxeFlies) Thrown(s *Skill) *Skill {
	c := *s
	c.Harm, c.Around, c.Held, c.Self = f.Harm, 0, nil, false
	c.Shot = &Shot{Speed: f.Speed, Range: f.Blocks, Width: f.Width, Pierce: true, Returns: true}
	return &c
}

// with gives a copy of a skill with another value of one of its own parts.
func (s *Skill) with(name string, p Part) *Skill {
	c := *s
	c.own = append([]ownNamed(nil), s.own...)
	for i := range c.own {
		if c.own[i].name == name {
			c.own[i].part = p
		}
	}
	return &c
}
