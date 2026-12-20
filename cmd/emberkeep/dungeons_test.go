package main

import (
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// delver gives a game in a run of the root cellar, its start banner
// heard, and what it told the server.
func delver(t *testing.T) (*game, *said) {
	t.Helper()
	g := &game{valley: new(world.World), at: travel{realm: proto.Dungeon}}
	g.vitals = vitals{health: playerMost, most: playerMost}
	g.fight.Hold(combat.SwordAndShield)
	link := &said{}
	g.link = link
	setNow(g, 0)
	g.hear([]proto.Event{proto.DungeonState{Run: 3, Dungeon: "root_cellar", Phase: proto.DungeonStart, Rooms: 4}})
	if g.dungeon == nil || g.dungeon.run != 3 {
		t.Fatalf("the run is %+v", g.dungeon)
	}
	return g, link
}

func dungeonActs(l *said) []proto.DungeonAct {
	var out []proto.DungeonAct
	for _, r := range l.asked {
		if a, ok := r.(proto.DungeonAct); ok {
			out = append(out, a)
		}
	}
	return out
}

func TestAStartedRunShowsItsBannerAndThenItsNotesInTurn(t *testing.T) {
	g, _ := delver(t)
	d := g.dungeon
	if len(d.banners) != 1 || d.banners[0].kind != dungeonStartBanner {
		t.Fatalf("banners %+v", d.banners)
	}
	// Notes heard together show one after another, not over each other.
	g.hear([]proto.Event{proto.DungeonNote{Note: proto.NoteOpen}, proto.DungeonNote{Note: proto.NoteChest}})
	if len(d.banners) != 3 || d.banners[1].at != bannerSpan || d.banners[2].at != 2*bannerSpan {
		t.Fatalf("banners %+v", d.banners)
	}
	d.pass(10 * bannerSpan)
	if len(d.banners) != 0 {
		t.Errorf("banners left %+v", d.banners)
	}
	// A shut door's lock does not wait behind another lock.
	g.hear([]proto.Event{proto.DungeonNote{Note: proto.NoteLocked, First: true}, proto.DungeonNote{Note: proto.NoteLocked}})
	if len(d.banners) != 1 || d.banners[0].kind != dungeonLocked || !d.banners[0].first {
		t.Fatalf("banners %+v", d.banners)
	}
	d.pass(20 * bannerSpan)
	// A challenge that no tier has shows nothing.
	g.hear([]proto.Event{proto.DungeonNote{Note: proto.NoteChallenge, Challenge: "nowhere"}})
	g.hear([]proto.Event{proto.DungeonNote{Note: proto.NoteChallenge, Challenge: dungeon.Flood}})
	if len(d.banners) != 1 || challengeName(d.banners[0].challenge) != "Against the flood" {
		t.Errorf("banners %+v", d.banners)
	}
}

func TestTheClearScreenKeepsEndBossBanners(t *testing.T) {
	g, _ := delver(t)
	g.dungeon.banners = nil
	g.hear([]proto.Event{
		proto.DungeonNote{Note: proto.NoteCalmed},
		proto.DungeonNote{Note: proto.NoteEmber},
		proto.DungeonState{Run: 3, Dungeon: dungeonTier().End.ID, Phase: proto.DungeonClear, Room: 3, Rooms: 4},
	})
	bs := g.dungeon.banners
	if len(bs) != 2 || bs[0].say != "Nature Elemental calmed!" || bs[1].say != "You got the Spring Ember!" || bs[1].at != bannerSpan {
		t.Fatalf("clear-screen banners %+v", bs)
	}
}

func TestDungeonEventsLearnTheServerClock(t *testing.T) {
	stateGame := &game{at: travel{realm: proto.Dungeon}}
	setNow(stateGame, 10)
	stateGame.hear([]proto.Event{proto.DungeonState{
		Run: 3, Dungeon: "root_cellar", Phase: proto.DungeonStart, Rooms: 4, From: 1000,
	}})
	if d := stateGame.dungeon; d == nil || len(d.banners) != 1 || d.banners[0].at != 10 {
		t.Fatalf("the state banner is %+v", d)
	}

	noteGame := &game{at: travel{realm: proto.Dungeon}, dungeon: &delving{run: 3, id: "root_cellar"}}
	setNow(noteGame, 20)
	noteGame.hear([]proto.Event{proto.DungeonNote{Note: proto.NoteOpen, At: 2000}})
	if b := noteGame.dungeon.banners; len(b) != 1 || b[0].at != 20 {
		t.Fatalf("the note banner is %+v", b)
	}
}

func TestAQuickRunKeepsEveryBanner(t *testing.T) {
	d := &delving{}
	d.show(dungeonBanner{kind: dungeonStartBanner})
	for room := 0; room < dungeon.MaxRooms; room++ {
		d.show(dungeonBanner{kind: dungeonLocked})
		if room >= dungeon.MaxRooms-2 {
			d.show(dungeonBanner{kind: dungeonChest})
			d.show(dungeonBanner{kind: dungeonLocked}) // the keeper returned to the door
		}
		if room < dungeon.MaxRooms-1 {
			d.show(dungeonBanner{kind: dungeonOpen})
		}
	}
	d.show(dungeonBanner{kind: dungeonChallenge, challenge: dungeon.Glass})
	d.show(dungeonBanner{kind: dungeonWonBanner})
	if len(d.banners) != maxBanners || d.banners[len(d.banners)-2].kind != dungeonChallenge || d.banners[len(d.banners)-1].kind != dungeonWonBanner {
		t.Fatalf("banners %+v", d.banners)
	}
}

func TestTheClearScreenOpensAndItsButtonsAsk(t *testing.T) {
	g, link := delver(t)
	g.hear([]proto.Event{
		proto.DungeonHaul{XP: 120, Found: gear.Found{Essence: 9}},
		proto.DungeonState{Run: 3, Dungeon: "root_cellar", Phase: proto.DungeonClear, Room: 3, Rooms: 4},
	})
	if !g.clearing() || !g.inMenu() || g.dungeon.haul.XP != 120 {
		t.Fatalf("clearing %v, haul %+v", g.clearing(), g.dungeon.haul)
	}
	rows := clearRows(gear.Built(), g.dungeon.haul)
	if len(rows) < 2 || rows[0].words != "+120 XP" || rows[1].words != "+9 Ember Essence" {
		t.Errorf("rows %+v", rows)
	}
	g.dungeonAgain()
	if a := dungeonActs(link); len(a) != 1 || a[0].Act != proto.DungeonAgain || !g.busy() || g.at.going != proto.Dungeon {
		t.Fatalf("Again told %+v", a)
	}
	g.at.asked = 0
	g.leaveDungeon()
	if a := dungeonActs(link); len(a) != 2 || a[1].Act != proto.DungeonLeave || g.at.going != proto.Land {
		t.Errorf("Leave told %+v", a)
	}
}

func TestLeavingADungeonAsksFirst(t *testing.T) {
	g, link := delver(t)
	if !g.rowShown(rowLeaveDungeon) || g.rowShown(rowLeaveSpar) {
		t.Fatal("the menu does not offer to leave the dungeon")
	}
	g.escape()
	g.choose(rowLeaveDungeon)
	if !g.menu.asking || !g.menu.askDungeon || len(dungeonActs(link)) != 0 {
		t.Fatal("the question did not open")
	}
	g.answer(false) // Stay
	if g.menu.asking || g.menu.row != rowLeaveDungeon || len(dungeonActs(link)) != 0 {
		t.Fatal("Stay left")
	}
	g.choose(rowLeaveDungeon)
	g.escape() // Esc is Stay too
	if g.menu.asking || g.menu.askDungeon || !g.menu.open {
		t.Fatal("Esc did not stay")
	}
	g.choose(rowLeaveDungeon)
	g.answer(true)
	if a := dungeonActs(link); len(a) != 1 || a[0].Act != proto.DungeonLeave || g.menu.open {
		t.Errorf("Leave told %+v; menu open %v", a, g.menu.open)
	}
	// Outside a dungeon the row is not there.
	g2, _ := sparrer()
	if g2.rowShown(rowLeaveDungeon) {
		t.Error("the row shows outside a dungeon")
	}
}

func TestInsideADungeonTheGuidesWaysAndGearWait(t *testing.T) {
	g, link := delver(t)
	for _, e := range []guideEntry{guideLand, guideGrounds, guideWorkshop} {
		if _, to, why := g.goTo(e); to >= 0 && why != "Not inside a dungeon!" {
			t.Errorf("entry %d goes to %d from a dungeon", e, to)
		}
	}
	if g.weaponWhy() != "Not inside a dungeon!" || g.gearWhy() != "Not inside a dungeon!" || g.dungeonWhy() != "Not inside a dungeon!" {
		t.Error("gear and weapons are not refused inside")
	}
	g.goDungeon("glasshouse")
	if len(dungeonActs(link)) != 0 {
		t.Error("a dungeon started from inside one")
	}
	g.toggleGuide()
	if g.guide.entry != guideDungeons || g.guideNote(guideDungeons) != "Here" {
		t.Errorf("the Guide opened at %d", g.guide.entry)
	}
	// Flying is not for dungeons.
	g.toggleFlying()
	if g.flying {
		t.Error("the player flies in a dungeon")
	}
}

func TestGoFromTheGuideStartsARun(t *testing.T) {
	g, link := sparrer()
	g.at.realm = proto.Land
	g.goDungeon("old_tree_hollow")
	a := dungeonActs(link)
	if len(a) != 1 || a[0] != (proto.DungeonAct{Act: proto.DungeonGo, ID: "old_tree_hollow"}) || g.at.going != proto.Dungeon {
		t.Fatalf("Go told %+v", a)
	}
	// Not from a Sparring run.
	g2, link2 := sparrer()
	state(g2, 1, proto.SparFight, 1, 3, 10)
	g2.goDungeon("glasshouse")
	if len(dungeonActs(link2)) != 0 || g2.dungeonWhy() != "Not while fighting!" {
		t.Error("a dungeon started from a Sparring run")
	}
}

func TestEnteringAnotherWorldEndsTheRun(t *testing.T) {
	g, _ := delver(t)
	g.hear([]proto.Event{proto.Prop{ID: 4, Kind: int(dungeon.Chest), Pos: [3]float64{1, 2, 3}}})
	if len(g.props) != 1 {
		t.Fatal("the chest was not kept")
	}
	if !g.enters(proto.Entered{World: proto.Land, At: [3]float64{1, 2, 3}}) || g.dungeon != nil || g.props != nil {
		t.Errorf("after going home: run %+v, props %v", g.dungeon, g.props)
	}
	if !g.enters(proto.Entered{World: proto.Dungeon, At: [3]float64{1, 2, 3}}) || g.at.realm != proto.Dungeon {
		t.Error("the game does not enter a dungeon")
	}
	g.hear([]proto.Event{proto.Prop{ID: 5, Kind: 99}})
	if len(g.props) != 0 {
		t.Error("a prop of no kind was kept")
	}
}

func TestADownedKeeperInADungeonStaysStill(t *testing.T) {
	g, _ := delver(t)
	g.hear([]proto.Event{proto.Downed{Who: me, At: 0, UpAt: 4}})
	if !g.downed() || g.spar != nil {
		t.Fatalf("downed %v", g.downed())
	}
	g.hear([]proto.Event{proto.Up{Who: me, Pos: [3]float64{160, 16, 162}, Yaw: 1, Health: 60, SafeUntil: 2}})
	if g.downed() || g.player.Pos != [3]float64{160, 16, 162} {
		t.Errorf("up: downed %v at %v", g.downed(), g.player.Pos)
	}
}

func TestChallengesShowWhatTheKeeperHasDone(t *testing.T) {
	g := &game{}
	var glass, elemental, party *challenge
	for _, tier := range gameTiers {
		for i := range tier.Challenges {
			switch tier.Challenges[i].ID {
			case dungeon.Glass:
				glass = &tier.Challenges[i]
			case dungeon.LetThemGrow:
				elemental = &tier.Challenges[i]
			case dungeon.TwoAgainstFour:
				party = &tier.Challenges[i]
			}
		}
	}
	if glass == nil || elemental == nil || party == nil {
		t.Fatal("the challenges are not in the tier")
	}
	// The Elemental's Garden's can be done (#325), and the party's (#326):
	// every Spring challenge.
	if !playable(elemental) || !playable(party) {
		t.Error("the garden's or the party's challenges are not open")
	}
	if g.done(glass) || !playable(glass) {
		t.Fatal("a challenge was done before it was")
	}
	g.hear([]proto.Event{proto.Deeds{Deeds: dungeon.Deeds{Done: []string{dungeon.Glass}}}})
	if !g.done(glass) || g.done(elemental) {
		t.Error("the deeds were not taken")
	}
	if strings.Contains(comingSoon, "first dungeon") {
		t.Error("the challenges still wait for the first dungeon")
	}
}
