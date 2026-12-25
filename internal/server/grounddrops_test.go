package server

import (
	"bytes"
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/lootdrop"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// somePieces gives n helms of the catalogue.
func somePieces(t *testing.T, n int) (out []loot.Item) {
	t.Helper()
	it, ok := loot.Built().Piece(loot.Helm, loot.BogHide, loot.Rare, progress.NoWeapon)
	if !ok {
		t.Fatal("no helm")
	}
	return slices.Repeat([]loot.Item{it}, n)
}

func anywhere(_, _, _ int) bool { return true }

// lay lays n pieces round a keeper, and gives what they were told.
func lay(t *testing.T, s *Server, c *client, n int) proto.LootDropped {
	t.Helper()
	s.Events(c.who)
	p := s.at(c.who)
	s.layLoot(p, p.pos, somePieces(t, n), anywhere)
	if len(p.drops) != n {
		t.Fatalf("%d pieces lie, want %d", len(p.drops), n)
	}
	return eventsOf[proto.LootDropped](s.Events(c.who))[0]
}

func eventsOf[T proto.Event](all []proto.Event) (out []T) {
	for _, e := range all {
		if m, ok := e.(T); ok {
			out = append(out, m)
		}
	}
	return out
}

// lootNotes gives the notes of a client's LootNotes.
func lootNotes(all []proto.Event) (out []int) {
	for _, n := range eventsOf[proto.LootNote](all) {
		out = append(out, n.Note)
	}
	return out
}

func dropServer(t *testing.T, names ...string) (*Server, []*client) {
	t.Helper()
	s := newServer(t, max(1, len(names)))
	var all []*client
	for _, n := range names {
		all = append(all, join(t, s, n))
	}
	pass(s, 0.1)
	return s, all
}

// A zone's boss rolls for each keeper there, and each is told of their own.
func TestAZonesBossDropsForEachKeeperAlone(t *testing.T) {
	t.Parallel()
	s := bogServer(t, 3, encounter.Arena)
	ann, bob, cat := join(t, s, "Ann"), join(t, s, "Bob"), join(t, s, "Cat")
	pk := s.packs.pockets[0]
	approach(t, s, ann, pk)
	stepTo(s, ann, offEdge(s, pk, 0))
	stepTo(s, bob, offEdge(s, pk, 0))
	stepTo(s, cat, offEdge(s, pk, s.encounters[0].Leash+5))
	pass(s, 0.1)
	var boss *thing
	for _, sl := range pk.slots {
		if sl.thing != nil && sl.den.kind.Loot == encounter.LootStrong {
			boss = sl.thing
		}
	}
	if boss == nil {
		t.Fatal("no boss")
	}
	for _, c := range []*client{ann, bob, cat} {
		s.Events(c.who)
	}
	told := map[*client][]proto.LootDrop{}
	tier, _ := loot.Built().TierOf(pk.zone.tune.Zone)
	// The roll is by chance: the boss's own fall is one, and the same call again others.
	s.defeat(boss, s.now)
	if ds := s.at(ann.who).kit.Materials; ds["bog_hide"] == 0 && len(ds) == 0 {
		t.Error("the boss gave Ann no material")
	}
	for range 40 {
		for _, c := range []*client{ann, bob} {
			s.zoneDrops(s.at(c.who), boss, tier)
		}
	}
	for _, c := range []*client{ann, bob, cat} {
		for _, e := range eventsOf[proto.LootDropped](s.Events(c.who)) {
			told[c] = append(told[c], e.Drops...)
		}
	}
	if len(told[ann]) == 0 || len(told[bob]) == 0 || len(told[cat]) != 0 || len(s.at(cat.who).drops) != 0 {
		t.Fatalf("Ann, Bob and Cat, who was away, are told of %d, %d and %d pieces", len(told[ann]), len(told[bob]), len(told[cat]))
	}
	for _, c := range []*client{ann, bob} {
		if len(told[c]) != len(s.at(c.who).drops) {
			t.Errorf("told of %d pieces of %d", len(told[c]), len(s.at(c.who).drops))
		}
		for _, d := range told[c] {
			x, y, z := int(math.Floor(d.To[0])), int(d.To[1]), int(math.Floor(d.To[2]))
			if d.Item.Tier != tier || !s.wild(x, z) || !pk.holds(d.To, pk.zone.tune.Leash) || !s.standable(x, y, z) || s.world.At(x, y, z).Liquid() {
				t.Errorf("a piece of tier %v lies at %v", d.Item.Tier, d.To)
			}
		}
	}
	// It stays there after the site is cleared.
	n := len(s.at(ann.who).drops)
	for _, sl := range pk.slots {
		if sl.thing != nil {
			s.defeat(sl.thing, s.now)
		}
	}
	pass(s, 3)
	if got := len(s.at(ann.who).drops); got < n {
		t.Errorf("%d of %d pieces lie 3 seconds after the site is cleared", got, n)
	}
	// Bob cannot take Ann's, not even from beside it.
	d := told[ann][0]
	stepTo(s, bob, d.To)
	bobs := len(s.at(bob.who).kit.Pieces)
	s.Events(bob.who)
	s.Handle(bob.who, proto.TakeLoot{ID: d.ID})
	if got := lootNotes(s.Events(bob.who)); !slices.Equal(got, []int{proto.LootNone}) || len(s.at(bob.who).kit.Pieces) != bobs || len(s.at(ann.who).drops) < n {
		t.Errorf("Bob took Ann's piece: notes %v", got)
	}
	// Ann walks out of the site: all of it is in her kit.
	had := len(s.at(ann.who).kit.Pieces)
	lie := len(s.at(ann.who).drops)
	stepTo(s, ann, offEdge(s, pk, 300))
	pass(s, 0.5)
	if p := s.at(ann.who); len(p.drops) != 0 || len(p.kit.Pieces) != had+lie {
		t.Errorf("away from the site %d pieces lie and %d are in the kit, want 0 and %d", len(p.drops), len(p.kit.Pieces), had+lie)
	}
}

func TestPickingUp(t *testing.T) {
	t.Parallel()
	s, cs := dropServer(t, "Ann")
	ann, p := cs[0], s.at(cs[0].who)
	told := lay(t, s, ann, 2)
	if a, b := told.Drops[0].To, told.Drops[1].To; flat(a, b) < lootdrop.Gap {
		t.Errorf("two pieces lie at %v and %v", a, b)
	}
	d, had, home := told.Drops[0], len(p.kit.Pieces), p.pos
	take := func(want ...int) []proto.Event {
		t.Helper()
		s.Events(ann.who)
		s.Handle(ann.who, proto.TakeLoot{ID: d.ID})
		all := s.Events(ann.who)
		if got := lootNotes(all); !slices.Equal(got, want) {
			t.Fatalf("notes %v, want %v", got, want)
		}
		return all
	}
	stepTo(s, ann, [3]float64{d.To[0] + lootReach + 1, d.To[1], d.To[2]})
	take(proto.LootFar)
	stepTo(s, ann, home)
	stepTo(s, ann, d.To)

	// A full pack leaves it there.
	before := p.kit
	for p.kit.Pieces = slices.Clone(p.kit.Pieces); len(p.kit.Pack()) < s.gearTuning().PackSize; {
		p.kit, _, _ = p.kit.Take(s.gearTuning(), somePieces(t, 1)[0], true)
	}
	take(proto.LootFull)
	if len(p.drops) != 2 {
		t.Fatalf("%d pieces lie, want 2", len(p.drops))
	}
	p.kit = before

	all := take(proto.LootTaken)
	if f := eventsOf[proto.Found](all); len(f) != 1 || len(f[0].Found.Pieces) != 1 || len(eventsOf[proto.Gear](all)) == 0 {
		t.Error("they are not told what they found")
	}
	if len(p.drops) != 1 || len(p.kit.Pieces) != had+1 {
		t.Errorf("%d lie and %d are in the kit, want 1 and %d", len(p.drops), len(p.kit.Pieces), had+1)
	}
	take(proto.LootNone) // the same request again
	if len(p.kit.Pieces) != had+1 {
		t.Error("a request that came twice gave two pieces")
	}
}

// What is left lying comes to the kit, over the pack's size too, once.
func TestLootLeftLyingIsKept(t *testing.T) {
	t.Parallel()
	for name, leave := range map[string]func(t *testing.T, s *Server, c *client){
		"time out":     func(_ *testing.T, s *Server, _ *client) { pass(s, lootLies+1) },
		"knocked down": func(_ *testing.T, s *Server, c *client) { s.at(c.who).down = true; s.lootTick() },
		"disconnect":   func(_ *testing.T, s *Server, c *client) { s.Leave(c.who) },
		"another place": func(_ *testing.T, s *Server, c *client) {
			s.Handle(c.who, proto.DungeonAct{Act: proto.DungeonGo, ID: "root_cellar"})
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s, cs := dropServer(t, "Ann")
			p := s.at(cs[0].who)
			for len(p.kit.Pack()) < s.gearTuning().PackSize {
				p.kit, _, _ = p.kit.Take(s.gearTuning(), somePieces(t, 1)[0], true)
			}
			had := len(p.kit.Pieces)
			lay(t, s, cs[0], 3)
			leave(t, s, cs[0])
			for range 2 { // and only once
				if len(p.drops) != 0 || len(p.kit.Pieces) != had+3 {
					t.Errorf("%d pieces lie and %d are in the kit, want 0 and %d", len(p.drops), len(p.kit.Pieces), had+3)
				}
				s.sweepLoot(p)
			}
		})
	}
}

// A server that stops, or falls, has what lies in the saved kit. The one that
// goes on has it on the ground still.
func TestASavedWorldKeepsWhatLies(t *testing.T) {
	t.Parallel()
	s, cs := dropServer(t, "Ann")
	p := s.at(cs[0].who)
	had := len(p.kit.Pieces)
	s.Snapshot()
	lay(t, s, cs[0], 3)
	if !s.dirty {
		t.Error("a drop alone does not make the world one to save")
	}
	var saved bytes.Buffer
	if _, err := s.Snapshot().WriteTo(&saved); err != nil {
		t.Fatal(err)
	}
	if len(p.drops) != 3 || len(p.kit.Pieces) != had {
		t.Errorf("after a save %d lie and %d are in the kit", len(p.drops), len(p.kit.Pieces))
	}
	again, err := Load(bytes.NewReader(saved.Bytes()), 1)
	if err != nil {
		t.Fatal(err)
	}
	ann := join(t, again, "Ann")
	if got := len(again.at(ann.who).kit.Pieces); got != had+3 {
		t.Errorf("the loaded keeper has %d pieces, want %d", got, had+3)
	}
}

// Pieces lie only where the keeper can walk to: not over a wall, in water or
// in a chasm, nor outside. With no place at all they are in the kit.
func TestLootLandsWhereTheKeeperCanWalk(t *testing.T) {
	t.Parallel()
	w := new(world.World)
	const y = 40
	for x := range 24 {
		for z := range 12 {
			w.Set(x, y-1, z, world.Stone)
			switch {
			case x == 16: // a wall two high
				w.Set(x, y, z, world.Stone)
				w.Set(x, y+1, z, world.Stone)
			case x == 8 && z < 6:
				w.Set(x, y, z, world.Water)
			case x == 4: // a chasm
				w.Set(x, y-1, z, world.Air)
			}
		}
	}
	in := func(_, _, z int) bool { return z >= 2 }
	got := lootPlaces(w, [3]float64{10.5, y, 5.5}, [3]float64{18.5, y, 5.5}, in)
	if len(got) < 40 {
		t.Fatalf("only %d places", len(got))
	}
	for _, at := range got {
		x, z := int(at[0]), int(at[2])
		if x <= 4 || x >= 16 || z < 2 || z > 11 || at[1] != y || x == 8 && z < 6 {
			t.Errorf("a piece may lie at %v", at)
		}
	}
	if got := lootPlaces(w, [3]float64{10.5, y, 5.5}, [3]float64{10.5, y, 5.5}, func(_, _, _ int) bool { return false }); got != nil {
		t.Errorf("places %v where none is allowed", got)
	}

	s, cs := dropServer(t, "Ann")
	p := s.at(cs[0].who)
	had := len(p.kit.Pieces)
	s.layLoot(p, p.pos, somePieces(t, 2), func(_, _, _ int) bool { return false })
	if len(p.drops) != 0 || len(p.kit.Pieces) != had+2 {
		t.Errorf("with no place %d lie and %d are in the kit, want 0 and %d", len(p.drops), len(p.kit.Pieces), had+2)
	}
}

// A dungeon's bosses drop beside what gear.json gives, in their own room, and
// the clear screen waits a little for what lies and then has it in its haul.
func TestADungeonsBossDrops(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	r := goDungeon(t, s, ann.who, "root_cellar")
	p := s.at(ann.who)
	pass(s, dungeonBanner+sparCue+0.1)
	for k := range r.delve.lay.Rooms {
		if k > 0 {
			intoRoom(s, r, ann.who, k)
		}
		for _, f := range slices.Clone(r.foes) {
			if f.loot == gear.FromBoss {
				for range 30 {
					s.bossDrops(r, p, f)
				}
				for _, g := range p.drops {
					if g.item.Tier != loot.MeadowCopper || !r.delve.lay.Rooms[k].Inside(g.at, 1) {
						t.Errorf("a piece of tier %v lies at %v", g.item.Tier, g.at)
					}
				}
				if len(p.drops) == 0 {
					t.Error("30 rolls of a boss gave nothing")
				}
			}
		}
		beatRoom(s, r, p)
		pass(s, 0.1)
	}
	if r.phase != proto.DungeonWon || len(p.drops) == 0 {
		t.Fatalf("phase %d with %d pieces", r.phase, len(p.drops))
	}
	if r.delve.hauls[p].found.Essence == 0 {
		t.Error("the end boss gave no essence")
	}
	s.Events(ann.who)
	pass(s, dungeonWon+1)
	if len(eventsOf[proto.DungeonHaul](s.Events(ann.who))) != 0 {
		t.Error("the clear screen did not wait for what lies")
	}
	lie := len(p.drops)
	pass(s, lootWait)
	h := eventsOf[proto.DungeonHaul](s.Events(ann.who))
	if len(h) != 1 || len(p.drops) != 0 {
		t.Fatalf("%d hauls, and %d pieces lie", len(h), len(p.drops))
	}
	if len(h[0].Found.Pieces) < lie {
		t.Errorf("the haul has %d pieces of %d", len(h[0].Found.Pieces), lie)
	}
}

func TestTheTierOfADungeon(t *testing.T) {
	t.Parallel()
	for level, want := range map[int]loot.Tier{2: loot.MeadowCopper, 5: loot.CragCrystal, 8: loot.AmberGilt, 10: loot.AshenObsidian, 20: loot.AshenObsidian} {
		if got := tierOfLevel(level); got != want {
			t.Errorf("level %d has tier %v, want %v", level, got, want)
		}
	}
}

// Second Wind gives a keeper who wears it some health for a beaten enemy.
func TestSecondWind(t *testing.T) {
	t.Parallel()
	for _, wears := range []bool{true, false} {
		s := bogServer(t, 1, encounter.Pocket)
		ann := join(t, s, "Ann")
		p := s.at(ann.who)
		pk := s.packs.pockets[0]
		if wears {
			it := somePieces(t, 1)[0]
			it.Perk = loot.SecondWind
			kit, f, err := p.kit.Take(s.gearTuning(), it, true)
			if err != nil {
				t.Fatal(err)
			}
			if kit, err = kit.Equip(f.Pieces[0].ID); err != nil {
				t.Fatal(err)
			}
			p.kit = kit
		}
		approach(t, s, ann, pk)
		stepTo(s, ann, offEdge(s, pk, 0))
		pass(s, 0.05)
		p.health = 20
		for _, sl := range pk.slots {
			if sl.thing != nil {
				s.defeat(sl.thing, s.now)
				break
			}
		}
		if got := p.health > 20; got != wears {
			t.Errorf("wearing it is %v, and health is %d after an enemy fell at 20", wears, p.health)
		}
	}
}

func TestLootLeavesOneSiteWithinTheSameRun(t *testing.T) {
	t.Parallel()
	s := bogServerWith(t, 1, 40, 90, encounter.Arena, encounter.Pocket)
	ann := join(t, s, "Ann")
	p := s.at(ann.who)
	a, b := s.packs.pockets[0], s.packs.pockets[1]
	approach(t, s, ann, a)
	approach(t, s, ann, b)
	stepTo(s, ann, offEdge(s, a, -a.Radius))
	pass(s, 0.1)
	r := s.runOf(p)
	if r == nil || !a.joined(p.pos) {
		t.Fatal("not at the first site")
	}
	tier, _ := loot.Built().TierOf(a.zone.tune.Zone)
	for i := 0; i < 40 && len(p.drops) == 0; i++ {
		s.zoneDrops(p, first(a), tier)
	}
	n, had := len(p.drops), len(p.kit.Pieces)
	if n == 0 {
		t.Fatal("no drops")
	}
	s.Events(ann.who)
	at := offEdge(s, b, -b.Radius)
	at[2] += 4
	stepTo(s, ann, at)
	pass(s, 0.1)
	if s.runOf(p) != r || a.joined(p.pos) || !b.joined(p.pos) {
		t.Fatalf("expected only the second site in the same run: %v %v %v", a.Site, b.Site, p.pos)
	}
	if len(p.drops) != 0 || len(p.kit.Pieces) != had+n || len(lootNotes(s.Events(ann.who))) != n {
		t.Errorf("left %d drops at the first site, got %d of %d", len(p.drops), len(p.kit.Pieces)-had, n)
	}
}

func TestLootReachOnASlope(t *testing.T) {
	t.Parallel()
	s, cs := dropServer(t, "Ann")
	c := cs[0]
	d := lay(t, s, c, 1).Drops[0]
	at := d.To
	at[0] += 3
	at[1] += 3
	stepTo(s, c, at)
	s.Handle(c.who, proto.TakeLoot{ID: d.ID})
	if got := lootNotes(s.Events(c.who)); !slices.Equal(got, []int{proto.LootFar}) {
		t.Fatalf("pickup more than four blocks away: %v", got)
	}
}

func TestLootKeptBeforeDungeonRetry(t *testing.T) {
	t.Parallel()
	s, cs := dropServer(t, "Ann")
	c := cs[0]
	r := goDungeon(t, s, c.who, "root_cellar")
	pass(s, dungeonBanner+sparCue+0.1)
	p := s.at(c.who)
	r.delve.winds = 0 // the last fall
	had := len(p.kit.Pieces)
	d := lay(t, s, c, 1).Drops[0]
	p.health = 0
	s.knockDown(p, s.now)
	if r.phase != proto.DungeonFell {
		t.Fatal("expected a retry")
	}
	s.Handle(c.who, proto.DungeonAct{Act: proto.DungeonAgain})
	s.lootTick()
	notes := eventsOf[proto.LootNote](s.Events(c.who))
	if p.down || len(p.drops) != 0 || len(p.kit.Pieces) != had+1 || !slices.Equal(notes, []proto.LootNote{{ID: d.ID, Note: proto.LootKept}}) {
		t.Fatalf("after retry: down %v, %d drops, %d gained, notes %v", p.down, len(p.drops), len(p.kit.Pieces)-had, notes)
	}
}

// Going home from a dungeon takes what lies along, and only once.
func TestLootLeftInADungeonIsKept(t *testing.T) {
	t.Parallel()
	s, cs := dropServer(t, "Ann")
	c := cs[0]
	r := goDungeon(t, s, c.who, "root_cellar")
	pass(s, dungeonBanner+sparCue+0.1)
	p := s.at(c.who)
	had := len(p.kit.Pieces)
	d := lay(t, s, c, 1).Drops[0]
	s.quitDungeon(p)
	if s.runOf(p) == r || len(p.drops) != 0 || len(p.kit.Pieces) != had+1 {
		t.Fatalf("after going home: %d drops, %d gained", len(p.drops), len(p.kit.Pieces)-had)
	}
	s.Handle(c.who, proto.TakeLoot{ID: d.ID})
	if len(p.kit.Pieces) != had+1 {
		t.Errorf("%d gained after asking for it too", len(p.kit.Pieces)-had)
	}
}

// A piece on an armour stand takes no room: with it there loot can be picked
// up. What is left lying then comes to a full pack, and the stand keeps its own.
func TestLootBesideAnArmourStand(t *testing.T) {
	t.Parallel()
	s, cs := dropServer(t, "Ann")
	c := cs[0]
	p := s.at(c.who)
	for len(p.kit.Pack()) < s.gearTuning().PackSize {
		p.kit, _, _ = p.kit.Take(s.gearTuning(), somePieces(t, 1)[0], true)
	}
	told := lay(t, s, c, 2)
	stepTo(s, c, told.Drops[0].To)
	take := func(want int) {
		t.Helper()
		s.Events(c.who)
		s.Handle(c.who, proto.TakeLoot{ID: told.Drops[0].ID})
		if got := lootNotes(s.Events(c.who)); !slices.Equal(got, []int{want}) {
			t.Fatalf("notes %v, want %d", got, want)
		}
	}
	take(proto.LootFull)
	shown := p.kit.Pack()[0].ID
	at := gear.Place{Home: [3]int{1, 40, 1}, Fitting: fineStand}
	var err error
	if p.kit, err = p.kit.Show(at, shown); err != nil {
		t.Fatal(err)
	}
	had := len(p.kit.Pieces)
	take(proto.LootTaken)
	s.sweepLoot(p) // the other one, into a full pack
	if len(p.drops) != 0 || len(p.kit.Pieces) != had+2 || !p.kit.OnStand(shown) || len(p.kit.Pack()) != s.gearTuning().PackSize+1 {
		t.Errorf("%d lie, %d gained, %d in the pack, on the stand %v", len(p.drops), len(p.kit.Pieces)-had, len(p.kit.Pack()), p.kit.OnStand(shown))
	}
}
