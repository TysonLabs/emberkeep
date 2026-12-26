package main

import (
	"bytes"
	"image/png"
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// signatureBar is a bar at weapon level 1: the signature skill in slot 1.
var signatureBar = [progress.BarSlots]int{1}

func TestTheFightingBarHoldsTheSwingTheSkillsAndTheDodge(t *testing.T) {
	row := fightRow(combat.SwordAndShield, signatureBar)
	want := []fightSlot{
		{kind: basicSlot, key: "LMB", name: "Swing"},
		{kind: skillSlot, skill: 1, key: "1", name: "Shield Slam"},
		{kind: dodgeSlot, key: "Shift", name: "Dodge"},
	}
	if len(row) != len(want) {
		t.Fatalf("the bar has %d slots, want %d", len(row), len(want))
	}
	for i := range want {
		if row[i] != want[i] {
			t.Errorf("slot %d is %+v, want %+v", i, row[i], want[i])
		}
	}
	// With no weapon only the dodge is left: no empty slots are drawn.
	if row := fightRow(nil, signatureBar); len(row) != 1 || row[0].kind != dodgeSlot {
		t.Errorf("with no weapon the bar is %+v", row)
	}
	g := &game{}
	g.fight.Hold(combat.SwordAndShield)
	if g.fightSlots() != 3 {
		t.Errorf("the game's bar has %d slots", g.fightSlots())
	}
}

func TestASlotIsHeldByItsKeyOrThePointer(t *testing.T) {
	row := fightRow(combat.SwordAndShield, signatureBar)
	down := map[int32]bool{}
	keyDown := func(k int32) bool { return down[k] }
	for i, sl := range row {
		if sl.held(i, 0, false, keyDown) {
			t.Errorf("slot %d is held with nothing down", i)
		}
		// The pointer's button held on a slot holds it, and no other.
		if !sl.held(i, i+1, true, keyDown) || sl.held(i, i+2, true, keyDown) {
			t.Errorf("slot %d does not follow the pointer", i)
		}
	}
	down[rl.KeyOne] = true
	if !row[1].held(1, 0, false, keyDown) || row[0].held(0, 0, false, keyDown) || row[2].held(2, 0, false, keyDown) {
		t.Error("key 1 holds the wrong slot")
	}
	down = map[int32]bool{rl.KeyLeftShift: true}
	if !row[2].held(2, 0, false, keyDown) || row[1].held(1, 0, false, keyDown) {
		t.Error("Shift holds the wrong slot")
	}
	// The right Shift does not roll, so it does not hold the dodge.
	down = map[int32]bool{rl.KeyRightShift: true}
	if row[2].held(2, 0, false, keyDown) {
		t.Error("the right Shift holds the dodge")
	}
}

func TestTheShieldSlamsSlotShowsItsAimAndItsWait(t *testing.T) {
	g := &game{}
	g.fight.Hold(combat.SwordAndShield)
	sl := g.row()[1]
	if a := g.skillAction(sl, false); a.Aimed || a.Wait != 0 || a.Seconds != 0 || a.Key != "1" || sl.name != "Shield Slam" {
		t.Errorf("ready: %+v", a)
	}
	// The slam is aimed first: its key, then the attack button.
	g.tryAim(1)
	if a := g.skillAction(sl, false); !a.Aimed {
		t.Errorf("aimed: %+v", a)
	}
	if !g.attack() {
		t.Fatal("the slam could not be used")
	}
	g.fight.Advance(1.5) // 4.5 of 6 s left
	a := g.skillAction(sl, false)
	if a.Aimed || a.Seconds != 5 || a.Wait < 0.74 || a.Wait > 0.76 {
		t.Errorf("waiting: %+v", a)
	}
	// A press now is refused: the seconds flash white. With reduced
	// motion the edge flashes red too, as the slot does not shake.
	g.tryAim(1)
	if a := g.skillAction(sl, false); !a.Flash || a.Warn || a.Still {
		t.Errorf("refused: %+v", a)
	}
	if a := g.skillAction(sl, true); !a.Flash || !a.Warn || !a.Still {
		t.Errorf("refused, reduced motion: %+v", a)
	}
	g.refused.pass(refuseFlash)
	if a := g.skillAction(sl, true); a.Flash || a.Warn {
		t.Errorf("after the flash: %+v", a)
	}
	for left, want := range map[float64]int{0: 0, -1: 0, 0.01: 1, 1: 1, 4.2: 5} {
		if got := waitSeconds(left); got != want {
			t.Errorf("%v s left shows %d", left, got)
		}
	}
}

func TestTheDodgesSlotFollowsReducedMotion(t *testing.T) {
	sl := fightRow(nil, signatureBar)[0]
	if a, ink := dodgeAction(sl, 0, false); !a.Ready || a.Wait != 0 || ink != ui.Gold || a.Key != "Shift" {
		t.Errorf("ready: %+v %v", a, ink)
	}
	if a, ink := dodgeAction(sl, 0.4, false); a.Ready || a.Wait != 0.4 || a.Seconds != 0 || ink != ui.Gold {
		t.Errorf("waiting: %+v %v", a, ink)
	}
	if a, ink := dodgeAction(sl, 0.4, true); a.Ready || a.Wait != 0 || ink != dodgeDim {
		t.Errorf("waiting, reduced motion: %+v %v", a, ink)
	}
	if a, ink := dodgeAction(sl, 0, true); !a.Ready || ink != ui.Gold {
		t.Errorf("ready, reduced motion: %+v %v", a, ink)
	}
}

func TestTheSlotIconsAreDrawnInWholeSteps(t *testing.T) {
	// Every weapon's attack and skill has a pixel-art picture, 48 by 48
	// (the Bow's, the Fire Staff's and the Ember Censer's since #341,
	// #342 and #343, and the skills of levels 2 to 8 since #371 S5;
	// the Herb Satchel's since #468); the Dodge keeps its drawn roll mark. The bars hold every skill:
	// the first four, then the fifth.
	var row []fightSlot
	for _, f := range progress.AllBuilt() {
		w := combat.Of(f)
		if n := w.Signature; n != 0 { // #606
			if len(w.Skills) != 6 || n != 6 || len(iconArt[w.Pick(n).Name]) == 0 {
				t.Fatalf("%s has %d skills, the signature at %d", w.Name, len(w.Skills), n)
			}
		} else if len(w.Skills) != 5 {
			t.Fatalf("%s has %d skills, want 5", w.Name, len(w.Skills))
		}
		row = append(row, fightRow(w, [progress.BarSlots]int{1, 2, 3, 4})...)
		row = append(row, fightRow(w, [progress.BarSlots]int{5})...)
	}
	if len(row) != len(progress.AllBuilt())*(6+3) {
		t.Fatalf("%d slots, want every weapon's attack, five skills and dodge twice", len(row))
	}
	later := laterIcons() // #469
	for _, sl := range row {
		art, ok := iconArt[sl.name]
		if !ok {
			art, ok = later[sl.name]
		}
		if ok == (sl.kind == dodgeSlot) {
			t.Errorf("%s: has a picture %v", sl.name, ok)
		}
		if !ok {
			continue
		}
		img, err := png.Decode(bytes.NewReader(art))
		if err != nil {
			t.Fatalf("%s: %v", sl.name, err)
		}
		if b := img.Bounds(); b.Dx() != iconNative || b.Dy() != iconNative {
			t.Errorf("the %s icon is %v, want 48 by 48", sl.name, b)
		}
		if _, _, _, a := img.At(0, 0).RGBA(); a != 0 {
			t.Errorf("the %s icon has no clear corner", sl.name)
		}
	}
	for _, c := range []struct {
		scale float32
		side  float32
	}{{1, 48}, {1.25, 48}, {1.5, 48}, {2, 96}, {2.5, 96}, {3, 144}, {0.5, 48}} {
		box := rl.NewRectangle(100*c.scale, 50*c.scale, 48*c.scale, 48*c.scale)
		r := wholeSteps(box, iconNative)
		if r.Width != c.side || r.Height != c.side {
			t.Errorf("at %v the icon is %v across, want %v", c.scale, r.Width, c.side)
		}
		if r.X != float32(int(r.X)) || r.Y != float32(int(r.Y)) {
			t.Errorf("at %v the icon is not on whole pixels: %v", c.scale, r)
		}
		if mid := r.X + r.Width/2; mid < box.X+box.Width/2-1 || mid > box.X+box.Width/2+1 {
			t.Errorf("at %v the icon is not centred: %v in %v", c.scale, r, box)
		}
	}
	if (icons{}).skill("Shield Slam") != nil || (icons{}).skill("Swing") != nil {
		t.Error("an icon was given before the pictures were loaded")
	}
}

// The fighting bar shows the keeper's loadout (#371): keys 1 to 4 are its
// slots, whatever the place of the skill in each, and a skill not unlocked
// is not on it.
func TestTheFightingBarFollowsTheLoadout(t *testing.T) {
	g := &game{}
	bow := combat.Of(progress.Bow)
	g.fight.Hold(bow)
	piercing := 0
	for i, s := range bow.Skills {
		if s.ID == "piercing_arrow" {
			piercing = i + 1
		}
	}
	c := &g.progress.Character
	c.Weapons[progress.Bow].Level = 1
	if row := g.row(); len(row) != 4 || row[0].name != "Quick Shot" || row[1].name != "Volley" || row[2].name != "Rain of Arrows" {
		t.Fatalf("at level 1 the bar is %+v", row)
	}
	c.Weapons[progress.Bow].Level = 6
	c.Loadout[progress.Bow] = [progress.BarSlots]uint8{6, 1, 0, 0}
	row := g.row()
	if len(row) < 3 || row[1].name != "Piercing Arrow" || row[1].key != "1" || row[1].skill != piercing || row[2].name != "Rain of Arrows" || row[2].key != "2" {
		t.Fatalf("the bar is %+v", row)
	}
	// Key 1 holds Piercing Arrow's slot.
	down := map[int32]bool{int32(rl.KeyOne): true}
	keyDown := func(k int32) bool { return down[k] }
	if !row[1].held(1, 0, false, keyDown) || row[2].held(2, 0, false, keyDown) {
		t.Error("key 1 does not hold the first slot alone")
	}
	// A skill off the bar is not aimed.
	c.Weapons[progress.Bow].Level = 5
	g.tryAim(piercing)
	if _, aimed := g.fight.Aimed(); aimed != 0 {
		t.Error("a locked skill was aimed")
	}
	c.Weapons[progress.Bow].Level = 6
	g.tryAim(piercing)
	if _, aimed := g.fight.Aimed(); aimed != piercing {
		t.Error("Piercing Arrow was not aimed")
	}
}

// The step asks for its skill also while another quest is followed.
func TestFightBarBowUntrackedRainStep(t *testing.T) {
	g, _ := comboGame(t)
	g.wield(progress.Bow)
	g.quests.journal = quest.Journal{Quests: []quest.Entry{{ID: "hats_off", Step: "rain"}}}
	if got := g.skillBar(); got[0] != 1 || got[1] != combat.Of(progress.Bow).Signature {
		t.Fatalf("rain step without tracking: %v", got)
	}
}

// Volley need not be on key 1, so the Codex names it.
func TestFightBarBowCodexNamesVolley(t *testing.T) {
	body := codexBook.Entry("bow").Body
	if !strings.Contains(body, "Volley") || strings.Contains(body, "Press 1 for three arrows") {
		t.Fatalf("the Bow should identify Volley even on a saved bar: %s", body)
	}
}

// The staff's own case of it: Pip's bucket asks for Burning Ground (#606). A
// keeper who chose a bar keeps it, and one who never did has Arcane Nova first.
func TestFightBarStaffKeepsWhatWasChosen(t *testing.T) {
	g, _ := comboGame(t)
	g.wield(progress.FireStaff)
	w := combat.Of(progress.FireStaff)
	if got := g.skillBar(); got[0] != w.Signature || got[1] != 1 {
		t.Errorf("a bar never chosen: %v", got)
	}
	g.quests.journal = quest.Journal{Quests: []quest.Entry{{ID: "burn_the_soup", Step: "big_fire"}}}
	if got := g.skillBar(); got[0] != 1 || got[1] != w.Signature {
		t.Errorf("while the bucket asks: %v", got)
	}
	g.quests.journal = quest.Journal{}
	mine := [progress.BarSlots]int{1}
	if got := w.Bar(1, w.Loadout(mine)); got != mine {
		t.Errorf("a chosen bar became %v", got)
	}
}
