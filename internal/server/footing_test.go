package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/footing"
	"github.com/TysonLabs/emberkeep/internal/progress"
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

// A skill aimed down a stair under a bridge lands where the game showed it,
// on the lower floor, and not on the bridge.
func TestASkillLandsUnderTheBridge(t *testing.T) {
	t.Parallel()
	r := playPart(t, `"harm":5,`+castSpot+`}`)
	w := r.blocksOf(proto.Grounds)
	x0, y0, z0 := int(math.Floor(r.ann.pos[0])), int(math.Round(r.ann.pos[1])), int(math.Floor(r.ann.pos[2]))
	for dx := 1; dx <= 12; dx++ {
		for dz := -4; dz <= 4; dz++ {
			down := min(dx, 4)
			w.Set(x0+dx, y0-down-1, z0+dz, world.Stone)
			for y := y0 - down; y < y0; y++ {
				w.Set(x0+dx, y, z0+dz, world.Air)
			}
			if dx >= 6 {
				w.Set(x0+dx, y0-1, z0+dz, world.Stone)
			}
		}
	}
	r.foe.pos = r.by(8, 0)
	r.foe.pos[1] -= 4
	shown, ok := footing.Put(w, r.ann.pos, r.foe.pos[0], r.foe.pos[2]) // the game's spotAt
	if !ok || shown != r.foe.pos {
		t.Fatalf("shown at %v %v, the foe stands at %v", shown, ok, r.foe.pos)
	}
	r.use(1, shown)
	pass(r.Server, 1)
	if len(r.spots) != 1 || r.spots[0].at != shown || hurtBy(r.foe) == 0 {
		t.Errorf("%d spots, harm %d, want one at %v that harms", len(r.spots), hurtBy(r.foe), shown)
	}
}

// A keeper who falls puts a skill on the floor under them.
func TestASkillPutDownInAFallHurtsOnTheFloor(t *testing.T) {
	t.Parallel()
	r := playPart(t, `"harm":5,`+castSpot+`}`)
	r.foe.pos = r.by(4, 0)
	floor := r.by(4, 0)
	r.ann.pos[1] += 6
	shown, _ := footing.Put(r.blocksOf(proto.Grounds), r.ann.pos, r.foe.pos[0], r.foe.pos[2])
	r.use(1, shown)
	pass(r.Server, 1)
	if len(r.spots) != 1 || shown != floor || r.spots[0].at != floor || hurtBy(r.foe) == 0 {
		t.Errorf("shown at %v; %d spots, harm %d; the foe is at %v", shown, len(r.spots), hurtBy(r.foe), floor)
	}
}

// A fireball from a rise that touches a dummy's head hurts it, and shows its
// burst on the floor the dummy stands on. So does one that comes down steeply.
func TestAFireballHurtsWhatItTouches(t *testing.T) {
	t.Parallel()
	ball, n := skillOf(t, progress.FireStaff, "fireball")
	for name, way := range map[string][3]float64{"level": {}, "down": {0.6, -0.8, 0}, "up": {0.6, 0.8, 0}} {
		s, ann, bob, foe, _ := armedAt(t, progress.FireStaff, ball.Level)
		p := s.at(ann.who)
		floor := p.pos[1]
		foe.pos = [3]float64{p.pos[0] + 8, floor, p.pos[2]}
		s.Events(bob.who)
		if way == ([3]float64{}) {
			p.pos[1] += 2
			s.Handle(ann.who, proto.Strike{Skill: n, Yaw: 0})
			pass(s, ball.Act.HitTime()+20/ball.Shot.Speed+0.2)
		} else {
			// Onto its head, and from the floor up into its middle.
			f := &shot{in: p.in, by: p, skill: ball, family: progress.FireStaff, n: n, dir: way, at: s.now, last: s.now}
			f.pos = [3]float64{foe.pos[0] - 3, floor + 6, foe.pos[2]}
			if way[1] > 0 {
				f.pos = [3]float64{foe.pos[0] - 1.5, floor + 0.2, foe.pos[2]}
			}
			f.from = f.pos
			s.shots = append(s.shots, f)
			pass(s, 0.6)
		}
		if taken(foe) == 0 {
			t.Errorf("%s: it touched the dummy and did nothing", name)
		}
		spots := events[proto.Spot](s, bob.who)
		if len(spots) != 1 || math.Abs(spots[0].At[1]-floor) > 0.01 {
			t.Errorf("%s: shown at %+v, the floor is at %v", name, spots, floor)
		}
	}
}
