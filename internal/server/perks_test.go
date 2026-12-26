package server

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// wearPerk puts a piece with a perk on a keeper in each of some slots.
func wearPerk(t *testing.T, s *Server, p *player, perk string, slots ...loot.Slot) {
	t.Helper()
	for _, slot := range slots {
		it, ok := loot.Built().Piece(slot, loot.BogHide, loot.Rare, progress.NoWeapon)
		if !ok {
			t.Fatalf("no %s", slot.ID())
		}
		it.Perk = perk
		kit, f, err := p.kit.Take(s.gearTuning(), it, true)
		if err != nil {
			t.Fatal(err)
		}
		if p.kit, err = kit.Equip(f.Pieces[0].ID); err != nil {
			t.Fatal(err)
		}
	}
}

// perkFight is a fight at a site of the bog: the keepers stand together at its
// edge, and its creatures stand where the test puts them until time passes.
func perkFight(t *testing.T, names ...string) (*Server, []*player, []*client, []*thing) {
	t.Helper()
	s := bogServer(t, max(2, len(names)), encounter.Pocket)
	pk := s.packs.pockets[0]
	var ps []*player
	var cs []*client
	for _, n := range names {
		c := join(t, s, n)
		if len(cs) == 0 {
			approach(t, s, c, pk)
		}
		stepTo(s, c, offEdge(s, pk, -3))
		ps, cs = append(ps, s.at(c.who)), append(cs, c)
	}
	pass(s, 0.05)
	var foes []*thing
	for _, sl := range pk.slots {
		if sl.thing != nil && !sl.thing.heavy() {
			foes = append(foes, sl.thing)
		}
	}
	if len(foes) < 2 {
		t.Fatalf("%d light creatures are out", len(foes))
	}
	for _, p := range ps {
		if !foes[0].run.has(p) {
			t.Fatalf("%s is not in the fight", p.name)
		}
	}
	s.now += 3 // all have come out
	for i, f := range foes {
		f.health, f.most, f.level = 1000, 1000, ps[0].char.Level
		f.pos = [3]float64{ps[0].pos[0] - 2 - 2*float64(i), ps[0].pos[1], ps[0].pos[2]}
	}
	return s, ps, cs, foes
}

// lands lets sparks and thorns land, and nothing else happen.
func lands(s *Server) {
	s.now += loot.Built().PerkNumbers.WarmSpark.Flight
	s.tickPerks()
}

func bites(f *thing) { f.brain.attack = &creature.Attack{Harm: 10} }

func TestBigShove(t *testing.T) {
	t.Parallel()
	n := loot.Built().PerkNumbers.BigShove
	push := func(harm int, before func(*Server, *player, *thing)) float64 {
		s, ps, _, foes := perkFight(t, "Ann")
		f := foes[0]
		f.most, f.health = 100, 100
		wearPerk(t, s, ps[0], loot.BigShove, loot.Ring, loot.Helm)
		if before != nil {
			before(s, ps[0], f)
		}
		was := f.pos
		s.hurtBy(ps[0], f, harm, s.now, proto.CauseBlow)
		s.hurtBy(ps[0], f, harm, s.now, proto.CauseBlow) // it rests
		if f.pos[0] > was[0]+1e-9 {
			t.Error("it was pulled to the keeper")
		}
		return flat(was, f.pos)
	}
	foesAway := func(s *Server, _ *player, f *thing) {
		for _, o := range f.run.foes {
			if o != f {
				o.pos[2] += 8
			}
		}
	}
	if d := push(40, foesAway); !near(d, n.Blocks) {
		t.Errorf("a big hit pushed %v blocks, want %v: once, for two pieces and two hits", d, n.Blocks)
	}
	if d := push(10, foesAway); d != 0 {
		t.Errorf("a small hit pushed %v blocks", d)
	}
	if d := push(40, func(s *Server, p *player, f *thing) { foesAway(s, p, f); p.kit.Pieces = nil }); d != 0 {
		t.Errorf("a big hit without the perk pushed %v blocks", d)
	}
	if d := push(40, func(s *Server, p *player, f *thing) { foesAway(s, p, f); f.loot = gear.FromStrongEnemy }); d != 0 {
		t.Errorf("a leader was pushed %v blocks", d)
	}
	wall := func(s *Server, p *player, f *thing) {
		foesAway(s, p, f)
		x, y, z := int(f.pos[0])-1, int(f.pos[1]), int(f.pos[2])
		if f.pos[0] < 0 {
			x--
		}
		for dz := -3; dz <= 3; dz++ {
			for up := range 4 {
				s.world.Set(x, y+up, z+dz, world.Stone)
			}
		}
	}
	if d := push(40, wall); d >= 1 {
		t.Errorf("a creature was pushed %v blocks, into a wall less than 1 away", d)
	}
}

// A site's creatures are never pushed out of its leash.
func TestBigShoveKeepsTheSite(t *testing.T) {
	t.Parallel()
	s, ps, _, foes := perkFight(t, "Ann")
	wearPerk(t, s, ps[0], loot.BigShove, loot.Ring)
	f, pk := foes[0], s.packs.pockets[0]
	for range 40 {
		ps[0].pos = [3]float64{f.pos[0] - 1, f.pos[1], f.pos[2]} // always toward the edge
		f.health = f.most
		s.hurtBy(ps[0], f, f.most/2, s.now, proto.CauseBlow)
		s.now += loot.Built().PerkNumbers.BigShove.Rest
		if !pk.holds(f.pos, pk.leash()+leashSlip) {
			t.Fatalf("it was pushed out of its site to %v", f.pos)
		}
	}
}

func TestHeavyCreaturesAreNotPushed(t *testing.T) {
	t.Parallel()
	for kind, m := range manners {
		if f := (&thing{kind: kind, brain: &brain{}}); (m.big || m.rooted) && !f.heavy() {
			t.Errorf("kind %d is big or rooted and can be pushed", kind)
		}
	}
	for _, from := range []gear.Source{gear.FromStrongEnemy, gear.FromBoss, gear.FromEndBoss} {
		if !(&thing{brain: &brain{}, loot: from}).heavy() {
			t.Errorf("one that drops as %v can be pushed", from)
		}
	}
}

func TestWarmSpark(t *testing.T) {
	t.Parallel()
	n := loot.Built().PerkNumbers.WarmSpark
	s, ps, cs, foes := perkFight(t, "Ann")
	ann := ps[0]
	a, b := foes[0], foes[1]
	taken := func() (out []int) {
		for _, f := range foes {
			out = append(out, 1000-f.health)
			f.health = 1000
		}
		return out
	}
	s.hurtBy(ann, a, 50, s.now, proto.CauseBlow)
	lands(s)
	if got := taken(); got[1] != 0 {
		t.Fatalf("without the perk another creature took %d", got[1])
	}
	wearPerk(t, s, ann, loot.WarmSpark, loot.Ring, loot.Helm)
	s.Events(cs[0].who)
	hit := s.against(ann, a, 50)
	s.hurtBy(ann, a, 50, s.now, proto.CauseBlow)
	s.hurtBy(ann, a, 50, s.now, proto.CauseBlow) // one spark in each rest
	if b.health != 1000 {
		t.Error("the spark landed at once")
	}
	lands(s)
	want := s.against(ann, b, shareOf(50, n.HarmShare))
	got := taken()
	if got[0] != 2*hit || got[1] != want {
		t.Errorf("the hit took %d and the spark %d, want %d and %d: one spark, for two pieces", got[0], got[1], 2*hit, want)
	}
	for i, h := range got[2:] {
		if h != 0 {
			t.Errorf("creature %d took %d of a spark at the nearest", i+2, h)
		}
	}
	all := s.Events(cs[0].who)
	if e := eventsOf[proto.PerkSpark](all); len(e) != 1 || e[0].From != a.id || e[0].To != b.id || e[0].Who != ann.number || !near(e[0].Lands-e[0].At, n.Flight) {
		t.Errorf("told %+v", e)
	}
	var by []int
	for _, h := range eventsOf[proto.Hurt](all) {
		if h.Cause == proto.CauseSpark {
			by = append(by, h.By)
		}
	}
	if !slices.Equal(by, []int{ann.number}) {
		t.Errorf("sparks landed for %v, want the keeper's own", by)
	}

	// No spark comes of a spark, of thorns or of a burn.
	s.now += n.Rest
	for _, cause := range []int{proto.CauseSpark, proto.CauseThorns, proto.CauseBurn} {
		s.hurtBy(ann, a, 50, s.now, cause)
	}
	if len(s.perkHits) != 0 {
		t.Errorf("%d sparks came of harm that is no hit", len(s.perkHits))
	}

	// Too far, and through a wall.
	taken()
	for i, f := range foes[1:] {
		f.pos[0] = a.pos[0] - n.Blocks - 1 - float64(i)
	}
	s.hurtBy(ann, a, 50, s.now, proto.CauseShot)
	if len(s.perkHits) != 0 {
		t.Error("a spark flew too far")
	}
	b.pos[0] = a.pos[0] - 4
	x, y, z := int(a.pos[0]-2), int(a.pos[1]), int(a.pos[2])
	for dx := -1; dx <= 0; dx++ {
		for dz := -2; dz <= 2; dz++ {
			for up := range 4 {
				s.world.Set(x+dx, y+up, z+dz, world.Stone)
			}
		}
	}
	s.hurtBy(ann, a, 50, s.now, proto.CauseShot)
	if len(s.perkHits) != 0 {
		t.Error("a spark flew through a wall")
	}
}

// A spark that beats a creature is the keeper's own win, through the game's own
// tick; and one whose keeper has left lands nowhere.
func TestASparkBeatsACreature(t *testing.T) {
	t.Parallel()
	for _, stays := range []bool{true, false} {
		s, ps, cs, foes := perkFight(t, "Ann", "Bo")
		wearPerk(t, s, ps[0], loot.WarmSpark, loot.Ring)
		foes[1].health = 1
		s.hurtBy(ps[0], foes[0], 50, s.now, proto.CauseBlow)
		if !stays {
			s.Leave(cs[0].who)
		}
		pass(s, 0.3)
		if s.has(foes[1]) == stays {
			t.Errorf("the keeper stays is %v, and the creature stands is %v", stays, s.has(foes[1]))
		}
	}
}

func TestThornBounce(t *testing.T) {
	t.Parallel()
	n := loot.Built().PerkNumbers.ThornBounce
	back := func(harm int, before func(p *player, f *thing), slots ...loot.Slot) int {
		s, ps, cs, foes := perkFight(t, "Ann")
		f := foes[0]
		bites(f)
		wearPerk(t, s, ps[0], loot.ThornBounce, slots...)
		if before != nil {
			before(ps[0], f)
		}
		s.Events(cs[0].who)
		s.harm(ps[0], f, harm, s.now)
		s.tickPerks()
		for _, h := range eventsOf[proto.Hurt](s.Events(cs[0].who)) {
			if h.ID != f.id || h.By != ps[0].number || h.Cause != proto.CauseThorns {
				t.Errorf("told %+v", h)
			}
		}
		return 1000 - f.health
	}
	if got := back(20, nil); got != 0 {
		t.Errorf("without the perk %d came back", got)
	}
	one := back(20, nil, loot.OffHand)
	if one <= 0 || one > shareOf(20, n.HarmShare) {
		t.Errorf("%d came back of a hit of 20, want at most %d", one, shareOf(20, n.HarmShare))
	}
	if two := back(20, nil, loot.OffHand, loot.Helm); two != one {
		t.Errorf("two pieces gave %d back, and one %d", two, one)
	}
	if got := back(20, func(_ *player, f *thing) { f.brain.attack = &creature.Attack{Harm: 10, Lob: 1} }, loot.OffHand); got != 0 {
		t.Errorf("%d came back of a thrown attack", got)
	}
	if got := back(20, func(_ *player, f *thing) { f.pos[0] -= 8 }, loot.OffHand); got != 0 {
		t.Errorf("%d came back of an attack from far away", got)
	}
}

func TestGoodFriend(t *testing.T) {
	t.Parallel()
	n := loot.Built().PerkNumbers.GoodFriend
	// taken is what Ann takes of a hit of 20.
	taken := func(before func(s *Server, ps []*player), wearers ...int) int {
		s, ps, _, foes := perkFight(t, "Ann", "Bo", "Cy")
		bites(foes[0])
		for _, i := range wearers {
			wearPerk(t, s, ps[i], loot.GoodFriend, loot.Cape, loot.Helm)
		}
		if before != nil {
			before(s, ps)
		}
		was := ps[0].health
		s.harm(ps[0], foes[0], 20, s.now)
		return was - ps[0].health
	}
	bare := taken(nil)
	less := shareOf(bare, 1-n.LessShare)
	if less >= bare {
		t.Fatal("the share is too small to test")
	}
	if got := taken(nil, 1); got != less {
		t.Errorf("near a friend with the perk a hit takes %d, want %d of %d", got, less, bare)
	}
	if got := taken(nil, 1, 2); got != less {
		t.Errorf("near two such friends a hit takes %d, want %d", got, less)
	}
	for name, before := range map[string]func(s *Server, ps []*player){
		"far":  func(_ *Server, ps []*player) { ps[1].pos[0] += n.Blocks + 1 },
		"down": func(_ *Server, ps []*player) { ps[1].down = true },
		"bare": func(_ *Server, ps []*player) { ps[1].kit.Pieces = nil },
	} {
		if got := taken(before, 1); got != bare {
			t.Errorf("a friend who is %s: a hit takes %d, want %d", name, got, bare)
		}
	}
	// Not for oneself: what Ann's own pieces guard is all she has.
	own := taken(func(_ *Server, ps []*player) {
		for i := range ps[0].kit.Pieces {
			ps[0].kit.Pieces[i].Perk = ""
		}
	}, 0)
	if got := taken(nil, 0); got != own {
		t.Errorf("her own perk makes a hit take %d, want %d", got, own)
	}
}

func TestLuckyFinder(t *testing.T) {
	t.Parallel()
	n := loot.Built().PerkNumbers.LuckyFinder
	const many = 400
	finds := func(slots ...loot.Slot) int {
		s, all := dropServer(t, "Ann")
		s.rolls = rand.New(rand.NewPCG(3, 4))
		p := s.at(all[0].who)
		wearPerk(t, s, p, loot.LuckyFinder, slots...)
		for range many {
			s.rollDrops(p, &thing{pos: p.pos}, loot.FromBoss, loot.BogHide, 0, func(_, _, _ int) bool { return false })
		}
		return p.kit.Materials["bog_hide_moss_iron"]
	}
	none, one, two := finds(), finds(loot.Helm), finds(loot.Helm, loot.Boots, loot.Gloves)
	want := float64(none) * (1 + n.MoreShare)
	if none == 0 || float64(one) < want*0.9 || float64(one) > want*1.1 {
		t.Errorf("%d with the perk and %d without, want about %.0f", one, none, want)
	}
	if float64(two) > want*1.1 {
		t.Errorf("three pieces find %d, want no more than one's %.0f", two, want)
	}
}

// The other games are told of a keeper's lantern, and that it is off again.
func TestAFriendsLanternIsTold(t *testing.T) {
	t.Parallel()
	s, all := dropServer(t, "Ann", "Bo")
	p := s.at(all[0].who)
	s.Events(all[1].who)
	last := func() (on, told bool) {
		s.tellOutfits()
		for _, o := range eventsOf[proto.Outfit](s.Events(all[1].who)) {
			if o.Who == p.number {
				on, told = o.Lantern, true
			}
		}
		return on, told
	}
	wearPerk(t, s, p, loot.LanternLight, loot.Amulet)
	if on, told := last(); !on || !told {
		t.Errorf("worn: lantern %v, told %v", on, told)
	}
	kit, err := p.kit.TakeOff(s.gearTuning(), p.kit.Worn[loot.Amulet])
	if err != nil {
		t.Fatal(err)
	}
	p.kit = kit
	if on, told := last(); on || !told {
		t.Errorf("taken off: lantern %v, told %v", on, told)
	}
}

// obtainable gives the perks of every piece a keeper can get today: what each
// kind of drop rolls in each tier that a place gives, and what is made.
func obtainable(t *testing.T) map[string]bool {
	t.Helper()
	c := loot.Built()
	tiers := map[loot.Tier]bool{}
	for level := range 60 {
		tiers[tierOfLevel(level)] = true
	}
	for _, e := range encounter.Built() {
		if tier, ok := c.TierOf(e.Zone); ok {
			tiers[tier] = true
		}
	}
	var types []progress.Type
	for f := range progress.Types {
		types = append(types, f)
	}
	got := map[string]bool{}
	add := func(it loot.Item) {
		if it.Perk != "" {
			got[it.Perk] = true
		}
	}
	r := rand.New(rand.NewPCG(1, 604))
	for tier := range tiers {
		for _, from := range []loot.Source{loot.FromEnemy, loot.FromPackLeader, loot.FromBoss, loot.FromRaidBoss} {
			for range 4000 {
				for _, it := range c.Roll(from, tier, types, r).Items {
					add(it)
				}
			}
		}
		for slot := range loot.Slots {
			for _, f := range append(types, progress.NoWeapon) {
				if it, _, ok := c.Recipe(slot, tier, f); ok {
					add(it)
				}
			}
		}
	}
	return got
}

// Every perk that a piece can be got with does something in the game. Each has
// a proof here, or the name of the game's own test for what a client does.
func TestEveryPerkYouCanGetWorks(t *testing.T) {
	t.Parallel()
	// Each proof gives a number that is another one with the perk.
	hit := func(perk string, wearer int, f func(s *Server, ps []*player, foes []*thing) float64) func(bool) float64 {
		return func(on bool) float64 {
			s, ps, _, foes := perkFight(t, "Ann", "Bo")
			wearPerk(t, s, ps[wearer], perk, loot.Ring)
			if !on {
				ps[wearer].kit.Pieces[len(ps[wearer].kit.Pieces)-1].Perk = ""
			}
			return f(s, ps, foes)
		}
	}
	proofs := map[string]func(bool) float64{
		loot.BigShove: hit(loot.BigShove, 0, func(s *Server, ps []*player, foes []*thing) float64 {
			for _, f := range foes[1:] {
				f.pos[2] += 8
			}
			s.hurtBy(ps[0], foes[0], 900, s.now, proto.CauseBlow)
			return foes[0].pos[0]
		}),
		loot.WarmSpark: hit(loot.WarmSpark, 0, func(s *Server, ps []*player, foes []*thing) float64 {
			s.hurtBy(ps[0], foes[0], 50, s.now, proto.CauseBlow)
			lands(s)
			return float64(foes[1].health)
		}),
		loot.ThornBounce: hit(loot.ThornBounce, 0, func(s *Server, ps []*player, foes []*thing) float64 {
			bites(foes[0])
			s.harm(ps[0], foes[0], 20, s.now)
			lands(s)
			return float64(foes[0].health)
		}),
		loot.GoodFriend: hit(loot.GoodFriend, 1, func(s *Server, ps []*player, foes []*thing) float64 {
			bites(foes[0])
			s.harm(ps[0], foes[0], 20, s.now)
			return float64(ps[0].health)
		}),
		loot.SecondWind: hit(loot.SecondWind, 0, func(s *Server, ps []*player, foes []*thing) float64 {
			ps[0].health = 20
			s.defeat(foes[0], s.now)
			return float64(ps[0].health)
		}),
		loot.LuckyFinder: hit(loot.LuckyFinder, 0, func(s *Server, ps []*player, _ []*thing) float64 {
			return float64(s.luckyFinds(ps[0], 100))
		}),
		loot.LanternLight: hit(loot.LanternLight, 0, func(s *Server, ps []*player, _ []*thing) float64 {
			if ps[0].outfit(s.tuning()).Lantern {
				return 1
			}
			return 0
		}),
	}
	// What the keeper's own game does, with its test in cmd/emberkeep.
	client := map[string]string{loot.MuckWalker: "TestFPicksLootUp", loot.LanternLight: "TestLanternLight"}

	got := obtainable(t)
	if len(got) == 0 {
		t.Fatal("no piece has a perk")
	}
	for perk := range got {
		proof := proofs[perk]
		if proof == nil && client[perk] == "" {
			t.Errorf("a piece with %s can be got, and nothing shows that it works", perk)
		}
		if proof != nil && proof(true) == proof(false) {
			t.Errorf("a piece with %s can be got, and it does nothing", perk)
		}
	}
	// No attack is Heartfire breath yet, so Breath Blocker does nothing: no
	// piece with it may be got before one is.
	if got[loot.BreathBlocker] {
		t.Error("a piece with Breath Blocker can be got, and no attack is Heartfire breath")
	}
}

func TestBigShoveStopsBeforeAnotherKeeper(t *testing.T) {
	t.Parallel()
	s, ps, _, foes := perkFight(t, "Ann", "Bo")
	f := foes[0]
	for _, other := range foes[1:] {
		other.pos[2] += 8
	}
	// Bo stands between the creature and the end of the shove.
	ps[1].pos = f.pos
	ps[1].pos[0] -= 1.4
	was := f.pos
	s.bigShove(ps[0], f, f.most/2, s.now)
	if f.pos[0] >= was[0] || f.pos[0]-ps[1].pos[0] < f.girth+physics.HalfWidth-1e-9 {
		t.Fatalf("shoved from %v toward Bo at %v to %v", was, ps[1].pos, f.pos)
	}
}

// A keeper who stands right up against a creature is behind the shove, not in
// its way.
func TestBigShoveWorksUpClose(t *testing.T) {
	t.Parallel()
	s, ps, _, foes := perkFight(t, "Ann")
	f := foes[0]
	for _, other := range foes[1:] {
		other.pos[2] += 8
	}
	ps[0].pos = f.pos
	ps[0].pos[0] += 0.3 // pressed into it
	was := f.pos
	s.bigShove(ps[0], f, f.most/2, s.now)
	if d, want := was[0]-f.pos[0], loot.Built().PerkNumbers.BigShove.Blocks; d < want-0.01 || d > want+0.01 {
		t.Errorf("a creature hit from up close went %.2f blocks, not %.2f", d, want)
	}
}
