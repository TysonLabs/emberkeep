package main

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// P, U, I and K open their menus, close them again, and change straight
// from one to another, in both modes; Esc closes any of them (#337).
func TestTheMenuKeysOpenCloseAndSwitch(t *testing.T) {
	for _, m := range []mode{building, fighting} {
		g := fighter()
		g.mode = m
		g.pressRPG(rpgCharacter)
		if g.rpg.open != rpgCharacter || !g.inMenu() {
			t.Fatalf("mode %v: P opened %d", m, g.rpg.open)
		}
		g.pressRPG(rpgWeapons)
		if g.rpg.open != rpgWeapons {
			t.Fatalf("mode %v: U from Character opened %d", m, g.rpg.open)
		}
		g.pressRPG(rpgInventory)
		if g.rpg.open != rpgInventory {
			t.Fatalf("mode %v: I from Weapons opened %d", m, g.rpg.open)
		}
		g.pressRPG(rpgTalents)
		if g.rpg.open != rpgTalents {
			t.Fatalf("mode %v: K from Inventory opened %d", m, g.rpg.open)
		}
		g.pressRPG(rpgTalents)
		if g.rpg.open != rpgNone || g.inMenu() || !g.changingMode {
			t.Fatalf("mode %v: K again left %d open (settled %v)", m, g.rpg.open, g.changingMode)
		}
		g.pressRPG(rpgCharacter)
		g.escape()
		if g.rpg.open != rpgNone || g.menu.open {
			t.Fatalf("mode %v: Esc in Character: menu %d, game menu %v", m, g.rpg.open, g.menu.open)
		}
		if g.mode != m {
			t.Errorf("a menu key changed the mode to %v", g.mode)
		}
	}
}

// The keys do nothing while a name is typed, with the game menu open, or
// on a Sparring or dungeon screen (Dungeon Clear too).
func TestTheMenuKeysWaitWhileTypingOrOnAScreen(t *testing.T) {
	for name, set := range map[string]func(g *game){
		"typing a name": func(g *game) { g.at.menu = true; g.shop.name.Focus() },
		"the painter":   func(g *game) { g.at.menu = true; g.guide.painting = &painter{} },
		"the game menu": func(g *game) { g.escape() },
		"a Sparring end screen": func(g *game) {
			g.sparUI.modal = modalEnd
		},
		"Dungeon Clear": func(g *game) {
			g.dungeon = &delving{phase: proto.DungeonClear}
		},
	} {
		g := fighter()
		set(g)
		for _, p := range []rpgPane{rpgCharacter, rpgInventory, rpgTalents} {
			g.pressRPG(p)
			if g.rpg.open != rpgNone {
				t.Errorf("%s: key for %d opened it", name, p)
			}
		}
	}
}

// A server-driven Sparring run or result, and a dungeon result, take over
// an RPG menu that was open during play. Otherwise the full-screen keeper
// menu stays over the run's controls or the result screen, while its keys
// are no longer allowed to close it.
func TestRunScreensCloseAnOpenRPGMenu(t *testing.T) {
	t.Run("another player starts Sparring", func(t *testing.T) {
		g, _ := sparrer()
		g.openRPG(rpgCharacter)
		state(g, 1, proto.SparFight, 1, 3, 10)
		if g.rpg.open != rpgNone || g.spar == nil {
			t.Errorf("menu %d, run %+v", g.rpg.open, g.spar)
		}
	})

	t.Run("Sparring ends", func(t *testing.T) {
		g, _ := sparrer()
		state(g, 1, proto.SparFight, 1, 3, 10)
		g.openRPG(rpgInventory)
		state(g, 1, proto.SparDone, 3, 3, 20)
		if g.rpg.open != rpgNone || g.sparUI.modal != modalEnd {
			t.Errorf("menu %d, screen %d", g.rpg.open, g.sparUI.modal)
		}
	})

	t.Run("dungeon clears", func(t *testing.T) {
		g, _ := delver(t)
		g.openRPG(rpgTalents)
		g.hear([]proto.Event{proto.DungeonState{
			Run: 3, Dungeon: "root_cellar", Phase: proto.DungeonClear,
			Room: 3, Rooms: 4,
		}})
		if g.rpg.open != rpgNone || !g.clearing() {
			t.Errorf("menu %d, clearing %v", g.rpg.open, g.clearing())
		}
	})

	t.Run("a friend leaves a dungeon", func(t *testing.T) {
		g, _ := delver(t)
		g.openRPG(rpgCharacter)
		g.hear([]proto.Event{proto.DungeonNote{Note: proto.NoteHome, Name: "Bo"}})
		if g.rpg.open != rpgNone || !g.choosing() {
			t.Errorf("menu %d, choosing %v", g.rpg.open, g.choosing())
		}
	})
}

// The menus' keys are P, I and K, read nowhere else; C still chips in
// build mode, and only C.
func TestTheMenuKeysLeaveChippingAlone(t *testing.T) {
	want := map[int32]rpgPane{rl.KeyP: rpgCharacter, rl.KeyU: rpgWeapons, rl.KeyI: rpgInventory, rl.KeyK: rpgTalents, rl.KeyM: rpgMap}
	if len(rpgKeys) != len(want) {
		t.Fatalf("%d menu keys", len(rpgKeys))
	}
	// Keys the game already reads for something else (main.go, fight.go).
	taken := []int32{rl.KeyC, rl.KeyW, rl.KeyA, rl.KeyS, rl.KeyD, rl.KeyQ, rl.KeyE, rl.KeyR, rl.KeyT, rl.KeyG,
		rl.KeyZ, rl.KeyY, rl.KeyL, rl.KeyX, rl.KeyF, rl.KeyV, rl.KeyH, rl.KeyB, rl.KeyTab, rl.KeySpace}
	for _, rk := range rpgKeys {
		if want[rk.key] != rk.pane {
			t.Errorf("key %d opens %d", rk.key, rk.pane)
		}
		for _, k := range taken {
			if rk.key == k {
				t.Errorf("menu key %d is already the game's", k)
			}
		}
	}
	held := func(keys ...int32) func(int32) bool {
		return func(k int32) bool {
			for _, h := range keys {
				if h == k {
					return true
				}
			}
			return false
		}
	}
	if !chipHeld(held(rl.KeyC)) {
		t.Error("C held does not chip")
	}
	if chipHeld(held(rl.KeyP, rl.KeyU, rl.KeyI, rl.KeyK)) {
		t.Error("a menu key chips")
	}
	// Opening a menu by its key does not chip or end chipping's key.
	g := fighter()
	g.chip = true
	g.pressRPG(rpgCharacter)
	g.closeRPG()
	if !g.chip {
		t.Error("a menu changed chipping")
	}
}

// The Character menu changes weapons away from the training grounds: on
// the land it asks the server, and inside a dungeon or a Sparring run it
// says why not.
func TestCharacterChangesWeaponsAwayFromTheGrounds(t *testing.T) {
	g := fighter()
	link := &said{}
	g.link = link
	if g.at.realm != proto.Land || g.weaponWhy() != "" {
		t.Fatalf("on the land in build mode: %q", g.weaponWhy())
	}
	g.pickWeapon(progress.FireStaff)
	if len(link.asked) != 1 || link.asked[0] != (proto.SetWeapon{Family: progress.FireStaff}) {
		t.Errorf("told %+v", link.asked)
	}
	g.at.realm = proto.Dungeon
	if g.weaponWhy() == "" {
		t.Error("weapons change inside a dungeon")
	}
	g.at.realm = proto.Land
	g.spar = &sparring{}
	if g.weaponWhy() == "" {
		t.Error("weapons change during a Sparring run")
	}
}

// The gold dots: Talents & Abilities while a Twist or mastery waits;
// Inventory after gear is found, until Inventory is opened.
func TestTheGoldDots(t *testing.T) {
	tu := progress.Built()
	c := progress.New()
	if talentsDue(c, tu) {
		t.Error("a new keeper has a Twist waiting")
	}
	c.Weapons[progress.Bow].Level = tu.TwistLevels[0]
	if !talentsDue(c, tu) {
		t.Error("no dot with a Twist to pick")
	}
	c.Weapons[progress.Bow].Twists.Picks[0] = 1
	if talentsDue(c, tu) {
		t.Error("the dot stays once the Twist is picked")
	}
	c.Weapons[progress.Bow].Level = tu.MasteryLevel
	for i := range c.Weapons[progress.Bow].Twists.Picks {
		c.Weapons[progress.Bow].Twists.Picks[i] = 2
	}
	if !talentsDue(c, tu) {
		t.Error("no dot with the mastery to pick")
	}

	g := fighter()
	g.learnFound(proto.Found{Found: gear.Found{Essence: 3}})
	if g.gearNew {
		t.Error("essence alone lit the Inventory dot")
	}
	g.learnFound(proto.Found{Found: gear.Found{Pieces: []gear.Piece{{ID: 5, Slot: loot.Helm}}}})
	if !g.gearNew {
		t.Fatal("new gear did not light the Inventory dot")
	}
	g.openRPG(rpgCharacter)
	if !g.gearNew {
		t.Error("Character cleared the Inventory dot")
	}
	g.openRPG(rpgInventory)
	if g.gearNew {
		t.Error("opening Inventory did not clear its dot")
	}
}

// The bar at the bottom right is on the screen and clear of the action bar in
// both modes, each button large enough to click; a click on it opens its menu
// and is used up.
func TestTheMicroBarIsAtTheBottomRight(t *testing.T) {
	for _, size := range hudScreens {
		w, h := size[0], size[1]
		for _, m := range []mode{building, fighting} {
			boxes := microBoxes(m, w, h)
			if len(boxes) != int(microButtons) {
				t.Fatalf("%d buttons", len(boxes))
			}
			panel, _ := microPanel(m, w, h)
			if panel.X+panel.W != w-hudMargin || panel.Y+panel.H != h-hudMargin {
				t.Errorf("%v mode %v: it is at %+v", size, m, panel)
			}
			bar := ui.FightBand(6, w, h)
			if m == building {
				bar = ui.BarPanel(barCells, w, h)
			}
			if rectsMeet(panel, bar) {
				t.Errorf("%v mode %v: %+v is over the action bar %+v", size, m, panel, bar)
			}
			for i, r := range boxes {
				if r.X < panel.X || r.Y < panel.Y || r.X+r.W > panel.X+panel.W || r.Y+r.H > panel.Y+panel.H || r.W < ui.MinTarget || r.H < ui.MinTarget {
					t.Errorf("%v mode %v: button %d at %+v is not in %+v", size, m, i, r, panel)
				}
				for _, o := range boxes[:i] {
					if rectsMeet(r, o) {
						t.Errorf("%v mode %v: button %d is over another", size, m, i)
					}
				}
			}
		}
	}
	g := fighter()
	boxes := microBoxes(g.mode, ui.RefWidth, ui.RefHeight)
	mid := func(r ui.Rect) (float32, float32) { return r.X + r.W/2, r.Y + r.H/2 }
	for b, want := range map[microButton]rpgPane{microCharacter: rpgCharacter, microWeapons: rpgWeapons, microInventory: rpgInventory, microTalents: rpgTalents} {
		g.closeRPG()
		x, y := mid(boxes[b])
		if !g.hudClick(x, y, ui.RefWidth, ui.RefHeight) || g.rpg.open != want {
			t.Errorf("button %d opened %d", b, g.rpg.open)
		}
	}
	g.closeRPG()
	x, y := mid(boxes[microGuide])
	if !g.hudClick(x, y, ui.RefWidth, ui.RefHeight) || !g.at.menu {
		t.Error("the Guide button did not open the Guide")
	}
	g.closeMenu()
	if g.hudClick(ui.RefWidth/2, ui.RefHeight/2, ui.RefWidth, ui.RefHeight) {
		t.Error("a click in the middle of the screen was used by the HUD")
	}
	// The parts beside the health, as drawn: its Keeper Level opens Character, its
	// weapon Talents.
	keeper := ui.Rect{X: 20, Y: 600, W: 200, H: 24}
	weapon := ui.Rect{X: 230, Y: 600, W: 100, H: 24}
	g.rpg.stripKeeper, g.rpg.stripWeapon = keeper, weapon
	if x, y := mid(keeper); !g.hudClick(x, y, ui.RefWidth, ui.RefHeight) || g.rpg.open != rpgCharacter {
		t.Error("the Keeper Level did not open Character")
	}
	g.closeRPG()
	if x, y := mid(weapon); !g.hudClick(x, y, ui.RefWidth, ui.RefHeight) || g.rpg.open != rpgTalents {
		t.Error("the weapon did not open Talents & Abilities")
	}
}

// Inventory's Hearth button opens the Hearth station, in the Guide at
// Your land.
func TestInventoryOpensTheHearth(t *testing.T) {
	g := fighter()
	g.openRPG(rpgInventory)
	g.openHearthMenu()
	if g.rpg.open != rpgNone || !g.at.menu || g.guide.entry != guideLand || !g.guide.hearth.open {
		t.Errorf("menu %d, guide %v at %d, hearth %v", g.rpg.open, g.at.menu, g.guide.entry, g.guide.hearth.open)
	}
}

// The first-play cue shows once, and is kept as seen.
func TestTheWeaponsCueShowsOnce(t *testing.T) {
	g := fighter()
	g.weaponsCue()
	if g.said != "" || g.settings.SeenWeaponsCue {
		t.Fatalf("with no weapon it says %q", g.said)
	}
	g.progress.Character.Unlock(progress.Bow)
	g.weaponsCue()
	if g.said != weaponsCueText || !g.settings.SeenWeaponsCue {
		t.Fatalf("said %q, seen %v", g.said, g.settings.SeenWeaponsCue)
	}
	g.said, g.saidFor = "", 0
	g.weaponsCue()
	if g.said != "" {
		t.Error("the cue showed twice")
	}
}

// Inventory shows every piece in the pack, or a slot's alone (a slot
// clicked on Character), and says what a piece gives over the one worn.
func TestInventoryFindsAndComparesGear(t *testing.T) {
	tu := gear.Built()
	kit := sampleKit()
	all := found(kit, gearView{})
	if len(all) != len(kit.Pack()) {
		t.Fatalf("%d of %d pieces", len(all), len(kit.Pack()))
	}
	chests := found(kit, gearView{only: true, slot: loot.Chest})
	if len(chests) == 0 {
		t.Fatal("no chest in the sample pack")
	}
	for _, p := range chests {
		if p.Slot != loot.Chest {
			t.Errorf("a %v among the chests", p.Slot)
		}
	}
	better := false
	for _, p := range chests {
		words, more := gainWords(tu, kit, p, progress.Bow)
		if more && (words == "" || words[0] != '+') {
			t.Errorf("gain %q", words)
		}
		better = better || more
	}
	if !better {
		t.Error("the sample's spare vest is not better than the worn one")
	}
	if worn, ok := kit.WornIn(loot.Chest); ok {
		if words, more := gainWords(tu, kit, worn, progress.Bow); more {
			t.Errorf("the worn piece gains %q over itself", words)
		}
	}
}
