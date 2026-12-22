package server

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/TysonLabs/emberkeep/internal/gear"
	keepplan "github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// sureRoll is a Rand whose every chance comes: Float64 is 0, IntN the
// least.
type sureRoll struct{}

func (sureRoll) IntN(int) int     { return 0 }
func (sureRoll) Float64() float64 { return 0 }

// lootServer gives a server with the Keep's wards and chests placed, its
// rolls sure, on a Keep day.
func lootServer(t *testing.T, capacity int, day int64) *Server {
	t.Helper()
	s := wardServer(t, capacity)
	s.rolls = sureRoll{}
	s.clock = func() int64 { return day }
	return s
}

// chestNamedT gives a chest of a server by its id.
func chestNamedT(t *testing.T, s *Server, id string) *keepChest {
	t.Helper()
	c := s.chestNamed(id)
	if c == nil {
		t.Fatalf("no chest %q", id)
	}
	return c
}

// boardSpot gives a floor within the board's reach, in front of it.
func boardSpot(t *testing.T, s *Server) [3]float64 {
	t.Helper()
	bx, by, bz, _, ok := s.land.KeepBoard()
	if !ok {
		t.Fatal("the land has no quest board")
	}
	reach := s.keepBounties().BoardReach
	for d := 2; d < int(reach)-1; d++ {
		for _, o := range [][2]int{{0, d}, {0, -d}, {d, 0}, {-d, 0}} {
			x, z := bx+o[0], bz+o[1]
			for y := by + 3; y >= by-3; y-- {
				if s.standable(x, y, z) {
					return [3]float64{float64(x) + 0.5, float64(y), float64(z) + 0.5}
				}
			}
		}
	}
	t.Fatal("no floor in front of the board")
	return [3]float64{}
}

// keepNotes gives a keeper's KeepNotes since the last look.
func keepNotes(s *Server, who int) []proto.KeepNote { return events[proto.KeepNote](s, who) }

func hasKeepNote(ns []proto.KeepNote, note int, id string) bool {
	return slices.ContainsFunc(ns, func(n proto.KeepNote) bool { return n.Note == note && n.ID == id })
}

// dayOffering gives a day the shipped board offers a bounty.
func dayOffering(t *testing.T, s *Server, id string) int64 {
	t.Helper()
	for day := int64(20000); day < 20100; day++ {
		if slices.Contains(s.keepBounties().Offers(day), id) {
			return day
		}
	}
	t.Fatalf("no day offers %q", id)
	return 0
}

// Every chest of loot.json stands on a floor in its ward in the game's
// Keep, and a joining keeper is told where each is and their ledger.
func TestEveryKeepChestHasAFloor(t *testing.T) {
	t.Parallel()
	s := lootServer(t, 2, 20000)
	ann := join(t, s, "Ann")
	rules := s.keepLoot()
	rooms := len(s.land.KeepSecrets().Rooms) // a chest in each hidden room, after the wards'
	if len(s.keepChests) != len(rules.Chests)+rooms {
		t.Fatalf("%d chests placed, the file has %d and the Keep %d hidden rooms", len(s.keepChests), len(rules.Chests), rooms)
	}
	for i, c := range s.keepChests[:len(rules.Chests)] {
		kw := wardNamed(t, s, rules.Chests[i].Ward)
		x, y, z := int(math.Floor(c.pos[0])), int(c.pos[1]), int(math.Floor(c.pos[2]))
		if !s.standable(x, y, z) || !kw.holds(c.pos) || c.level != kw.levels[1] {
			t.Errorf("chest %s at %v (level %d) is no floor of %s", c.id, c.pos, c.level, kw.name)
		}
	}
	_ = ann
	s2 := lootServer(t, 2, 20000)
	who, err := s2.Join(hello("Bob"))
	if err != nil {
		t.Fatal(err)
	}
	var chests *proto.KeepChests
	var ledger *proto.KeepLedger
	for _, e := range s2.Events(who) {
		switch e := e.(type) {
		case proto.KeepChests:
			chests = &e
		case proto.KeepLedger:
			ledger = &e
		}
	}
	if chests == nil || len(chests.Chests) != len(rules.Chests)+rooms || ledger == nil || ledger.Day != 20000 || len(ledger.Offers) != 3 {
		t.Errorf("on joining: chests %+v, ledger %+v", chests, ledger)
	}
}

// A chest is each keeper's own: Ann opens it and gets its XP and loot;
// she cannot open it again today; Bob opens the same chest and gets his
// own. A keeper not at it is told they are too far.
func TestAKeepChestIsEachKeepersOwn(t *testing.T) {
	t.Parallel()
	s := lootServer(t, 3, 20000)
	ann, bob, cy := join(t, s, "Ann"), join(t, s, "Bob"), join(t, s, "Cy")
	c := chestNamedT(t, s, "garden_chest_west")
	stepTo(s, ann, c.pos)
	stepTo(s, bob, c.pos)
	for _, k := range []*client{ann, bob, cy} {
		s.Events(k.who)
	}
	xp := s.at(ann.who).char.XP
	s.Handle(ann.who, proto.OpenChest{ID: c.id})
	evs := s.Events(ann.who)
	var found []proto.Found
	var prog []proto.Progress
	var ns []proto.KeepNote
	for _, e := range evs {
		switch e := e.(type) {
		case proto.Found:
			found = append(found, e)
		case proto.Progress:
			prog = append(prog, e)
		case proto.KeepNote:
			ns = append(ns, e)
		}
	}
	want := s.keepLoot().Band(c.level).Chest
	if !hasKeepNote(ns, proto.NoteChestOpened, c.id) || len(found) != 1 || len(found[0].Found.Pieces) != 1 {
		t.Fatalf("Ann opened the chest: notes %+v, found %+v", ns, found)
	}
	if len(prog) != 1 || prog[0].XP != want.XP || prog[0].For != proto.XPChest || s.at(ann.who).char.XP != xp+want.XP {
		t.Errorf("Ann's XP: %+v, want %d for the chest", prog, want.XP)
	}
	s.Handle(ann.who, proto.OpenChest{ID: c.id})
	if ns := keepNotes(s, ann.who); !hasKeepNote(ns, proto.NoteChestEmpty, c.id) {
		t.Errorf("Ann opened it again today: %+v", ns)
	}
	s.Handle(bob.who, proto.OpenChest{ID: c.id})
	if ns := keepNotes(s, bob.who); !hasKeepNote(ns, proto.NoteChestOpened, c.id) {
		t.Errorf("Bob could not open the chest Ann opened: %+v", ns)
	}
	s.Handle(cy.who, proto.OpenChest{ID: c.id})
	if ns := keepNotes(s, cy.who); !hasKeepNote(ns, proto.NoteFar, c.id) {
		t.Errorf("Cy, far away, was not told: %+v", ns)
	}
	if _, ok := s.at(cy.who).ledger.OpenedOn(c.id); ok {
		t.Error("Cy's ledger has the chest")
	}
	s.Handle(ann.who, proto.OpenChest{ID: "no_such_chest"})
	if len(s.Events(ann.who)) != 0 {
		t.Error("a chest that is not was answered")
	}
}

// A ward's chest fills again for a keeper when a new Keep day starts, and
// every keeper here is told the new day.
func TestAWardChestFillsAgainTheNextDay(t *testing.T) {
	t.Parallel()
	s := lootServer(t, 2, 20000)
	ann := join(t, s, "Ann")
	c := chestNamedT(t, s, "barracks_chest_east")
	stepTo(s, ann, c.pos)
	pass(s, 1.5)
	s.Handle(ann.who, proto.OpenChest{ID: c.id})
	s.Events(ann.who)
	day := int64(20001)
	s.clock = func() int64 { return day }
	pass(s, 1.5)
	ls := events[proto.KeepLedger](s, ann.who)
	if len(ls) != 1 || ls[0].Day != day {
		t.Fatalf("the new day was told as %+v", ls)
	}
	s.Handle(ann.who, proto.OpenChest{ID: c.id})
	if ns := keepNotes(s, ann.who); !hasKeepNote(ns, proto.NoteChestOpened, c.id) {
		t.Errorf("the chest did not fill again the next day: %+v", ns)
	}
}

// A keeper who joins just before the day boundary is told the new day
// even when the first day tick is just after it. Joining is what first
// observes the old day; the tick must not mistake the new one for the
// server's initial observation.
func TestTheFirstKeepDayTickNoticesAChangeAfterJoin(t *testing.T) {
	t.Parallel()
	s := lootServer(t, 2, 20000)
	ann := join(t, s, "Ann")
	s.Events(ann.who)
	s.clock = func() int64 { return 20001 }

	pass(s, 0.05)
	ls := events[proto.KeepLedger](s, ann.who)
	if len(ls) != 1 || ls[0].Day != 20001 {
		t.Fatalf("the first day tick after the boundary told %+v", ls)
	}
}

// The Keep's day starts at the board's hour, server time: 03:59 is the
// day before, 04:00 the new day.
func TestTheKeepsDayStartsAtFour(t *testing.T) {
	t.Parallel()
	zone := time.FixedZone("here", -5*3600)
	before := time.Date(2026, 12, 21, 3, 59, 0, 0, zone)
	after := time.Date(2026, 12, 21, 4, 0, 0, 0, zone)
	if a, b := keepDayOf(before, 4), keepDayOf(after, 4); b != a+1 {
		t.Errorf("03:59 is day %d, 04:00 day %d", a, b)
	}
	if a, b := keepDayOf(after, 4), keepDayOf(after.Add(23*time.Hour+59*time.Minute), 4); a != b {
		t.Errorf("04:00 is day %d and 03:59 the next morning %d", a, b)
	}
	if got := keepDayOf(time.Date(1969, 12, 31, 12, 0, 0, 0, time.UTC), 4); got != -1 {
		t.Errorf("a day before 1970 is %d, want -1", got)
	}
}

// Every keeper in a ward rolls their own drop when a creature falls, by
// its level: a low ward's drops are its band's and a high ward's its
// band's. A keeper out of the ward gets none.
func TestWardCreaturesDropByLevel(t *testing.T) {
	t.Parallel()
	s := lootServer(t, 3, 20000)
	ann, bob, cy := join(t, s, "Ann"), join(t, s, "Bob"), join(t, s, "Cy")
	for _, c := range []struct {
		ward     string
		material string
	}{{"Garden Ward", s.keepLoot().Band(1).Drop.Material}, {"Spire Court", s.keepLoot().Band(10).Drop.Material}} {
		kw := wardNamed(t, s, c.ward)
		spot := wardSpot(t, s, kw, true, 3, 40, 15)
		stepTo(s, ann, spot)
		stepTo(s, bob, spot)
		pass(s, 0.1)
		for _, k := range []*client{ann, bob, cy} {
			s.Events(k.who)
		}
		var foe *thing
		for _, sl := range kw.slots {
			if sl.thing != nil && sl.thing.loot == gear.FromEnemy {
				foe = sl.thing
				break
			}
		}
		if foe == nil {
			t.Fatalf("%s: no creature out", c.ward)
		}
		want := s.keepLoot().Band(foe.level).Drop
		s.defeat(foe, s.now)
		for _, k := range []*client{ann, bob} {
			fs := events[proto.Found](s, k.who)
			if len(fs) != 1 || fs[0].Found.Materials[want.Material] != want.Count[0] || fs[0].Found.Essence != want.Essence[0] {
				t.Errorf("%s: keeper %d found %+v, want %v", c.ward, k.who, fs, want)
			}
		}
		if fs := events[proto.Found](s, cy.who); len(fs) != 0 {
			t.Errorf("%s: Cy, out of the ward, found %+v", c.ward, fs)
		}
		// The Garden Ward's creatures may drop the Gardener's Key (loot.json
		// keys, K8's giveKey); the rolls are sure here. Cy, out of the
		// ward, gets none.
		if c.ward == "Garden Ward" {
			for _, k := range []*client{ann, bob} {
				if !s.at(k.who).finds.Has("gardeners_key") {
					t.Errorf("keeper %d has no Gardener's Key from the Garden Ward", k.who)
				}
			}
			if s.at(cy.who).finds.Has("gardeners_key") {
				t.Error("Cy, out of the ward, has the Gardener's Key")
			}
		}
		if want.Material != c.material {
			t.Errorf("%s: level %d dropped %s, want the band's %s", c.ward, foe.level, want.Material, c.material)
		}
	}
	if s.keepLoot().Band(1).Drop.Material == s.keepLoot().Band(10).Drop.Material {
		t.Error("the lowest and highest bands drop the same material")
	}
}

// shortBounties gives the shipped board with every goal counting to
// most, at most, so a test reaches them quickly.
func shortBounties(s *Server, most int) *keepplan.Bounties {
	b := *s.keepBounties()
	b.List = slices.Clone(b.List)
	for i := range b.List {
		b.List[i].Goal.Count = min(b.List[i].Goal.Count, most)
	}
	return &b
}

// A bounty is taken at the board, counts as its goal is met, and is
// claimed at the board for its reward, once. One the board does not offer
// today cannot be taken, nor one claimed before it is done.
func TestABountyIsTakenCountedAndClaimed(t *testing.T) {
	t.Parallel()
	s := lootServer(t, 2, 0)
	day := dayOffering(t, s, "garden_sweep")
	s.clock = func() int64 { return day }
	s.bountyRules = shortBounties(s, 2)
	ann := join(t, s, "Ann")
	board := boardSpot(t, s)
	kw := wardNamed(t, s, "Garden Ward")
	spot := wardSpot(t, s, kw, true, 3, 40, 15)

	stepTo(s, ann, spot)
	s.Events(ann.who)
	s.Handle(ann.who, proto.BountyAct{Act: proto.BountyTake, ID: "garden_sweep"})
	if ns := keepNotes(s, ann.who); !hasKeepNote(ns, proto.NoteFar, "garden_sweep") {
		t.Errorf("Ann took a bounty far from the board: %+v", ns)
	}
	stepTo(s, ann, board)
	s.Events(ann.who)
	var other string
	for _, b := range s.keepBounties().List {
		if !slices.Contains(s.keepBounties().Offers(day), b.ID) {
			other = b.ID
			break
		}
	}
	s.Handle(ann.who, proto.BountyAct{Act: proto.BountyTake, ID: other})
	if ns := keepNotes(s, ann.who); !hasKeepNote(ns, proto.NoteNotOffered, other) {
		t.Errorf("Ann took %s, not offered today: %+v", other, ns)
	}
	s.Handle(ann.who, proto.BountyAct{Act: proto.BountyTake, ID: "garden_sweep"})
	if ns := keepNotes(s, ann.who); !hasKeepNote(ns, proto.NoteTook, "garden_sweep") {
		t.Fatalf("Ann could not take the bounty: %+v", ns)
	}
	s.Handle(ann.who, proto.BountyAct{Act: proto.BountyClaim, ID: "garden_sweep"})
	if ns := keepNotes(s, ann.who); !hasKeepNote(ns, proto.NoteNotDone, "garden_sweep") {
		t.Errorf("Ann claimed a bounty not done: %+v", ns)
	}

	stepTo(s, ann, spot)
	pass(s, 0.1)
	s.Events(ann.who)
	var counts []int
	for _, sl := range kw.slots[:2] {
		s.defeat(sl.thing, s.now)
		for _, n := range keepNotes(s, ann.who) {
			if n.ID == "garden_sweep" {
				counts = append(counts, n.Note, n.Count)
			}
		}
	}
	if want := []int{proto.NoteCounted, 1, proto.NoteDone, 2}; !slices.Equal(counts, want) {
		t.Errorf("the defeats counted %v, want %v", counts, want)
	}

	stepTo(s, ann, board)
	s.Events(ann.who)
	xp := s.at(ann.who).char.XP
	s.Handle(ann.who, proto.BountyAct{Act: proto.BountyClaim, ID: "garden_sweep"})
	reward, _ := s.keepBounties().Bounty("garden_sweep")
	var claimed bool
	var prog []proto.Progress
	var found []proto.Found
	for _, e := range s.Events(ann.who) {
		switch e := e.(type) {
		case proto.KeepNote:
			claimed = claimed || e.Note == proto.NoteClaimed
		case proto.Progress:
			prog = append(prog, e)
		case proto.Found:
			found = append(found, e)
		}
	}
	if !claimed || len(prog) != 1 || prog[0].For != proto.XPBounty || prog[0].XP != reward.Reward.XP || len(found) != 1 {
		t.Fatalf("the claim: claimed %v, progress %+v, found %+v", claimed, prog, found)
	}
	if got := s.at(ann.who).char.XP; got <= xp && s.at(ann.who).char.Level == 1 {
		t.Errorf("Ann's XP did not grow: %d", got)
	}
	s.Handle(ann.who, proto.BountyAct{Act: proto.BountyClaim, ID: "garden_sweep"})
	if ns := keepNotes(s, ann.who); !hasKeepNote(ns, proto.NoteNotDone, "garden_sweep") || len(events[proto.Found](s, ann.who)) != 0 {
		t.Errorf("Ann claimed the bounty twice: %+v", ns)
	}
}

// Friends share a bounty's counting: a friend in the keeper's party near
// them counts with them, a keeper not in their party does not, and a
// friend far away does not.
func TestFriendsNearShareABountysCount(t *testing.T) {
	t.Parallel()
	s, who := partyOfN(t, 3, Config{})
	day := dayOffering(t, s, "reach_middle")
	s.clock = func() int64 { return day }
	s.makeWards()
	ann, bo, cy := s.at(who[0]), s.at(who[1]), s.at(who[2])
	dan := s.at(join(t, s, "Dan").who)
	for _, p := range []*player{ann, bo, cy, dan} {
		l, _ := p.ledger.Today(day).Take("reach_middle")
		p.ledger = l
	}
	kw := wardNamed(t, s, "Middle Ward")
	spot := wardSpot(t, s, kw, true, 3, 40, 15)
	near := [3]float64{spot[0] + 5, spot[1], spot[2]}
	ann.pos, bo.pos, dan.pos = spot, near, near
	cy.pos = [3]float64{spot[0] + 200, spot[1], spot[2]}
	s.countReach(ann, kw)
	for _, c := range []struct {
		p    *player
		want int
	}{{ann, 1}, {bo, 1}, {cy, 0}, {dan, 0}} {
		if tk, _ := c.p.ledger.Taken("reach_middle"); tk.Count != c.want {
			t.Errorf("%s counted %d, want %d", c.p.name, tk.Count, c.want)
		}
	}
	// Each keeper counts once for a creature, however many friends near.
	s.countBounties([]*player{ann, bo}, true, func(keepplan.Goal) bool { return true })
	if tk, _ := bo.ledger.Taken("reach_middle"); tk.Count != 1 {
		t.Errorf("Bo counted twice: %d", tk.Count)
	}
}

// Coming into a ward counts on a bounty to reach it.
func TestComingIntoAWardCountsOnAReachBounty(t *testing.T) {
	t.Parallel()
	s := lootServer(t, 2, 0)
	day := dayOffering(t, s, "reach_middle")
	s.clock = func() int64 { return day }
	ann := join(t, s, "Ann")
	stepTo(s, ann, boardSpot(t, s))
	s.Handle(ann.who, proto.BountyAct{Act: proto.BountyTake, ID: "reach_middle"})
	s.Events(ann.who)
	kw := wardNamed(t, s, "Middle Ward")
	stepTo(s, ann, wardSpot(t, s, kw, true, 3, 40, 15))
	pass(s, 0.1)
	if ns := keepNotes(s, ann.who); !hasKeepNote(ns, proto.NoteDone, "reach_middle") {
		t.Errorf("coming into the Middle Ward did not reach the bounty: %+v", ns)
	}
}

// A new day takes away the bounties a keeper took and offers new ones.
func TestANewDayClearsTheBounties(t *testing.T) {
	t.Parallel()
	s := lootServer(t, 2, 0)
	day := dayOffering(t, s, "garden_sweep")
	s.clock = func() int64 { return day }
	ann := join(t, s, "Ann")
	stepTo(s, ann, boardSpot(t, s))
	pass(s, 1.5)
	s.Handle(ann.who, proto.BountyAct{Act: proto.BountyTake, ID: "garden_sweep"})
	s.Events(ann.who)
	s.clock = func() int64 { return day + 1 }
	pass(s, 1.5)
	ls := events[proto.KeepLedger](s, ann.who)
	if len(ls) != 1 || len(ls[0].Ledger.Bounties) != 0 || ls[0].Ledger.Day != day+1 || slices.Equal(ls[0].Offers, s.keepBounties().Offers(day)) {
		t.Errorf("the new day: %+v", ls)
	}
}

// A keeper's ledger is saved with the world and read back; a world of the
// form before keeps no ledger; a chest or a bounty the data no longer has
// is forgotten.
func TestTheLedgerIsSavedAndLoaded(t *testing.T) {
	t.Parallel()
	s := lootServer(t, 2, 0)
	day := dayOffering(t, s, "garden_sweep")
	s.clock = func() int64 { return day }
	ann := join(t, s, "Ann")
	c := chestNamedT(t, s, "garden_chest_east")
	stepTo(s, ann, c.pos)
	s.Handle(ann.who, proto.OpenChest{ID: c.id})
	stepTo(s, ann, boardSpot(t, s))
	s.Handle(ann.who, proto.BountyAct{Act: proto.BountyTake, ID: "garden_sweep"})
	p := s.at(ann.who)
	p.ledger, _ = p.ledger.Count("garden_sweep", 3, 8)
	p.ledger = p.ledger.Open("gone_chest", day)
	want := p.ledger

	loaded := saved(t, s, saveForm, "")
	got := loaded.players[0].ledger
	if got.Day != want.Day || len(got.Bounties) != 1 || got.Bounties[0] != want.Bounties[0] || len(got.Chests) != 1 || got.Chests[0].ID != c.id {
		t.Errorf("loaded %+v, saved %+v (gone_chest forgotten)", got, want)
	}
	if old := saved(t, s, ledgerForm-1, ""); len(old.players[0].ledger.Chests) != 0 || len(old.players[0].ledger.Bounties) != 0 {
		t.Errorf("a form %d world has a ledger: %+v", ledgerForm-1, old.players[0].ledger)
	}
}

// Each hidden room of the Keep (K8) has a chest of its own, by the room's
// id, on the room's floor: it opens once for good for each keeper, gives
// the secret chest's reward, and stays open the next day.
func TestEveryHiddenRoomHasAChestThatOpensOnce(t *testing.T) {
	t.Parallel()
	s := lootServer(t, 2, 20000)
	rooms := s.land.KeepSecrets().Rooms
	if len(rooms) == 0 {
		t.Fatal("the Keep has no hidden rooms")
	}
	for _, r := range rooms {
		c := chestNamedT(t, s, r.ID)
		x, y, z := int(math.Floor(c.pos[0])), int(c.pos[1]), int(math.Floor(c.pos[2]))
		if !c.secret || x < r.X0 || x >= r.X1 || y < r.Y0 || y >= r.Y1 || z < r.Z0 || z >= r.Z1 || !s.standable(x, y, z) {
			t.Errorf("room %s: chest %+v is not on a floor inside %v", r.ID, c, r)
		}
	}
	ann := join(t, s, "Ann")
	c := chestNamedT(t, s, rooms[0].ID)
	stepTo(s, ann, c.pos)
	s.Events(ann.who)
	s.Handle(ann.who, proto.OpenChest{ID: c.id})
	if ns := keepNotes(s, ann.who); !hasKeepNote(ns, proto.NoteChestOpened, c.id) {
		t.Fatalf("opening the room's chest: %+v", ns)
	}
	s.clock = func() int64 { return 20001 }
	s.Handle(ann.who, proto.OpenChest{ID: c.id})
	if ns := keepNotes(s, ann.who); !hasKeepNote(ns, proto.NoteChestEmpty, c.id) {
		t.Errorf("the room's chest the next day: %+v, want it empty for good", ns)
	}
	// The room's id stays in a saved ledger.
	loaded := saved(t, s, saveForm, "")
	if _, ok := loaded.players[0].ledger.OpenedOn(c.id); !ok {
		t.Errorf("the room's chest is forgotten on loading: %+v", loaded.players[0].ledger)
	}
}

// A ward's chest may hold a key of the Keep (loot.json keys), given with
// K8's giveKey. A keeper who carries the key is not given it again, and
// hears nothing of it.
func TestAKeyIsFoundInAChest(t *testing.T) {
	t.Parallel()
	s := lootServer(t, 2, 20000)
	ann := join(t, s, "Ann")
	c := chestNamedT(t, s, "garden_chest_east")
	stepTo(s, ann, c.pos)
	s.Events(ann.who)
	s.Handle(ann.who, proto.OpenChest{ID: c.id})
	if !s.at(ann.who).finds.Has("gardeners_key") {
		t.Fatal("the chest gave no Gardener's Key")
	}
	if ns := events[proto.SecretNote](s, ann.who); len(ns) != 1 || ns[0].Note != proto.SecretKey || ns[0].ID != "gardeners_key" {
		t.Errorf("finding the key: %+v", ns)
	}
	s.clock = func() int64 { return 20001 }
	s.Handle(ann.who, proto.OpenChest{ID: c.id})
	if ns := events[proto.SecretNote](s, ann.who); len(ns) != 0 {
		t.Errorf("the chest again, with the key: %+v", ns)
	}
}

// A world of form 16 (K8's) loads with each keeper's finds and an empty
// ledger; form 17 keeps both: the explicit way from 16 to 17 (#441
// carries saves forward from here).
func TestAForm16WorldLoadsWithAnEmptyLedger(t *testing.T) {
	t.Parallel()
	s := lootServer(t, 1, 20000)
	ann := join(t, s, "Ann")
	c := chestNamedT(t, s, "garden_chest_east")
	stepTo(s, ann, c.pos)
	s.Handle(ann.who, proto.OpenChest{ID: c.id}) // the Gardener's Key too
	if ledgerForm != 17 || secretsForm != 16 || saveForm != 17 {
		t.Fatalf("forms: ledger %d, secrets %d, save %d", ledgerForm, secretsForm, saveForm)
	}
	old := saved(t, s, 16, "").players[0]
	if !old.finds.Has("gardeners_key") {
		t.Errorf("a form 16 world lost Ann's finds: %+v", old.finds)
	}
	if len(old.ledger.Chests)+len(old.ledger.Bounties) != 0 {
		t.Errorf("a form 16 world has a ledger: %+v", old.ledger)
	}
	now := saved(t, s, 17, "").players[0]
	if _, ok := now.ledger.OpenedOn(c.id); !ok || !now.finds.Has("gardeners_key") {
		t.Errorf("a form 17 world: ledger %+v, finds %+v", now.ledger, now.finds)
	}
}
