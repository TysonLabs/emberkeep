package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// hill makes the grounds rise a block for each block along +X from a
// player, up to most, and gives the place so many blocks along it.
func hill(r *partRun, from [3]float64, most int) func(along float64) [3]float64 {
	w := r.blocksOf(proto.Grounds)
	x0, y0, z0 := int(math.Floor(from[0])), int(math.Round(from[1])), int(math.Floor(from[2]))
	for dx := 1; dx <= 16; dx++ {
		for dz := -4; dz <= 4; dz++ {
			for up := range min(dx, most) {
				w.Set(x0+dx, y0+up, z0+dz, world.Stone)
			}
		}
	}
	return func(along float64) [3]float64 {
		return [3]float64{from[0] + along, float64(y0 + min(int(math.Floor(from[0]+along))-x0, most)), from[2]}
	}
}

// #506: an enemy's shape follows the ground up a hill, and so does its
// harm: a keeper 5 blocks up it is in the shape they see.
func TestAnAttackHitsUpAHill(t *testing.T) {
	t.Parallel()
	r := playPart(t, `"harm":30,"toss_blocks":3`)
	at := hill(r, r.foe.pos, 8)
	r.ann.pos = at(5)
	r.ann.prev = r.ann.pos
	if math.Abs(r.ann.pos[1]-r.foe.pos[1]) <= combat.Tall {
		t.Fatal("the hill is too low to show anything")
	}
	was := r.ann.health
	r.windUp(r.foe, creature.EmberLunge, r.ann)
	pass(r.Server, creature.EmberLunge.WindUp+0.1)
	if r.ann.health == was {
		t.Errorf("a keeper in the shape up the hill was not hit")
	}
}

// A circle an enemy throws at a keeper up a hill lies where the keeper
// stands, not in the hill at the enemy's height.
func TestAThrownCircleLiesAtTheKeepersFeet(t *testing.T) {
	t.Parallel()
	r := playPart(t, `"harm":30,"toss_blocks":3`)
	at := hill(r, r.foe.pos, 12)
	r.ann.pos = at(7)
	r.ann.prev = r.ann.pos
	r.windUp(r.foe, creature.MudLob, r.ann)
	if got := r.foe.brain.area.At; got != r.ann.pos {
		t.Errorf("the circle lies at %v, the keeper stands at %v", got, r.ann.pos)
	}
}

// A keeper on a wall too high for the shape to climb is not in it, and one
// behind the wall is.
func TestAnAttackStopsAtAWallsTop(t *testing.T) {
	t.Parallel()
	r := playPart(t, `"harm":30,"toss_blocks":3`)
	a := combat.Area{Form: combat.Strip, At: r.foe.pos, Length: 8, Width: 2}
	w := r.blocksOf(proto.Grounds)
	x, y, z := int(math.Floor(a.At[0])), int(math.Round(a.At[1])), int(math.Floor(a.At[2]))
	for dz := -3; dz <= 3; dz++ {
		for up := range 5 {
			w.Set(x+3, y+up, z+dz, world.Stone)
		}
	}
	top := [3]float64{float64(x) + 3.5, float64(y) + 5, a.At[2]}
	behind := [3]float64{float64(x) + 5.5, float64(y), a.At[2]}
	if r.inside(proto.Grounds, a, top, 0.3) || !r.inside(proto.Grounds, a, behind, 0.3) {
		t.Error("the wall's top is in the shape, or the ground behind it is not")
	}
}

// A skill's point is put on the ground of a hill, though it is higher over
// the player than a point may be.
func TestASkillIsPutOnTheHill(t *testing.T) {
	t.Parallel()
	r := playPart(t, `"harm":30,"toss_blocks":3`)
	at := hill(r, r.ann.pos, 12)
	want := at(9)
	point, _ := placeAt(r.ann.pos, want, 20)
	if point[1] == want[1] {
		t.Fatal("the point was not brought to the feet: the test shows nothing")
	}
	if got := r.onGround(r.ann, point); got != want {
		t.Errorf("put at %v, want %v", got, want)
	}
}
