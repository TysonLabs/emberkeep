package server

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Spring enemies, the Elemental's Garden and the Nature Elemental
// (#325).

const garden = "elementals_garden"

// arenaServer gives a server whose dungeon runs start at the end
// dungeon's arena, open to all, with a keeper in a run of it and its boss
// out.
func arenaServer(t *testing.T) (*Server, *client, *run) {
	t.Helper()
	s, err := New(Config{Seed: 7, Capacity: 2, Armed: true, OpenEnd: true, SkipTo: 99})
	if err != nil {
		t.Fatal(err)
	}
	ann := join(t, s, "Ann")
	r := goDungeon(t, s, ann.who, garden)
	pass(s, dungeonBanner+sparCue+0.1)
	if r.delve.boss == nil || r.phase != proto.DungeonFight {
		t.Fatalf("no boss: phase %d room %d", r.phase, r.delve.room)
	}
	return s, ann, r
}

// windUps gives the WindUps among events.
func windUps(events []proto.Event) (out []proto.WindUp) {
	for _, e := range events {
		if w, ok := e.(proto.WindUp); ok {
			out = append(out, w)
		}
	}
	return out
}

func hasNote(events []proto.Event, note int) bool {
	return slices.ContainsFunc(notes(events), func(n proto.DungeonNote) bool { return n.Note == note })
}

func TestTheEndOpensWhenEachSoloDungeonIsCleared(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	p := s.at(ann.who)
	s.Handle(ann.who, proto.DungeonAct{Act: proto.DungeonGo, ID: garden})
	if s.runOf(p) != nil {
		t.Fatal("the garden opened with nothing cleared")
	}
	for _, d := range s.tier().Dungeons[:2] {
		p.deeds, _ = p.deeds.Clear(d.ID)
	}
	s.Handle(ann.who, proto.DungeonAct{Act: proto.DungeonGo, ID: garden})
	if s.runOf(p) != nil {
		t.Fatal("the garden opened with one solo dungeon not cleared")
	}
	p.deeds, _ = p.deeds.Clear(s.tier().Dungeons[2].ID)
	r := goDungeon(t, s, ann.who, garden)
	if !s.tier().IsEnd(r.delve.d) || r.delve.room != 0 {
		t.Errorf("the garden run starts at room %d", r.delve.room)
	}
}

func TestEachEnemyHasItsFilesNumbers(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	r := goDungeon(t, s, ann.who, "glasshouse")
	d := r.delve.d
	// Into the room with the Brambleback, the bruiser.
	k := slices.IndexFunc(r.delve.lay.Rooms, func(p dungeon.Place) bool {
		return slices.ContainsFunc(p.Room.Foes, func(f dungeon.Foe) bool { return f.Kind == dungeon.Brambleback })
	})
	s.spawnRoom(r, k, s.now)
	n := s.tier().Enemies[dungeon.Brambleback]
	i := slices.IndexFunc(r.foes, func(t *thing) bool { return t.kind == proto.Brambleback })
	if i < 0 {
		t.Fatal("no Brambleback came out")
	}
	b := r.foes[i]
	want := int(math.Round(float64(n.Health) * d.Health))
	if b.health != want || b.brain.speed != n.Speed || b.brain.reach != n.Range || b.brain.wait != n.Wait || b.brain.harm != n.Harm {
		t.Errorf("the Brambleback has %d health, brain %+v; want %d and %+v", b.health, b.brain, want, n)
	}
	// A mini-boss gets its bar: a Boss with no phase.
	s.Events(ann.who)
	s.spawnRoom(r, len(r.delve.lay.Rooms)-1, s.now)
	var bar *proto.Boss
	for _, ev := range s.Events(ann.who) {
		if e, ok := ev.(proto.Boss); ok {
			bar = &e
		}
	}
	if bar == nil || bar.Kind != proto.Bloomwarden || bar.Phase != -1 {
		t.Errorf("the Bloomwarden's bar is %+v", bar)
	}
}

// foeOf brings one creature of a kind out in a fresh glasshouse run for
// one keeper, active, with its target set and its wait over.
func foeOf(t *testing.T, kind int) (*Server, *client, *thing) {
	t.Helper()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	r := goDungeon(t, s, ann.who, "glasshouse")
	pass(s, dungeonBanner+sparCue+0.1)
	s.clearFoes(r)
	place := r.delve.lay.Rooms[r.delve.room]
	s.lastID++
	at := [3]float64{place.Entry[0], dungeon.Floor, place.Entry[2] + 10}
	f := &thing{in: r.in, id: s.lastID, kind: kind, pos: at, health: 100, most: 100, girth: foes[kind].girth, run: r,
		brain: &brain{at: s.now, ready: s.now}}
	s.things = append(s.things, f)
	r.foes = append(r.foes, f)
	s.Events(ann.who)
	return s, ann, f
}

func TestALobHitsWhenItsSeedLands(t *testing.T) {
	t.Parallel()
	s, ann, newt := foeOf(t, proto.MireNewt)
	p := s.at(ann.who)
	stand := [3]float64{newt.pos[0], dungeon.Floor, newt.pos[2] - 7.5}
	walk(s, ann.who, stand)
	walk(s, ann.who, stand) // its last two reports
	s.roam(newt)
	b := newt.brain
	if b.attack != creature.MudLob {
		t.Fatalf("the newt started %v", b.attack)
	}
	flight := 7.5 / creature.MudLob.Lob
	ws := windUps(s.Events(ann.who))
	if len(ws) != 1 || ws[0].Lob != creature.MudLob.Lob || math.Abs(ws[0].WindUp-(creature.MudLob.WindUp+flight)) > 1e-9 {
		t.Fatalf("the newt's wind-up %+v, want a lob landing %v after its throw", ws, flight)
	}
	// Rule 7: an enemy's thrown seed flies at 10 to 14 blocks a second.
	if l := creature.MudLob.Lob; l < 10 || l > 14 {
		t.Errorf("the seed flies at %v", l)
	}
	// Still there at the throw: the seed has not landed.
	pass(s, creature.MudLob.WindUp+0.01)
	if b.landed || p.health != p.most() {
		t.Fatal("the lob hit as it was thrown")
	}
	pass(s, flight)
	if !b.landed || p.health == p.most() {
		t.Errorf("the lob did not hit as its seed landed: landed %v, health %d", b.landed, p.health)
	}
}

func TestTheSplashIsThreeCirclesWithRoomBetween(t *testing.T) {
	t.Parallel()
	s, ann, gardener := foeOf(t, proto.DrownedGardener)
	walk(s, ann.who, [3]float64{gardener.pos[0], dungeon.Floor, gardener.pos[2] - 8})
	s.roam(gardener)
	ws := windUps(s.Events(ann.who))
	if len(ws) != 3 || ws[0].Start != ws[1].Start || ws[1].Start != ws[2].Start {
		t.Fatalf("the splash is %+v", ws)
	}
	b := gardener.brain
	// Between two circles is safe; the middle one is not.
	between := [3]float64{(ws[0].At[0] + ws[1].At[0]) / 2, dungeon.Floor, (ws[0].At[2] + ws[1].At[2]) / 2}
	if b.inside(between, physics.HalfWidth) || !b.inside(ws[0].At, physics.HalfWidth) || !b.inside(ws[2].At, physics.HalfWidth) {
		t.Errorf("between %v is in a splash, or a splash's middle is not", between)
	}
}

func TestTheOldRootmotherSlamsAKeeperOutOfItsSweep(t *testing.T) {
	t.Parallel()
	s, ann, mother := foeOf(t, proto.OldRootmother)
	mother.brain.reach = 10
	walk(s, ann.who, [3]float64{mother.pos[0], dungeon.Floor, mother.pos[2] - 9})
	s.roam(mother)
	if mother.brain.attack != creature.RootSlam {
		t.Fatalf("far off it started %v", mother.brain.attack)
	}
	s2, ann2, near := foeOf(t, proto.OldRootmother)
	near.brain.reach = 10
	walk(s2, ann2.who, [3]float64{near.pos[0], dungeon.Floor, near.pos[2] - 4})
	s2.roam(near)
	if near.brain.attack != creature.RootSweep {
		t.Errorf("near it started %v", near.brain.attack)
	}
}

// Rule 5: every enemy's wind-up in the spring tier is at least 600 ms, the
// boss's patterns' too.
func TestSpringWindUpsAreAtLeast600ms(t *testing.T) {
	t.Parallel()
	for kind, m := range manners {
		for _, a := range []*creature.Attack{m.attack, m.far, m.special} {
			if a != nil && a.WindUp < dungeon.MinWindUp {
				t.Errorf("kind %d: %s winds up in %v", kind, a.Name, a.WindUp)
			}
		}
	}
	for name, p := range s0().End.Boss.Attacks {
		a := map[string]*creature.Attack{dungeon.PatternSweep: creature.ElementalSweep, dungeon.PatternSlam: creature.ElementalSlam,
			dungeon.PatternWalls: creature.ThornWalls, dungeon.PatternBlast: creature.BloomBlast, dungeon.PatternPetals: creature.FallingPetals}[name]
		if a.WindUp+windUpOf(a, p) < dungeon.MinWindUp {
			t.Errorf("%s winds up in %v", name, a.WindUp+windUpOf(a, p))
		}
	}
}

func s0() *dungeon.Tier { return dungeon.Built() }

func TestTheBossComesOutWithItsSeedlings(t *testing.T) {
	t.Parallel()
	s, err := New(Config{Seed: 7, Capacity: 1, Armed: true, OpenEnd: true, SkipTo: 99})
	if err != nil {
		t.Fatal(err)
	}
	ann := join(t, s, "Ann")
	r := goDungeon(t, s, ann.who, garden)
	s.Events(ann.who)
	pass(s, dungeonBanner+0.1)
	events := s.Events(ann.who)
	bf := r.delve.boss
	e := s.endOf()
	if bf == nil || bf.t.health != e.Boss.Health || len(bf.seedlings) != e.Boss.Seedlings || !hasNote(events, proto.NoteBoss) {
		t.Fatalf("the boss %+v with %d seedlings; the arena's banner shown %v", bf, len(bf.seedlings), hasNote(events, proto.NoteBoss))
	}
	if r.delve.room != len(r.delve.lay.Rooms)-1 {
		t.Errorf("SkipTo started in room %d", r.delve.room)
	}
	var told *proto.Boss
	for _, ev := range events {
		if b, ok := ev.(proto.Boss); ok {
			told = &b
		}
	}
	if told == nil || told.Kind != proto.NatureElemental || told.Phase != proto.PhaseRoots || told.Health != bf.t.most {
		t.Errorf("the keepers were told %+v", told)
	}
	// Rooted: a blow does not push it.
	at := bf.t.pos
	s.knock(s.at(ann.who), bf.t, 3)
	if bf.t.pos != at {
		t.Error("a blow pushed the boss")
	}
	// The party hook (#326): for two keepers it is stronger at the start.
	if e.Party(2) <= e.Party(1) {
		t.Error("the party does not make the boss stronger")
	}
}

// lastAttack lets the boss start its next attack, and gives its shapes.
func nextAttack(t *testing.T, s *Server, ann *client, bf *bossFight) []proto.WindUp {
	t.Helper()
	b := bf.t.brain
	b.attack, b.ready, bf.mend = nil, s.now, [2]float64{}
	s.Events(ann.who)
	s.bossThink(bf.t)
	ws := windUps(s.Events(ann.who))
	if b.attack == nil || len(ws) == 0 {
		t.Fatal("the boss started nothing")
	}
	return ws
}

// safeSpot says whether the arena has ground outside every shape of the
// boss's attack within reach of a keeper: the walk of its wind-up, at a
// keeper's walking speed.
func safeSpot(r *run, b *brain, from [3]float64) bool {
	place := r.delve.lay.Rooms[r.delve.room]
	reach := 4.0 * (b.hitAt() - b.start)
	for x := place.Lo[0] + 0.5; x < place.Hi[0]; x += 0.5 {
		for z := place.Lo[1] + 0.5; z < place.Hi[1]; z += 0.5 {
			p := [3]float64{x, dungeon.Floor, z}
			if flat(p, from) <= reach && !b.inside(p, physics.HalfWidth) && flat(p, b.from) > b.boss.t.girth+physics.HalfWidth {
				return true
			}
		}
	}
	return false
}

func TestTheBossFightsInThreePhases(t *testing.T) {
	t.Parallel()
	s, ann, r := arenaServer(t)
	bf := r.delve.boss
	boss := bf.t
	p := s.at(ann.who)
	walk(s, ann.who, [3]float64{boss.pos[0] + 2, dungeon.Floor, boss.pos[2] - 7})

	// Roots: a fan towards the keeper, then a circle under them.
	ws := nextAttack(t, s, ann, bf)
	if ws[0].Attack != proto.ElementalSweep || ws[0].Form != proto.Sector || !(ws[0].WindUp >= dungeon.MinWindUp) {
		t.Fatalf("Roots started with %+v", ws[0])
	}
	if !safeSpot(r, boss.brain, p.pos) {
		t.Error("Root Sweep leaves nowhere to stand")
	}
	ws = nextAttack(t, s, ann, bf)
	if ws[0].Attack != proto.ElementalSlam || ws[0].Form != proto.Circle || flat(ws[0].At, p.pos) > 1e-9 {
		t.Fatalf("then %+v under the keeper at %v", ws[0], p.pos)
	}
	if !safeSpot(r, boss.brain, p.pos) {
		t.Error("Root Slam leaves nowhere to stand")
	}

	// Thorns at two thirds: walls with gaps, then the blast and its weak
	// spot.
	boss.health = int(float64(boss.most)*bf.e.Boss.Phases[0]) - 1
	s.Events(ann.who)
	ws = nextAttack(t, s, ann, bf)
	if bf.phase != proto.PhaseThorns || ws[0].Attack != proto.ThornWalls {
		t.Fatalf("phase %d started %+v", bf.phase, ws[0])
	}
	if !safeSpot(r, boss.brain, p.pos) {
		t.Error("the thorn walls leave no gap")
	}
	for _, w := range ws {
		if w.Width < 1 {
			t.Errorf("a wall %v wide", w.Width)
		}
	}
	nextAttack(t, s, ann, bf)
	ws = nextAttack(t, s, ann, bf)
	if ws[0].Attack != proto.BloomBlast || bf.weak[0] != s.now || bf.weak[1] != boss.brain.hitAt() {
		t.Fatalf("then %+v, weak %v", ws[0], bf.weak)
	}
	if !safeSpot(r, boss.brain, p.pos) {
		t.Error("Bloom Blast leaves nowhere to stand")
	}
	// A hit while the weak spot glows takes more; after it, not.
	if got := weakened(boss, 10, s.now+0.1); got != int(math.Round(10*bf.e.Boss.Weak)) {
		t.Errorf("a hit on the weak spot takes %d", got)
	}
	if got := weakened(boss, 10, bf.weak[1]+0.1); got != 10 {
		t.Errorf("a hit after it takes %d", got)
	}
	// Every weapon's blow (swing, slam, arrow, bolt, burn, ember wave)
	// lands through hurt: it does double harm in the glow and tells the
	// games so, for the ×2! (#340); after the glow it is a plain blow.
	if bf.e.Boss.Weak != 2 {
		t.Errorf("the glow does %v times the harm, want 2", bf.e.Boss.Weak)
	}
	health := boss.health
	s.Events(ann.who)
	p.char.Level = progress.MaxLevel // at the boss's level: full harm (#367)
	s.hurt(p, boss, 10, s.now+0.1)
	s.hurt(p, boss, 10, bf.weak[1]+0.1)
	hs := events[proto.Hurt](s, ann.who)
	if len(hs) != 2 || hs[0].Harm != 20 || !hs[0].Weak || hs[1].Harm != 10 || hs[1].Weak {
		t.Errorf("a blow in the glow, then one after it, told %+v", hs)
	}
	boss.health = health

	// Blossom at a third: falling petals, and mending.
	boss.health = int(float64(boss.most)*bf.e.Boss.Phases[1]) - 1
	ws = nextAttack(t, s, ann, bf)
	if bf.phase != proto.PhaseBlossom || ws[0].Attack != proto.FallingPetals || len(ws) != bf.e.Boss.Attacks[dungeon.PatternPetals].Count {
		t.Fatalf("phase %d started %d of %+v", bf.phase, len(ws), ws[0])
	}
	if !safeSpot(r, boss.brain, p.pos) {
		t.Error("the petals leave nowhere to stand")
	}
	b := boss.brain
	b.attack, b.ready = nil, s.now
	s.Events(ann.who)
	s.bossThink(boss)
	if bf.mend[1] == 0 || !hasNote(s.Events(ann.who), proto.NoteMend) {
		t.Fatal("the boss did not mend")
	}
	low := boss.health
	m := bf.e.Boss.Mend
	pass(s, m.Seconds+0.1)
	want := min(boss.most, low+m.Heal+m.PerSeedling*len(bf.seedlings))
	if boss.health != want {
		t.Errorf("it mended to %d, want %d", boss.health, want)
	}
	// Mending past a third does not take it back to Thorns.
	if boss.health > int(float64(boss.most)*bf.e.Boss.Phases[1]) {
		s.nextPhase(bf)
		if bf.phase != proto.PhaseBlossom {
			t.Error("mending took the boss back a phase")
		}
	}
}

func TestBrokenSeedlingsMendLess(t *testing.T) {
	t.Parallel()
	s, ann, r := arenaServer(t)
	bf := r.delve.boss
	p := s.at(ann.who)
	for _, sd := range slices.Clone(bf.seedlings[:2]) {
		s.hurt(p, sd, sd.health, s.now)
		s.defeat(sd, s.now)
	}
	if bf.broken != 2 || len(bf.seedlings) != bf.grown-2 || len(r.foes) != 1 || r.phase != proto.DungeonFight {
		t.Fatalf("broken %d, growing %d, foes %d, phase %d", bf.broken, len(bf.seedlings), len(r.foes), r.phase)
	}
	bf.t.health = 100
	s.blossomMending(bf.t)
	m := bf.e.Boss.Mend
	if bf.mendHeal != m.Heal+m.PerSeedling*(bf.grown-2) {
		t.Errorf("it mends %d", bf.mendHeal)
	}
}

// calm beats the boss with one blow of a keeper.
func calm(s *Server, r *run, p *player) {
	boss := r.delve.boss.t
	s.hurt(p, boss, boss.health, s.now)
	s.defeat(boss, s.now)
}

func doneOf(events []proto.Event) (out []string) {
	for _, n := range notes(events) {
		if n.Note == proto.NoteChallenge {
			out = append(out, n.Challenge)
		}
	}
	return out
}

func TestCalmingTheBossGivesTheSpringEmber(t *testing.T) {
	t.Parallel()
	s, ann, r := arenaServer(t)
	p := s.at(ann.who)
	embers := p.kit.Embers
	s.Events(ann.who)
	calm(s, r, p)
	events := s.Events(ann.who)
	if !hasNote(events, proto.NoteCalmed) || !hasNote(events, proto.NoteEmber) || r.phase != proto.DungeonWon {
		t.Fatalf("calmed %v, ember %v, phase %d", hasNote(events, proto.NoteCalmed), hasNote(events, proto.NoteEmber), r.phase)
	}
	if p.kit.Embers != embers+1 {
		t.Errorf("Ann has %d embers, had %d", p.kit.Embers, embers)
	}
	found := false
	for _, ev := range events {
		if f, ok := ev.(proto.Found); ok && f.Found.Embers == 1 && (f.Found.Fragments >= 1 || len(f.Found.Pieces) > 0) {
			found = true
		}
	}
	if !found {
		t.Error("the end boss's loot did not come")
	}
	// The seedlings go with it, and no seedling broken, alone, with no
	// fire staff: those challenges are done.
	if len(r.delve.boss.seedlings) != 0 {
		t.Error("seedlings left")
	}
	done := doneOf(events)
	for _, c := range []string{dungeon.LetThemGrow, dungeon.WrongTools, dungeon.AloneInTheGarden, dungeon.BraveAndBold} {
		if !slices.Contains(done, c) || !p.deeds.HasDone(c) {
			t.Errorf("%s not done: %v", c, done)
		}
	}
	if slices.Contains(done, dungeon.RootAndBranch) || !p.deeds.HasCleared(garden) {
		t.Errorf("done %v; cleared %v", done, p.deeds.Cleared)
	}
}

func TestRootAndBranchBreaksEverySeedlingFirst(t *testing.T) {
	t.Parallel()
	s, ann, r := arenaServer(t)
	p := s.at(ann.who)
	for _, sd := range slices.Clone(r.delve.boss.seedlings) {
		s.hurt(p, sd, sd.health, s.now)
		s.defeat(sd, s.now)
	}
	s.Handle(ann.who, proto.Roll{})
	s.Events(ann.who)
	calm(s, r, p)
	done := doneOf(s.Events(ann.who))
	if !slices.Contains(done, dungeon.RootAndBranch) || slices.Contains(done, dungeon.LetThemGrow) {
		t.Errorf("done %v", done)
	}
	// A dodge roll: not Brave and bold.
	if slices.Contains(done, dungeon.BraveAndBold) {
		t.Error("Brave and bold with a dodge roll")
	}
}

func TestAFireStaffIsTheWrongTool(t *testing.T) {
	t.Parallel()
	s, ann, r := arenaServer(t)
	p := s.at(ann.who)
	s.delveStrike(p, progress.FireStaff, false)
	s.Events(ann.who)
	calm(s, r, p)
	if slices.Contains(doneOf(s.Events(ann.who)), dungeon.WrongTools) {
		t.Error("Wrong tools done with a Fire Staff in the party")
	}
}

func TestTheHearthTakesTheSpringEmberOnce(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	p := s.at(ann.who)
	answer := func() (g proto.Gear, d *proto.Deeds) {
		for _, ev := range s.Events(ann.who) {
			switch e := ev.(type) {
			case proto.Gear:
				g = e
			case proto.Deeds:
				d = &e
			}
		}
		return g, d
	}
	s.Events(ann.who)
	s.Handle(ann.who, proto.UpgradeHearth{})
	if g, d := answer(); g.Act != proto.ActHearth || g.Refused != proto.NotEnough || d != nil || p.deeds.Hearth != 0 {
		t.Fatalf("with no ember: %+v %+v", g, d)
	}
	p.kit.Embers = 1
	s.Handle(ann.who, proto.UpgradeHearth{})
	if g, d := answer(); g.Refused != proto.Kept || g.Kit.Embers != 0 || d == nil || d.Deeds.Hearth != 1 || !p.deeds.SeasonDone() {
		t.Fatalf("with an ember: %+v %+v", g, d)
	}
	p.kit.Embers = 1
	s.Handle(ann.who, proto.UpgradeHearth{})
	if g, _ := answer(); g.Refused != proto.NotAgain || p.kit.Embers != 1 {
		t.Errorf("a second time: %+v", g)
	}
	// Kept with the world.
	s.Leave(ann.who)
	loaded := saveAndLoad(t, s)
	who, err := loaded.Join(hello("Ann"))
	if err != nil {
		t.Fatal(err)
	}
	if loaded.at(who).deeds.Hearth != 1 {
		t.Error("the hearth was not saved")
	}
}

func TestTheHearthWaitsOutsideADungeon(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	p := s.at(ann.who)
	p.kit.Embers = 1
	goDungeon(t, s, ann.who, "root_cellar")
	s.Events(ann.who)
	s.Handle(ann.who, proto.UpgradeHearth{})
	if p.deeds.Hearth != 0 || p.kit.Embers != 1 {
		t.Error("the hearth was upgraded inside a dungeon")
	}
}

// Every shape a dungeon enemy may start is one the client can draw, with
// the size floors of the skill-shot rules (rule 4).
func TestEveryDungeonShapeKeepsTheFloors(t *testing.T) {
	t.Parallel()
	check := func(name string, a combat.Area) {
		switch a.Form {
		case combat.Circle:
			if a.Radius < 1.5 {
				t.Errorf("%s: a circle of %v", name, a.Radius)
			}
		case combat.Strip:
			if a.Width < 1 {
				t.Errorf("%s: a strip %v wide", name, a.Width)
			}
		case combat.Sector:
			if a.Arc < 25*math.Pi/180 {
				t.Errorf("%s: a fan of %v", name, a.Arc)
			}
		case combat.Ring:
			if a.Radius-a.Inner < 1 || a.Inner < 1.5 {
				t.Errorf("%s: a ring %v to %v", name, a.Inner, a.Radius)
			}
		}
	}
	for _, m := range manners {
		for _, a := range []*creature.Attack{m.attack, m.far, m.special} {
			if a != nil {
				area, _ := a.Area([3]float64{}, [3]float64{5, 0, 0})
				check(a.Name, area)
			}
		}
	}
}

// A sword swing and a Shield Slam both reach the glowing boss from a
// place the Bloom Blast does not hit (#340): the keeper's whole body
// outside the ring. A blow reaches the boss's nearest part (its girth);
// the blast hits any part of the keeper (physics.HalfWidth).
func TestASwingReachesTheGlowingBossFromOutsideTheBlast(t *testing.T) {
	t.Parallel()
	_, _, r := arenaServer(t)
	bf := r.delve.boss
	boss := bf.t
	blast := combat.Area{Form: combat.Circle, At: boss.pos, Radius: bf.e.Boss.Attacks[dungeon.PatternBlast].Radius}
	safe := blast.Radius + physics.HalfWidth // nearer than this, the blast hits
	sword := combat.SwordAndShield
	for _, sk := range []*combat.Skill{&sword.Basic, &sword.Skills[0]} {
		reach := sword.Reach(sk) + boss.girth
		if !(reach > safe) {
			t.Errorf("%s reaches %.2f blocks; the blast hits within %.2f", sk.Name, reach, safe)
			continue
		}
		// Stand between the two, facing the boss, from each side.
		far := (reach + safe) / 2
		for _, yaw := range []float64{0, math.Pi / 2, 2.5} {
			at := [3]float64{boss.pos[0] - far*math.Cos(yaw), boss.pos[1], boss.pos[2] - far*math.Sin(yaw)}
			if blast.Inside(at, physics.HalfWidth) {
				t.Errorf("%s: the blast hits a keeper %.2f blocks away", sk.Name, far)
			}
			if !combat.Lands(sk.Act, sword.Reach(sk), at, yaw, boss.pos, boss.girth) {
				t.Errorf("%s from %.2f blocks misses the boss", sk.Name, far)
			}
		}
	}
}
