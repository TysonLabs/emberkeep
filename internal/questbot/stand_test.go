package questbot_test

import (
	"fmt"
	"math"
	"sync"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/questbot"
	"github.com/TysonLabs/emberkeep/internal/questprop"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// Every thing of a quest stands on the ground of a Home world, or on a thing
// that does, unless its model means it to hang: hangs. The robots show the
// things as they come to them (home_test.go).

const voxels = 16 // a block

// box is what is filled of a part, in voxels.
type box struct{ lo, hi [3]float64 }

func (f box) turned(turn int) box {
	for range turn {
		f.lo[0], f.hi[0], f.lo[2], f.hi[2] = -f.hi[2], -f.lo[2], f.lo[0], f.hi[0]
	}
	return f
}

func shelfTurnsAboutItsAnchor(t *testing.T) {
	// The back of the shelf is at its anchor. After a half turn the
	// whole shelf is north of it, on the other side of a possible ledge.
	b := filled(t, "quest_shelf_pie").turned(2)
	if b.lo[2] != -17 || b.hi[2] != 0 {
		t.Errorf("turned shelf extends from %v to %v", b.lo[2], b.hi[2])
	}
}

func (a box) meets(b box, by float64) bool {
	for i := range a.lo {
		if a.lo[i] > b.hi[i]+by || b.lo[i] > a.hi[i]+by {
			return false
		}
	}
	return true
}

var pieceBoxes sync.Map

// filled gives the box of a piece round its anchor, turned no way.
func filled(t *testing.T, name string) (b box) {
	if v, ok := pieceBoxes.Load(name); ok {
		return v.(box)
	}
	lib, err := detail.ShippedPieces()
	if err != nil {
		t.Fatal(err)
	}
	if p := lib.Piece(name); p != nil {
		b = box{[3]float64{999, 999, 999}, [3]float64{-999, -999, -999}}
		for y := range p.Size[1] {
			for z := range p.Size[2] {
				for x := range p.Size[0] {
					if p.At(x, y, z) != detail.Empty {
						for i, v := range [3]int{x - p.Anchor[0], y - p.Anchor[1], z - p.Anchor[2]} {
							b.lo[i], b.hi[i] = min(b.lo[i], float64(v)), max(b.hi[i], float64(v+1))
						}
					}
				}
			}
		}
	} else {
		s, err := questprop.ReadShape(name)
		if err != nil {
			t.Fatal(err)
		}
		k := voxels / float64(s.PerBlock)
		for i := range b.lo {
			b.lo[i], b.hi[i] = -float64(s.Anchor[i])*k, float64(s.Size[i]-s.Anchor[i])*k
		}
	}
	pieceBoxes.Store(name, b)
	return b
}

// hangs are the things of quests that are not on the ground of a Home world,
// and why that is right.
var hangs = map[string]string{
	"careful_scratches claw_card":   "the lit picture over a mark, to find it by",
	"polite_weeds hopping_drop":     "hops along",
	"hide_and_seek bucket_statue":   "a giggle: a word in the air",
	"hide_and_seek feet_banner":     "a giggle: a word in the air",
	"hide_and_seek giggle_barrel":   "a giggle: a word in the air",
	"large_chair bird":              "on the chair that the keeper built",
	"one_boot small_one":            "walks after the keeper, and the robot goes through hills",
	"playhouse_please drawing":      "on the wall that the keeper built",
	"playhouse_please paper_boat":   "on the wall that the keeper built",
	"slightly_overdue runaway_book": "a book that flies",
	"slightly_overdue weeding_book": "on the Librarian's brazier",
	"the_lullaby song_picture":      "a picture in the air over the well",
	"who_took_blankets wool_ball":   "rolls after the keeper, and the robot goes through hills",
	"window_box_wars ribbon":        "on the window box that the keeper built",
}

// stands gives a Config.Watch that faults each part of a thing of the quest
// that hangs in the air of a Home world or is stuck in its ground.
func stands(t *testing.T, q *quest.Quest) func(worldgen.Land, int, []proto.QuestProp) {
	h, told := q.InHome(), map[string]bool{}
	var w *world.World
	return func(l worldgen.Land, step int, things []proto.QuestProp) {
		if w == nil {
			w = questbot.MadeLand(l)
		}
		type part struct {
			box
			prop, name string
			on         bool // it is on the ground, or on what is
		}
		var all []*part
		fault := func(p *part, how string) {
			if _, right := hangs[q.ID+" "+p.prop]; !right && !told[p.name+how] {
				told[p.name+how] = true
				t.Errorf("at the step %s %s %s", q.Steps[step].ID, p.name, how)
			}
		}
		for _, p := range things {
			if p.State != proto.PropHere && p.State != proto.PropDone {
				continue
			}
			pr, _ := h.Prop(p.Prop)
			looks, _ := questprop.Built().Looks(h, pr.Model, questprop.Now{Spot: p.Spot, Done: p.State == proto.PropDone, Step: step, Nth: 1, Look: p.Look})
			for _, k := range looks {
				f, times := filled(t, k.Piece), max(1, k.Times)
				f = f.turned(k.Turn)
				one := &part{prop: p.Prop, name: fmt.Sprintf("%s of %s %d at %.0f", k.Piece, p.Prop, p.Spot, p.Pos)}
				for i := range one.lo {
					at := p.Pos[i]*voxels + float64(k.At[i])
					if i == 1 {
						at = floor(k, p, things, w)*voxels + float64(k.At[1])
					}
					one.lo[i], one.hi[i] = at+f.lo[i]*times, at+f.hi[i]*times
				}
				area, full := 0.0, 0.0
				for x := math.Floor(one.lo[0] / voxels); x*voxels < one.hi[0]; x++ {
					for z := math.Floor(one.lo[2] / voxels); z*voxels < one.hi[2]; z++ {
						solid := func(y float64) bool { return w.At(int(x), int(y), int(z)).Solid() }
						in := true
						for y := math.Floor(one.lo[1] / voxels); y*voxels < max(one.hi[1]-2, one.lo[1]+0.1); y++ {
							in = in && solid(y)
						}
						// A slope may cover only the tip of a long, thin piece.
						width := min(one.hi[0], (x+1)*voxels) - max(one.lo[0], x*voxels)
						depth := min(one.hi[2], (z+1)*voxels) - max(one.lo[2], z*voxels)
						area += width * depth
						if in {
							full += width * depth
						}
						for y := math.Floor((one.lo[1] - 2.1) / voxels); y*voxels < one.hi[1]; y++ {
							one.on = one.on || solid(y)
						}
					}
				}
				if all = append(all, one); full*2 > area {
					fault(one, "is stuck in the ground")
				}
			}
		}
		for more := true; more; {
			more = false
			for _, a := range all {
				for _, b := range all {
					if !a.on && b.on && a.meets(b.box, 2) {
						a.on, more = true, true
					}
				}
			}
		}
		for _, a := range all {
			if !a.on {
				fault(a, "hangs in the air")
			}
		}
	}
}

// floor is what a part of a thing counts its height from, as the client has it.
func floor(k questprop.Part, p proto.QuestProp, things []proto.QuestProp, w *world.World) float64 {
	at := p.Pos
	at[0] += float64(k.At[0]) / voxels
	at[2] += float64(k.At[2]) / voxels
	return k.Floor(w, true, at, func(prop string) (float64, bool) {
		for _, o := range things {
			if o.Prop == prop && o.Spot == 1 {
				return o.Pos[1], true
			}
		}
		return 0, false
	})
}
