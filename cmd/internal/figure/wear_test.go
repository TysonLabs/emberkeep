package figure

import (
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
	"github.com/TysonLabs/emberkeep/models"
)

func wayfarer() *Model {
	m := newModel("test", "", gearSets[0].sculpt(), false)
	return &m
}

// wear dresses a keeper, without a window.
func wear(t *testing.T, look Look) *Model {
	t.Helper()
	m, err := Dress(wayfarer(), look, false)
	if err != nil {
		t.Fatal(err)
	}
	return &m
}

func hold(t *testing.T, id string) *Model {
	t.Helper()
	slot, ok := SlotOfUnique(id)
	if !ok {
		t.Fatalf("no piece %q", id)
	}
	var look Look
	if err := look.Put(slot, id); err != nil {
		t.Fatal(err)
	}
	return wear(t, look)
}

func shippedLoot(t *testing.T) *loot.Catalogue {
	t.Helper()
	b, err := os.ReadFile("../../../data/gear/catalogue.json")
	if err != nil {
		t.Fatal(err)
	}
	c, err := loot.Read("catalogue.json", b)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// Every file of Design's is read by some slot, and every file a slot asks for
// is there: 30 of the tiers, 6 of the bosses, and the stand.
func TestEveryGearFileIsReadAndFits(t *testing.T) {
	var paths []string
	err := fs.WalkDir(models.Gear, "gear", func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			paths = append(paths, strings.TrimSuffix(strings.TrimPrefix(path, "gear/"), ".vox"))
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 36 {
		t.Errorf("%d files, want 36", len(paths))
	}
	fits := map[string]fit{"helm": helmFit, "chest": chestFit, "cape": capeFit, "sword": swordFit, "shield": guardFit}
	sizes := map[string][3]int{}
	for _, path := range paths {
		kind := filepath.Base(path)
		f, ok := fits[kind]
		if u := uniqueOf(kind); u != nil {
			f, ok = u.fit, true
		}
		if !ok {
			t.Errorf("%s: nothing wears it", path)
			continue
		}
		g, err := gearGrid(path, f)
		if err != nil {
			t.Error(err)
			continue
		}
		lo, hi := boxOf(g)
		for k := range lo {
			if side := hi[k] - lo[k]; side <= 0 || side > 2.6 {
				t.Errorf("%s: %.2f blocks along axis %d", path, side, k)
			}
		}
		if strings.HasPrefix(path, "tiers/") {
			size := [3]int{g.nx, g.ny, g.nz}
			if was, ok := sizes[kind]; ok && was != size {
				t.Errorf("%s: its file is %v, and the other tiers' %v: one fit cannot do for both", path, size, was)
			}
			sizes[kind] = size
		}
	}
	if _, err := NewStand(Look{}, false); err != nil {
		t.Error(err)
	}
}

func TestEveryPieceOfTheCatalogueCanBeWorn(t *testing.T) {
	c := shippedLoot(t)
	for _, tier := range c.TierList {
		if tierNames[tier.ID] != tier.Name {
			t.Errorf("%s is called %q here and %q in the catalogue", tier.ID, tierNames[tier.ID], tier.Name)
		}
	}
	named := map[string]bool{"": true} // a piece with no model yet does not drop
	for _, u := range c.Uniques {
		named[u.Model] = true
		if u.Model == "" {
			continue
		}
		it, ok := c.Unique(u.ID)
		if !ok {
			t.Fatalf("no piece %q", u.ID)
		}
		var look Look
		if err := look.Put(it.Slot, u.Model); err != nil {
			t.Errorf("%s: %v", u.ID, err)
			continue
		}
		if it.Slot != loot.MainHand {
			continue
		}
		look.OffHand = loot.BogHide.ID()
		if m := wear(t, look); m.Weapon.Alone != it.TwoHanded || (m.Shield == nil) != it.TwoHanded {
			t.Errorf("%s: held in both hands is %v, and the rules say %v", u.ID, m.Weapon.Alone, it.TwoHanded)
		}
	}
	for _, id := range Uniques() {
		if !named[id] {
			t.Errorf("%s has a file, and no piece of the catalogue names it as its model", id)
		}
	}
	for tier := loot.NoTier + 1; tier < loot.Tiers; tier++ {
		m := wear(t, LookOf(tier))
		if m.Cape == nil || m.Weapon == nil || m.Shield == nil {
			t.Errorf("%s: a piece is missing", tier.ID())
		}
	}
}

// A keeper who came with a shield and wears one from loot has only the worn
// one, also when the game gives them the sword
// and the shield of their weapon type (Hands).
func TestAWornShieldReplacesTheKeepersOwn(t *testing.T) {
	own := func(slot Slot, name string) *Item { return newItem(name, slot, newGrid(1, 1, 1, 0, 0, 0), 0) }
	for _, id := range append(ModelsFor(loot.OffHand), "") {
		base := wayfarer()
		sword, shield := own(MainHand, "own sword"), own(OffHand, "own shield")
		base.Weapon, base.Shield = sword, shield
		m, err := Dress(base, Look{OffHand: id}, false)
		if err != nil {
			t.Fatal(err)
		}
		main, off := m.Hands(sword, shield)
		if main != sword || (off == shield) != (id == "") {
			t.Errorf("with the shield %q the hands hold %v and %v", id, main, off)
		}
		if id != "" && off != m.Shield {
			t.Errorf("%s: the hands hold %q, and the look %q", id, off.Name, m.Shield.Name)
		}
	}
	// A bow is in the off hand, and a weapon for both hands leaves no room.
	m := wear(t, Look{OffHand: "bog_hide"})
	bow := own(OffHand, "bow")
	bow.Alone = true
	if main, off := m.Hands(nil, bow); main != nil || off != bow {
		t.Errorf("with a bow the hands hold %v and %v", main, off)
	}
	maul := own(MainHand, "maul")
	maul.Alone = true
	if main, off := m.Hands(maul, nil); main != maul || off != nil {
		t.Errorf("with a maul the hands hold %v and %v", main, off)
	}
	m = hold(t, "dread_knight_ashen_blade")
	if main, off := m.Hands(own(MainHand, "own sword"), own(OffHand, "own shield")); main != m.Weapon || off != nil {
		t.Errorf("with the Ashen Blade the hands hold %v and %v", main, off)
	}
}

func TestALookRefusesWhatDoesNotFitTheSlot(t *testing.T) {
	var look Look
	for _, c := range []struct {
		slot  loot.Slot
		model string
	}{
		{loot.Ring, "bog_hide"}, {loot.Amulet, "bog_hide"}, {loot.Helm, "mud"},
		{loot.Helm, "bog_walker_boots"}, {loot.OffHand, "crystal_troll_maul"},
	} {
		if err := look.Put(c.slot, c.model); err == nil {
			t.Errorf("%s took %q", c.slot.ID(), c.model)
		}
	}
	if look != (Look{}) {
		t.Errorf("a refused piece changed the look: %+v", look)
	}
	if _, err := Dress(wayfarer(), Look{Helm: "mud"}, false); err == nil {
		t.Error("a keeper wore a helm that is not there")
	}
	if _, err := NewStand(Look{Cape: "mud"}, false); err == nil {
		t.Error("the stand wore a cape that is not there")
	}
	if err := look.Put(loot.Helm, "bog_hide"); err != nil || look.Helm != "bog_hide" {
		t.Errorf("the helm: %v, %+v", err, look)
	}
	if err := look.Put(loot.Helm, ""); err != nil || look != (Look{}) {
		t.Errorf("a helm did not come off: %v, %+v", err, look)
	}
}

// Each slot changes its own bones and no other, and the keeper it was put on
// stays as they were.
func TestAPieceChangesOnlyItsOwnBones(t *testing.T) {
	arms := []int{pose.BoneUpperArmR, pose.BoneUpperArmL}
	for slot, want := range map[loot.Slot][]int{
		loot.Helm:   {pose.BoneHead},
		loot.Chest:  append([]int{pose.BoneTorso, pose.BoneChest}, arms...),
		loot.Legs:   {pose.BonePelvis, pose.BoneThighR, pose.BoneThighL},
		loot.Boots:  {pose.BoneShinR, pose.BoneFootR, pose.BoneToeR, pose.BoneShinL, pose.BoneFootL, pose.BoneToeL},
		loot.Gloves: {pose.BoneForearmR, pose.BoneHandR, pose.BoneForearmL, pose.BoneHandL},
	} {
		for _, id := range ModelsFor(slot) {
			var look Look
			if err := look.Put(slot, id); err != nil {
				t.Fatal(err)
			}
			base := gearSets[0].sculpt()
			d, err := base.dressed(look)
			if err != nil {
				t.Fatal(err)
			}
			var got []int
			for b := range d.swap {
				got = append(got, b)
			}
			slices.Sort(got)
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Errorf("%s of %s changes the bones %v, want %v", slot.ID(), id, got, want)
			}
			if base.swap != nil || base.over != nil {
				t.Errorf("%s of %s changed the keeper it was put on", slot.ID(), id)
			}
		}
	}
}

// The shapes Design has not drawn have the tier's colours, and none of a
// tier's pieces shows the skin or the straps of the starter clothes.
func TestTheRecolouredPiecesHaveTheTiersColours(t *testing.T) {
	near := func(a, b rl.Color) bool {
		return a.A != 0 && absInt(int(a.R)-int(b.R)) < 3 && absInt(int(a.G)-int(b.G)) < 3 && absInt(int(a.B)-int(b.B)) < 3
	}
	for _, tier := range Tiers() {
		var own []rl.Color
		for _, kind := range []string{"helm", "chest", "cape", "sword", "shield"} {
			g, err := gearGrid("tiers/"+tier.ID()+"/"+kind, chestFit)
			if err != nil {
				t.Fatal(err)
			}
			for _, c := range g.cells {
				if c.A != 0 && !slices.Contains(own, c) {
					own = append(own, c)
				}
			}
		}
		s := tierSets[tier.ID()]
		for name, c := range map[string]rl.Color{
			"cloth": s.cloth, "dark cloth": s.clothDark, "trim": s.trim, "legs": s.legs,
			"leather": s.leather, "metal": s.metal, "low metal": s.metalLow,
		} {
			if !slices.ContainsFunc(own, func(o rl.Color) bool { return near(o, c) }) {
				t.Errorf("%s: its %s, %v, is in none of its files", tier.ID(), name, c)
			}
		}
		d, err := gearSets[0].sculpt().dressed(Look{Legs: tier.ID(), Boots: tier.ID(), Gloves: tier.ID()})
		if err != nil {
			t.Fatal(err)
		}
		for b, g := range d.swap {
			for _, c := range g.cells {
				if near(c, gearSets[0].skin) || near(c, rgb(72, 46, 30)) || near(c, bone) {
					t.Errorf("%s: bone %d still has the starter's %v", tier.ID(), b, c)
					break
				}
			}
		}
	}
}

func absInt(a int) int { return max(a, -a) }

// through calls see with a keeper at moments through every movement there is.
func through(t *testing.T, m *Model, see func(motion string, f *Figure, anim *pose.Animator)) {
	t.Helper()
	for name, motion := range pose.Motions {
		var a pose.Animator
		a.Settle(motion)
		if motion.Act != nil {
			a.Start(motion.Act)
		}
		const dt = 1.0 / 15
		for clock := 0.0; clock < min(4, motion.Period()); clock += dt {
			see(name, &Figure{Model: m, Main: m.Weapon, Off: m.Shield, Pose: a.Pose()}, &a)
			a.Play(motion, clock, dt)
		}
	}
}

// In every movement the left fist is on the haft of a weapon for both hands
// whenever the arm can reach it, the arm keeps its length, and nothing but the
// left arm has moved.
func TestBothHandsAreOnAHaftInEveryMovement(t *testing.T) {
	left := armBones[1][:]
	for _, id := range []string{"crystal_troll_maul", "amber_lantern_staff", "dread_knight_ashen_blade", "heartfire_greatsword"} {
		m := hold(t, id)
		if m.Weapon.haft == nil {
			t.Fatalf("%s has no haft", id)
		}
		if m.Weapon.Rest.Idle() == nil {
			t.Errorf("%s: no body rests as %q", id, m.Weapon.Rest)
		}
		on := map[string]bool{}
		through(t, m, func(motion string, f *Figure, _ *pose.Animator) {
			placed := slices.Clone(f.place())
			haft := m.Weapon.haft
			m.Weapon.haft = nil
			was := slices.Clone(f.place())
			m.Weapon.haft = haft
			at := func(b int) [3]float64 { return placed[b].Origin() }
			for b := range placed {
				if !slices.Contains(left, b) && placed[b] != was[b] {
					t.Fatalf("%s, %s: bone %d moved", id, motion, b)
				}
			}
			for _, pair := range [][2]int{{pose.BoneUpperArmL, pose.BoneForearmL}, {pose.BoneForearmL, pose.BoneGripL}} {
				long, want := dist(at(pair[0]), at(pair[1])), dist(was[pair[0]].Origin(), was[pair[1]].Origin())
				if math.Abs(long-want) > 1e-6 {
					t.Fatalf("%s, %s: the arm is %.4f long, want %.4f", id, motion, long, want)
				}
			}
			a, b := haftAt(placed, m.Weapon)
			fist := was[pose.BoneGripL].Origin()
			to := nearestOn(a, b, fist)
			upper, fore := dist(at(pose.BoneUpperArmL), at(pose.BoneForearmL)), dist(at(pose.BoneForearmL), at(pose.BoneGripL))
			far := dist(at(pose.BoneUpperArmL), to)
			if _, ok := on[motion]; !ok {
				on[motion] = true
			}
			if far > upper+fore-1e-3 || far < math.Abs(upper-fore)+1e-3 {
				on[motion] = false // out of reach
				return
			}
			if d := dist(at(pose.BoneGripL), to); d > 1e-3 {
				t.Errorf("%s, %s: the left hand is %.3f blocks from the haft", id, motion, d)
			}
		})
		// The great axe's clips are keyed for both hands. The staff's hold it
		// in the right hand alone.
		if m.Weapon.Rest == "great-axe" {
			for _, motion := range []string{"great-axe-idle", "great-axe-ready"} {
				if !on[motion] {
					t.Errorf("%s: the left hand lets go in %s", id, motion)
				}
			}
		}
	}
}

func TestAWeaponForOneHandLeavesTheOtherArmAlone(t *testing.T) {
	m := wear(t, LookOf(loot.AshenObsidian))
	bare := wayfarer()
	through(t, m, func(motion string, f *Figure, _ *pose.Animator) {
		got := slices.Clone(f.place())
		if want := (&Figure{Model: bare, Pose: f.Pose}).place(); !slices.Equal(got, want) {
			t.Fatalf("%s: a bone moved", motion)
		}
	})
}

// The cloth of a cape hangs behind the back it is on, from a standing keeper
// to a sprinting one, and lifts with speed.
func TestATiersCapeHangsBehindTheBack(t *testing.T) {
	for _, tier := range Tiers() {
		m := wear(t, Look{Chest: tier.ID(), Cape: tier.ID()})
		cloth := m.Cape.cloth.of.grid()
		body := m.sculpt.swap[pose.BoneTorso]
		still := pose.Pose{Body: voxBody, Hips: voxBody.HipHeight()}
		placed := slices.Clone(voxBody.Rig().Place(still.Stance(nil), rig.Shift(0, still.Hips, 0), nil))
		back, _ := boxOf(body)
		hem := func(lift float64) (out float64, inside int) {
			o := placed[pose.BoneTorso].Origin() // the body is upright: only moved
			at := rig.Shift(-o[0], -o[1], -o[2]).Then(m.Cape.clothAt(placed[wornBack], lift))
			v := float64(cloth.voxel())
			for y := range cloth.ny {
				for z := range cloth.nz {
					for x := range cloth.nx {
						if !cloth.filled(x, y, z) {
							continue
						}
						p := at.Apply([3]float64{(float64(x) + 0.5 - float64(cloth.px)) * v, (float64(y) + 0.5 - float64(cloth.py)) * v, (float64(z) + 0.5 - float64(cloth.pz)) * v})
						out = min(out, p[0])
						bv := float64(body.voxel())
						if body.filled(int(math.Floor(p[0]/bv+float64(body.px))), int(math.Floor(p[1]/bv+float64(body.py))), int(math.Floor(p[2]/bv+float64(body.pz)))) {
							inside++
						}
					}
				}
			}
			return out, inside
		}
		was := back[0]
		for _, speed := range []float64{0, 9, 14} {
			out, inside := hem(CapeLift(speed, 0, true))
			if inside > 0 {
				t.Errorf("%s: at %v blocks a second %d voxels of the cloth are in the back", tier.ID(), speed, inside)
			}
			if out >= was {
				t.Errorf("%s: at %v blocks a second the hem is %.2f behind, and at the speed before %.2f", tier.ID(), speed, -out, -was)
			}
			was = out
		}
	}
}

func TestTheStandWearsALook(t *testing.T) {
	bare, err := NewStand(Look{}, false)
	if err != nil {
		t.Fatal(err)
	}
	if lo, hi := bare.Box(); math.Abs(lo[1]) > 1e-6 || hi[1] < 1.5 || hi[1] > 3.5 {
		t.Errorf("the bare stand is from %.2f to %.2f", lo[1], hi[1])
	}
	for _, slot := range ShownSlots() {
		for _, id := range ModelsFor(slot) {
			var look Look
			if err := look.Put(slot, id); err != nil {
				t.Fatal(err)
			}
			s, err := NewStand(look, false)
			if err != nil {
				t.Fatal(err)
			}
			if len(s.parts) <= len(bare.parts) {
				t.Errorf("%s of %s does not show on the stand", slot.ID(), id)
			}
			if lo, _ := s.Box(); lo[1] < -0.06 {
				t.Errorf("%s of %s is %.2f blocks into the ground", slot.ID(), id, -lo[1])
			}
		}
	}
	if it := bare.Item(); it.Name != StandName || it.stand != bare {
		t.Errorf("the stand's item is %+v", it)
	}
}

func TestTheGearFolderIsNotACharacter(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, gearDir), 0o755); err != nil {
		t.Fatal(err)
	}
	var said strings.Builder
	if got := loadModelFiles(dir, true, &said); len(got) != 0 || strings.Contains(said.String(), gearDir) {
		t.Errorf("%d characters, and it said %q", len(got), said.String())
	}
}

func TestHandsOverrideLootGloves(t *testing.T) {
	m := wear(t, Look{Gloves: "bog_hide"})
	donor := Shapes()[2]
	before := m.sculpt.parts()
	if err := m.WearHands(&donor); err != nil {
		t.Fatal(err)
	}
	got := m.sculpt.parts()
	for _, b := range []int{pose.BoneHandR, pose.BoneHandL} {
		sameGrid(t, "borrowed hand", got[b], donor.sculpt.parts()[b])
	}
	for _, b := range []int{pose.BoneForearmR, pose.BoneForearmL} {
		sameGrid(t, "sleeve", got[b], before[b])
	}
}

func TestStandRestsItemsOnGround(t *testing.T) {
	s, err := NewStand(Look{MainHand: "bog_hide", OffHand: "meadow_copper"}, false)
	if err != nil {
		t.Fatal(err)
	}
	for i, part := range s.parts[1:] {
		pos, _, _ := part.g.faces()
		low := math.Inf(1)
		for j := 0; j < len(pos); j += 3 {
			low = min(low, part.at.Apply([3]float64{float64(pos[j]), float64(pos[j+1]), float64(pos[j+2])})[1])
		}
		if math.Abs(low) > 1e-6 {
			t.Errorf("item %d is %v above ground", i, low)
		}
	}
}

func TestReachableHaft(t *testing.T) {
	m := hold(t, "crystal_troll_maul")
	through(t, m, func(name string, f *Figure, anim *pose.Animator) {
		if f.Pose.EmptyHanded() {
			return
		}
		p := f.place()
		a, b := haftAt(p, m.Weapon)
		sh, el, fi := p[pose.BoneUpperArmL].Origin(), p[pose.BoneForearmL].Origin(), p[pose.BoneGripL].Origin()
		upper, lower := away(sh, el), away(el, fi)
		if away(sh, nearestOn(a, b, sh)) > upper+lower || max(away(sh, a), away(sh, b)) < math.Abs(upper-lower) {
			return
		}
		if gap := away(fi, nearestOn(a, b, fi)); !(gap < 1e-4) {
			t.Fatalf("%s: fist %v from reachable haft", name, gap)
		}
	})
}

// The Keep shield's outward face is -z, its boss's side: the hand holds it
// with the fist on its +z side, the face to the body.
func TestTheKeepShieldFacesOutAwayFromTheBody(t *testing.T) {
	m := newModel("test", "", gearSets[1].sculpt(), false)
	if got := m.Shield.Outward(); got != -1 {
		t.Fatalf("the Keep shield faces out along %v z, want -1", got)
	}
	for _, motion := range []string{"stand", "ready", "block"} {
		var a pose.Animator
		a.Settle(pose.Motions[motion])
		f := &Figure{Model: &m, Pose: a.Pose(), Main: m.Weapon, Off: m.Shield}
		placed := f.place()
		at := placed[OffHand.bone()].Then(f.Off.at)
		o, out := at.Origin(), at.Apply([3]float64{0, 0, m.Shield.Outward()})
		chest := placed[pose.BoneChest].Origin()
		var w, toChest [3]float64
		for k := range 3 {
			w[k], toChest[k] = out[k]-o[k], chest[k]-o[k]
		}
		if !(dot(w, toChest) < 0) {
			t.Errorf("%s: the outward face turns to the chest", motion)
		}
	}
}
