package main

import (
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Parties, downed and revive on the game's side (#326).

func partyActs(l *said) []proto.PartyAct {
	var out []proto.PartyAct
	for _, r := range l.asked {
		if a, ok := r.(proto.PartyAct); ok {
			out = append(out, a)
		}
	}
	return out
}

func TestInviteFriendsAsksForEachKeeperNotYetAsked(t *testing.T) {
	g, link := delver(t)
	g.hear([]proto.Event{proto.Party{
		Members: []proto.PartyKeeper{{Who: me, Name: "Ann"}, {Who: me + 1, Name: "Bo", Weapon: progress.Bow}},
		Keepers: []proto.PartyKeeper{{Who: me + 1, Name: "Bo"}, {Who: me + 2, Name: "Cy", Invited: true}, {Who: me + 3, Name: "Di"}},
	}})
	if !g.inParty() || !g.waiting() || !g.mayInvite() {
		t.Fatalf("in a party %v, waiting %v, may invite %v", g.inParty(), g.waiting(), g.mayInvite())
	}
	g.inviteFriends()
	if a := partyActs(link); len(a) != 1 || a[0] != (proto.PartyAct{Act: proto.PartyInvite, Who: me + 3}) {
		t.Errorf("invited %+v; want Di alone", a)
	}
	if k, ok := g.keeperOf(me + 1); !ok || k.Weapon != progress.Bow {
		t.Errorf("Bo is %+v", k)
	}
}

func TestAFamilyRefusalShowsOnThePartyPage(t *testing.T) {
	g := &game{}
	g.hear([]proto.Event{proto.Party{Members: []proto.PartyKeeper{
		{Who: me, Name: "Ann", Weapon: progress.SwordShield},
		{Who: me + 2, Name: "Cy", Weapon: progress.SwordShield},
	}}})
	g.hear([]proto.Event{proto.DungeonNote{Note: proto.NoteFamily, Who: [2]int{me, me + 2}}})
	if g.partyNote.note != proto.NoteFamily || g.partyNote.who != [2]int{me, me + 2} {
		t.Fatalf("the note is %+v", g.partyNote)
	}
	if got := familyRefusal(progress.SwordShield); got != "Two of you picked melee weapons! Pick different kinds." {
		t.Errorf("the words are %q", got)
	}
	if got := familyRefusal(progress.EmberCenser); !strings.Contains(got, "support weapons") {
		t.Errorf("the words are %q", got)
	}
	// The other keeper can correct their weapon while this page remains
	// open. Their new Party event is the refusal's terminal event.
	g.hear([]proto.Event{proto.Party{Members: []proto.PartyKeeper{
		{Who: me, Name: "Ann", Weapon: progress.SwordShield},
		{Who: me + 2, Name: "Cy", Weapon: progress.Bow},
	}}})
	if g.partyNote != (partyNote{}) {
		t.Errorf("the resolved family refusal remains %+v", g.partyNote)
	}
}

func TestDownedInADungeonWaitsForAFriendOrASecondWind(t *testing.T) {
	g, _ := delver(t)
	d := g.dungeon
	g.hear([]proto.Event{proto.Downed{Who: me, At: 10}})
	if !g.downed() || d.wind {
		t.Fatalf("down %v, by a second wind %v", g.downed(), d.wind)
	}
	g.hear([]proto.Event{proto.Revive{Who: me, Share: 0.25, Rate: 0.5, At: 11}})
	at := d.revives[me].at
	if got := d.revives[me].now(at + 1); got != 0.75 {
		t.Errorf("helped %.2f of the way a second later, want 0.75", got)
	}
	if got := d.revives[me].now(at + 9); got != 1 {
		t.Errorf("helped %.2f of the way, want at most 1", got)
	}
	g.hear([]proto.Event{proto.Up{Who: me, Pos: g.player.Pos, Health: 50, SafeUntil: 14}})
	if g.downed() || len(d.revives) != 0 || g.vitals.health != 50 {
		t.Errorf("down %v, revives %v, health %d", g.downed(), d.revives, g.vitals.health)
	}
	g.hear([]proto.Event{proto.Downed{Who: me, At: 20, UpAt: 22}})
	if !d.wind {
		t.Error("a down with a time to get up is not a second wind")
	}
}

func TestAFriendsHealthShowsOnTheHUD(t *testing.T) {
	g, _ := delver(t)
	g.hear([]proto.Event{proto.Vitals{Who: me + 1, Health: 110, Most: 110}, proto.PlayerHurt{Who: me + 1, Harm: 30, Health: 80}})
	if f := g.friends[me+1]; f.health != 80 || f.most != 110 || f.down {
		t.Fatalf("Bo is %+v", f)
	}
	g.hear([]proto.Event{proto.Downed{Who: me + 1}})
	if f := g.friends[me+1]; !f.down || f.health != 0 {
		t.Errorf("Bo is %+v", f)
	}
	g.hear([]proto.Event{proto.Up{Who: me + 1, Health: 50}})
	if f := g.friends[me+1]; f.down || f.health != 50 {
		t.Errorf("Bo is %+v", f)
	}
}

func TestTheRunFellAndTryAgainStaysInTheRun(t *testing.T) {
	g, link := delver(t)
	g.hear([]proto.Event{
		proto.Downed{Who: me, At: 29},
		proto.DungeonState{Run: 3, Dungeon: "root_cellar", Phase: proto.DungeonFell, Room: 2, Rooms: 4, From: 30, Until: 150},
	})
	if !g.falling() || !g.dungeonModal() || !g.inMenu() {
		t.Fatalf("falling %v, a screen open %v", g.falling(), g.dungeonModal())
	}
	if fellWords("root_cellar") != "So close! Try again?" || fellWords(dungeonTier().End.ID) != "The garden was too strong this time. Try again?" {
		t.Errorf("the words are %q and %q", fellWords("root_cellar"), fellWords(dungeonTier().End.ID))
	}
	g.dungeonAgain()
	if a := dungeonActs(link); len(a) != 1 || a[0].Act != proto.DungeonAgain || g.busy() {
		t.Fatalf("Try again told %+v; journeying %v", a, g.busy())
	}
	// This is the server's retry order: everyone is placed with Up, then
	// the restarted room enters its fight phase.
	g.hear([]proto.Event{
		proto.Up{Who: me, Pos: g.player.Pos, Yaw: g.turned, Health: playerMost, SafeUntil: 33},
		proto.DungeonState{Run: 3, Dungeon: "root_cellar", Phase: proto.DungeonFight, Room: 2, Rooms: 4, From: 31},
	})
	if g.falling() || g.dungeonModal() {
		t.Error("Try again? is still open")
	}
	if g.dungeon.body.wasDowned || g.dungeon.body.upAt != 0 {
		t.Errorf("Try again scheduled the help-up panel: %+v", g.dungeon.body)
	}
}

func TestAFriendWhoWentHomeAsksKeepGoing(t *testing.T) {
	g, _ := delver(t)
	g.hear([]proto.Event{proto.DungeonState{Run: 3, Dungeon: "root_cellar", Phase: proto.DungeonFight, Rooms: 4}})
	g.hear([]proto.Event{proto.DungeonNote{Note: proto.NoteHome, Who: [2]int{me + 1, 0}, Name: "Bo"}})
	if !g.choosing() || g.dungeon.home.name != "Bo" || !g.inMenu() {
		t.Fatalf("choosing %v, home %+v", g.choosing(), g.dungeon.home)
	}
	g.keepGoing()
	if g.choosing() {
		t.Error("Keep going did not close the question")
	}
}

func TestSecondWindsShowAsHearthEmbers(t *testing.T) {
	g, _ := delver(t)
	g.hear([]proto.Event{proto.DungeonState{Run: 3, Dungeon: "root_cellar", Phase: proto.DungeonFight, Rooms: 4, Winds: 1, WindsMost: 2}})
	if d := g.dungeon; d.winds != 1 || d.windsMost != 2 {
		t.Fatalf("winds %d of %d", d.winds, d.windsMost)
	}
	// More left than at the start is not a state.
	g.hear([]proto.Event{proto.DungeonState{Run: 3, Dungeon: "root_cellar", Phase: proto.DungeonFight, Rooms: 4, Winds: 3, WindsMost: 2}})
	if g.dungeon.winds != 1 {
		t.Errorf("winds %d after a state that is none", g.dungeon.winds)
	}
	g.hear([]proto.Event{proto.DungeonNote{Note: proto.NoteWind, At: 5}})
	if b := g.dungeon.banners; len(b) == 0 || b[len(b)-1].say != "Second wind!" || b[len(b)-1].art != artWind {
		t.Errorf("banners %+v", b)
	}
}
