package main

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// everyScreen calls do with the room of a menu on every window and UI size.
func everyScreen(do func(name string, room ui.Rect)) {
	for _, win := range [][2]int{{1024, 600}, {1280, 720}, {1920, 1080}, {2560, 1440}, {3840, 2160}} {
		for size, off := range uiSizeOffsets {
			sc := ui.AutoScale(win[0], win[1], off)
			do(strings.Join([]string{ui.Signed(win[0]), ui.Signed(win[1]), ui.Signed(int(size))}, " "), rpgRoom(float32(win[0])/sc, float32(win[1])/sc))
		}
	}
}

func TestTheLootPaneFitsEveryScreen(t *testing.T) {
	const tallestCard = 290 // with a perk of two lines
	everyScreen(func(name string, room ui.Rect) {
		l := layLootWear(room)
		parts := []ui.Rect{l.figure, l.totals}
		for _, r := range l.tiles {
			whole := ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H + lootNameTall}
			if r.W < ui.MinTarget || !inside(whole, l.doll) {
				t.Errorf("%s: a slot is at %+v in %+v", name, r, l.doll)
			}
			parts = append(parts, whole)
		}
		for i, a := range parts {
			for _, b := range parts[:i] {
				if overlaps(a, b) {
					t.Errorf("%s: %+v is over %+v", name, a, b)
				}
			}
		}
		for _, pic := range [][2]float32{{300, 700}, {640, 700}} { // a sword down, and a long weapon across
			if at := lootStanding(l.figure, pic[0], pic[1]); !inside(at, l.figure) || at.W < l.figure.W-0.1 && at.H < l.figure.H-0.1 {
				t.Errorf("%s: a picture of %v is at %+v in %+v", name, pic, at, l.figure)
			}
		}
		if l.card.H < tallestCard || !inside(l.pack, room) || !inside(l.acts[1], room) || l.pack.W < 220 {
			t.Errorf("%s: the card has %.0f, the pack is %+v, the buttons %+v in %+v", name, l.card.H, l.pack, l.acts, room)
		}

		m := layLootMake(room)
		for _, r := range append(append([]ui.Rect{m.weapon, m.button}, m.tier[:]...), m.slot[:]...) {
			if r.H < ui.MinTarget || !inside(r, room) {
				t.Errorf("%s: a part of making is at %+v in %+v", name, r, room)
			}
		}
		if last := m.slot[4]; last.Y+last.H > m.weapon.Y-20 {
			t.Errorf("%s: the slots end at %.0f and the weapon starts at %.0f", name, last.Y+last.H, m.weapon.Y)
		}
		if room := m.cost.Y - m.card.Y; room < 200 {
			t.Errorf("%s: a card without a perk has %.0f", name, room)
		}
		if b := layLootBreak(room); b.foot.Y-b.card.Y < tallestCard {
			t.Errorf("%s: the salvage card has %.0f", name, b.foot.Y-b.card.Y)
		}
	})
}

// A list, its pager and the words under it are never over each other, and
// every piece is on a page.
func TestTheLootListsFit(t *testing.T) {
	everyScreen(func(name string, room ui.Rect) {
		in := sectionRoom(300, room.H)
		for _, cols := range []int{1, 2} {
			for n := range 60 {
				rows, pages := lootRows(in, cols, n)
				if rows*cols*pages < n {
					t.Fatalf("%s: %d pages of %d for %d pieces", name, pages, rows*cols, n)
				}
				end := in.H - lootFootTall
				if pages > 1 {
					end = lootPagerAt(in).Y
				}
				if last := lootRowAt(in, cols, rows*cols-1); last.Y+last.H > end+0.01 {
					t.Fatalf("%s: %d pieces end at %.0f of %.0f", name, n, last.Y+last.H, end)
				}
			}
		}
	})
}

func TestEverySlotIsBesideTheKeeperOnce(t *testing.T) {
	var all []loot.Slot
	for _, side := range lootSides {
		all = append(all, side[:]...)
	}
	slices.Sort(all)
	for i := range loot.Slots {
		if len(all) != int(loot.Slots) || all[i] != i || goesHere[i] == "" {
			t.Fatalf("the slots beside the keeper are %v; slot %v says %q", all, i, goesHere[i])
		}
	}
}

func TestThePackShowsTheBetterPiecesFirst(t *testing.T) {
	d := newLootPaneDemo()
	v := d.view()
	worn, last := v.worn(), lootBetter
	helms := v.packIn(loot.Helm)
	if len(helms) != 7 {
		t.Fatalf("%d helms", len(helms))
	}
	for _, p := range helms {
		g := gainOf(worn.Change(p.Item))
		if g > last {
			t.Errorf("%s is after a worse piece", p.name())
		}
		last = g
	}
	if !v.betterIn(loot.Helm) || v.betterIn(loot.Cape) {
		t.Errorf("better helm %v, better cape %v", v.betterIn(loot.Helm), v.betterIn(loot.Cape))
	}
	helm := func(id string, def, health int) lootPiece {
		return lootPiece{ID: id, Item: loot.Item{Slot: loot.Helm, Numbers: loot.Numbers{Defense: def, Health: health}}}
	}
	own := helm("own", 10, 10)
	mix := keeperLoot{Pack: []lootPiece{helm("mixed", 40, 5), helm("better", 11, 10)}}
	mix.Worn[loot.Helm] = &own
	if first := mix.packIn(loot.Helm)[0]; first.ID != "better" {
		t.Errorf("a piece that takes something away is before a better one")
	}
	if g := gainOf(loot.Numbers{Attack: 9, Defense: -1}); g != lootMixed {
		t.Errorf("up and down is %v", g)
	}
	if g := gainOf(loot.Numbers{}); g != lootNotBetter {
		t.Errorf("the same is %v", g)
	}
}

func TestATwoHandedWeaponSaysWhyTheOffHandIsEmpty(t *testing.T) {
	d := newLootPaneDemo()
	v := d.view()
	if v.handsFull() != nil {
		t.Fatal("a sword leaves a hand free")
	}
	for _, p := range v.packIn(loot.MainHand) {
		if p.Item.Unique != "" {
			d.equip(p.ID)
			break
		}
	}
	v = d.view()
	head, body := v.emptyWords(loot.OffHand)
	if m := v.handsFull(); m == nil || head != "Both hands are busy" || !strings.Contains(body, m.name()) {
		t.Fatalf("%q %q", head, body)
	}
	if head, _ := v.emptyWords(loot.Ring); head != "Nothing here yet" {
		t.Errorf("an empty ring says %q", head)
	}
}

// Worn pieces and keepsakes are never salvaged, and Rare and above only
// after a second yes.
func TestSalvageIsSafe(t *testing.T) {
	d := newLootPaneDemo()
	v := d.view()
	var asked []string
	v.Salvage = func(id string) { asked = append(asked, id) }
	for _, p := range v.Worn {
		if p != nil {
			if _, ok := v.gives(p); ok {
				t.Errorf("%s is worn and can be salvaged", p.name())
			}
		}
	}
	for _, p := range v.breakable() {
		if p.Keepsake {
			t.Errorf("%s is a keepsake", p.name())
		}
	}
	for _, it := range v.Pack {
		asked = nil
		p := lootPane{broken: it.ID}
		p.salvage(&v, false)
		first := len(asked)
		switch {
		case it.Keepsake:
			p.salvage(&v, true)
			if len(asked) != 0 || p.asking {
				t.Errorf("the keepsake %s was salvaged", it.name())
			}
		case it.Item.Rarity >= loot.Rare:
			if first != 0 || !p.asking {
				t.Errorf("a %v piece went without a question", it.Item.Rarity.Name())
			}
			if p.salvage(&v, true); !slices.Equal(asked, []string{it.ID}) || p.asking {
				t.Errorf("after yes, %v were salvaged", asked)
			}
		case first != 1 || p.asking:
			t.Errorf("a %v piece: %d salvaged, asking %v", it.Item.Rarity.Name(), first, p.asking)
		}
	}
	v.Why, asked = "Wait", nil
	p := lootPane{broken: v.breakable()[0].ID}
	if p.salvage(&v, true); len(asked) != 0 {
		t.Error("salvaged in a fight")
	}
}

func TestMakingSaysWhatItTakes(t *testing.T) {
	d := newLootPaneDemo()
	v := d.view()
	for tier := loot.NoTier + 1; tier < loot.Tiers; tier++ {
		info, _ := loot.Built().Tier(tier)
		if where := foundIn(info); where == "" || where == "Not found yet" || strings.Contains(where, "_") {
			t.Errorf("%s is found in %q", info.Name, where)
		}
		for slot := range loot.Slots {
			p := lootPane{tier: tier, makes: slot, weapon: progress.Bow}
			m, known := v.making(slot, tier, p.madeWith())
			if !known || m.take < 1 || m.ok != (v.Materials[info.Material.ID] >= m.take) {
				t.Fatalf("%s %s: %+v, known %v", info.Name, slot.ID(), m, known)
			}
			before, have := len(d.pack), v.Materials[info.Material.ID]
			p.make(&v)
			if made := len(d.pack) > before; made != m.ok || made && d.stuff[info.Material.ID] != have-m.take {
				t.Errorf("%s %s: made %v, %d left of %d", info.Name, slot.ID(), made, d.stuff[info.Material.ID], have)
			}
			v = d.view()
		}
	}
	v.Why = "Wait"
	if m, _ := v.making(loot.Ring, loot.MeadowCopper, progress.NoWeapon); m.ok {
		t.Error("made in a fight")
	}
	v.Weapons = []progress.Type{progress.Bow, progress.FireStaff}
	p := lootPane{}
	var seen []progress.Type
	for range 3 {
		p.nextWeapon(&v, 1)
		seen = append(seen, p.weapon)
	}
	if !slices.Equal(seen, []progress.Type{progress.FireStaff, progress.Bow, progress.FireStaff}) {
		t.Errorf("the weapons went %v", seen)
	}
}

func TestThePaneSharesTheGroundCard(t *testing.T) {
	d := newLootPaneDemo()
	v := d.view()
	great := demoGreat()
	ground := (&lootSeen{worn: v.worn()}).cardOf(great)
	if got := v.card(&lootPiece{ID: "x", Item: great}); got != ground {
		t.Errorf("the pane says %+v, the ground %+v", got, ground)
	}
	c := v.card(v.Worn[loot.Amulet])
	if c.kind != "Keepsake" || c.name != "Firefly Lantern" || c.does == "" || c.instead != "You wear this" {
		t.Errorf("a worn keepsake says %+v", c)
	}
	for _, r := range c.rows {
		if r.by != 0 {
			t.Errorf("a worn piece changes %s by %d", r.name, r.by)
		}
	}
	for _, p := range v.packIn(loot.Amulet) {
		if c := v.card(p); c.instead != "Swaps out Firefly Lantern" {
			t.Errorf("%q", c.instead)
		}
	}
}

// Every worn piece gives a look that can be dressed, also a signature piece
// with no model of its own and a piece from before the tiers.
func TestTheKeeperShowsWhatIsWorn(t *testing.T) {
	v := newLootPaneDemo().view()
	v.Worn[loot.OffHand] = &lootPiece{Item: loot.Item{Slot: loot.OffHand, Tier: loot.MeadowCopper, Unique: "no_model_yet"}}
	v.Worn[loot.Cape] = &lootPiece{Item: loot.Item{Slot: loot.Cape}}
	great := demoGreat()
	v.Worn[loot.MainHand] = &lootPiece{Item: great}
	want := figure.Look{Helm: "crag_crystal", Chest: "amber_gilt", Legs: "crag_crystal", Boots: "bog_hide", Gloves: "meadow_copper", MainHand: great.Unique, OffHand: "meadow_copper"}
	if got := v.lookOf(); got != want {
		t.Errorf("%+v, want %+v", got, want)
	}
}

func TestTheLootPaneIsAMenuAndEscClosesIt(t *testing.T) {
	g, _ := comboGame(t)
	if !showLootPane(g, "lootcraft-sure") || !g.inMenu() || !drawsGameUI("x.png", false, g) {
		t.Fatal("the pane is not open as a menu")
	}
	if g.escape(); g.lootPane.view == nil || g.lootPane.asking {
		t.Fatal("Esc is No to the question first")
	}
	if g.escape(); g.lootPane.view != nil || g.inMenu() || g.menu.open {
		t.Fatal("Esc did not close the pane alone")
	}
	for _, what := range []string{"paperdoll", "paperdoll-pack", "paperdoll-hands", "paperdoll-empty", "paperdoll-busy", "lootcraft", "lootcraft-weapon", "lootcraft-salvage"} {
		if !showLootPane(g, what) {
			t.Errorf("no picture %q", what)
		}
	}
	if g.closeRPG(); showLootPane(g, "paperdoll-what") || g.lootPane.view != nil {
		t.Error("an unknown picture opened the pane")
	}
}

// The pane knows nothing of the saved gear: whoever opens it does.
func TestTheLootPaneDoesNotKnowTheKit(t *testing.T) {
	files, _ := filepath.Glob("lootpane*.go")
	if len(files) < 4 {
		t.Fatalf("only %v", files)
	}
	for _, name := range files {
		f, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, im := range f.Imports {
			if strings.HasSuffix(im.Path.Value, `internal/gear"`) {
				t.Errorf("%s imports %s", name, im.Path.Value)
			}
		}
	}
}

func TestLootSalvagePageShowsSelection(t *testing.T) {
	for _, picture := range []string{"lootcraft-salvage", "lootcraft-sure"} {
		g := new(game)
		showLootPane(g, picture)
		p := &g.lootPane
		v := p.view()
		all := v.breakable()
		everyScreen(func(name string, room ui.Rect) {
			l := layLootBreak(room)
			rows, pages := lootRows(sectionRoom(l.list.W, l.list.H), l.cols, len(all))
			per := rows * l.cols
			page := p.salvagePage(all, per, pages)
			if !slices.ContainsFunc(all[page*per:min(len(all), (page+1)*per)], func(it *lootPiece) bool { return it.ID == p.broken }) {
				t.Fatalf("%s %s: selected piece %q missing from page %d", picture, name, p.broken, page)
			}
		})
	}
}

func TestLootPagingCancelsSalvage(t *testing.T) {
	g := new(game)
	showLootPane(g, "lootcraft-sure")
	p := &g.lootPane
	v := p.view()
	p.breakAt = p.salvagePage(v.breakable(), 10, 2)
	if p.breakAt != 1 || !p.asking {
		t.Fatal("expected a confirmation on the second page")
	}
	p.changeSalvagePage(0)
	if p.asking || p.broken != "" {
		t.Fatal("the previous page's piece is still offered for salvage")
	}
}

func TestLootPackPreviewFollowsKeyboard(t *testing.T) {
	if !lootPreview(true, false, true) || lootPreview(true, true, false) {
		t.Fatal("a pointer left on a later row overrides the keyboard's choice")
	}
	if !lootPreview(false, true, false) {
		t.Fatal("moving the pointer back to a row should preview it")
	}
}
