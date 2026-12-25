package main

import (
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

func lootItem(t *testing.T, slot loot.Slot, perk string) loot.Item {
	t.Helper()
	it, ok := loot.Built().Piece(slot, loot.BogHide, loot.Rare, progress.SwordShield)
	if !ok {
		t.Fatal("no such piece")
	}
	it.Perk = perk
	return it
}

// The server's drops lie, F asks for the near one that the prompt and the card
// name, and it goes when the server says so.
func TestFPicksLootUp(t *testing.T) {
	g := fighter()
	link := &said{}
	g.link = link
	setNow(g, 100)
	helm, cape := lootItem(t, loot.Helm, ""), lootItem(t, loot.Cape, "")
	at, far := g.player.Pos, g.player.Pos
	at[0]++
	far[0] += 5
	g.hear([]proto.Event{proto.LootDropped{From: at, Drops: []proto.LootDrop{
		{ID: 7, Item: helm, To: at, At: 100}, {ID: 8, Item: cape, To: far, At: 100},
	}}})
	if len(g.loot.drops) != 2 || len(g.loot.chimes) == 0 {
		t.Fatalf("%d pieces and %d chimes", len(g.loot.drops), len(g.loot.chimes))
	}
	if _, ok := g.lootHere(); ok {
		t.Error("a piece in the air can be picked up")
	}
	setNow(g, 110)
	g.lootNow(110)
	if w, want := g.promptWord(), "Pick up "+loot.Built().Name(helm); w != want {
		t.Errorf("the prompt says %q, want %q", w, want)
	}
	if it, ok := g.lootLooked(&g.cam); !ok || it != helm {
		t.Error("the card is not of the piece that F picks up")
	}
	link.asked = nil
	g.pressUse()
	if !slices.Contains(link.asked, proto.Request(proto.TakeLoot{ID: 7})) {
		t.Fatalf("F asked for %v", link.asked)
	}
	g.lootNote(proto.LootNote{Note: proto.LootFull, ID: 7})
	if len(g.loot.drops) != 2 || g.said == "" {
		t.Error("with a full pack the piece does not stay, with words")
	}
	g.lootNote(proto.LootNote{Note: proto.LootTaken, ID: 7})
	if len(g.loot.drops) != 1 || g.loot.drops[0].ID != 8 {
		t.Errorf("%v lies after one was picked up", g.loot.drops)
	}
	g.lootNote(proto.LootNote{Note: proto.LootKept, ID: 8})
	if len(g.loot.drops) != 0 {
		t.Error("a piece that is in the kit still lies")
	}
}

// The card compares with the set the Character menu shows, and Bog-Walker works
// when worn.
func TestTheGroundCardComparesWithThePanesSet(t *testing.T) {
	g := fighter()
	boots := lootItem(t, loot.Boots, loot.MuckWalker)
	kit, f, err := gear.Kit{}.Take(gear.Built(), boots, false)
	if err != nil {
		t.Fatal(err)
	}
	g.hear([]proto.Event{proto.Gear{Kit: kit}})
	if c := g.groundCard(boots); c.instead != "You wear nothing here yet" || c.rows[1].by != boots.Defense || g.sureFeet(physics.Input{}).Sure {
		t.Error("boots in the pack count as worn")
	}
	if kit, err = kit.Equip(f.Pieces[0].ID); err != nil {
		t.Fatal(err)
	}
	g.hear([]proto.Event{proto.Gear{Kit: kit}})
	v := g.kitLoot()
	if w := v.Worn[loot.Boots]; w == nil || w.Item != boots || !g.sureFeet(physics.Input{}).Sure {
		t.Errorf("worn boots are %v", w)
	}
	if c := g.groundCard(boots); c.instead != "Swaps out "+v.Worn[loot.Boots].name() || c.rows != [3]lootRow{{"Attack", boots.Attack, 0}, {"Defense", boots.Defense, 0}, {"Health", boots.Health, 0}} {
		t.Errorf("against the same boots worn: %+v", c)
	}
}

func TestLootPromptOnASlope(t *testing.T) {
	g := fighter()
	setNow(g, 110)
	at := g.player.Pos
	at[0] += 3
	at[1] += 3
	g.learnLoot(proto.LootDropped{From: at, Drops: []proto.LootDrop{
		{ID: 7, Item: lootItem(t, loot.Helm, ""), To: at, At: 100},
	}})
	if _, ok := g.lootHere(); ok {
		t.Error("F offers loot more than four blocks away")
	}
}
