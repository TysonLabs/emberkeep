package server

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The mountain's creatures (#578).
var mountainKinds = []int{proto.SkeletonWarrior, proto.SkeletonMage, proto.KeepPhantom,
	proto.AshenDreadKnight, proto.CinderHatchling, proto.ObsidianGargoyle}

// Each walks up to a player who stands still, winds up, and hits them at
// the moment its WindUp told of, for its attack's harm.
func TestTheMountainsCreaturesFight(t *testing.T) {
	t.Parallel()
	for _, kind := range mountainKinds {
		a := manners[kind].attack
		if a == nil {
			t.Fatalf("kind %d has no attack", kind)
		}
		s, who, foe := bogFoe(t, kind, 8)
		w := untilWindUp(t, s, who, foe.id)
		if w.Attack != a.ID || w.WindUp != a.WindUp || w.Form != a.Form || w.Length != a.Length || w.Width != a.Width {
			t.Errorf("%s was told as %+v", a.Name, w)
		}
		harm := 0
		for s.now < w.Start+a.WindUp+0.1 {
			s.Tick(0.05)
			for _, e := range fightHeard(s, who) {
				if h, ok := e.(proto.PlayerHurt); ok && math.Abs(h.At-(w.Start+a.WindUp)) < 1e-9 {
					harm += h.Harm
				}
			}
		}
		if harm != a.Harm {
			t.Errorf("%s did %d harm at its hit, want %d", a.Name, harm, a.Harm)
		}
	}
}

// Each fights with both its attack and its special, and never makes its
// special first or twice in a row.
func TestEveryMountainCreatureUsesBothItsAttacks(t *testing.T) {
	t.Parallel()
	for _, kind := range mountainKinds {
		m := manners[kind]
		s, who, foe := bogFoe(t, kind, 2.5)
		foe.since = s.now - sparCue
		got := numbers(starts(s, who, foe, 40))
		if !slices.Contains(got, m.attack.ID) || !slices.Contains(got, m.special.ID) || got[0] != m.attack.ID {
			t.Fatalf("kind %d made the attacks %v; want %d first, and %d", kind, got, m.attack.ID, m.special.ID)
		}
		for i := 1; i < len(got); i++ {
			if got[i] == m.special.ID && got[i-1] == m.special.ID {
				t.Errorf("kind %d made its special twice in a row: %v", kind, got)
			}
		}
	}
}

// While its attack waits, each stops where both its attack and its special
// reach its target.
func TestTheMountainsCreaturesKeepTheirDistance(t *testing.T) {
	t.Parallel()
	for _, kind := range mountainKinds {
		m := manners[kind]
		want := max(closeIn, m.stand)
		s, who, foe := bogFoe(t, kind, 8)
		foe.brain.ready = s.now + 100
		pass(s, 6)
		if d := flat(foe.pos, s.players[who-1].pos); math.Abs(d-want) > 0.01 || d > min(m.attack.Range, m.special.Range) {
			t.Errorf("kind %d waits %v from its target, want %v, in reach of %v and %v", kind, d, want, m.attack.Range, m.special.Range)
		}
	}
}

// Every distance an attack or a special may start from is one it hits a
// keeper who stands still from.
func TestTheMountainsAttacksHitFromWhereTheyStart(t *testing.T) {
	t.Parallel()
	for _, kind := range mountainKinds {
		m := manners[kind]
		for _, a := range []*creature.Attack{m.attack, m.special} {
			for _, d := range []float64{1.6, (1.6 + a.Range) / 2, a.Range} {
				s, who, _, w := bogStart(t, kind, a, d)
				if !bogHit(s, who, w) {
					t.Errorf("%s misses a keeper who stands %v away", a.Name, d)
				}
			}
		}
	}
}

// The Chill Pulse and the Dread Slam are round the creature, which stays
// where it is; the Lava Ring and the Stone Slam are where the target stood.
// They hit no one who has left the circle.
func TestTheMountainsCirclesAreWhereTheyAreTold(t *testing.T) {
	t.Parallel()
	for kind, round := range map[int]bool{proto.SkeletonMage: false, proto.KeepPhantom: true, proto.AshenDreadKnight: true, proto.ObsidianGargoyle: false} {
		a := manners[kind].special
		s, who, foe, w := bogStart(t, kind, a, 3)
		at := s.players[who-1].pos
		if round {
			at = foe.pos
		}
		if flat(w.At, at) > 1e-9 {
			t.Errorf("%s is at %v, want %v", a.Name, w.At, at)
		}
		if round { // it hits behind the creature too
			s.players[who-1].pos[0] = foe.pos[0] - 2.5
			if !bogHit(s, who, w) {
				t.Errorf("%s misses a keeper behind the creature", a.Name)
			}
			if flat(foe.pos, w.At) > 1e-9 {
				t.Errorf("%s: the creature is %v from the middle of its circle at the hit", a.Name, flat(foe.pos, w.At))
			}
			s, who, _, w = bogStart(t, kind, a, 3)
		}
		s.players[who-1].pos[0] = w.At[0] + a.Radius + 1
		if bogHit(s, who, w) {
			t.Errorf("%s hits a keeper past its circle", a.Name)
		}
	}
}

// How far the foremost part of the body or the weapon is ahead of the
// creature's middle at most in an attack once it has stepped in, in blocks:
// measured on the model over the clip.
var mountainFront = []struct {
	kind  int
	a     *creature.Attack
	front float64
}{
	{proto.SkeletonWarrior, creature.SwordChop, 0.69},
	{proto.SkeletonWarrior, creature.ShieldBash, 0.85},
	{proto.KeepPhantom, creature.PhantomReach, 0.46},
	{proto.AshenDreadKnight, creature.DreadCleave, 0.94},
	{proto.CinderHatchling, creature.CinderBite, 1.23},
	{proto.ObsidianGargoyle, creature.ObsidianRake, 0.88},
}

// A melee attack leaves 0.8 to 1 block between its foremost part and where
// its target stood, from where the creature stands to fight and from the
// farthest it starts from. From nearer it does not travel into its target.
func TestTheMountainsMeleeStopsInFrontOfItsTarget(t *testing.T) {
	t.Parallel()
	for _, c := range mountainFront {
		a := c.a
		stand := max(closeIn, manners[c.kind].stand)
		for d := a.Short - 0.3; d <= a.Range+1e-9; d += 0.05 {
			most := 0.0
			for at := 0.0; at <= a.RecoverEnd; at += 0.01 {
				most = max(most, a.Forward(at, d))
			}
			gap := d - most - c.front
			if most > 0 && gap < 0.8 || d >= stand && gap > 1.01 {
				t.Errorf("%s from %v away ends %v from its target", a.Name, d, gap)
			}
		}
		// The server moves it as far as a game told the WindUp draws it.
		s, _, foe, w := bogStart(t, c.kind, a, a.Range)
		from := foe.pos
		passTo(s, w.Start+a.WindUp)
		if got, want := flat(foe.pos, from), a.Forward(a.WindUp, w.Radius); math.Abs(got-want) > 0.01 || want == 0 {
			t.Errorf("%s: the server has it %v along at the hit, a game %v", a.Name, got, want)
		}
	}
}

// The Stone Slam comes down in the middle of its circle at the hit, from
// any distance it starts from.
func TestTheStoneSlamLandsOnItsCircle(t *testing.T) {
	t.Parallel()
	for _, d := range []float64{1.6, 2.85, creature.StoneSlam.Range} {
		s, _, foe, w := bogStart(t, proto.ObsidianGargoyle, creature.StoneSlam, d)
		passTo(s, w.Start+w.WindUp)
		if off := flat(foe.pos, w.At); off > 0.01 {
			t.Errorf("from %v away it lands %v from the middle of its circle", d, off)
		}
	}
}

// On the land the leap goes up a step and comes down on its circle, and a
// wall in its way stops it: it is never in a block.
func TestTheStoneSlamKeepsOutOfWalls(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		from, to, tall int // the columns ahead of it that are raised, and by how much
		lands          bool
	}{
		"level ground": {0, 0, 0, true},
		"a step up":    {3, 8, 1, true},
		"a wall":       {3, 8, 4, false},
		"two steps":    {2, 8, 2, true},
	} {
		s := bogServer(t, 1, encounter.Pocket)
		ann := join(t, s, "Ann")
		pk := s.packs.pockets[0]
		approach(t, s, ann, pk)
		foe := first(pk)
		foe.kind, foe.girth = proto.ObsidianGargoyle, foes[proto.ObsidianGargoyle].girth
		for _, sl := range pk.slots {
			if sl.thing != foe {
				sl.thing = nil
			}
		}
		s.packs.ward.run.foes = []*thing{foe}
		x, y, z := int(math.Floor(pk.X))-3, int(pk.y), int(math.Floor(pk.Z))
		// A floor of its own, so that the ground of the seed does not matter.
		for i := -2; i <= 9; i++ {
			for k := -3; k <= 3; k++ {
				s.world.Set(x+i, y-1, z+k, world.Stone)
				for h := 0; h < 8; h++ {
					b := world.Air
					if i >= c.from && i < c.to && h < c.tall || c.tall == 2 && i == 1 && h == 0 {
						b = world.Stone
					}
					s.world.Set(x+i, y+h, z+k, b)
				}
			}
		}
		foe.pos = [3]float64{float64(x) + 0.2, float64(y), float64(z) + 0.5}
		p := s.at(ann.who)
		p.pos = [3]float64{foe.pos[0] + 5, float64(y + c.tall), foe.pos[2]}
		p.prev, p.safeUntil = p.pos, math.Inf(1)
		s.packs.ward.run.players = []*player{p}
		s.alarm(p, foe)
		foe.brain.alert = 0 // it has stared
		if got := s.canLeap(foe, p.pos); got != c.lands {
			t.Errorf("%s: it may leap: %v", name, got)
		}
		// Its combo goes on to the slam only where it can land it (#635): the
		// slam follows its rake, which has just hit.
		b := foe.brain
		b.course.move, b.course.step = &movesOf[foe.kind].Moves(false)[1], 0
		b.attack, b.landed, b.target, s.packs.ward.run.calm = creature.ObsidianRake, true, p, 0
		b.start = s.now - creature.ObsidianRake.WindUp - b.course.move.Steps[1].After - b.shift
		s.chains(foe)
		if got := foe.brain.attack == creature.StoneSlam; got != c.lands {
			t.Errorf("%s: it started %v", name, foe.brain.attack)
		}
		// A wall that comes up after the start still stops it.
		s.newCourse(foe)
		s.windUp(foe, creature.StoneSlam, p)
		at, start := foe.brain.area.At, s.now
		for s.now < start+creature.StoneSlam.RecoverEnd-0.05 {
			s.Tick(0.05)
			bx, by, bz := int(math.Floor(foe.pos[0])), int(math.Round(foe.pos[1])), int(math.Floor(foe.pos[2]))
			if s.world.At(bx, by, bz) != world.Air || s.world.At(bx, by+1, bz) != world.Air || s.world.At(bx, by-1, bz) == world.Air {
				t.Fatalf("%s: %v s in it is at %v, in a block or in the air", name, s.now-start, foe.pos)
			}
		}
		if off := flat(foe.pos, at); (off < 0.01) != c.lands {
			t.Errorf("%s: it comes down %v from the middle of its circle, at %v", name, off, foe.pos)
		}
	}
}

// The knight and the gargoyle keep their whole width from the others.
func TestTheMountainsElitesKeepTheirWidthApart(t *testing.T) {
	t.Parallel()
	for kind, want := range map[int]float64{proto.AshenDreadKnight: 1.6, proto.ObsidianGargoyle: 1.7, proto.SkeletonMage: apart} {
		s, _, foe := bogFoe(t, kind, 9)
		o := *foe
		o.id, o.kind, o.girth = foe.id+1, proto.SkeletonWarrior, foes[proto.SkeletonWarrior].girth
		o.pos[0] += 0.5
		s.spar.foes = append(s.spar.foes, &o)
		if got := flat(s.room(foe, foe.pos), o.pos); math.Abs(got-want) > 1e-9 {
			t.Errorf("kind %d keeps %v from a skeleton, want %v", kind, got, want)
		}
	}
}

// Each creature is known by its folder, which a pocket's file names it by,
// with health, and every number is its own.
func TestTheMountainsCreaturesAreKnown(t *testing.T) {
	t.Parallel()
	for i, id := range []string{"skeleton_warrior", "skeleton_mage", "keep_phantom", "ashen_dread_knight", "cinder_hatchling", "obsidian_gargoyle"} {
		if kind := kindNumbers[id]; kind != mountainKinds[i] || kind != 33+i || creature.Named(id) == nil || foes[kind].health <= 0 || foes[kind].girth <= 0 {
			t.Errorf("%s is kind %d, with %+v", id, kind, foes[kind])
		}
	}
}
