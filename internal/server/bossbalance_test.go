package server

import (
	"fmt"
	"math"
	"os"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The end boss's balance (#367 part 5): progression must matter. A
// deterministic fight on the real server: the Nature Elemental thinks,
// aims, mends and changes phase as in a game, and every blow goes through
// strike and hurt (the levels, the gear, the enemy-level share and the
// glow). Only the keepers are scripted. A scripted keeper stands at its
// place round the boss, steps out of each telegraphed shape at walking
// speed (and does not attack while it walks), and uses each harm skill on
// its bar when it is ready, its basic attack between, at kidPace of a
// perfect player's rate. It never misses a dodge, so the times are a
// skilled party's: real kids are slower, and the bands leave room.
//
// To print the whole table after a change of the boss's numbers:
//
//	EMBERKEEP_BOSS_TABLE=1 go test ./internal/server/ -run TestBossBalanceTable -v

// kidPace is the share of a perfect player's rate of blows the scripted
// keepers keep: the rest is time lost looking, aiming and missing.
const kidPace = 0.7

// simStep is the sim's tick, as a host's.
const simStep = 0.05

// simWalk is a keeper's walking speed, in blocks a second
// (internal/physics).
const simWalk = 9.0

// loadout is a keeper's levels and gear for the sim: a keeper level, the
// weapon in hand at a weapon level, and a weapon piece of its line with
// damage percent more harm (0: the starting common weapon).
type loadout struct {
	keeper, weapon, damage int
}

var (
	// fresh is a new keeper: level 1, a level 1 weapon, common gear.
	fresh = loadout{1, 1, 0}
	// expected is a keeper at the end dungeon's level band (9 to 10)
	// after a normal path: keeper level 9, the weapon they played most at
	// 9, and an uncommon weapon (10 to 15% damage in data/gear/gear.json).
	expected = loadout{9, 9, 12}
	// swapped is a levelled keeper with a weapon they never played.
	swapped = loadout{9, 1, 0}
)

// starters are the four weapon families, one for each keeper of a party.
var starters = []progress.Type{progress.SwordShield, progress.Bow, progress.FireStaff, progress.EmberCenser}

// simKeeper is one scripted keeper.
type simKeeper struct {
	who   int
	p     *player
	f     progress.Type
	angle float64                       // where round the boss it stands
	ready [combat.MaxSkills + 2]float64 // when each skill place is ready again
	busy  float64                       // when its last blow is over
	step  int                           // the sword's combo step next
	t0    float64                       // when the sword's combo started
	dodge [3]float64                    // the safe spot it walks to
	from  float64                       // the boss attack it dodges, by its start
}

// fightResult is how a fight went.
type fightResult struct {
	won     bool
	seconds float64
	left    float64 // the boss's health left, as a share, when not won
}

func (r fightResult) String() string {
	if r.won {
		return "won in " + clock(r.seconds)
	}
	return fmt.Sprintf("not won in %s (%.0f%% left)", clock(r.seconds), 100*r.left)
}

func clock(secs float64) string {
	s := int(math.Round(secs))
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

// fightBoss fights the end boss with a party, one loadout and weapon
// family each, for at most limit seconds. With roots the keepers break
// the seedlings first (Root and branch), so Blossom Mending heals less;
// else they leave them.
func fightBoss(t *testing.T, kits []loadout, families []progress.Type, roots bool, limit float64) fightResult {
	t.Helper()
	return fightBossFrom(t, 0, kits, families, roots, limit)
}

// bossPlaces are how far round the boss one keeper starts, in the tests that
// take the mean of a few fights: one fight alone hangs on where they stand.
var bossPlaces = []float64{-0.4, 0, 0.4}

// fightBossFrom is fightBoss with everybody so far round the boss.
func fightBossFrom(t *testing.T, turn float64, kits []loadout, families []progress.Type, roots bool, limit float64) fightResult {
	t.Helper()
	s, who := partyOfN(t, len(kits), Config{OpenEnd: true, SkipTo: 99})
	var ks []*simKeeper
	for i, w := range who {
		p := s.at(w)
		f := families[i]
		p.char.Hand = f
		p.char.Level = kits[i].keeper
		p.char.Weapons[f].Unlocked, p.char.Weapons[f].Level = true, kits[i].weapon
		if d := kits[i].damage; d > 0 {
			p.kit.Pieces = append(p.kit.Pieces, gear.Piece{ID: 9000, Slot: loot.MainHand, Rarity: loot.Uncommon, Line: gear.LineOf(f), Numbers: loot.Numbers{Attack: d}})
			p.kit.Worn[loot.MainHand] = 9000
		}
		s.levelHealth(p)
		// Spread round the front of the boss: the way in is to its -z.
		off := []float64{0, -0.7, 0.7, 1.4}[i]
		ks = append(ks, &simKeeper{who: w, p: p, f: f, angle: -math.Pi/2 + off + turn, from: -1})
	}
	r := goDungeon(t, s, who[0], garden)
	pass(s, dungeonBanner+sparCue+0.1)
	if r.delve.boss == nil {
		t.Fatal("no boss")
	}
	bf := r.delve.boss
	boss := bf.t
	for _, k := range ks {
		s.Handle(k.who, proto.Stance{Fighting: true})
	}
	start := s.now
	for s.now-start < limit {
		if boss.health <= 0 || r.delve.boss == nil {
			return fightResult{won: true, seconds: s.now - start}
		}
		for _, k := range ks {
			simAct(s, k, r, bf, roots)
			s.Events(k.who)
		}
		s.Tick(simStep)
	}
	return fightResult{seconds: s.now - start, left: float64(boss.health) / float64(boss.most)}
}

// simAct is a scripted keeper's turn: step out of a shape on the way,
// else go to its place, else strike.
func simAct(s *Server, k *simKeeper, r *run, bf *bossFight, roots bool) {
	p := k.p
	if p.down || !r.has(p) {
		k.step = 0
		return
	}
	target := bf.t
	if roots && len(bf.seedlings) > 0 {
		target = nearestThing(bf.seedlings, p.pos)
	}
	b := bf.t.brain
	danger := b.attack != nil && s.now < b.hitAt()
	goal := homeOf(k, r, target)
	switch {
	case danger && (b.inside(p.pos, physics.HalfWidth) || k.from == b.start):
		if k.from != b.start {
			k.from = b.start
			k.dodge = safeFrom(r, b, p.pos)
		}
		goal = k.dodge
	case danger && b.inside(goal, physics.HalfWidth):
		goal = p.pos // wait where it is safe
	}
	if flat(goal, p.pos) > 0.05 {
		walkToward(s, k, goal, target)
		k.step = 0 // walking breaks the combo
		return
	}
	if s.now >= k.busy {
		simStrike(s, k, target)
	}
}

// homeOf gives where a keeper stands to fight a target: a melee keeper
// close, the others back, at its angle round the boss.
func homeOf(k *simKeeper, r *run, target *thing) [3]float64 {
	dist := 9.0
	if k.f == progress.SwordShield {
		dist = target.girth + 1.5
	}
	place := r.delve.lay.Rooms[r.delve.room]
	at := target.pos
	ang := k.angle
	if target.kind == proto.Seedling {
		// Stand between the seedling and the way in.
		ang = math.Atan2(place.Lo[1]-at[2], (place.Lo[0]+place.Hi[0])/2-at[0])
		dist = min(dist, 5)
	}
	return place.Keep([3]float64{at[0] + dist*math.Cos(ang), at[1], at[2] + dist*math.Sin(ang)}, 0.6)
}

// safeFrom gives the nearest ground outside every shape of the boss's
// attack, and clear of its body.
func safeFrom(r *run, b *brain, from [3]float64) [3]float64 {
	place := r.delve.lay.Rooms[r.delve.room]
	best, bestD := from, math.Inf(1)
	for x := place.Lo[0] + 0.75; x < place.Hi[0]-0.5; x += 0.25 {
		for z := place.Lo[1] + 0.75; z < place.Hi[1]-0.5; z += 0.25 {
			c := [3]float64{x, from[1], z}
			d := flat(c, from)
			if d >= bestD || b.inside(c, physics.HalfWidth+0.1) || flat(c, b.boss.t.pos) < b.boss.t.girth+physics.HalfWidth+0.2 {
				continue
			}
			best, bestD = c, d
		}
	}
	return best
}

// walkToward moves a keeper a tick's walk toward a spot, facing a target.
func walkToward(s *Server, k *simKeeper, goal [3]float64, target *thing) {
	p := k.p
	step := simWalk * simStep
	to := goal
	if d := flat(goal, p.pos); d > step {
		to = [3]float64{p.pos[0] + (goal[0]-p.pos[0])*step/d, goal[1], p.pos[2] + (goal[2]-p.pos[2])*step/d}
	}
	yaw := math.Atan2(target.pos[2]-to[2], target.pos[0]-to[0])
	s.Handle(k.who, proto.Moved{Pos: to, Yaw: yaw, Aim: yaw})
}

// nearestThing gives the thing nearest a spot.
func nearestThing(ts []*thing, at [3]float64) *thing {
	var best *thing
	for _, t := range ts {
		if best == nil || flat(t.pos, at) < flat(best.pos, at) {
			best = t
		}
	}
	return best
}

// simStrike is a keeper's next blow at a target: a harm skill on its bar
// that is ready, else its basic attack. Each blow keeps it busy for its
// clip, and longer at kidPace.
func simStrike(s *Server, k *simKeeper, target *thing) {
	p := k.p
	w := combat.Of(k.f)
	yaw := math.Atan2(target.pos[2]-p.pos[2], target.pos[0]-p.pos[0])
	slow := 1 / kidPace
	if k.step == 0 {
		for n := 1; n <= len(w.Skills); n++ {
			sk := w.Pick(n)
			switch {
			case sk.Harm <= 0 && (sk.Spot == nil || sk.Spot.FirstHarm <= 0) || sk.Move != nil || !s.onBar(p, n) || s.now < k.ready[n]:
				continue
			case sk.Spot != nil && sk.Spot.Range > 0 && flat(target.pos, p.pos) > sk.Spot.Range:
				continue
			case sk.Around > 0 && flat(target.pos, p.pos) > sk.Around+target.girth:
				continue
			}
			s.robotStrikes(k.who, proto.Strike{Skill: n, Yaw: yaw, Point: target.pos})
			k.ready[n] = s.now + sk.Wait
			k.busy = s.now + sk.Act.Length()*slow
			return
		}
	}
	switch {
	case w.Back.Act != nil: // the sword's combo: slash, slash up, finisher
		f := fluidity.Tuned()
		if k.step == 0 {
			k.t0 = s.now
		}
		s.robotStrikes(k.who, proto.Strike{Skill: 0, Combo: k.step, At: int(f.StepStartMS(k.step)), Yaw: yaw})
		k.step++
		if k.step < 3 {
			k.busy = k.t0 + f.StepStartMS(k.step)/1000
			return
		}
		k.step = 0
		k.busy = k.t0 + pose.Combo.Length()*slow
	case w.Basic.Draw != nil: // the Bow: a full draw, then loose
		d := w.Basic.Draw.Full
		s.robotStrikes(k.who, proto.Strike{Skill: 0, Yaw: yaw, Draw: int(d * 1000)})
		k.busy = s.now + (d+w.Basic.Act.Length()-w.Basic.Act.WindUp)*slow
	default:
		s.robotStrikes(k.who, proto.Strike{Skill: 0, Yaw: yaw})
		k.busy = s.now + w.Basic.Act.Length()*slow
	}
}

// crew gives n keepers with one loadout.
func crew(n int, l loadout) []loadout {
	out := make([]loadout, n)
	for i := range out {
		out[i] = l
	}
	return out
}

// The bands of #367 part 5. A fresh party cannot realistically win: even
// four fresh keepers who break the seedlings and never miss a dodge need
// more than freshLimit. A party at the level band wins in about 2 to 3
// minutes, one keeper alone not much later, and a levelled parent still
// carries three fresh children. A levelled keeper with a weapon they
// never played is much slower: weapon levels and skills matter.
const (
	freshLimit   = 10 * 60.0
	partyFastest = 90.0
	partySlowest = 3 * 60.0
	soloSlowest  = 3*60.0 + 30 // Sword & Shield, Bow, Fire Staff
	censerSolo   = 5 * 60.0    // the support weapon alone is the slowest
	carryLimit   = 8 * 60.0
	swapSlower   = 1.4
)

func TestTheEndBossNeedsLevelledKeepers(t *testing.T) {
	t.Parallel()
	for _, n := range []int{1, 2, 4} {
		if got := fightBoss(t, crew(n, fresh), starters[:n], true, freshLimit); got.won {
			t.Errorf("%d fresh keepers: %v, want no win within %s", n, got, clock(freshLimit))
		}
	}
	for _, n := range []int{2, 4} {
		got := fightBoss(t, crew(n, expected), starters[:n], false, freshLimit)
		if !got.won || got.seconds < partyFastest || got.seconds > partySlowest {
			t.Errorf("%d keepers at the level band: %v, want a win in %s to %s", n, got, clock(partyFastest), clock(partySlowest))
		}
	}
	var sword fightResult
	for _, f := range starters {
		got := fightBoss(t, crew(1, expected), []progress.Type{f}, false, freshLimit)
		most := soloSlowest
		if f == progress.EmberCenser {
			most = censerSolo
		}
		if !got.won || got.seconds > most {
			t.Errorf("one keeper at the level band with the %s: %v, want a win within %s", f.ID(), got, clock(most))
		}
		if f == progress.SwordShield {
			sword = got
		}
	}
	if got := fightBoss(t, crew(1, swapped), starters[:1], true, freshLimit); got.won && got.seconds < swapSlower*sword.seconds {
		t.Errorf("a level 9 keeper with a level 1 sword: %v, want at least %.1f times the levelled sword's %s", got, swapSlower, clock(sword.seconds))
	}
	if got := fightBoss(t, []loadout{expected, fresh, fresh, fresh}, starters, true, freshLimit); !got.won || got.seconds > carryLimit {
		t.Errorf("one levelled keeper with three fresh ones: %v, want a win within %s", got, clock(carryLimit))
	}
}

// No attack of the end boss downs a keeper at once: a fresh keeper takes
// at least four hits of its hardest attack, and one at the level band at
// least five, before any armour.
func TestNoEndBossAttackDownsAKeeperAtOnce(t *testing.T) {
	t.Parallel()
	tune := progress.Built()
	hardest := 0
	for _, p := range s0().End.Boss.Attacks {
		hardest = max(hardest, p.Harm)
	}
	for _, c := range []struct {
		l    loadout
		hits int
	}{{fresh, 4}, {expected, 5}} {
		most := playerMost + tune.Health(c.l.keeper)
		if got := (most + hardest - 1) / hardest; got < c.hits {
			t.Errorf("a keeper level %d with %d health is down in %d hits of %d, want at least %d", c.l.keeper, most, got, hardest, c.hits)
		}
	}
}

// TestBossBalanceTable prints the time to beat the end boss for parties
// of each size at several levels, for tuning (#367 part 5). It runs only
// with EMBERKEEP_BOSS_TABLE set: it takes about two minutes.
func TestBossBalanceTable(t *testing.T) {
	t.Parallel()
	if os.Getenv("EMBERKEEP_BOSS_TABLE") == "" {
		t.Skip("set EMBERKEEP_BOSS_TABLE=1 to print the table")
	}
	for _, lv := range []int{1, 6, 7, 8, 9, 10} {
		l := loadout{lv, lv, 0}
		if lv >= 9 {
			l.damage = expected.damage
		}
		for _, n := range []int{1, 2, 4} {
			leave := fightBoss(t, crew(n, l), starters[:n], false, 15*60)
			roots := fightBoss(t, crew(n, l), starters[:n], true, 15*60)
			t.Logf("keeper and weapon level %2d, %d keepers: seedlings left %v; broken first %v", lv, n, leave, roots)
		}
	}
	for _, f := range starters {
		t.Logf("one keeper at the level band with the %s: %v", f.ID(), fightBoss(t, crew(1, expected), []progress.Type{f}, false, 15*60))
	}
	t.Logf("a level 9 keeper with a level 1 sword: %v", fightBoss(t, crew(1, swapped), starters[:1], true, 15*60))
	t.Logf("one levelled keeper and three fresh: %v", fightBoss(t, []loadout{expected, fresh, fresh, fresh}, starters, true, 15*60))
}

// robotStrikes is a robot's Strike with the reticle on the middle of the foe
// it faces most nearly, as a player who aims (#505), or level ahead with none.
func (s *Server) robotStrikes(who int, r proto.Strike) {
	p := s.players[who-1]
	from := chest(p.pos)
	r.Target = along(from, combat.WayTo(r.Yaw, 0), 20)
	best := math.Inf(1)
	for _, t := range s.things {
		if !s.mayHurt(p, t, s.now) {
			continue
		}
		off := math.Abs(math.Remainder(math.Atan2(t.pos[2]-from[2], t.pos[0]-from[0])-r.Yaw, 2*math.Pi))
		// Of two in one line it is the nearer.
		if off += flat(t.pos, from) * 1e-6; off < min(best, 20*math.Pi/180) {
			r.Target, best = chest(t.pos), off
		}
	}
	s.Handle(who, r)
}
