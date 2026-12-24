package server

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The mixes of two later weapons (#469). Dan holds the second one's weapon
// and Bob the first one's: keeperOf lends them so.

// later gives who does the second skill of a mix and who the first.
func (r *mixRun) later(id string) (who, with *player) {
	r.t.Helper()
	m := combat.BuiltMixes().Of(id)
	if m == nil {
		r.t.Fatalf("no mix %s", id)
	}
	ff, _ := progress.TypeByID(m.First.Weapon)
	sf, _ := progress.TypeByID(m.Second.Weapon)
	who = r.keeperOf(sf)
	return who, r.keeperOf(ff)
}

// ofMix gives the Spots told as a mix's.
func ofMix(all []proto.Event, id string) (out []proto.Spot) {
	for _, e := range of[proto.Spot](all) {
		if e.Mix == id {
			out = append(out, e)
		}
	}
	return out
}

// Bowling: the pillar goes, and rolls 8 blocks the way of the chop. Who it
// meets takes its harm once and goes to the side. A chop past it does
// nothing to it.
func TestBowling(t *testing.T) {
	t.Parallel()
	r := playMix(t)
	who, with := r.later("bowling")
	r.foe.pos = r.at(6.5, 0.5)
	far := r.spar.foes[1]
	far.pos = r.at(14, 0)
	r.put(who, -3, 0)
	r.lay(with, "up_you_go", r.at(0, 0))
	r.hit(who, r.blow(who, "big_chop", [3]float64{}, math.Pi, r.now)) // the other way
	if ids, _ := r.told(r.dan); len(ids) != 0 || len(r.parts.solids) != 1 {
		t.Fatalf("a chop the other way: %v, %d pillars", ids, len(r.parts.solids))
	}
	r.hit(who, r.blow(who, "big_chop", [3]float64{}, 0, r.now))
	if hurtBy(r.foe) != 0 {
		t.Error("it was there at once")
	}
	pass(r.Server, 1.2)
	all := r.wantMix("bowling", who, with)
	if len(r.parts.solids) != 0 || len(of[proto.LaidGone](all)) != 1 {
		t.Errorf("%d pillars still stand", len(r.parts.solids))
	}
	if a, b := hurtBy(r.foe), hurtBy(far); a != 16 || b != 0 {
		t.Errorf("took %d and %d, want 16 and 0", a, b)
	}
	if side := r.foe.pos[2] - proto.SparZ; side < 1.5 {
		t.Errorf("it stands %.1f beside the way, want it knocked aside", side)
	}
	if e := ofMix(all, "bowling"); len(e) != 1 || e[0].Length != 8 || !(e[0].Thick > 0) {
		t.Errorf("told of %+v", e)
	}
}

// The Giant Snowball: from the ice on the marble is twice as wide. It takes
// the first three small ones it hits along to its end and sets them down;
// each takes the marble's harm once, as ever.
func TestTheGiantSnowball(t *testing.T) {
	t.Parallel()
	r := playMix(t)
	who, with := r.later("the_giant_snowball")
	before, wide := r.foe, r.spar.foes[1]
	r.put(who, -8, 0)
	r.put(with, -3, 0)
	before.pos, wide.pos = r.at(-6, 3.2), r.at(0, 3.2) // beside the marble's own 4 blocks
	r.lay(with, "frost_path", [3]float64{})
	cold := hurtBy(wide)
	harm := r.blow(who, "giant_marble", [3]float64{}, 0, r.now).skill.Harm
	r.hit(who, r.blow(who, "giant_marble", [3]float64{}, 0, r.now))
	pass(r.Server, 0.9)
	if !wide.parts.rides {
		t.Error("it does not ride")
	}
	pass(r.Server, 1.2)
	all := r.wantMix("the_giant_snowball", who, with)
	if hurtBy(before) != 0 || hurtBy(wide)-cold != harm {
		t.Errorf("took %d before the ice and %d on it, want 0 and %d", hurtBy(before), hurtBy(wide)-cold, harm)
	}
	if at := wide.pos[0] - proto.SparX; at < 6 || wide.parts.rides {
		t.Errorf("it is at %.1f and rides %v, want it set down at the end, by 8", at, wide.parts.rides)
	}
	if e := ofMix(all, "the_giant_snowball"); len(e) != 1 || e[0].Width != 8 {
		t.Errorf("told of %+v", e)
	}
	if len(r.spots) != 1 {
		t.Error("the ice did not stay") // its 4 s are not over
	}
}

// Who leaves while their snowball rolls lets go of whom it carries.
func TestASnowballLetsGo(t *testing.T) {
	t.Parallel()
	r := playMix(t)
	who, with := r.later("the_giant_snowball")
	r.put(who, -4, 0)
	r.put(with, -4, 0)
	r.lay(with, "frost_path", [3]float64{})
	r.hit(who, r.blow(who, "giant_marble", [3]float64{}, 0, r.now))
	pass(r.Server, 0.6)
	if !r.foe.parts.rides {
		t.Fatal("it does not ride")
	}
	r.Leave(who.number)
	if r.foe.parts.rides {
		t.Error("it still rides")
	}
}

// The Ghost Parade: called in the march, Little Boo copies a quarter more,
// and four walk behind the drummer as long as it stays. Out of the march it is
// alone.
func TestTheGhostParade(t *testing.T) {
	t.Parallel()
	var took [2]int
	for i, in := range []bool{false, true} {
		r := playMix(t)
		who, with := r.later("the_ghost_parade")
		r.put(who, -2, 0)
		r.put(with, map[bool]float64{true: -4, false: -9}[in], 0)
		r.lay(with, "march", [3]float64{})
		r.hit(who, r.blow(who, "little_boo", [3]float64{}, 0, r.now))
		big := r.blow(who, "", [3]float64{}, 0, r.now)
		k := *big.skill
		k.Harm = 40 // so that a quarter shows
		big.skill = &k
		pass(r.Server, 0.1)
		big.lands = r.now
		r.hit(who, big)
		pass(r.Server, 1)
		took[i] = hurtBy(r.foe)
		if !in {
			if ids, _ := r.told(r.dan); len(ids) != 0 {
				t.Errorf("out of the march: %v", ids)
			}
			continue
		}
		all := r.wantMix("the_ghost_parade", who, with)
		e := ofMix(all, "the_ghost_parade")
		if len(e) != 1 || e[0].Follow != with.number {
			t.Fatalf("told of %+v", e)
		}
		// A new Little Boo sends the parade home.
		pass(r.Server, 0.1)
		r.put(who, 10, 0)
		r.hit(who, r.blow(who, "little_boo", [3]float64{}, 0, r.now))
		gone := false
		for _, o := range of[proto.SpotEnded](r.Events(r.dan.number)) {
			gone = gone || o.ID == e[0].ID
		}
		if !gone {
			t.Error("the parade walks on without Little Boo")
		}
	}
	if took[1]-took[0] != 6 { // 20 copied, and 25; and of the second cut 3, and 4
		t.Errorf("it took %d alone and %d with the parade, want 6 more", took[0], took[1])
	}
}

// Ding-a-Zap: the spark flies on, and one runs round the edge: each on it
// takes the spark's harm once, and so does who the spark itself hits. The
// bell still counts for 3 s, and mixes once.
func TestDingAZap(t *testing.T) {
	t.Parallel()
	for _, wait := range []float64{0, 2.5, 3.6} {
		r := playMix(t)
		who, with := r.later("ding_a_zap")
		r.put(with, 0, 0)
		r.put(who, -8, 0)
		on, off := r.spar.foes[1], r.spar.foes[2]
		r.foe.pos = r.at(5, 0) // on the ring, and on the spark's own way
		on.pos, off.pos = r.at(0, 5), r.at(0, 2)
		r.lay(with, "big_bell", [3]float64{})
		pass(r.Server, wait)
		k := r.blow(who, "", [3]float64{}, 0, r.now)
		r.hit(who, k)
		pass(r.Server, 1.6)
		if wait > 3.3 {
			if ids, _ := r.told(r.dan); len(ids) != 0 || hurtBy(on) != 0 {
				t.Errorf("after the bell: %v, and it took %d", ids, hurtBy(on))
			}
			continue
		}
		all := r.wantMix("ding_a_zap", who, with)
		h := k.skill.Harm
		if a, b, c := hurtBy(r.foe), hurtBy(on), hurtBy(off); a != h || b != h || c != 0 {
			t.Errorf("after %v s: took %d, %d and %d, want %d, %d and 0", wait, a, b, c, h, h)
		}
		if e := ofMix(all, "ding_a_zap"); len(e) != 1 || e[0].Radius != 5 || e[0].Heal {
			t.Errorf("told of %+v", e)
		}
		if wait == 0 { // the same bell again
			r.hit(who, r.blow(who, "", [3]float64{}, 0, r.now))
			pass(r.Server, 1)
			if ids, _ := r.told(r.dan); len(ids) != 0 {
				t.Errorf("one bell mixed again: %v", ids)
			}
		}
	}
}

// Little Thundercloud: the smoke goes, who hid in it stays hidden, and the
// nearest enemy, and only it, is zapped five times wherever it goes. With
// nobody near the smoke stays.
func TestLittleThundercloud(t *testing.T) {
	t.Parallel()
	r := playMix(t)
	who, with := r.later("little_thundercloud")
	r.put(who, -5, 0)
	r.put(with, -8, 0)
	r.foe.pos = r.at(2, 0) // out of the vane's reach
	r.spar.foes[1].pos = r.at(4, 0)
	g := r.lay(with, "smoke_pot", [3]float64{})
	pass(r.Server, 0.2)
	r.hit(who, r.blow(who, "weather_vane", [3]float64{}, 0, r.now))
	if u := with.parts.hiddenUntil; math.Abs(u-(g.until+1)) > 0.01 {
		t.Errorf("hidden until %v, want %v", u, g.until+1)
	}
	pass(r.Server, 1.5)
	r.foe.pos = r.at(8, 6) // it cannot run from it
	pass(r.Server, 5)
	all := r.wantMix("little_thundercloud", who, with)
	if a, b := hurtBy(r.foe), hurtBy(r.spar.foes[1]); a != 10 || b != 0 {
		t.Errorf("took %d and %d, want 10 and 0", a, b)
	}
	if e := ofMix(all, "little_thundercloud"); len(e) != 1 || e[0].Chase != r.foe.id {
		t.Errorf("told of %+v", e)
	}
	if n := len(r.mixes.later.clouds); n != 0 {
		t.Errorf("%d clouds left", n)
	}

	o := playMix(t)
	who, with = o.later("little_thundercloud")
	for _, f := range o.spar.foes {
		f.pos = o.at(14, 14)
	}
	o.put(who, -8, 0)
	o.put(with, -8, 0)
	o.lay(with, "smoke_pot", [3]float64{})
	o.hit(who, o.blow(who, "weather_vane", [3]float64{}, 0, o.now))
	if ids, _ := o.told(o.dan); len(ids) != 0 || len(o.spots) != 2 {
		t.Errorf("with nobody near: %v, %d spots", ids, len(o.spots))
	}
}

// Who leaves takes what these mixes keep of them along.
func TestALaterMixGoesWithItsKeeper(t *testing.T) {
	t.Parallel()
	r := playMix(t)
	who, with := r.later("ding_a_zap")
	r.put(with, 0, 0)
	r.put(who, -8, 0)
	r.lay(with, "big_bell", [3]float64{})
	r.hit(who, r.blow(who, "", [3]float64{}, 0, r.now))
	pass(r.Server, 0.3)
	if k := r.mixes.later; len(k.rounds) != 1 || len(k.rings) != 1 {
		t.Fatalf("%d sparks and %d rings", len(k.rounds), len(k.rings))
	}
	r.Leave(who.number)
	r.Leave(with.number)
	if k := r.mixes.later; len(k.rounds)+len(k.rings)+len(k.clouds) != 0 {
		t.Errorf("left over: %+v", k)
	}
}

// Falling ends the continuing harm or movement a later mix made, just as
// leaving does.
func TestAFallEndsLaterMixes(t *testing.T) {
	t.Parallel()
	t.Run("round", func(t *testing.T) {
		r := playMix(t)
		who, with := r.later("ding_a_zap")
		r.put(with, 0, 0)
		r.put(who, -8, 0)
		on := r.spar.foes[1]
		on.pos = r.at(0, 5)
		r.lay(with, "big_bell", [3]float64{})
		r.hit(who, r.blow(who, "", [3]float64{}, 0, r.now))
		pass(r.Server, 0.12)
		if len(r.mixes.later.rounds) != 1 {
			t.Fatal("no spark ran round")
		}
		r.knockDown(who, r.now)
		pass(r.Server, 0.5)
		if len(r.mixes.later.rounds) != 0 || hurtBy(on) != 0 {
			t.Errorf("after the keeper fell: %d sparks, %d harm", len(r.mixes.later.rounds), hurtBy(on))
		}
	})

	t.Run("grown wave", func(t *testing.T) {
		r := playMix(t)
		who, with := r.later("the_giant_snowball")
		r.put(who, -4, 0)
		r.put(with, -4, 0)
		r.lay(with, "frost_path", [3]float64{})
		r.hit(who, r.blow(who, "giant_marble", [3]float64{}, 0, r.now))
		pass(r.Server, 0.6)
		if !r.foe.parts.rides {
			t.Fatal("the creature did not ride")
		}
		r.knockDown(who, r.now)
		if r.foe.parts.rides || slices.ContainsFunc(r.parts.waves, func(w *sweep) bool { return w.mix != "" }) {
			t.Error("the fallen keeper's mixed wave carried on")
		}
	})
}

// A straw keeper more moves no creature's ID: it is the way the creature
// wanders, and a new mix would change every fight.
func TestStrawKeepersTakeNoIDs(t *testing.T) {
	t.Parallel()
	r := playMix(t)
	was := r.lastID
	r.openStraws()
	if got := r.lastID - was; got != strawIDsOnce {
		t.Errorf("%d IDs gone, want %d", got, strawIDsOnce)
	}
	for i, o := range r.mixes.straws {
		if o.said.ID != strawIDs+i {
			t.Errorf("straw keeper %d has ID %d", i, o.said.ID)
		}
	}
}
