package server

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The mixes (#484) with every Twist and mastery of the starter weapons
// (#481, #482): a mix finds a skill by its id, and what a Twist makes of the
// skill's shape is met as it is.

// pick gives a keeper the Twist or the mastery with an id, beside those
// they have.
func (r *mixRun) pick(p *player, id string) {
	r.t.Helper()
	f := p.char.Hand
	for at := range progress.TwistMastery + 1 {
		for i, c := range combat.Of(f).Choices(at) {
			if c.ID != id {
				continue
			}
			if tw := &p.char.Weapons[f].Twists; at == progress.TwistMastery {
				tw.Mastery = uint8(i + 1)
			} else {
				tw.Picks[at] = uint8(i + 1)
			}
			return
		}
	}
	r.t.Fatalf("no Twist %q", id)
}

// twistsOf gives the ids of the choices that change a skill, and "" for the
// skill as it is.
func twistsOf(f progress.Type, skill string) []string {
	out, w := []string{""}, combat.Of(f)
	for at := range progress.TwistMastery + 1 {
		for _, c := range w.Choices(at) {
			if w.Pick(c.Skill).ID == skill {
				out = append(out, c.ID)
			}
		}
	}
	return out
}

// keeperOf gives who holds a weapon type. A later one (#469) is lent to Dan
// until the next clean, and a second one to Bob.
func (r *mixRun) keeperOf(f progress.Type) *player {
	if f >= progress.Basics {
		p := r.dan
		if p.char.Hand >= progress.Basics && p.char.Hand != f {
			p = r.bob
		}
		p.char.Hand = f
		w := &p.char.Weapons[f]
		w.Unlocked, w.Level, w.Twists = true, progress.MaxLevel, progress.Twists{}
		return p
	}
	return []*player{r.ann, r.bob, r.cat, r.dan}[f]
}

// clean takes away all that was cast, and puts everyone back.
func (r *mixRun) clean() {
	r.spots, r.shots, r.burns, r.parts, r.mixes.casts, r.mixes.blankets = nil, nil, nil, parts{at: r.now}, nil, nil
	r.mixes.later, r.mixes.herb = mixesLater{}, mixesHerb{}
	for i, p := range []*player{r.ann, r.bob, r.cat, r.dan} {
		p.char.Weapons[p.char.Hand].Twists = progress.Twists{}
		p.char.Hand = progress.Type(i)
		p.parts, p.blows, p.ward, p.wardUntil, p.health = keeperParts{}, nil, 0, 0, p.most()
		r.put(p, -8, -3+2*float64(i))
	}
	for i, o := range r.spar.foes {
		o.health, o.parts, o.pinUntil, o.brain.ready = 1000, thingParts{}, 0, r.now+600
		o.pos = [3]float64{proto.SparX - 6 + 2*float64(i), o.pos[1], proto.SparZ + 11}
	}
	r.hush()
}

// Every mix comes of its two skills with every Twist of the one and of the
// other, once for a cast, and uses the ground up as ever.
func TestEveryMixWorksWithEveryTwist(t *testing.T) {
	t.Parallel()
	r := playMix(t) // one land for them all: each cast starts from a clean one
	for _, m := range combat.BuiltMixes() {
		ff, _ := progress.TypeByID(m.First.Weapon)
		sf, _ := progress.TypeByID(m.Second.Weapon)
		for _, first := range m.First.Skills {
			for _, second := range m.Second.Skills {
				for _, a := range twistsOf(ff, first) {
					for _, b := range twistsOf(sf, second) {
						r.clean()
						who, with := r.keeperOf(sf), r.keeperOf(ff)
						if a != "" {
							r.pick(with, a)
						}
						if b != "" {
							r.pick(who, b)
						}
						id := second
						if id == combat.MixBasic {
							id = ""
						}
						hit := r.blow(who, id, r.at(0, 0), 0, 0)
						at := -1.0 // beside its middle, but a shot flies to it
						if hit.skill.Shot != nil {
							at = -8
						}
						if sp := r.blow(with, first, r.at(0, 0), 0, 0).skill.Spot; sp != nil && (sp.Strip != nil || sp.AtSelf) {
							r.put(with, 0, 0)
						}
						if m.Tuck != nil {
							r.foe.pos = r.at(0.5, 0)
						}
						if m.Mend > 0 || m.Lids != nil {
							r.put(r.cat, 6, 0)
							r.cat.health = 10
						}
						r.put(who, at, 0)
						if m.Within > 0 {
							r.hit(with, r.blow(with, first, r.at(0, 0), 0, r.now))
							pass(r.Server, 0.5)
							r.strikeWith(who, second, r.at(0, 0))
						} else if m.Longer > 0 { // decided as the key is pressed
							r.lay(with, first, r.at(0, 0))
							r.strikeWith(who, second, r.at(0, 0))
						} else {
							if sk := r.blow(with, first, r.at(0, 0), 0, 0).skill; sk.Raise != nil && sk.Raise.Ahead > 0 {
								r.put(with, -sk.Raise.Ahead, 0)
							} else if sk.Raise != nil && sk.Raise.Ring {
								r.put(with, -sk.Raise.Radius, 0)
							}
							r.lay(with, first, r.at(0, 0))
							if m.Tuck != nil {
								pass(r.Server, 0.6) // the bell has rung
							}
							hit = r.blow(who, id, r.at(0, 0), 0, r.now)
							r.hit(who, hit)
						}
						pass(r.Server, 1.2)
						ids, all := r.told(r.dan)
						if !slices.Equal(ids, []string{m.ID}) {
							t.Errorf("%s with %q and %q: mixes %v", m.ID, a, b, ids)
						}
						used := slices.ContainsFunc(of[proto.SpotEnded](all), func(e proto.SpotEnded) bool { return e.Why == proto.SpotUsed })
						if m.Roll != nil && m.Roll.Harm > 0 { // a pillar is no Spot
							used = len(of[proto.LaidGone](all)) == 1
						}
						if used != m.UsesUp() {
							t.Errorf("%s with %q and %q: used up %v", m.ID, a, b, used)
						}
						if l := m.Lids; l != nil && r.cat.health < 10+l.Mend {
							t.Errorf("%s with %q and %q: Cat has %d", m.ID, a, b, r.cat.health)
						}
						if m.Mend > 0 && r.cat.health < 10+m.Mend {
							t.Errorf("%s with %q and %q: Cat has %d", m.ID, a, b, r.cat.health)
						}
					}
				}
			}
		}
	}
}

// Three turns are one cast: through three fires it mixes once. A fire laid
// after its first turn is met by the next.
func TestASpinningTopMixesOnce(t *testing.T) {
	t.Parallel()
	r := playMix(t)
	r.pick(r.ann, "spinning_top")
	for _, dx := range []float64{-3, -2, -1} {
		r.lay(r.cat, "burning_ground", r.at(dx, 0))
	}
	r.ann.blows = append(r.ann.blows, r.blow(r.ann, "spin_slash", [3]float64{}, 0, r.now+0.01))
	pass(r.Server, 1.2)
	if ids, _ := r.told(r.dan); !slices.Equal(ids, []string{"fire_whirl"}) || len(r.spots) != 2 {
		t.Errorf("mixes %v, %d fires left, want one and 2", ids, len(r.spots))
	}

	r = playMix(t)
	r.pick(r.ann, "spinning_top")
	r.ann.blows = append(r.ann.blows, r.blow(r.ann, "spin_slash", [3]float64{}, 0, r.now+0.01))
	pass(r.Server, 0.1)
	r.lay(r.cat, "burning_ground", r.at(-1, 0))
	pass(r.Server, 1)
	r.wantMix("fire_whirl", r.ann, r.cat)
}

// The second slam of an Aftershock lands past the first, and meets a line
// that the first did not. It is the same cast.
func TestAnAftershockShovesTheFire(t *testing.T) {
	t.Parallel()
	r := playMix(t)
	r.pick(r.ann, "aftershock")
	r.foe.pos = r.at(8, 0)
	r.put(r.ann, -5, 0)
	slam := r.blow(r.ann, "shield_slam", [3]float64{}, 0, r.now)
	r.put(r.cat, -5+slam.reach+1, 0)
	r.lay(r.cat, "flame_line", [3]float64{})
	r.hit(r.ann, slam)
	if ids, _ := r.told(r.ann); len(ids) != 0 {
		t.Fatalf("the first slam reached it: %v", ids)
	}
	pass(r.Server, 0.6)
	r.wantMix("rolling_fire", r.ann, r.cat)
}

// The Whole Keep meets a line as far as it reaches.
func TestTheWholeKeepShovesTheFireFromAfar(t *testing.T) {
	t.Parallel()
	for id, want := range map[string]int{"": 0, "the_whole_keep": 1} {
		r := playMix(t)
		if id != "" {
			r.pick(r.ann, id)
		}
		r.put(r.ann, -5, 0)
		r.put(r.cat, 2, 3.2) // its line begins 7 blocks ahead, 3.2 to the side
		r.lay(r.cat, "flame_line", [3]float64{})
		r.hit(r.ann, r.blow(r.ann, "shield_slam", [3]float64{}, 0, r.now))
		if ids, _ := r.told(r.dan); len(ids) != want {
			t.Errorf("%q: mixes %v", id, ids)
		}
	}
}

// A Snowball that has landed rolls through a cloud, and it pops.
func TestASnowballRollsIntoTheCloud(t *testing.T) {
	t.Parallel()
	r := playMix(t)
	r.pick(r.cat, "snowball_effect")
	r.put(r.cat, -8, 0)
	r.lay(r.dan, "drowsy_smoke", r.at(6, 0))
	r.hit(r.cat, r.blow(r.cat, "fireball", [3]float64{}, 0, r.now))
	pass(r.Server, 0.3) // it hit foe, and rolls
	if ids, _ := r.told(r.dan); len(ids) != 0 || len(r.parts.ember.balls) != 1 {
		t.Fatalf("mixes %v and %d balls before the cloud", ids, len(r.parts.ember.balls))
	}
	pass(r.Server, 1)
	r.wantMix("pop_goes_the_cloud", r.cat, r.dan)
}

// The little balls of a split one are its cast: they do not pop a second
// cloud, and one of them pops the cloud the big one never came to.
func TestLittleFiresAreOneCast(t *testing.T) {
	t.Parallel()
	for _, both := range []bool{true, false} {
		r := playMix(t)
		r.pick(r.cat, "three_little_fires")
		r.put(r.cat, -8, 0)
		r.spar.foes[1].pos = r.at(5, 0)
		if both {
			r.lay(r.dan, "drowsy_smoke", r.at(-4, 0))
		}
		r.lay(r.dan, "drowsy_smoke", r.at(5, 0))
		r.hit(r.cat, r.blow(r.cat, "fireball", [3]float64{}, 0, r.now))
		pass(r.Server, 1.2)
		if ids, _ := r.told(r.dan); !slices.Equal(ids, []string{"pop_goes_the_cloud"}) {
			t.Errorf("both %v: mixes %v", both, ids)
		}
	}
}

// A Fuse that is shoved along robs nobody: who stands in the circle of its
// end, off the line, takes what the end would have given.
func TestAShovedFuseRobsNobody(t *testing.T) {
	t.Parallel()
	r := playMix(t)
	r.pick(r.cat, "fuse")
	r.put(r.cat, -4, 0)
	r.put(r.ann, -4, 0)
	r.foe.pos = r.at(2, 2.6) // 6 along, beside the line
	g := r.lay(r.cat, "flame_line", [3]float64{})
	want := g.skill.Spot.End.Harm
	r.hit(r.ann, r.blow(r.ann, "shield_slam", [3]float64{}, 0, r.now))
	pass(r.Server, 1.5)
	r.wantMix("rolling_fire", r.ann, r.cat)
	if got := hurtBy(r.foe); got != want {
		t.Errorf("it took %d, want %d", got, want)
	}
}

// An arrow on its way home is still the arrow: a fire laid behind it turns
// it to gold, and the games are told that it still flies home.
func TestABoomerangTurnsGoldOnItsWayHome(t *testing.T) {
	t.Parallel()
	r := playMix(t)
	r.pick(r.bob, "boomerangs")
	r.hit(r.bob, r.blow(r.bob, "triple_shot", [3]float64{}, 0, r.now))
	pass(r.Server, 0.3)
	i := slices.IndexFunc(r.shots, func(f *shot) bool { return f.home != nil })
	if i < 0 {
		t.Fatal("no arrow is on its way home")
	}
	id := r.shots[i].id
	r.lay(r.cat, "burning_ground", r.at(-5, 0))
	r.hush()
	pass(r.Server, 1.5)
	all := r.wantMix("golden_arrow", r.bob, r.cat)
	var gold, home, caught bool
	for _, e := range all {
		switch e := e.(type) {
		case proto.Shot:
			gold = gold || e.ID == id && e.Mix == "golden_arrow"
		case proto.ShotTurned:
			home = home || gold && e.ID == id && e.How == proto.ShotReturns
			caught = caught || home && e.ID == id && e.How == proto.ShotCaught
		}
	}
	if !caught {
		t.Errorf("gold %v, home %v, caught %v", gold, home, caught)
	}
}

// One of a Fan of Five's arrows turns to a hurt friend between two of them
// too, and is no fan's arrow any more.
func TestAFanOfFiveDeliversBetweenItsArrows(t *testing.T) {
	t.Parallel()
	r := playMix(t)
	r.pick(r.bob, "fan_of_five")
	r.foe.pos = r.at(0, 9)
	sin, cos := math.Sincos(7 * math.Pi / 180)
	r.put(r.cat, -8+14*cos, 14*sin)
	r.cat.health = 10
	r.lay(r.dan, "ring_of_embers", r.at(-6, 0))
	r.hit(r.bob, r.blow(r.bob, "triple_shot", [3]float64{}, 0, r.now))
	pass(r.Server, 0.9)
	all := r.wantMix("special_delivery", r.bob, r.dan)
	if r.cat.health < 22 {
		t.Errorf("Cat has %d, want 22 or more", r.cat.health)
	}
	for _, e := range of[proto.Shot](all) {
		if e.Mix != "" && e.Twist != 0 {
			t.Errorf("an arrow that mends is told with a Twist: %+v", e)
		}
	}
}

// A flock that comes back off a wall gives what was left to nobody twice.
func TestARicochetsFlockGivesOnce(t *testing.T) {
	t.Parallel()
	r := playMix(t)
	r.pick(r.bob, "ricochet")
	r.foe.pos = r.at(2, 0)
	r.parts.solids = append(r.parts.solids, &solid{in: r.bob.in, area: strikeOn(r.at(0, 0), 0, 5, 1, 6), height: 3, shots: combat.StopAll, from: r.now, until: r.now + 60})
	left := r.lay(r.bob, "rain_of_arrows", r.at(-3, 0)).left()
	big := r.blow(r.bob, "piercing_arrow", [3]float64{}, 0, r.now)
	r.hit(r.bob, big)
	pass(r.Server, 1.2)
	r.wantMix("flock_of_arrows", r.bob, r.bob)
	if got, want := hurtBy(r.foe), left+2*big.skill.Harm; got != want {
		t.Errorf("it took %d, want %d", got, want)
	}
}

// A ward that waits in the glow does what its Twist does when its time is
// over at last, and a glow that went to a friend keeps only theirs waiting.
func TestABlanketWithTwists(t *testing.T) {
	t.Parallel()
	r := playMix(t)
	r.pick(r.dan, "keep_warm")
	r.put(r.dan, 0, 5)
	r.lay(r.dan, "warm_glow", [3]float64{})
	r.lay(r.dan, "ember_shield", r.at(0, 5))
	pass(r.Server, 0.55)
	r.wantMix("warm_blanket", r.dan, r.dan)
	if r.dan.parts.ward.until != r.dan.wardUntil {
		t.Errorf("its end is at %v, the ward's at %v", r.dan.parts.ward.until, r.dan.wardUntil)
	}
	r.put(r.dan, 6, 5)
	pass(r.Server, 0.05)
	if r.dan.parts.ward.until != r.dan.wardUntil || !sameTime(r.dan.wardUntil, r.now+6) {
		t.Errorf("out of the glow its end is at %v, the ward's at %v, now %v", r.dan.parts.ward.until, r.dan.wardUntil, r.now)
	}
	r.dan.health = 10
	left := int(math.Round(float64(r.dan.ward) * r.dan.parts.ward.def.Mends))
	pass(r.Server, 6.1)
	if r.dan.health != 10+left || left <= 0 {
		t.Errorf("the end healed %d, want %d", r.dan.health-10, left)
	}

	r = playMix(t)
	r.pick(r.dan, "pass_it_on")
	r.put(r.dan, 0, 5)
	r.put(r.cat, 4, 5)
	r.put(r.bob, 4.5, 5)
	r.cat.health = 10
	r.lay(r.dan, "warm_glow", [3]float64{})
	pass(r.Server, 3.1)
	i := slices.IndexFunc(r.spots, func(g *spot) bool { return g.on == r.cat })
	if i < 0 {
		t.Fatal("the glow did not go to Cat")
	}
	on := r.spots[i]
	r.lay(r.dan, "ember_shield", r.at(4.2, 5))
	pass(r.Server, 0.55)
	if !sameTime(r.cat.wardUntil, on.until+6) || !(r.bob.wardUntil < on.until+5.9) {
		t.Errorf("Cat's ward until %v, Bob's until %v; her glow ends at %v", r.cat.wardUntil, r.bob.wardUntil, on.until)
	}
}

// With a Twist a skill counts for the lantern as it does without: a mix
// once for a cast, and a friend mended as mending.
func TestTwistsFillTheLanternAsTheirSkills(t *testing.T) {
	t.Parallel()
	s, r, ps, l := lanternRun(t, 2, "root_cellar", Config{})
	for i, f := range []progress.Type{progress.SwordShield, progress.FireStaff} {
		ps[i].char.Hand = f
		ps[i].char.Weapons[f].Level = progress.MaxLevel
	}
	for _, f := range r.foes { // out of reach
		f.pos[0] += 200
	}
	m := &mixRun{Server: s, t: t}
	m.pick(ps[0], "spinning_top")
	for range 3 {
		m.lay(ps[1], "burning_ground", ps[0].pos)
	}
	was := l.full
	ps[0].blows = append(ps[0].blows, m.blow(ps[0], "spin_slash", ps[0].pos, 0, s.now+0.01))
	pass(s, 1)
	if math.Abs(l.full-was-lanternMix) > 1e-9 {
		t.Errorf("three turns through three fires filled %.3f, want %.3f", l.full-was, lanternMix)
	}

	for _, id := range []string{"", "late_bloom", "walking_ring", "pass_it_on", "pocket_ember"} {
		s, r, ps, l := lanternRun(t, 2, "root_cellar", Config{})
		for _, f := range r.foes {
			f.pos[0] += 200
		}
		ps[1].char.Hand = progress.EmberCenser
		ps[1].char.Weapons[progress.EmberCenser].Level = progress.MaxLevel
		ps[0].pos = ps[1].pos
		ps[0].health = 1
		m := &mixRun{Server: s, t: t}
		skill := "ring_of_embers"
		if id != "" {
			m.pick(ps[1], id)
		}
		if id == "pass_it_on" || id == "pocket_ember" {
			skill = "warm_glow"
		}
		b := m.blow(ps[1], skill, ps[1].pos, 0, s.now)
		s.hit(ps[1], b)
		if skill == "warm_glow" { // only what the Twist gives may mend
			for _, g := range s.spots {
				g.skill = &combat.Skill{ID: g.skill.ID, Twist: g.skill.Twist, Spot: &combat.Spot{AtSelf: true, Radius: 2, Seconds: 3, Every: 0.5, Glow: g.skill.Spot.Glow, Leaves: g.skill.Spot.Leaves}}
			}
		}
		pass(s, 5.5)
		if ps[0].health <= 1 || !(l.full > 0) {
			t.Errorf("%q: health %d, and mending a friend filled %.4f", id, ps[0].health, l.full)
		}
	}
}
