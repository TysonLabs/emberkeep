package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The Stone Wand in a real fight (docs/storyboards/stone-wand.md): its
// skills, its Twists, its mastery and the parts only it has.

// The places of its skills.
const (
	upYouGo = iota + 1
	littleWall
	steppingStones
	stoneTeeth
	oneBrickShort
)

func playWand(t *testing.T, picks ...uint8) *partRun {
	t.Helper()
	return playWeapon(t, progress.StoneWand, picks...)
}

// up puts a player so far from Ann and so high over the ground.
func (r *partRun) up(p *player, dx, dz, high float64) {
	at := r.by(dx, dz)
	at[1] += high
	for range 2 {
		r.Handle(p.number, proto.Moved{Pos: at, Yaw: p.yaw})
	}
}

// aloft are the stones that are in the air now.
func (r *partRun) aloft() (out []*solid) {
	for _, o := range r.parts.solids {
		if o.from <= r.now && r.now < o.until {
			out = append(out, o)
		}
	}
	return out
}

func TestStoneWandBrick(t *testing.T) {
	t.Parallel()
	r := playWand(t)
	r.foe.pos = r.by(17, 0)
	r.Handle(r.ann.number, proto.Strike{Point: r.foe.pos})
	pass(r.Server, 1.2)
	if got := hurtBy(r.foe); got != r.held(r.ann).Basic.Harm {
		t.Errorf("a brick at 17 blocks did %d", got)
	}
}

// Up You Go: who is under the pillar is tossed off it, and it stands 4 s.
func TestStoneWandUpYouGo(t *testing.T) {
	t.Parallel()
	r := playWand(t)
	r.foe.pos = r.by(8, 0.5)
	far := r.other(0, 8, 4)
	r.use(upYouGo, r.by(8, 0))
	if hurtBy(r.foe) != 35 || r.foe.parts.airHigh != 2 || hurtBy(far) != 0 {
		t.Errorf("it took %d and flies %v high; the far one took %d", hurtBy(r.foe), r.foe.parts.airHigh, hurtBy(far))
	}
	if flat(r.foe.pos, r.by(8, 0)) < 1.8 {
		t.Error("it is still inside the pillar")
	}
	if n := events[proto.Laid](r.Server, r.bob.number); len(n) != 1 || n[0].What != proto.LaidPillar || n[0].Size[1] != 2.5 {
		t.Errorf("the others were told of %+v", n)
	}
	pass(r.Server, 3.8)
	if len(r.aloft()) != 1 {
		t.Error("it is gone before 4 s")
	}
	pass(r.Server, 0.4)
	if len(r.aloft()) != 0 {
		t.Error("it is left standing")
	}
}

// Catapult: an enemy on it flies the way it is pointed, a boss does not, and
// a friend who stands on it is thrown a moment later, by their own game.
func TestStoneWandCatapult(t *testing.T) {
	t.Parallel()
	r := playWand(t, 1)
	r.foe.pos = r.by(6, 0)
	boss := r.other(0, 6.5, 0.5)
	boss.brain.rooted = true
	stays := boss.pos
	r.stand(r.bob, 5.4, 0)
	r.use(upYouGo, r.by(6, 0))
	if hurtBy(r.foe) != 35 || hurtBy(boss) != 35 {
		t.Errorf("they took %d and %d, want 35", hurtBy(r.foe), hurtBy(boss))
	}
	r.up(r.bob, 5.4, 0, 2.5)
	events[proto.Spot](r.Server, r.bob.number)
	pass(r.Server, 0.4)
	thrown := 0
	for _, e := range events[proto.Spot](r.Server, r.bob.number) {
		if e.Follow == r.bob.number && e.Yaw == 0 {
			thrown++
		}
		if e.Follow == r.ann.number {
			t.Error("Ann was not on it")
		}
	}
	if thrown != 1 {
		t.Errorf("the friend was thrown %d times", thrown)
	}
	pass(r.Server, 0.8)
	if got := r.foe.pos[0] - r.by(6, 0)[0]; math.Abs(got-7) > 0.3 || flat(boss.pos, stays) > 0.01 {
		t.Errorf("it flew %.2f blocks (want 7), and the boss is at %v, was at %v", got, boss.pos, stays)
	}
}

// Lookout: a shot from the top goes farther, whoever's it is, and one from
// the ground does not.
func TestStoneWandLookout(t *testing.T) {
	t.Parallel()
	r := playWand(t, 2)
	r.use(upYouGo, r.by(5, 0))
	pass(r.Server, 0.5)
	reach := func(high float64) float64 {
		r.up(r.bob, 5, 0, high)
		r.Events(r.ann.number)
		r.Handle(r.bob.number, proto.Strike{Point: r.by(20, 0), Draw: 700})
		pass(r.Server, 0.6)
		for _, e := range events[proto.Shot](r.Server, r.ann.number) {
			if e.Who == r.bob.number {
				return e.Range
			}
		}
		t.Fatal("Bob did not shoot")
		return 0
	}
	r.bob.char.Hand = progress.StoneWand
	r.Handle(r.bob.number, proto.Stance{Fighting: true})
	low, high := reach(0), reach(2.5)
	if low != 20 || high != 30 {
		t.Errorf("a brick flies %v from the ground and %v from the top, want 20 and 30", low, high)
	}
	pass(r.Server, 8)
	if got := reach(2.5); got != 20 {
		t.Errorf("with the tower gone it flies %v", got)
	}
}

// Little Wall: nobody's shots go through, and a creature cannot hit past it.
func TestStoneWandWalls(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name   string
		pick   uint8
		hits   int
		height float64
	}{{"a wall", 0, 0, 2}, {"a Window", 1, 1, 2.8}} {
		r := playWand(t, 0, c.pick)
		r.foe.pos = r.by(8, 0)
		r.use(littleWall, [3]float64{})
		if o := r.aloft(); len(o) != 1 || o[0].height != c.height {
			t.Fatalf("%s: %+v", c.name, o)
		}
		pass(r.Server, 0.4)
		r.Handle(r.ann.number, proto.Strike{Point: r.foe.pos})
		pass(r.Server, 0.8)
		if got := hurtBy(r.foe) > 0; got != (c.hits > 0) {
			t.Errorf("%s: a brick through it did %d", c.name, hurtBy(r.foe))
		}
		was := r.ann.health
		r.lob(r.foe, r.ann)
		pass(r.Server, 1.5)
		if r.ann.health != was {
			t.Errorf("%s let an enemy's shot through", c.name)
		}
	}
}

// Shove: the wall takes who it meets with it, and falls flat on them.
func TestStoneWandShove(t *testing.T) {
	t.Parallel()
	r := playWand(t, 0, 2)
	r.foe.pos = r.by(4, 0)
	r.use(littleWall, [3]float64{})
	pass(r.Server, 0.9)
	if len(r.aloft()) != 1 || hurtBy(r.foe) != 3 {
		t.Errorf("on its way: %d walls, and it took %d", len(r.aloft()), hurtBy(r.foe))
	}
	pass(r.Server, 0.4)
	if len(r.aloft()) != 0 || hurtBy(r.foe) != 7 {
		t.Errorf("where it stops: %d walls, and it took %d, want 7", len(r.aloft()), hurtBy(r.foe))
	}
	if got := r.foe.pos[0] - r.ann.pos[0]; got < 6.5 {
		t.Errorf("it was swept to %.2f blocks", got)
	}
	pass(r.Server, 1)
	if hurtBy(r.foe) != 7 {
		t.Error("it falls more than once")
	}
}

// Stepping Stones: six steps, each no higher than a body steps up, that no
// creature is stopped by.
func TestStoneWandSteppingStones(t *testing.T) {
	t.Parallel()
	r := playWand(t)
	r.foe.pos = r.by(4, 3)
	r.use(steppingStones, [3]float64{})
	pass(r.Server, 0.5)
	steps := r.aloft()
	if len(steps) != 6 {
		t.Fatalf("%d steps", len(steps))
	}
	floor, along := r.ann.pos[1], r.ann.pos[0]
	for i, o := range steps {
		top := o.said.Pos[1] + o.said.Size[1]
		if d := top - floor; d < 0.4 || d > 0.6 {
			t.Errorf("step %d is %.2f up from the last", i, d)
		}
		if gap := o.said.Pos[0] - o.said.Size[2]/2 - along; gap > 0.01 {
			t.Errorf("a gap of %.2f before step %d", gap, i)
		}
		floor, along = top, o.said.Pos[0]+o.said.Size[2]/2
	}
	if math.Abs(floor-r.ann.pos[1]-3) > 1e-6 {
		t.Errorf("the last is %.2f up", floor-r.ann.pos[1])
	}
	to := r.by(4, -3)
	if got := r.barred(r.foe, to); got != to {
		t.Error("a creature cannot walk under them")
	}
	pass(r.Server, 6.3)
	if len(r.aloft()) != 0 {
		t.Error("they stay for ever")
	}
}

// Mind Your Head: a stone that somebody has stood on drops when they step
// off, once, and the ones nobody touched fall when their time is up.
func TestStoneWandMindYourHead(t *testing.T) {
	t.Parallel()
	r := playWand(t, 0, 0, 2)
	r.foe.pos = r.by(2, 0) // under the second
	r.use(steppingStones, [3]float64{})
	pass(r.Server, 0.5)
	r.up(r.ann, 2, 0, 1)
	pass(r.Server, 0.3)
	if hurtBy(r.foe) != 0 || len(r.aloft()) != 6 {
		t.Fatal("it fell under her feet")
	}
	r.up(r.ann, 4, 0, 1.5)
	pass(r.Server, 0.6)
	if hurtBy(r.foe) != 10 {
		t.Errorf("the stone did %d, want 10", hurtBy(r.foe))
	}
	pass(r.Server, 0.5)
	if len(r.aloft()) != 5 {
		t.Errorf("%d are left, want 5", len(r.aloft()))
	}
	pass(r.Server, 6)
	if len(r.aloft()) != 0 || hurtBy(r.foe) != 30 { // and the ones on both sides, a step away
		t.Errorf("at the end %d are left, and it took %d", len(r.aloft()), hurtBy(r.foe))
	}
}

// Follow Me: there is always a stone under the feet and before them, at one
// height, over a gap as well as over the ground; and it ends.
func TestStoneWandFollowMe(t *testing.T) {
	t.Parallel()
	r := playWand(t, 0, 0, 1)
	r.foe.pos = r.by(5, 0)
	from := r.ann.pos
	r.use(steppingStones, [3]float64{})
	level := from[1] + wandStoneRise
	for i := 1; i <= 40; i++ {
		at := [3]float64{from[0] + 0.3*float64(i), level, from[2]}
		if i > 30 {
			at[2] += 0.3 * float64(i-30) // round a corner
			at[0] = from[0] + 9
		}
		under := false
		for _, o := range r.aloft() {
			under = under || math.Abs(o.said.Pos[1]+wandStoneThick-level) < 1e-6 && flat(o.said.Pos, at) < wandStoneWide*0.72
		}
		if !under {
			t.Fatalf("nothing under her feet after %.1f blocks", 0.3*float64(i))
		}
		r.Handle(r.ann.number, proto.Moved{Pos: at})
		pass(r.Server, 1.0/30)
	}
	if hurtBy(r.foe) == 0 {
		t.Error("the stones that came up under it did nothing")
	}
	if n := len(r.aloft()); n > wandStoneMost {
		t.Errorf("%d stones at once", n)
	}
	pass(r.Server, 8)
	if len(r.aloft()) != 0 {
		t.Error("the path stays for ever")
	}
}

// Stone Teeth bump who is in their way, once, the near ones first.
func TestStoneWandStoneTeeth(t *testing.T) {
	t.Parallel()
	r := playWand(t)
	near, far := r.foe, r.other(0, 7, 0)
	r.use(stoneTeeth, [3]float64{})
	pass(r.Server, 0.1)
	if hurtBy(near) != 40 || near.parts.airHigh != 1 || hurtBy(far) != 0 {
		t.Errorf("at first they took %d (tossed %v) and %d", hurtBy(near), near.parts.airHigh, hurtBy(far))
	}
	pass(r.Server, 0.6)
	if hurtBy(near) != 40 || hurtBy(far) != 40 {
		t.Errorf("they took %d and %d", hurtBy(near), hurtBy(far))
	}
}

// Big Bite holds who is in it for 2 s, but never a boss.
func TestStoneWandBigBite(t *testing.T) {
	t.Parallel()
	r := playWand(t, 0, 0, 0, 1)
	boss := r.other(0, 4, 0)
	boss.brain.rooted = true
	r.windUp(r.foe, creature.MudLob, r.bob)
	r.use(stoneTeeth, [3]float64{})
	pass(r.Server, 0.4)
	if r.stopped(r.foe) != 0 || r.foe.brain.attack != nil || r.stopped(boss) != combat.PinBoss {
		t.Errorf("it walks at %v, and the boss at %v", r.stopped(r.foe), r.stopped(boss))
	}
	pass(r.Server, 2.1)
	if r.stopped(r.foe) != 1 {
		t.Error("it is held for more than 2 s")
	}
}

// Round the Table sends everybody out of the ring, for one harm each, and
// keeps them out for 3 s.
func TestStoneWandRoundTheTable(t *testing.T) {
	t.Parallel()
	r := playWand(t, 0, 0, 0, 2)
	want := r.held(r.ann).Pick(stoneTeeth).Harm
	r.foe.pos = r.by(1.2, 0)
	on := r.other(0, 0, 2.7)
	r.use(stoneTeeth, [3]float64{})
	pass(r.Server, 0.2)
	for _, f := range []*thing{r.foe, on} {
		if hurtBy(f) != want || flat(f.pos, r.ann.pos) < 3.2 {
			t.Errorf("it took %d (want %d) and stands %.2f off", hurtBy(f), want, flat(f.pos, r.ann.pos))
		}
	}
	if got := r.barred(r.foe, r.ann.pos); flat(got, r.ann.pos) < 2.5 {
		t.Error("it walks back in")
	}
	pass(r.Server, 3)
	if got := r.barred(r.foe, r.ann.pos); flat(got, r.ann.pos) > 0.01 {
		t.Error("the fence stays")
	}
}

// One Brick Short: nothing falls until the brick is pulled, then it falls
// the way she faces now. Not pulled, it falls by itself.
func TestStoneWandOneBrickShort(t *testing.T) {
	t.Parallel()
	r := playWand(t)
	ahead, side := r.foe, r.other(0, 2, 5)
	ahead.pos = r.by(7, 0)
	r.use(oneBrickShort, [3]float64{})
	pass(r.Server, 1)
	if hurtBy(ahead)+hurtBy(side) != 0 {
		t.Fatal("it fell by itself at once")
	}
	r.Handle(r.ann.number, proto.Strike{Skill: oneBrickShort, Press: 1, Yaw: math.Pi / 2})
	pass(r.Server, 0.6)
	if hurtBy(side) != 0 {
		t.Error("it harms before it is down")
	}
	pass(r.Server, 0.6)
	if hurtBy(side) != 88 || hurtBy(ahead) != 0 {
		t.Errorf("who it was pointed at took %d (want 88), and the other %d", hurtBy(side), hurtBy(ahead))
	}
	pass(r.Server, 5)
	if hurtBy(side) != 88 {
		t.Error("it falls twice")
	}

	r = playWand(t)
	r.foe.pos = r.by(7, 0)
	r.use(oneBrickShort, [3]float64{})
	pass(r.Server, 4.4)
	if hurtBy(r.foe) != 0 {
		t.Error("it did not wait 4 s")
	}
	pass(r.Server, 1)
	if hurtBy(r.foe) != 88 {
		t.Errorf("by itself it did %d", hurtBy(r.foe))
	}
}

// Domino Day: three towers, one after the other, and the far one reaches 17
// blocks.
func TestStoneWandDominoDay(t *testing.T) {
	t.Parallel()
	r := playWand(t, 0, 0, 0, 0, 1)
	r.stand(r.ann, -6, 0) // the ring is no longer than the row
	first, last := r.foe, r.other(0, 15.5, 1)
	first.pos = r.by(5, 0)
	r.use(oneBrickShort, [3]float64{})
	pass(r.Server, 0.7)
	r.press(oneBrickShort)
	pass(r.Server, 0.6)
	if hurtBy(first) != 88 || hurtBy(last) != 0 {
		t.Errorf("after one knock they took %d and %d", hurtBy(first), hurtBy(last))
	}
	pass(r.Server, 0.5)
	if hurtBy(first) != 88 || hurtBy(last) != 88 {
		t.Errorf("they took %d and %d, want 88 each", hurtBy(first), hurtBy(last))
	}
}

// What a keeper built goes with them: no stone, wall or tower stays, and
// nothing falls after they left.
func TestStoneWandLeavesNothing(t *testing.T) {
	t.Parallel()
	for n := upYouGo; n <= oneBrickShort; n++ {
		r := playWand(t, 0, 0, 2)
		r.use(n, r.by(4, 0))
		pass(r.Server, 0.3)
		was := hurtBy(r.foe)
		r.Leave(r.ann.number)
		pass(r.Server, 6)
		if len(r.parts.solids) != 0 || hurtBy(r.foe) != was && n != stoneTeeth {
			t.Errorf("skill %d: %d solids stay, and it took %d more", n, len(r.parts.solids), hurtBy(r.foe)-was)
		}
	}
}

// Follow Me up a hill: the stones go up with the keeper, and none is inside
// the ground.
func TestStoneWandFollowMeUphill(t *testing.T) {
	t.Parallel()
	r := playWand(t, 0, 0, 1)
	from := r.ann.pos
	floor := int(math.Floor(from[1]))
	x0 := int(math.Floor(from[0]))
	for x := x0 + 3; x < x0+12; x++ { // two steps up
		for z := int(math.Floor(from[2])) - 3; z <= int(math.Floor(from[2]))+3; z++ {
			r.grounds.Set(x, floor, z, world.Stone)
			if x >= x0+6 {
				r.grounds.Set(x, floor+1, z, world.Stone)
			}
		}
	}
	r.use(steppingStones, [3]float64{})
	for i := 1; i <= 35; i++ {
		at := [3]float64{from[0] + 0.25*float64(i), from[1], from[2]}
		for r.grounds.At(int(math.Floor(at[0])), int(math.Floor(at[1])), int(math.Floor(at[2]))).Solid() {
			at[1]++
		}
		r.Handle(r.ann.number, proto.Moved{Pos: at})
		pass(r.Server, 0.05)
	}
	if up := r.ann.pos[1] - from[1]; up < 2 {
		t.Fatalf("she is only %.1f up", up)
	}
	under := false
	for _, o := range r.aloft() {
		top := o.said.Pos[1] + wandStoneThick
		under = under || flat(o.said.Pos, r.ann.pos) < wandStoneWide*0.72 && math.Abs(top-r.ann.pos[1]-wandStoneRise) < 1e-6
		if r.grounds.At(int(math.Floor(o.said.Pos[0])), int(math.Floor(top)), int(math.Floor(o.said.Pos[2]))).Solid() {
			t.Errorf("a stone is buried at %v", o.said.Pos)
		}
	}
	if !under {
		t.Error("no stone is at her feet on the hill")
	}
}

// Mind Your Head: a stone falls to the ground under it, not to the height of
// the cast.
func TestStoneWandStonesFallToTheGround(t *testing.T) {
	t.Parallel()
	r := playWand(t, 0, 0, 2)
	from := r.ann.pos
	x, y, z := int(math.Floor(from[0]))+7, int(math.Floor(from[1])), int(math.Floor(from[2]))
	for dx := -1; dx <= 1; dx++ {
		for dz := -2; dz <= 2; dz++ {
			r.grounds.Set(x+dx, y, z+dz, world.Stone)
		}
	}
	r.use(steppingStones, [3]float64{})
	events[proto.Spot](r.Server, r.bob.number)
	pass(r.Server, 6.6)
	raised := 0
	for _, e := range events[proto.Spot](r.Server, r.bob.number) {
		if e.Skill == steppingStones && int(math.Floor(e.At[0])) == x && math.Abs(e.At[1]-float64(y+1)) < 1e-9 {
			raised++
		}
	}
	if raised == 0 {
		t.Error("none falls onto the raised ground")
	}
}

// Stones outlive the world they stand in: a scene that closes, and a dungeon
// done again.
func TestStoneWandStonesOutliveTheirWorld(t *testing.T) {
	t.Parallel()
	for pick := uint8(1); pick <= 2; pick++ {
		r := playWand(t, 0, 0, pick)
		st := quest.Plain("plain")
		c := &questScene{in: sceneBase + 1, id: st.ID, stage: st, w: r.stageWorld(st)}
		r.questScenesOn = append(r.questScenesOn, c)
		k := r.held(r.ann).Pick(steppingStones)
		cast := func() {
			b := blow{family: progress.StoneWand, n: steppingStones, skill: k, from: r.ann.pos, lands: r.now}
			r.wandSteps(r.ann, b)
			if len(keeps[wandKept](r.Server).stairs) == 0 {
				t.Fatal("no stones")
			}
		}
		was, at := r.ann.in, r.ann.pos
		r.ann.in, r.ann.pos = c.in, st.Start.At
		cast()
		pass(r.Server, 0.2)
		r.questScenesOn = nil // closed, with her still in it for a moment
		pass(r.Server, 0.2)
		if n := len(keeps[wandKept](r.Server).stairs); n != 0 {
			t.Errorf("Twist %d: %d stairs are left of a world that is gone", pick, n)
		}
		r.ann.in, r.ann.pos = was, at
		pass(r.Server, 8)
	}

	for pick := uint8(1); pick <= 2; pick++ {
		s := newServer(t, 1)
		who := join(t, s, "Ann").who
		p := s.at(who)
		p.char.Hand = progress.StoneWand
		p.char.Weapons[progress.StoneWand].Level = progress.MaxLevel
		p.char.Weapons[progress.StoneWand].Unlocked = true
		p.char.Weapons[progress.StoneWand].Twists.Picks[2] = pick
		old := goDungeon(t, s, who, "root_cellar")
		clearRun(t, s, old, who)
		s.wandSteps(p, blow{family: progress.StoneWand, n: steppingStones, skill: s.held(p).Pick(steppingStones), from: p.pos, lands: s.now})
		pass(s, 0.2)
		s.Handle(who, proto.DungeonAct{Act: proto.DungeonAgain})
		if again := s.runOf(p); again == nil || again == old {
			t.Fatal("no new run")
		}
		pass(s, 8)
	}
}
