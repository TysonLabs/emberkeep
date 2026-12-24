package server

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// A keeper who falls while a skill goes on: what it does is over, and the
// others are told that its picture is too.
func TestAFallEndsThePicturesOfASkill(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name   string
		f      progress.Type
		skill  int
		twists []uint8
		wait   float64 // after its hit, or with early after it began
		early  bool
	}{
		{"the Doorbell", progress.WardingBell, 1, []uint8{2}, 0.3, false},
		{"bouncy ground", progress.WarDrum, 4, []uint8{0, 0, 0, 2}, 0.3, false},
		{"the footprints of a march", progress.WarDrum, 1, []uint8{1}, 0.3, false},
		{"the dancer's shadow", progress.TwinDaggers, 5, nil, 0.45, true},
	} {
		r := playWeapon(t, c.f, c.twists...)
		r.Events(r.bob.number)
		if c.early {
			r.ann.char.Loadout[c.f] = [progress.BarSlots]uint8{uint8(r.skills[c.skill-1].Level)}
			r.Handle(r.ann.number, proto.Strike{Skill: c.skill})
		} else {
			r.use(c.skill, [3]float64{})
		}
		pass(r.Server, c.wait)
		up := map[int]bool{}
		hear := func() {
			for _, e := range r.Events(r.bob.number) {
				switch e := e.(type) {
				case proto.Spot:
					// Only what this skill leaves lying there: not the beat's
					// square, nor a flash that is over by itself.
					if e.Who == r.ann.number && e.Skill == c.skill && e.Patch && e.Until > r.now+0.3 {
						up[e.ID] = true
					}
				case proto.SpotEnded:
					delete(up, e.ID)
				}
			}
		}
		hear()
		if len(up) == 0 {
			t.Errorf("%s: nothing is shown", c.name)
		}
		r.knockDown(r.ann, r.now)
		hear()
		if len(up) != 0 {
			t.Errorf("%s: %d pictures stay when its keeper falls", c.name, len(up))
		}
	}

	// A small drum goes with the friend it was given to.
	r := playWeapon(t, progress.WarDrum, 0, 0, 2)
	d := &smallDrum{on: r.bob, by: r.ann, in: r.ann.in, b: blow{skill: &r.skills[2]}, next: r.now + 100, until: r.now + 5}
	d.shown = r.tellSpot(r.ann.in, r.ann, proto.Spot{Who: r.ann.number, Follow: r.bob.number, From: r.now, Until: r.now + 5})
	r.drums().small = append(r.drums().small, d)
	r.Events(r.ann.number)
	r.knockDown(r.bob, r.now)
	ended := false
	for _, e := range events[proto.SpotEnded](r.Server, r.ann.number) {
		ended = ended || e.ID == d.shown
	}
	if !ended {
		t.Error("the small drum of a fallen friend is still shown")
	}
}
