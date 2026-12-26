package server

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// goDungeon starts a run of a dungeon for a player and gives it.
func goDungeon(t *testing.T, s *Server, who int, id string) *run {
	t.Helper()
	s.Handle(who, proto.DungeonAct{Act: proto.DungeonGo, ID: id})
	r := s.runOf(s.at(who))
	if r == nil || r.delve == nil || r.delve.d.ID != id {
		t.Fatalf("no run of %s for player %d", id, who)
	}
	return r
}

// walk stands a player somewhere.
func walk(s *Server, who int, at [3]float64) {
	s.Handle(who, proto.Moved{Pos: at, Yaw: math.Pi / 2})
}

// beatRoom beats the foes of a run that are out, each by one blow of a
// player.
func beatRoom(s *Server, r *run, p *player) {
	for _, t := range slices.Clone(r.foes) {
		s.hurt(p, t, t.health, s.now)
		s.defeat(t, s.now)
	}
}

// intoRoom walks a player well into room k of their run, and lets a tick
// go by.
func intoRoom(s *Server, r *run, who, k int) {
	e := r.delve.lay.Rooms[k].Entry
	walk(s, who, [3]float64{e[0], e[1], e[2] + 2})
	pass(s, 0.05)
}

// clearRun beats every room of a run, walking into each, and lets the
// "Dungeon clear!" moment pass, and the wait for loot left on the ground.
func clearRun(t *testing.T, s *Server, r *run, who int) {
	t.Helper()
	pass(s, dungeonBanner+sparCue+0.1)
	p := s.at(who)
	for k := range r.delve.lay.Rooms {
		if k > 0 {
			intoRoom(s, r, who, k)
		}
		if r.phase != proto.DungeonFight || r.delve.room != k {
			t.Fatalf("in room %d the run is in phase %d of room %d", k, r.phase, r.delve.room)
		}
		pass(s, sparCue+0.05)
		beatRoom(s, r, p)
	}
	if r.phase != proto.DungeonWon {
		t.Fatalf("every room beaten, the run is in phase %d", r.phase)
	}
	pass(s, dungeonWon+0.05)
	if r.phase == proto.DungeonWon && len(p.drops) > 0 {
		pass(s, lootWait) // #604
	}
}

func dungeonStates(events []proto.Event) (out []proto.DungeonState) {
	for _, e := range events {
		if st, ok := e.(proto.DungeonState); ok {
			out = append(out, st)
		}
	}
	return out
}

func notes(events []proto.Event) (out []proto.DungeonNote) {
	for _, e := range events {
		if n, ok := e.(proto.DungeonNote); ok {
			out = append(out, n)
		}
	}
	return out
}

func TestADungeonRunIsAWorldOfItsOwn(t *testing.T) {
	t.Parallel()
	s := newServer(t, 3)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	s.Events(ann.who) // Bob came
	land := s.World()
	home := s.at(ann.who).pos
	before := len(land.StoredChunks())
	r := goDungeon(t, s, ann.who, "root_cellar")
	e, rest := entered(t, s, ann.who, r.delve.w)
	if e.World != proto.Dungeon || e.At != r.delve.lay.Start || e.Yaw != r.delve.lay.StartYaw {
		t.Fatalf("Ann entered %+v", e)
	}
	if !inDungeon(s.at(ann.who).in) || len(land.StoredChunks()) != before {
		t.Fatal("the run is on the land")
	}
	props := 0
	for _, ev := range rest {
		if _, ok := ev.(proto.Prop); ok {
			props++
		}
	}
	if props != len(r.delve.props) || props == 0 {
		t.Errorf("Ann was told %d props of %d", props, len(r.delve.props))
	}
	st := dungeonStates(rest)
	if len(st) != 1 || st[0].Phase != proto.DungeonStart || st[0].Dungeon != "root_cellar" || st[0].Rooms != 4 || st[0].Run != r.number {
		t.Errorf("Ann was told %+v", st)
	}
	// Bob runs another dungeon at the same time, in another world: the
	// two never see each other.
	rb := goDungeon(t, s, bob.who, "glasshouse")
	if rb.in == r.in || s.Dungeons() != 2 {
		t.Fatalf("Bob's run is in world %d, Ann's in %d; %d runs", rb.in, r.in, s.Dungeons())
	}
	for _, ev := range s.Events(ann.who) {
		if pl, ok := ev.(proto.Player); ok && pl.Who == bob.who {
			t.Error("Ann sees Bob in her dungeon")
		}
	}
	pass(s, dungeonBanner+0.1)
	for _, th := range s.things {
		if th.run == r && th.in != r.in || th.run == rb && th.in != rb.in {
			t.Errorf("a creature of one run is in world %d", th.in)
		}
	}
	// Ann leaves: home where she left the land. Her run's world and
	// creatures go; Bob's run goes on.
	s.Events(ann.who)
	s.Handle(ann.who, proto.DungeonAct{Act: proto.DungeonLeave})
	// First that the run is over for her, then the land.
	var gone []proto.Event
	for len(ann.s.players[ann.who-1].out) > 0 {
		if _, ok := s.players[ann.who-1].out[0].(proto.Entered); ok {
			break
		}
		gone = append(gone, s.players[ann.who-1].out[0])
		s.players[ann.who-1].out = s.players[ann.who-1].out[1:]
	}
	if st := dungeonStates(gone); len(st) != 1 || st[0] != (proto.DungeonState{}) {
		t.Errorf("Ann was told %+v on leaving", st)
	}
	e, _ = entered(t, s, ann.who, land)
	if e.World != proto.Land || e.At != home {
		t.Errorf("Ann went to %+v, want home at %v", e, home)
	}
	if s.Dungeons() != 1 || s.dungeonOf(r.in) != nil {
		t.Errorf("%d runs after Ann left", s.Dungeons())
	}
	for _, th := range s.things {
		if th.in == r.in {
			t.Error("a creature of Ann's run is still there")
		}
	}
	// Bob leaves the server: he comes back on the land, and his run ends.
	s.Leave(bob.who)
	if s.Dungeons() != 0 || s.players[bob.who-1].in != proto.Land {
		t.Errorf("%d runs after Bob left; he is in %d", s.Dungeons(), s.players[bob.who-1].in)
	}
}

func TestOneMayNotStartADungeonFromARunOrAnother(t *testing.T) {
	t.Parallel()
	s, who := sparGrounds(t, 1)
	s.Handle(who[0], proto.Spar{Act: proto.SparStart})
	s.Handle(who[0], proto.DungeonAct{Act: proto.DungeonGo, ID: "root_cellar"})
	if s.Dungeons() != 0 {
		t.Fatal("a dungeon started from a Sparring run")
	}
	s.Handle(who[0], proto.Spar{Act: proto.SparLeave})
	for _, id := range []string{"", "nowhere", "elementals_garden"} {
		s.Handle(who[0], proto.DungeonAct{Act: proto.DungeonGo, ID: id})
		if s.Dungeons() != 0 {
			t.Fatalf("a run of %q started", id)
		}
	}
	r := goDungeon(t, s, who[0], "root_cellar")
	s.Handle(who[0], proto.DungeonAct{Act: proto.DungeonGo, ID: "glasshouse"})
	s.Handle(who[0], proto.Travel{To: proto.Grounds})
	s.Handle(who[0], proto.Travel{To: proto.Workshop})
	if s.Dungeons() != 1 || s.runOf(s.at(who[0])) != r {
		t.Error("a keeper in a dungeon went somewhere but home")
	}
	s.Handle(who[0], proto.DungeonAct{Act: proto.DungeonAgain})
	if s.runOf(s.at(who[0])) != r {
		t.Error("Again started a run before the clear screen")
	}
}

func TestNothingIsBuiltOrBrokenInADungeon(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	r := goDungeon(t, s, ann.who, "glasshouse")
	w := r.delve.w
	wall := [3]int{int(r.delve.lay.Rooms[0].Lo[0]) - 1, dungeon.Floor, dungeon.NearZ + 3}
	floor := [3]int{dungeon.MidX, dungeon.Floor - 1, dungeon.NearZ + 4}
	air := [3]int{dungeon.MidX + 2, dungeon.Floor + 1, dungeon.NearZ + 6}
	was := [3]world.BlockID{w.At(wall[0], wall[1], wall[2]), w.At(floor[0], floor[1], floor[2]), w.At(air[0], air[1], air[2])}
	land := s.World().StoredChunks()
	for _, req := range []proto.Request{
		proto.Break{Cell: wall, Size: 1},
		proto.Break{Cell: floor, Size: 2},
		proto.Place{Cell: air, Size: 1, Block: world.Brick},
		proto.BreakPiece{Cell: wall, Size: 1},
		proto.Chip{From: [3]float64{float64(air[0]), float64(air[1]), float64(air[2])}, Dir: [3]float64{-1, 0, 0}, Reach: 8, Radius: 1},
	} {
		if n := s.Handle(ann.who, req); n != 0 {
			t.Errorf("%T changed %d blocks", req, n)
		}
	}
	now := [3]world.BlockID{w.At(wall[0], wall[1], wall[2]), w.At(floor[0], floor[1], floor[2]), w.At(air[0], air[1], air[2])}
	if now != was || !slices.Equal(land, s.World().StoredChunks()) {
		t.Errorf("the blocks were %v and are %v", was, now)
	}
}

func TestGearIsRefusedInsideADungeon(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	rich(s, ann.who)
	id := give(s, ann.who, gear.Piece{Slot: loot.Helm, Rarity: loot.Common, Line: gear.Melee, Numbers: loot.Numbers{Defense: 2}})
	goDungeon(t, s, ann.who, "root_cellar")
	s.Events(ann.who)
	kit := s.at(ann.who).kit
	for _, req := range []proto.Request{proto.Equip{Piece: id}, proto.Craft{Slot: loot.Legs, Line: gear.Melee}, proto.BreakDown{Piece: id}} {
		s.Handle(ann.who, req)
		if g := lastGear(t, s, ann.who); g.Refused != proto.NotDungeon {
			t.Errorf("%T was answered %d, want NotDungeon", req, g.Refused)
		}
	}
	if !s.at(ann.who).kit.Equal(kit) {
		t.Error("the kit changed inside")
	}
	s.Handle(ann.who, proto.SetWeapon{Family: progress.Bow})
	if s.at(ann.who).char.Hand != progress.SwordShield {
		t.Error("the weapon changed inside a dungeon")
	}
	// Home again, the same Equip is kept.
	s.Handle(ann.who, proto.DungeonAct{Act: proto.DungeonLeave})
	s.Events(ann.who)
	s.Handle(ann.who, proto.Equip{Piece: id})
	if g := lastGear(t, s, ann.who); g.Refused != proto.Kept {
		t.Errorf("Equip at home was answered %d", g.Refused)
	}
}

func TestADoorOpensWhenItsRoomIsBeaten(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	r := goDungeon(t, s, ann.who, "root_cellar")
	lay := r.delve.lay
	s.Events(ann.who)
	pass(s, dungeonBanner+0.1)
	if r.phase != proto.DungeonFight || r.delve.room != 0 || len(r.foes) != lay.Rooms[0].Room.Count() {
		t.Fatalf("after the banner: phase %d room %d, %d foes", r.phase, r.delve.room, len(r.foes))
	}
	for _, th := range r.foes {
		if !lay.Rooms[0].Inside(th.pos, 1) {
			t.Errorf("a foe appeared at %v, outside the first room", th.pos)
		}
	}
	// Up to the shut door: its words the first time, then only the lock.
	door := lay.Rooms[0].DoorAt
	byDoor := [3]float64{door[0], door[1], door[2] - 2}
	walk(s, ann.who, byDoor)
	pass(s, 0.05)
	walk(s, ann.who, lay.Rooms[0].Entry)
	pass(s, 0.05)
	walk(s, ann.who, byDoor)
	pass(s, 0.05)
	got := notes(s.Events(ann.who))
	if len(got) != 2 || got[0].Note != proto.NoteLocked || !got[0].First || got[1].Note != proto.NoteLocked || got[1].First {
		t.Fatalf("by the door Ann was told %+v", got)
	}
	for _, c := range lay.Rooms[0].Door {
		if r.delve.w.At(c[0], c[1], c[2]) != dungeon.DoorBlock {
			t.Fatal("the door is open with the foes out")
		}
	}
	// Walking into the next room is not possible yet, and does not bring
	// its foes out.
	pass(s, sparCue)
	beatRoom(s, r, s.at(ann.who))
	if r.phase != proto.DungeonOpen {
		t.Fatalf("the room beaten, the phase is %d", r.phase)
	}
	events := s.Events(ann.who)
	if n := notes(events); len(n) != 1 || n[0].Note != proto.NoteOpen || n[0].Place == [3]float64{} {
		t.Errorf("Ann was told %+v as the room was beaten", n)
	}
	opened := 0
	for _, ev := range events {
		if c, ok := ev.(proto.Chunk); ok {
			opened++
			for _, d := range lay.Rooms[0].Door {
				if d[0]/world.ChunkSize == c.At[0] && d[1]/world.ChunkSize == c.At[1] && d[2]/world.ChunkSize == c.At[2] {
					opened += 100
				}
			}
		}
	}
	if opened < 100 {
		t.Error("the door's chunk was not sent")
	}
	for _, c := range lay.Rooms[0].Door {
		if r.delve.w.At(c[0], c[1], c[2]) != world.Air {
			t.Fatal("the door is still shut")
		}
	}
	// The next room's foes come out when Ann walks in.
	pass(s, 1)
	if r.phase != proto.DungeonOpen {
		t.Error("the next room's foes came out with nobody in it")
	}
	intoRoom(s, r, ann.who, 1)
	if r.phase != proto.DungeonFight || r.delve.room != 1 || len(r.foes) != lay.Rooms[1].Room.Count() {
		t.Errorf("in room 1: phase %d room %d, %d foes", r.phase, r.delve.room, len(r.foes))
	}
}

func TestEveryFoeGivesItsXPAndLoot(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	r := goDungeon(t, s, ann.who, "root_cellar")
	pass(s, dungeonBanner+sparCue+0.1)
	s.Events(ann.who)
	p := s.at(ann.who)
	essence := p.kit.Essence
	n := len(r.foes)
	beatRoom(s, r, p)
	events := s.Events(ann.who)
	gains, found := 0, 0
	for _, ev := range events {
		switch e := ev.(type) {
		case proto.Progress:
			if e.XP != s.tuning().Awards.Enemy {
				t.Errorf("a foe gave %d XP, want %d", e.XP, s.tuning().Awards.Enemy)
			}
			gains++
		case proto.Found:
			found++
		}
	}
	if gains != n || found != n {
		t.Errorf("%d foes gave %d gains and %d finds", n, gains, found)
	}
	if p.kit.Essence <= essence {
		t.Error("no ember essence")
	}
	if h := r.delve.hauls[p]; h.xp != n*s.tuning().Awards.Enemy || h.found.Essence != p.kit.Essence-essence {
		t.Errorf("the haul is %+v", h)
	}
}

func TestADungeonIsClearedWithItsChestAndItsScreen(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	r := goDungeon(t, s, ann.who, "root_cellar")
	p := s.at(ann.who)
	xp := p.char.XP + 0
	s.Events(ann.who)
	clearRun(t, s, r, ann.who)
	events := s.Events(ann.who)
	if r.phase != proto.DungeonClear {
		t.Fatalf("the run is in phase %d", r.phase)
	}
	var haul *proto.DungeonHaul
	var deeds *proto.Deeds
	chest := 0
	var challenges []string
	opened := 0
	for _, ev := range events {
		switch e := ev.(type) {
		case proto.DungeonHaul:
			haul = &e
		case proto.Deeds:
			deeds = &e
		case proto.DungeonNote:
			switch e.Note {
			case proto.NoteChest:
				chest++
			case proto.NoteChallenge:
				challenges = append(challenges, e.Challenge)
			}
		case proto.Prop:
			if e.Kind == int(dungeon.Chest) && e.State == 1 {
				opened++
			}
		}
	}
	if chest != 1 || opened != 1 {
		t.Errorf("%d chest notes and %d chests opened", chest, opened)
	}
	foes := 0
	for _, room := range r.delve.d.Rooms {
		foes += room.Count()
	}
	a := s.tuning().Awards
	want := foes*a.Enemy + a.Chest + a.DungeonClear + a.DailyFirstClear // the day's first clear (#367 part 4)
	if haul == nil || haul.XP != want || haul.Found.Essence == 0 {
		t.Fatalf("the haul is %+v, want %d XP and some essence", haul, want)
	}
	if p.char.Level == 1 && p.char.XP != xp+want {
		t.Errorf("Ann has %d XP, want %d", p.char.XP, xp+want)
	}
	if deeds == nil || !deeds.Deeds.HasCleared("root_cellar") || !p.deeds.HasCleared("root_cellar") {
		t.Errorf("deeds %+v", deeds)
	}
	// The cellar was cleared before the water went down, by Ann alone
	// with no dodge roll or Shield Slam (#325).
	if !slices.Equal(challenges, []string{dungeon.Flood, dungeon.BraveAndBold}) || !p.deeds.HasDone(dungeon.Flood) || !p.deeds.HasDone(dungeon.BraveAndBold) {
		t.Errorf("challenges %v, done %v", challenges, p.deeds.Done)
	}
	// Again: a new run of the same dungeon, in a new world; the old one
	// goes.
	s.Handle(ann.who, proto.DungeonAct{Act: proto.DungeonAgain})
	again := s.runOf(p)
	if again == nil || again == r || again.delve.d.ID != "root_cellar" || s.Dungeons() != 1 || again.in == r.in {
		t.Fatalf("Again gave run %+v; %d runs", again, s.Dungeons())
	}
	e, _ := entered(t, s, ann.who, again.delve.w)
	if e.World != proto.Dungeon {
		t.Errorf("Again entered %+v", e)
	}
}

func TestTheClearScreenClosesHome(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	home := s.at(ann.who).pos
	r := goDungeon(t, s, ann.who, "root_cellar")
	clearRun(t, s, r, ann.who)
	s.Events(ann.who)
	pass(s, dungeonShown-1)
	if s.Dungeons() != 1 {
		t.Fatal("the clear screen closed early")
	}
	pass(s, 1.1)
	if s.Dungeons() != 0 || s.at(ann.who).in != proto.Land || s.at(ann.who).pos != home {
		t.Errorf("%d runs; Ann is in %d at %v", s.Dungeons(), s.at(ann.who).in, s.at(ann.who).pos)
	}
}

func TestTheFloodGoesDown(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	r := goDungeon(t, s, ann.who, "root_cellar")
	water := r.delve.lay.Water
	// The first room's foes stand still: alone, Ann would fall (#326).
	pass(s, dungeonBanner+sparCue+0.1)
	hold(r)
	pass(s, r.delve.d.FloodSeconds-1-s.now+r.delve.start)
	if r.delve.w.At(water[0][0], water[0][1], water[0][2]) != world.Water {
		t.Fatal("the water went down early")
	}
	pass(s, 1.1)
	for _, c := range water {
		if r.delve.w.At(c[0], c[1], c[2]) != world.Dirt {
			t.Fatalf("water at %v after the flood", c)
		}
	}
	s.Events(ann.who)
	clearRun(t, s, r, ann.who)
	if n := notes(s.Events(ann.who)); slices.ContainsFunc(n, func(n proto.DungeonNote) bool {
		return n.Note == proto.NoteChallenge && n.Challenge == dungeon.Flood
	}) {
		t.Error("Against the flood was done after the water went down")
	}
	if s.at(ann.who).deeds.HasDone(dungeon.Flood) || !s.at(ann.who).deeds.HasCleared("root_cellar") {
		t.Errorf("deeds %+v", s.at(ann.who).deeds)
	}
}

func TestAFinalHitBeforeTheFloodDeadlineBeatsTheFlood(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	r := goDungeon(t, s, ann.who, "root_cellar")
	deadline := r.delve.start + r.delve.d.FloodSeconds

	// Tick updates the flood before resolving a blow or projectile whose
	// exact landing time is earlier than the tick. The challenge follows
	// the hit's time even though the water is already down when it resolves.
	s.now = deadline + 0.1
	s.flood(r)
	if !slices.Contains(s.challengesDone(r, deadline-0.01), dungeon.Flood) {
		t.Fatal("a final hit before the deadline lost Against the flood")
	}
	if slices.Contains(s.challengesDone(r, deadline), dungeon.Flood) {
		t.Fatal("a final hit at the deadline beat Against the flood")
	}
}

// strikeAt stands a player facing a point from 1.5 blocks and lands a
// swing on it.
func strikeAt(s *Server, who int, at [3]float64) {
	from := [3]float64{at[0], dungeon.Floor, at[2] - 1.5}
	if at[0] < dungeon.MidX {
		from = [3]float64{at[0] + 1.5, dungeon.Floor, at[2]}
	} else if at[0] > dungeon.MidX+1 {
		from = [3]float64{at[0] - 1.5, dungeon.Floor, at[2]}
	}
	yaw := math.Atan2(at[2]-from[2], at[0]-from[0])
	s.Handle(who, proto.Moved{Pos: from, Yaw: yaw})
	s.Handle(who, proto.Stance{Fighting: true})
	s.Handle(who, proto.Strike{Skill: 0, Yaw: yaw})
	pass(s, 1)
}

func firstProp(r *run, kind dungeon.PropKind) *prop {
	for _, pr := range r.delve.props {
		if pr.Kind == kind && pr.Room == 0 {
			return pr
		}
	}
	return nil
}

func TestAHitBreaksGlassAndTheGardenIsNotUntouched(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	r := goDungeon(t, s, ann.who, "glasshouse")
	pane := firstProp(r, dungeon.Pane)
	s.Events(ann.who)
	strikeAt(s, ann.who, pane.Pos)
	if pane.state != 1 || !r.delve.glass {
		t.Fatal("the swing did not break the pane")
	}
	told := false
	for _, ev := range s.Events(ann.who) {
		if pr, ok := ev.(proto.Prop); ok && pr.ID == pane.id && pr.State == 1 {
			told = true
		}
	}
	if !told {
		t.Error("Ann was not told the pane broke")
	}
	clearRun(t, s, r, ann.who)
	if s.at(ann.who).deeds.HasDone(dungeon.Glass) {
		t.Error("Untouched garden was done with glass broken")
	}
}

func TestAnUntouchedGardenIsDone(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	r := goDungeon(t, s, ann.who, "glasshouse")
	clearRun(t, s, r, ann.who)
	if !s.at(ann.who).deeds.HasDone(dungeon.Glass) {
		t.Error("Untouched garden was not done")
	}
}

func TestAShotLightsALantern(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	s.at(ann.who).char.Hand = progress.Bow
	r := goDungeon(t, s, ann.who, "old_tree_hollow")
	lantern := firstProp(r, dungeon.Lantern)
	from := [3]float64{dungeon.MidX + 0.5, dungeon.Floor, lantern.Pos[2]}
	yaw := math.Atan2(lantern.Pos[2]-from[2], lantern.Pos[0]-from[0])
	s.Handle(ann.who, proto.Moved{Pos: from, Yaw: yaw})
	s.Handle(ann.who, proto.Stance{Fighting: true})
	s.Handle(ann.who, proto.Strike{Skill: 0, Yaw: yaw})
	pass(s, 2)
	if lantern.state != 1 || !r.delve.lit {
		t.Fatal("the arrow did not light the lantern")
	}
	clearRun(t, s, r, ann.who)
	if s.at(ann.who).deeds.HasDone(dungeon.Lights) {
		t.Error("Lights out was done with a lantern lit")
	}
}

func TestDeedsAreSavedAndToldOnJoining(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	r := goDungeon(t, s, ann.who, "root_cellar")
	clearRun(t, s, r, ann.who)
	s.Leave(ann.who)
	loaded := saveAndLoad(t, s)
	who, err := loaded.Join(hello("Ann"))
	if err != nil {
		t.Fatal(err)
	}
	var told *proto.Deeds
	for _, ev := range loaded.Events(who) {
		if d, ok := ev.(proto.Deeds); ok {
			told = &d
		}
	}
	if told == nil || !told.Deeds.HasCleared("root_cellar") || !told.Deeds.HasDone(dungeon.Flood) {
		t.Errorf("Ann was told %+v", told)
	}
}

func TestAnyRunEndsWhenEveryoneHasLeftIt(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	r := goDungeon(t, s, ann.who, "old_tree_hollow")
	pass(s, dungeonBanner+sparCue+0.1)
	if len(r.foes) == 0 {
		t.Fatal("no foes")
	}
	s.Handle(ann.who, proto.Travel{To: proto.Land})
	if s.Dungeons() != 0 || len(s.things) != 1 { // the dummy is left
		t.Errorf("%d runs and %d things after the last keeper left", s.Dungeons(), len(s.things))
	}
	if s.blocksOf(r.in) != nil {
		t.Error("the run's world is still held")
	}
}

// A dungeon's world number is above every workshop's: no keeper owns it
// as a workshop, and its blocks are the run's.
func TestADungeonWorldIsNoWorkshop(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	r := goDungeon(t, s, ann.who, "glasshouse")
	if workshopOwner(r.in) > 0 || workshopOwner(dungeonIn(1)) > 0 || !inDungeon(r.in) || inDungeon(workshopIn(ann.who)) {
		t.Errorf("world %d is owned as workshop %d", r.in, workshopOwner(r.in))
	}
	if s.blocksOf(r.in) != r.delve.w {
		t.Error("the run's world is not its blocks")
	}
}

// Each dodge roll counts for Brave and bold, also one that cancels no blow.
func TestAnyRollEndsBraveAndBold(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann").who
	r, p := goDungeon(t, s, ann, "root_cellar"), s.at(ann)
	if !s.braveAndBold(r, p) {
		t.Fatal("not brave at the start")
	}
	s.Handle(ann, proto.Motion{What: proto.MotionJump})
	if !s.braveAndBold(r, p) {
		t.Error("a jump counted as a roll")
	}
	s.Handle(ann, proto.Motion{What: proto.MotionRoll})
	if s.braveAndBold(r, p) {
		t.Error("a roll with no blow under way did not count")
	}
	delete(r.delve.guarded, p)
	s.Handle(ann, proto.Stance{Fighting: true})
	s.Handle(ann, proto.Block{On: true})
	if s.braveAndBold(r, p) {
		t.Error("a held block did not count (#635)")
	}
}
