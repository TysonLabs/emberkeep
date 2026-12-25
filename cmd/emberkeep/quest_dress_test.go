package main

import (
	"math"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/castmodel"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// Every set piece that is a copy of a place has that place's own recipes, and
// the Keep's light where it is the Keep's: also in a land with no Keep.
func TestASetPieceIsDressedAsItsPlace(t *testing.T) {
	for name, l := range map[string]worldgen.Land{"old": worldgen.New(3, 1), "home": worldgen.FreshHome(3, 1)} {
		t.Run(name, func(t *testing.T) { dressedAsItsPlace(t, l) })
	}
}

func dressedAsItsPlace(t *testing.T, l worldgen.Land) {
	kx, ky, kz := l.KeepOrigin()
	for id, want := range map[string]string{"weed_garden": "house", "hall_supper": "great_hall", "lesson_ground": "halls", "bramble_ground": "halls"} {
		st := quest.Built().Stage(id)
		c := copyOfStage(st, l)
		if c == nil {
			t.Fatalf("%s is a copy of nothing", id)
		}
		found := false
		for _, p := range c.set(l).Places() {
			found = found || strings.HasPrefix(p.Name(), want)
		}
		if !found {
			t.Errorf("%s has no recipe %s", id, want)
		}
		keeps := st.Copy.Of == quest.InKeep
		if s := c.site(l); (s != nil) != keeps {
			t.Errorf("%s: the Keep's site is %v", id, s)
		} else if keeps && [3]int{s.X, s.Y, s.Z} != [3]int{-st.Copy.From[0], -st.Copy.From[1], -st.Copy.From[2]} {
			t.Errorf("%s: the Keep stands at %d, %d, %d of it", id, s.X, s.Y, s.Z)
		}
		if k := c.light(l); (k.reach > 0) != keeps {
			t.Errorf("%s: the Keep's light is %v", id, k)
		}

		g := &game{land: l}
		g.at.realm, g.at.scene = proto.Scene, id
		if g.grows(5, 5) {
			t.Errorf("%s: grass grows before it is known what it is a copy of", id)
		}
		g.at.copy = g.sceneCopy()
		if g.grows(5, 5) != keeps {
			t.Errorf("%s: whether grass grows is not as at its place", id)
		}
		if _, x, z, ok := g.onLand(5, 6); keeps && (!ok || x != kx+st.Copy.From[0]+5 || z != kz+st.Copy.From[2]+6) {
			t.Errorf("%s: its column 5, 6 is %d, %d of the land", id, x, z)
		}
	}
	_ = ky
	if copyOfStage(quest.Plain("x"), l) != nil {
		t.Error("a plain set piece is a copy of something")
	}
}

// A giant's cubes are too large for a line round each: it is graph paper. The
// small figures keep theirs.
func TestGiantsHaveNoLinesRoundTheirCubes(t *testing.T) {
	c, err := castmodel.Shipped()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range c.Figures {
		if lines := castLines(f.PerBlock); (f.Top > castTall) == (lines > 0) {
			t.Errorf("%s, %.1f blocks tall with %.1f cubes a block, has lines of %v", f.ID, f.Top, f.PerBlock, lines)
		}
	}
	if !strings.Contains(castFragmentShader, "1.0 - lines *") {
		t.Error("the shader does not ask how dark the lines are")
	}
}

// Where a step starts, a giant who is there for something else stands far
// enough away to be seen, and not only his boots.
func TestNobodyStartsAtAGiantsBoots(t *testing.T) {
	const least = 19.0
	b := quest.Written()
	c, err := castmodel.Shipped()
	if err != nil {
		t.Fatal(err)
	}
	giant := func(who string) bool {
		m, ok := b.Cast.Member(who)
		return ok && c.Figure(m.Model) != nil && c.Figure(m.Model).Top > castTall
	}
	away := func(what string, from, at [3]float64) {
		if math.Abs(from[1]-at[1]) > 30 {
			return // on another floor
		}
		if d := math.Hypot(from[0]-at[0], from[2]-at[2]); d < least {
			t.Errorf("%s starts %.1f blocks from a giant, want %.0f", what, d, least)
		}
	}
	for _, s := range b.Stages {
		for _, m := range s.Cast {
			if giant(m.Who) {
				away("the set piece "+s.ID, s.Start.At, m.At)
			}
		}
	}
	for _, q := range b.Quests {
		for i, s := range q.Steps {
			if q.SceneOf(i) != "" {
				continue // it starts in there, where only the set piece's own cast is
			}
			at, ok := q.StartsAt(i)
			if !ok || at.In != quest.InKeep || at.At == nil {
				continue
			}
			for _, m := range b.Cast.Members {
				// The one a quest is about is what one looks for there, and
				// who is carved is part of the Keep.
				if m.ID == q.Teller() || m.Carved {
					continue
				}
				if m.Place != nil && m.Place.In == quest.InKeep && m.Place.At != nil && giant(m.ID) {
					// Nor one who holds what the step finds, as a bell's note, or
					// works at the wall it is on: one walks up to that.
					if s.Find != nil && math.Hypot(at.At[0]-m.Place.At[0], at.At[2]-m.Place.At[2]) < 15 {
						continue
					}
					away(q.ID+", step "+s.ID+", with "+m.ID, *at.At, *m.Place.At)
				}
			}
		}
	}
}
