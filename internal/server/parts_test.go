package server

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The shared skill parts of #480 (docs/skills.md, "Shared parts"), each
// played from a weapon's file as a Twist or a new weapon will write it.

// partRun is a Sparring fight whose Sword & Shield has the skills given,
// as the fields of the file over a name, a note, a clip and a wait. Ann
// holds it at level 10 of a weapon that adds nothing, 2 blocks before foe
// and facing it (+X), and Bob is 4 blocks behind her. No creature walks
// or attacks by itself, and the others stand far off to one side.
type partRun struct {
	*Server
	t        *testing.T
	ann, bob *player
	foe      *thing
	skills   []combat.Skill
}

func playPart(t *testing.T, fields ...string) *partRun {
	t.Helper()
	b, err := data.Weapons.ReadFile(combat.WeaponFile(progress.SwordShield))
	if err != nil {
		t.Fatal(err)
	}
	var file map[string]any
	if err := json.Unmarshal(b, &file); err != nil {
		t.Fatal(err)
	}
	var skills []any
	for i, f := range fields {
		k := map[string]any{"id": "part_" + string(rune('a'+i)), "level": []int{1, 2, 4, 6}[i], "name": "Part", "note": "A part.", "clip": "slam", "harm": 0, "wait_s": 5}
		if err := json.Unmarshal([]byte("{"+f+"}"), &k); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		skills = append(skills, k)
	}
	sword := file["weapon"].(map[string]any)
	sword["skills"] = skills
	delete(sword, "twists")
	delete(sword, "masteries")
	if b, err = json.Marshal(file); err != nil {
		t.Fatal(err)
	}
	played, err := combat.ReadWeapon(combat.WeaponFile(progress.SwordShield), b)
	if err != nil {
		t.Fatal(err)
	}
	s, ann, bob, foe := pairInRun(t, progress.SwordShield)
	s.weapons = map[progress.Type]*combat.Weapon{progress.SwordShield: played}
	tune := *s.tuning()
	tune.Power.WeaponHarm = 0
	s.progress = &tune
	return readyRun(&partRun{Server: s, t: t, ann: ann, bob: bob, foe: foe, skills: played.Skills})
}

// playWeapon is the same fight with a weapon as it is in the game, at its top
// level and with no Twist picked: for the test of a weapon's own file (#469,
// docs/weapons.md). twists are the picks of its four places and its mastery.
func playWeapon(t *testing.T, f progress.Type, twists ...uint8) *partRun {
	t.Helper()
	s, ann, bob, foe := pairInRun(t, f)
	tune := *s.tuning()
	tune.Power.WeaponHarm = 0
	s.progress = &tune
	w := &ann.char.Weapons[f]
	w.Unlocked, w.Level = true, progress.MaxLevel
	for i, pick := range twists {
		if i < len(w.Twists.Picks) {
			w.Twists.Picks[i] = pick
		} else {
			w.Twists.Mastery = pick
		}
	}
	return readyRun(&partRun{Server: s, t: t, ann: ann, bob: bob, foe: foe, skills: s.held(ann).Skills})
}

// readyRun stands everyone where the tests want them.
func readyRun(r *partRun) *partRun {
	s, ann, bob, foe := r.Server, r.ann, r.bob, r.foe
	for i, o := range s.spar.foes {
		o.health, o.most = 1000, 1000
		o.brain.speed = 1e-9
		if o != foe {
			o.pos = [3]float64{proto.SparX - 6 + 2*float64(i), foe.pos[1], proto.SparZ + 10}
		}
	}
	r.stand(ann, 0, 0)
	r.stand(bob, -4, 0)
	r.Events(bob.number)
	return r
}

// use strikes with a skill, by its place from 1, the way +X, at a point,
// and lets time go by to just after its hit.
func (r *partRun) use(n int, point [3]float64) {
	r.t.Helper()
	if f := r.ann.char.Hand; !r.onBar(r.ann, n) {
		r.ann.char.Loadout[f] = [progress.BarSlots]uint8{uint8(r.skills[n-1].Level)} // the fifth
	}
	r.Handle(r.ann.number, proto.Strike{Skill: n, Point: point})
	if len(r.ann.blows) == 0 {
		r.t.Fatal("the strike was refused")
	}
	pass(r.Server, r.skills[n-1].Act.HitTime()+0.001)
}

// other gives one of the creatures but foe, put so far from Ann.
func (r *partRun) other(i int, dx, dz float64) *thing {
	for _, o := range r.spar.foes {
		if o == r.foe {
			continue
		}
		if i--; i < 0 {
			o.pos = r.by(dx, dz)
			return o
		}
	}
	r.t.Fatal("no such creature")
	return nil
}

// by gives the place so far from Ann.
func (r *partRun) by(dx, dz float64) [3]float64 {
	return [3]float64{r.ann.pos[0] + dx, r.ann.pos[1], r.ann.pos[2] + dz}
}

// stand puts a player so far from where Ann stands, as if they had stood
// there for two reports.
func (r *partRun) stand(p *player, dx, dz float64) {
	at := r.by(dx, dz)
	r.Handle(p.number, proto.Moved{Pos: at, Yaw: p.yaw})
	r.Handle(p.number, proto.Moved{Pos: at, Yaw: p.yaw})
}

// lob makes a creature throw a mud seed at a player.
func (r *partRun) lob(t *thing, p *player) {
	r.windUp(t, creature.MudLob, p)
}

func hurtBy(t *thing) int { return 1000 - t.health }

const (
	castSpot = `"clip":"cast","spot":{"range_blocks":14,"radius_blocks":3,"heal":0,"seconds":4,"every_seconds":0.5`
	selfSpot = `"clip":"cast","self":true,"spot":{"at_self":true,"radius_blocks":3,"heal":0,"seconds":4,"every_seconds":0.5`
	oneShot  = `"clip":"cast","harm":10,"shot":{"speed_blocks_s":30,"range_blocks":10,"width_blocks":1,"assist_deg":0`
)

// A spot that follows its user harms where they are now, not where it was
// put down (Kitchen Storm), and ends with a ring that hits once.
func TestASpotFollowsItsUserAndEndsInARing(t *testing.T) {
	t.Parallel()
	r := playPart(t, `"harm":5,`+selfSpot+`,"follow":{"who":"user"},"end":{"harm":12,"wave":{"from_blocks":4,"to_blocks":7,"blocks_s":10,"thick_blocks":1}}}`)
	r.stand(r.ann, -6, 0) // foe is 8 blocks off
	r.use(1, [3]float64{})
	pass(r.Server, 1)
	if got := hurtBy(r.foe); got != 0 {
		t.Fatalf("it took %d from a spot 8 blocks off", got)
	}
	r.stand(r.ann, 6, 0)
	pass(r.Server, 1)
	if got := hurtBy(r.foe); got != 10 {
		t.Fatalf("2 ticks of the spot that came along took %d, want 10", got)
	}
	r.stand(r.ann, -4, 0) // 6 off: in the ring's way only
	pass(r.Server, 3)
	if got := hurtBy(r.foe); got != 22 {
		t.Errorf("with the ring at its end it took %d, want 22", got)
	}
	if len(r.spots) != 0 || len(r.parts.waves) != 0 {
		t.Errorf("left over: %d spots, %d waves", len(r.spots), len(r.parts.waves))
	}
}

// A spot drifts after the nearest enemy, or crawls the way it faced, at
// its own speed.
func TestASpotDriftsAndCrawls(t *testing.T) {
	t.Parallel()
	for who, want := range map[string][2]float64{"enemy": {2, -2}, "way": {3, 0}} {
		r := playPart(t, `"harm":1,`+castSpot+`,"follow":{"who":"`+who+`","blocks_s":2}}`)
		at := r.by(1, 0)
		if who == "enemy" {
			r.foe.pos = r.by(1+4, -4)
		}
		r.use(1, at)
		pass(r.Server, math.Sqrt2-0.001)
		if who == "way" {
			pass(r.Server, 1.5-math.Sqrt2)
		}
		g := r.spots[0]
		if dx, dz := g.at[0]-at[0], g.at[2]-at[2]; math.Abs(dx-want[0]) > 0.1 || math.Abs(dz-want[1]) > 0.1 {
			t.Errorf("%s: it moved %.2f, %.2f, want %v", who, dx, dz, want)
		}
	}
}

// Popcorn, Downpour and Late Bloom: a spot's end harms the enemies in it
// or heals the friends in it, once.
func TestASpotsEnd(t *testing.T) {
	t.Parallel()
	r := playPart(t, `"clip":"cast","spot":{"range_blocks":14,"radius_blocks":3,"heal":0,"seconds":1,"every_seconds":1,"end":{"harm":24,"knock_blocks":2}}`)
	was := r.foe.pos
	r.ann.health = 10
	r.use(1, r.by(0, 0))
	pass(r.Server, 0.9)
	if got := hurtBy(r.foe); got != 0 {
		t.Fatalf("before the end it took %d", got)
	}
	pass(r.Server, 0.2)
	if got, moved := hurtBy(r.foe), r.foe.pos[0]-was[0]; got != 24 || math.Abs(moved-2) > 0.05 {
		t.Errorf("the end took %d (want 24) and pushed %.2f (want 2)", got, moved)
	}
	pass(r.Server, 2)
	if got := hurtBy(r.foe); got != 24 || r.ann.health != 10 {
		t.Errorf("later it has taken %d, and Ann's health is %d", got, r.ann.health)
	}

	b := playPart(t, `"clip":"cast","spot":{"range_blocks":14,"radius_blocks":3,"heal":2,"seconds":1,"every_seconds":0.5,"end":{"heal":20}}`)
	b.ann.health, b.bob.health = 10, 10
	b.use(1, b.by(0, 0)) // Bob is 4 off
	pass(b.Server, 1.2)
	// The weapon's level makes heals more (#367): both by the same share.
	tick, end := b.levelled(b.ann, &b.skills[0], progress.SwordShield).Spot.Heal, b.levelled(b.ann, &b.skills[0], progress.SwordShield).Spot.End.Heal
	flowers := 0
	for _, e := range events[proto.Spot](b.Server, b.bob.number) {
		if e.Patch && e.Heal && e.Radius == 3 {
			flowers++
		}
	}
	if flowers != 1 {
		t.Errorf("Bob was told of %d ends of a healing spot, want 1", flowers)
	}
	if b.ann.health != 10+2*tick+end || b.bob.health != 10 || hurtBy(b.foe) != 0 {
		t.Errorf("Ann has %d (want %d), Bob %d, and the enemy took %d", b.ann.health, 10+2*tick+end, b.bob.health, hurtBy(b.foe))
	}
}

// A strip that travels hits each enemy once, the near one first, and
// pushes it out to the side (Giant Marble, Grand Parade).
func TestAWaveTravelsAndHitsOnce(t *testing.T) {
	t.Parallel()
	r := playPart(t, `"harm":30,"knock_blocks":3,"wave":{"length_blocks":10,"width_blocks":4,"blocks_s":10,"thick_blocks":2,"aside":true}`)
	r.stand(r.ann, -4, 0)
	r.foe.pos = r.by(3, 1)
	far, beside := r.other(0, 8, -1), r.other(1, 5, 4)
	r.use(1, [3]float64{})
	pass(r.Server, 0.4)
	if a, b := hurtBy(r.foe), hurtBy(far); a != 30 || b != 0 {
		t.Fatalf("0.4 s on the near one took %d (want 30), the far one %d (want 0)", a, b)
	}
	pass(r.Server, 2)
	if a, b, c := hurtBy(r.foe), hurtBy(far), hurtBy(beside); a != 30 || b != 30 || c != 0 {
		t.Errorf("they took %d, %d and %d, want 30, 30 and 0", a, b, c)
	}
	if got := r.by(0, 0); r.foe.pos[2]-got[2] < 3.5 || far.pos[2]-got[2] > -3.5 {
		t.Errorf("not pushed to their own sides: %.2f and %.2f", r.foe.pos[2]-got[2], far.pos[2]-got[2])
	}
	var strips int
	for _, e := range events[proto.Spot](r.Server, r.bob.number) {
		if e.Patch && e.Length == 10 && e.Width == 4 {
			strips++
		}
	}
	if strips != 1 {
		t.Errorf("Bob was told of %d strips", strips)
	}
}

// A shot that hops goes from enemy to enemy, each once, and no farther
// than it reaches.
func TestAShotHops(t *testing.T) {
	t.Parallel()
	r := playPart(t, oneShot+`,"hops":{"count":3,"reach_blocks":5}}`)
	second, third := r.other(0, 5, 3), r.other(1, 5, -9)
	r.use(1, [3]float64{})
	pass(r.Server, 1.5)
	if a, b, c := hurtBy(r.foe), hurtBy(second), hurtBy(third); a != 10 || b != 10 || c != 0 {
		t.Errorf("they took %d, %d and %d, want 10, 10 and 0", a, b, c)
	}
	told := r.Events(r.bob.number)
	shots, turns, ends := of[proto.Shot](told), of[proto.ShotTurned](told), of[proto.ShotEnded](told)
	if len(shots) != 1 || len(turns) != 1 || len(ends) != 1 || len(r.shots) != 0 {
		t.Fatalf("Bob was told %v, %v and %v; %d still fly", shots, turns, ends, len(r.shots))
	}
	if e := turns[0]; e.ID != shots[0].ID || e.ID != ends[0].ID || e.How != proto.ShotHops || e.Thing != r.foe.id || !(e.Speed > 0) || !(e.Range > 0) {
		t.Errorf("the hop was told as %+v", e)
	}
	// With one hop, the third in reach is left alone.
	r = playPart(t, oneShot+`,"hops":{"count":1,"reach_blocks":5}}`)
	second, third = r.other(0, 5, 3), r.other(1, 7, 6)
	r.use(1, [3]float64{})
	pass(r.Server, 1.5)
	if b, c := hurtBy(second), hurtBy(third); b != 10 || c != 0 {
		t.Errorf("one hop took %d and %d, want 10 and 0", b, c)
	}
}

// A shot that returns hits again on the way home, where its user is now.
func TestAShotComesHome(t *testing.T) {
	t.Parallel()
	r := playPart(t, oneShot+`,"pierce":true,"returns":true}`)
	side := r.other(0, 5, 3) // on the way home only, once Ann has moved
	r.use(1, [3]float64{})
	pass(r.Server, 0.25)
	if got := hurtBy(r.foe); got != 10 {
		t.Fatalf("on the way out it took %d, want 10", got)
	}
	r.stand(r.ann, 0, 6)
	pass(r.Server, 1.5)
	if a, b := hurtBy(r.foe), hurtBy(side); a != 10 || b != 10 {
		t.Errorf("they took %d and %d, want 10 and 10", a, b)
	}
	if len(r.shots) != 0 {
		t.Error("it still flies")
	}
	r = playPart(t, oneShot+`,"pierce":true,"returns":true}`)
	r.use(1, [3]float64{})
	pass(r.Server, 1.5)
	if got := hurtBy(r.foe); got != 20 {
		t.Errorf("there and back it took %d, want 20", got)
	}
}

// What stuck flies home to its user when called, through the enemies on
// its way, and takes harm from one at most so many times (Come Back!).
func TestWhatStuckIsCalledHome(t *testing.T) {
	t.Parallel()
	r := playPart(t, oneShot+`,"sticks":{"seconds":20,"most":3}}`, `"harm":9,"self":true,"recall":{"speed_blocks_s":30,"width_blocks":1.5,"most_hits":2}`)
	back := r.other(0, 2, 8)
	for range 4 {
		r.use(1, [3]float64{})
		pass(r.Server, 0.3)
	}
	if got := len(r.parts.marks); got != 3 || hurtBy(r.foe) != 40 {
		t.Fatalf("%d marks (want 3), and %d harm (want 40)", got, hurtBy(r.foe))
	}
	// They stay in the creature as it moves.
	r.foe.pos = r.by(4, 0)
	pass(r.Server, 0.1)
	if got := r.parts.marks[0].at; math.Abs(got[0]-r.foe.pos[0]) > 1e-9 {
		t.Errorf("the mark is at %v, its creature at %v", got, r.foe.pos)
	}
	r.stand(r.ann, 0, 10) // past the other one
	back.pos = [3]float64{(r.ann.pos[0] + r.foe.pos[0]) / 2, r.foe.pos[1], (r.ann.pos[2] + r.foe.pos[2]) / 2}
	r.use(2, [3]float64{})
	pass(r.Server, 1)
	if a, b := hurtBy(r.foe), hurtBy(back); a != 40+18 || b != 18 {
		t.Errorf("called home they took %d and %d, want 58 and 18", a, b)
	}
	if len(r.parts.marks) != 0 || len(r.shots) != 0 {
		t.Error("marks or shots are left")
	}
}

// Come Here pulls enemies to 2 blocks from the user, and Hurrah speeds the
// friends in the same circle up; the end boss and a rooted one stand.
func TestAPullAndAHurrah(t *testing.T) {
	t.Parallel()
	r := playPart(t, `"harm":5,"self":true,"around":{"radius_blocks":6},"pull_to_blocks":2,"haste":{"share":1.3,"seconds":4}`)
	r.foe.pos = r.by(5, 0)
	stands, near := r.other(0, 0, 5), r.other(1, 0, -1.5)
	stands.brain.rooted = true
	r.use(1, [3]float64{})
	if got := flat(r.foe.pos, r.ann.pos); math.Abs(got-2) > 0.05 {
		t.Errorf("it is %.2f blocks off, want 2", got)
	}
	if a, b := flat(stands.pos, r.ann.pos), flat(near.pos, r.ann.pos); math.Abs(a-5) > 1e-6 || math.Abs(b-1.5) > 1e-6 {
		t.Errorf("a rooted one is %.2f off (want 5), and one already nearer %.2f (want 1.5)", a, b)
	}
	if a, b := r.ann.hasteOf(r.now), r.bob.hasteOf(r.now); a != 1.3 || b != 1.3 {
		t.Errorf("Ann runs %v, Bob %v, want 1.3 both", a, b)
	}
	pass(r.Server, 4.1)
	if got := r.bob.hasteOf(r.now); got != 1 {
		t.Errorf("after its time Bob runs %v", got)
	}
}

// A toss throws a creature up and down again, told as it goes, and it
// loses the attack it was winding up.
func TestATossGoesUpAndStopsAnAttack(t *testing.T) {
	t.Parallel()
	r := playPart(t, `"harm":30,"toss_blocks":3`)
	hop := r.skills[0].Act.HitTime()
	was := r.ann.health
	r.Handle(r.ann.number, proto.Strike{Skill: 1})
	pass(r.Server, hop-0.1)
	r.windUp(r.foe, creature.SeedlingHop, r.ann)
	r.Events(r.bob.number)
	pass(r.Server, 2)
	top, last := 0.0, 0.0
	var cancelled int
	for _, e := range r.Events(r.bob.number) {
		switch e := e.(type) {
		case proto.ThingMoved:
			if e.ID == r.foe.id {
				last = e.Pos[1] - r.foe.pos[1]
				top = max(top, last)
			}
		case proto.Cancelled:
			cancelled++
		}
	}
	if math.Abs(top-3) > 0.1 || last != 0 || cancelled != 1 {
		t.Errorf("it went %.2f up (want 3), ended %.2f up, and %d attacks were cancelled", top, last, cancelled)
	}
	if r.ann.health != was || r.foe.brain.attack != nil {
		t.Error("the attack it lost hit")
	}
}

// Rocket's circle hits on the ground though its user is up in the air.
func TestAMoveUpHitsTheGround(t *testing.T) {
	t.Parallel()
	r := playPart(t, `"harm":8,"self":true,"around":{"radius_blocks":3.5},"move":{"blocks":0,"seconds":0.4,"up_blocks":4}`)
	r.Handle(r.ann.number, proto.Strike{Skill: 1})
	at := r.ann.pos
	at[1] += 4
	r.Handle(r.ann.number, proto.Moved{Pos: at})
	pass(r.Server, r.skills[0].Act.HitTime()+0.001)
	if got := hurtBy(r.foe); got != 8 {
		t.Errorf("it took %d, want 8", got)
	}
}

// A little wall stops a creature, its blow and its thrown shot for its
// seconds, and nothing of it is ever a block of the world.
func TestALittleWallStopsEnemies(t *testing.T) {
	t.Parallel()
	const wall = `"clip":"cast","raise":{"ahead_blocks":2,"width_blocks":4,"depth_blocks":1,"height_blocks":2,"seconds":3,"shots":"all"}`
	r := playPart(t, wall, oneShot+`}`)
	r.foe.pos = r.by(6, 0)
	blocks := r.blocksOf(proto.Grounds)
	stored := len(blocks.StoredChunks())
	r.use(1, [3]float64{})
	for y := range 3 {
		at := r.by(2, 0)
		if b := blocks.At(int(at[0]), int(at[1])+y, int(at[2])); b.Solid() {
			t.Fatalf("a block of the world: %v", b)
		}
	}
	if len(blocks.StoredChunks()) != stored {
		t.Error("the world holds more chunks")
	}
	// Bob's side of it, as he sees it.
	if got := events[proto.Laid](r.Server, r.bob.number); len(got) != 1 || got[0].What != proto.LaidWall || got[0].Size != [3]float64{4, 2, 1} ||
		flat(got[0].Pos, r.by(2, 0)) > 1e-9 || got[0].Until != got[0].From+3 {
		t.Errorf("Bob was told %+v", got)
	}
	was := r.ann.health
	r.lob(r.foe, r.ann)
	pass(r.Server, 1.6)
	if r.ann.health != was || r.foe.brain.attack != nil {
		t.Errorf("the seed flew through the wall: health %d, was %d", r.ann.health, was)
	}
	r.foe.brain.speed = 6
	pass(r.Server, 0.6)
	if x := r.foe.pos[0] - r.ann.pos[0]; x < 2.5+r.foe.girth-0.01 || x > 3.5 {
		t.Errorf("it stands %.2f ahead, want it at the wall", x)
	}
	r.foe.brain.speed = 1e-9
	r.landAttackOn(r.foe, r.ann)
	if r.ann.health != was {
		t.Error("a blow went through the wall")
	}
	r.use(2, [3]float64{})
	pass(r.Server, 0.2)
	if got := hurtBy(r.foe); got != 0 {
		t.Errorf("Ann's own shot went through it: %d", got)
	}
	pass(r.Server, 1) // it is gone
	r.foe.brain.attack, r.foe.brain.ready = nil, r.now+60
	r.landAttackOn(r.foe, r.ann)
	if r.ann.health == was || len(r.parts.solids) != 0 {
		t.Error("the wall is still there")
	}
}

// landAttackOn is a creature's blow that hits a player where they stand,
// now.
func (r *partRun) landAttackOn(t *thing, p *player) {
	r.windUp(t, creature.SeedlingHop, p)
	r.landAttack(t, r.now)
}

// Up You Go: a pillar comes up under an enemy, which takes its harm, goes
// up and comes down beside it.
func TestAPillarTossesWhatStandsThere(t *testing.T) {
	t.Parallel()
	r := playPart(t, `"clip":"cast","harm":24,"toss_blocks":2,"raise":{"range_blocks":14,"radius_blocks":1.5,"height_blocks":2.5,"seconds":4}`)
	at := r.by(5, 0)
	r.foe.pos = r.by(5.5, 0)
	r.use(1, at)
	if got := hurtBy(r.foe); got != 24 || r.foe.parts.airUntil <= r.now {
		t.Errorf("it took %d (want 24), in the air until %v", got, r.foe.parts.airUntil)
	}
	if d := flat(r.foe.pos, at); d < 1.5+r.foe.girth {
		t.Errorf("it stands %.2f from the pillar's middle, in it", d)
	}
}

// A thrown shot is turned back to whoever threw it by a parry before the
// user, and not by one that faces away (Ring Back).
func TestAThrownShotIsTurnedBack(t *testing.T) {
	t.Parallel()
	const ring = `"clip":"cast","parry":{"does":"turn","harm":12,"arc_deg":120,"radius_blocks":5,"seconds":3}`
	for _, facing := range []bool{true, false} {
		r := playPart(t, ring)
		r.foe.pos = r.by(7, 0)
		if !facing {
			r.Handle(r.ann.number, proto.Moved{Pos: r.ann.pos, Yaw: math.Pi})
		}
		was := r.ann.health
		r.use(1, [3]float64{})
		r.lob(r.foe, r.ann)
		r.Events(r.bob.number)
		pass(r.Server, 2.5)
		if hurt := r.ann.health < was; hurt == facing {
			t.Errorf("facing it %v: Ann hurt %v", facing, hurt)
		}
		if got := hurtBy(r.foe); (got == 12) != facing || got != 0 && got != 12 {
			t.Errorf("facing it %v: the thrower took %d", facing, got)
		}
		if got := len(events[proto.Shot](r.Server, r.bob.number)); (got == 1) != facing {
			t.Errorf("facing it %v: Bob was told of %d shots", facing, got)
		}
	}
}

// Boing: a raised shield turns shots back too.
func TestAShieldTurnsAShotBack(t *testing.T) {
	t.Parallel()
	r := playPart(t, `"self":true,"guard":{"seconds":2.5,"share":0.3,"arc_deg":120,"shots":{"does":"turn","harm":10}}`)
	r.foe.pos = r.by(7, 0)
	was := r.ann.health
	r.use(1, [3]float64{})
	r.lob(r.foe, r.ann)
	pass(r.Server, 2.4)
	if got := hurtBy(r.foe); got != 10 || r.ann.health != was {
		t.Errorf("the thrower took %d (want 10), and Ann has %d of %d", got, r.ann.health, was)
	}
}

// Only the shot that meets something is stopped: the Splash's others land,
// and a keeper in the stopped one's circle did not dodge it.
func TestOneOfThreeShotsIsStopped(t *testing.T) {
	t.Parallel()
	r := playPart(t, `"clip":"cast","raise":{"ahead_blocks":2,"width_blocks":2,"depth_blocks":1,"height_blocks":2,"seconds":10,"shots":"enemy"}`)
	r.foe.pos = r.by(8, 0)
	r.stand(r.bob, 0, 5.4) // under the third of them
	ann, bob := r.ann.health, r.bob.health
	r.use(1, [3]float64{})
	r.windUp(r.foe, creature.Splash, r.ann)
	pass(r.Server, 2.5)
	if r.ann.health != ann || r.bob.health >= bob {
		t.Errorf("Ann has %d of %d (want all), Bob %d of %d (want less)", r.ann.health, ann, r.bob.health, bob)
	}
	if r.ann.dodges != 0 {
		t.Error("Ann dodged a shot that never came")
	}
}

// Finders Keepers: caught shots fly from the user's next basic attack.
// Gift Wrap: they become a ward for the nearest friend.
func TestACaughtShotIsKeptOrGiven(t *testing.T) {
	t.Parallel()
	r := playPart(t, `"clip":"cast","parry":{"does":"catch","harm":12,"most":3,"arc_deg":120,"radius_blocks":5,"seconds":3}`)
	r.foe.pos = r.by(7, 0)
	was := r.ann.health
	r.use(1, [3]float64{})
	r.lob(r.foe, r.ann)
	pass(r.Server, 2)
	if r.ann.parts.caught != 1 || r.ann.health != was || hurtBy(r.foe) != 0 {
		t.Fatalf("she keeps %d, has %d of %d, and the thrower took %d", r.ann.parts.caught, r.ann.health, was, hurtBy(r.foe))
	}
	bow := *combat.Of(progress.Bow)
	r.weapons[progress.SwordShield].Basic = bow.Basic
	r.weapons[progress.SwordShield].Back.Act = nil
	arrow := r.weapons[progress.SwordShield].Basic.Harm
	r.weapons[progress.SwordShield].Basic.Harm = 1
	r.weapons[progress.SwordShield].Basic.Draw = nil
	r.Handle(r.ann.number, proto.Strike{Skill: 0})
	pass(r.Server, 1.5)
	if got := hurtBy(r.foe); got != 1+12 || r.ann.parts.caught != 0 {
		t.Errorf("her next arrow (1, not %d) and the caught shot took %d, want 13; she keeps %d", arrow, got, r.ann.parts.caught)
	}

	g := playPart(t, `"clip":"cast","parry":{"does":"catch","ward":{"absorb":8,"seconds":6},"arc_deg":120,"radius_blocks":5,"seconds":3}`)
	g.foe.pos = g.by(7, 0)
	g.use(1, [3]float64{})
	g.lob(g.foe, g.ann)
	pass(g.Server, 2)
	if g.bob.ward < 8 || g.ann.ward != 0 {
		t.Errorf("Bob's ward is %d (want 8 or more), Ann's %d", g.bob.ward, g.ann.ward)
	}
}

// Three presses put three stars down, held within reach of each other, and
// the third closes a triangle that harms who is in it.
func TestThreeStarsMakeATriangle(t *testing.T) {
	t.Parallel()
	const stars = `"clip":"cast","harm":50,"stars":{"range_blocks":16,"apart_blocks":8,"seconds":8,"delay_s":0.3}`
	r := playPart(t, stars)
	r.foe.pos = r.by(4, 0)
	out := r.other(0, 4, 6)
	r.use(1, r.by(1, -3))
	r.use(1, r.by(8, 0))
	pass(r.Server, 1)
	if hurtBy(r.foe) != 0 || len(r.ann.parts.stars) != 2 {
		t.Fatalf("two stars took %d, and %d are down", hurtBy(r.foe), len(r.ann.parts.stars))
	}
	r.use(1, r.by(1, 3))
	if hurtBy(r.foe) != 0 {
		t.Error("the third star hit at once")
	}
	pass(r.Server, 0.35)
	if a, b := hurtBy(r.foe), hurtBy(out); a != 50 || b != 0 {
		t.Errorf("inside took %d (want 50), outside %d", a, b)
	}
	// Stars left too long are gone: the next one starts a new shape.
	r.use(1, r.by(1, -3))
	r.use(1, r.by(8, 0))
	pass(r.Server, 8)
	r.use(1, r.by(1, 3))
	pass(r.Server, 1)
	if got := hurtBy(r.foe); got != 50 || len(r.ann.parts.stars) != 1 {
		t.Errorf("a late third star: %d harm, %d down", got, len(r.ann.parts.stars))
	}
}

// Giggle Smoke: an enemy wanders for its time in place of attacking, once
// for each smoke; a rooted one does not.
func TestAnEnemyWanders(t *testing.T) {
	t.Parallel()
	r := playPart(t, castSpot+`,"wander_s":1.5}`)
	r.foe.brain.speed, r.foe.brain.ready = 4, 0
	r.use(1, r.foe.pos)
	r.foe.brain.ready = 0
	pass(r.Server, 0.55)
	was, ann := r.foe.pos, r.ann.health
	if r.now >= r.foe.parts.wanderUntil {
		t.Fatal("it does not wander")
	}
	walked := 0.0
	for r.now < r.foe.parts.wanderUntil-0.05 {
		pass(r.Server, 0.05)
		walked += flat(r.foe.pos, was)
		was = r.foe.pos
		if r.foe.brain.attack != nil {
			t.Fatal("it attacks")
		}
	}
	if walked < 1 || r.ann.health != ann {
		t.Errorf("it walked %.2f, and Ann has %d of %d", walked, r.ann.health, ann)
	}
	pass(r.Server, 0.5)
	if r.now < r.foe.parts.wanderUntil {
		t.Error("the same smoke muddles it again")
	}
}

// Lullaby: an enemy slows, then sleeps, and a hit or a keeper's touch
// wakes it. A rooted one is only slowed.
func TestAnEnemySleepsUntilTouched(t *testing.T) {
	t.Parallel()
	const lullaby = castSpot + `,"sleep":{"drowsy_s":1.5,"slow":0.5,"seconds":5}}`
	for _, wake := range []string{"nothing", "hit", "touch"} {
		r := playPart(t, lullaby)
		r.foe.brain.speed, r.foe.brain.ready = 1, 0
		stands := r.other(0, 2, 2)
		stands.brain.rooted = true
		r.use(1, r.by(2, 1))
		r.foe.brain.attack, r.foe.brain.ready = nil, r.now+1.8 // it would attack in its sleep
		pass(r.Server, 0.6)
		if got := r.slowAt(r.foe); got != 0.5 || r.foe.asleep(r.now) {
			t.Fatalf("drowsy it walks at %v, asleep %v", got, r.foe.asleep(r.now))
		}
		pass(r.Server, 1.7)
		if !r.foe.asleep(r.now) || stands.asleep(r.now) || r.slowAt(stands) != 0.5 {
			t.Fatalf("asleep %v, a rooted one %v at %v", r.foe.asleep(r.now), stands.asleep(r.now), r.slowAt(stands))
		}
		if r.foe.brain.attack != nil {
			t.Error("it attacks in its sleep")
		}
		r.foe.brain.ready = 0 // awake, it attacks at once
		switch wake {
		case "hit":
			r.hurt(r.ann, r.foe, 1, r.now)
		case "touch":
			at := r.foe.pos
			at[0] += r.foe.girth + 0.5 // Ann stands against it on the other side
			r.Handle(r.bob.number, proto.Moved{Pos: at})
		}
		pass(r.Server, 0.1)
		if got := r.foe.asleep(r.now); got != (wake == "nothing") {
			t.Errorf("after %s it sleeps: %v", wake, got)
		}
		if got := r.foe.brain.attack != nil; got != (wake != "nothing") {
			t.Errorf("after %s it attacks: %v", wake, got)
		}
		pass(r.Server, 5)
		if r.foe.asleep(r.now) {
			t.Error("it sleeps on")
		}
	}
}

// Smoke Pot: enemies forget a keeper in the smoke, and for a while after,
// and go for one they see.
func TestAKeeperHidesInSmoke(t *testing.T) {
	t.Parallel()
	r := playPart(t, selfSpot+`,"hide_s":1}`)
	r.foe.brain.target = nil
	r.look(r.foe)
	if r.foe.brain.target != r.ann {
		t.Fatal("it is not after Ann")
	}
	r.use(1, [3]float64{})
	pass(r.Server, 0.6)
	r.look(r.foe)
	if r.foe.brain.target != r.bob {
		t.Error("it is not after Bob, whom it sees")
	}
	r.stand(r.bob, 1, 0) // into the smoke
	pass(r.Server, 0.5)
	r.look(r.foe)
	if r.foe.brain.target != nil {
		t.Error("it is after someone it cannot see")
	}
	pass(r.Server, 4.5)
	r.look(r.foe)
	if r.foe.brain.target == nil {
		t.Error("the smoke is gone, and it sees nobody")
	}
}

// Pea Soup: an enemy inside throws nothing, and a shot on its way as it
// was thrown inside drops.
func TestNobodyThrowsInTheSoup(t *testing.T) {
	t.Parallel()
	const soup = castSpot + `,"slow":0.5,"no_throw":true}`
	for _, inside := range []bool{true, false} {
		r := playPart(t, soup)
		r.foe.pos = r.by(8, 0)
		at := r.foe.pos
		if !inside {
			at = r.by(0, -8)
		}
		was := r.ann.health
		r.use(1, at)
		if r.hushed(r.foe) != inside {
			t.Fatalf("inside %v: hushed %v", inside, r.hushed(r.foe))
		}
		r.lob(r.foe, r.ann)
		pass(r.Server, 2)
		if hurt := r.ann.health < was; hurt == inside {
			t.Errorf("inside %v: Ann hurt %v", inside, hurt)
		}
	}
	// A thrower in the soup starts no throw at all.
	r := playPart(t, soup)
	r.foe.kind = proto.MireNewt
	r.foe.pos = r.by(6, 0)
	r.use(1, r.foe.pos)
	r.foe.brain.ready = 0
	pass(r.Server, 1)
	if r.foe.brain.attack != nil {
		t.Error("it throws in the soup")
	}
	pass(r.Server, 4)
	if r.foe.brain.attack == nil && r.ann.health == r.ann.most() {
		t.Error("out of the soup it does not throw")
	}
}

// Special Delivery: a shot that mends flies past enemies and whole friends
// to a hurt one, and leans toward them.
func TestAShotMendsAFriend(t *testing.T) {
	t.Parallel()
	const post = `"clip":"cast","shot":{"speed_blocks_s":30,"range_blocks":20,"width_blocks":1,"assist_deg":12,"mend":12}`
	r := playPart(t, post)
	r.stand(r.bob, 7, 0.8) // behind the enemy
	mend := r.levelled(r.ann, &r.skills[0], progress.SwordShield).Shot.Mend
	r.bob.health, r.ann.health = 20, 20
	r.Events(r.bob.number)
	r.use(1, [3]float64{})
	pass(r.Server, 1)
	if got := events[proto.ShotEnded](r.Server, r.bob.number); len(got) != 1 || got[0].Hit != proto.HitKeeper || got[0].Thing != r.bob.number {
		t.Errorf("it ended %+v", got)
	}
	if r.bob.health != 20+mend || r.ann.health != 20 || hurtBy(r.foe) != 0 {
		t.Errorf("Bob has %d (want %d), Ann %d, and the enemy took %d", r.bob.health, 20+mend, r.ann.health, hurtBy(r.foe))
	}
	r.bob.health = r.bob.most()
	r.Events(r.bob.number)
	r.use(1, [3]float64{})
	pass(r.Server, 1)
	if got := events[proto.Mended](r.Server, r.bob.number); len(got) != 0 {
		t.Errorf("a whole friend was mended: %+v", got)
	}
}

// Frost Path speeds friends up on the ground that harms enemies, and heals
// nobody: one spot never both heals and harms.
func TestFrostPathHelpsAndHarms(t *testing.T) {
	t.Parallel()
	r := playPart(t, `"clip":"cast","spot":{"strip":{"length_blocks":10,"width_blocks":3},"heal":0,"first_harm":28,"seconds":4,"every_seconds":0.5,"haste":{"share":1.4,"seconds":0.6}}`)
	r.stand(r.bob, 5, 0)
	r.bob.health = 10
	r.use(1, [3]float64{})
	pass(r.Server, 0.6)
	if got := hurtBy(r.foe); got != 28 || r.bob.hasteOf(r.now) != 1.4 || r.bob.health != 10 {
		t.Errorf("the enemy took %d (want 28), Bob runs %v (want 1.4) with %d health", got, r.bob.hasteOf(r.now), r.bob.health)
	}
	if got := events[proto.Spot](r.Server, r.bob.number); len(got) != 1 || got[0].Heal {
		t.Errorf("Bob was told %+v: not a healing spot", got)
	}
}

// Hoop: a ring that stays round its user pushes who comes near, each time.
func TestAHoopPushes(t *testing.T) {
	t.Parallel()
	r := playPart(t, `"harm":1,`+selfSpot+`,"follow":{"who":"user"},"push_blocks":1}`)
	r.use(1, [3]float64{})
	pass(r.Server, 3)
	if d := flat(r.foe.pos, r.ann.pos); d < 3 {
		t.Errorf("it is %.2f off", d)
	}
}

// What a keeper's parts left goes with them.
func TestPartsGoWithTheirKeeper(t *testing.T) {
	t.Parallel()
	r := playPart(t, oneShot+`,"sticks":{"seconds":20,"most":3}}`,
		`"clip":"cast","raise":{"ahead_blocks":2,"width_blocks":4,"depth_blocks":1,"height_blocks":2,"seconds":10}`,
		`"clip":"cast","parry":{"does":"stop","arc_deg":120,"radius_blocks":5,"seconds":5}`,
		`"clip":"cast","harm":5,"stars":{"range_blocks":16,"apart_blocks":8,"seconds":8,"delay_s":2}`)
	r.use(1, [3]float64{})
	pass(r.Server, 0.3)
	r.use(2, [3]float64{})
	r.use(3, [3]float64{})
	for range 3 {
		r.use(4, r.by(3, 0))
	}
	ps := &r.parts
	if len(ps.marks) != 1 || len(ps.solids) != 1 || len(ps.parries) != 1 || len(ps.dues) != 1 {
		t.Fatalf("%d marks, %d solids, %d parries, %d dues", len(ps.marks), len(ps.solids), len(ps.parries), len(ps.dues))
	}
	r.Leave(r.ann.number)
	if len(ps.marks)+len(ps.solids)+len(ps.parries)+len(ps.dues) != 0 {
		t.Errorf("left: %+v", ps)
	}
	pass(r.Server, 3)
}

// What the shared parts harm says what it came of (proto.CauseBlow and the
// others): a wave its blow, and the end of a spot, its wave too, the ground.
func TestThePartsSayWhatAHurtCameOf(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, skill string
		cause       int
	}{
		{"a wave", `"clip":"cast","self":true,"harm":10,"wave":{"from_blocks":0.5,"to_blocks":5,"blocks_s":10,"thick_blocks":1}`, proto.CauseBlow},
		{"a spot's end", selfSpot + `,"end":{"harm":10}}`, proto.CauseSpot},
		{"the wave of a spot's end", selfSpot + `,"end":{"harm":10,"wave":{"from_blocks":0.5,"to_blocks":5,"blocks_s":10,"thick_blocks":1}}}`, proto.CauseSpot},
	} {
		r := playPart(t, c.skill)
		r.Events(r.bob.number)
		r.use(1, [3]float64{})
		pass(r.Server, 6)
		if got := events[proto.Hurt](r.Server, r.bob.number); len(got) != 1 || got[0].Cause != c.cause {
			t.Errorf("%s: the hurts are %+v, want one of cause %d", c.name, got, c.cause)
		}
	}
}
