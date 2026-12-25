package server

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/feats"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// floorForm is the oldest save form that loads (#441). It went up once, to
// the world in fine detail (#459), and never goes up again: a world that
// loads in one release from then on loads in every later one.
const floorForm = 18

// fixturePath names the saved world of a form in testdata/saves, and its
// manifest.
func fixturePath(form uint64) (world, manifest string) {
	name := filepath.Join("testdata", "saves", fmt.Sprintf("form-%02d", form))
	return name + ".emberkeep", name + ".json"
}

// readFixture reads the saved world of a form and its manifest.
func readFixture(t *testing.T, form uint64) ([]byte, fixtureManifest) {
	t.Helper()
	return readWorld(t, form, "")
}

// readWorld reads another saved world of a form, by what its name has more.
func readWorld(t *testing.T, form uint64, more string) ([]byte, fixtureManifest) {
	t.Helper()
	path, manifest := fixturePath(form)
	path, manifest = strings.Replace(path, ".emb", more+".emb", 1), strings.Replace(manifest, ".json", more+".json", 1)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("form %d has no saved world in testdata/saves: %v", form, err)
	}
	js, err := os.ReadFile(manifest)
	if err != nil {
		t.Fatalf("form %d's saved world has no manifest: %v", form, err)
	}
	var m fixtureManifest
	if err := json.Unmarshal(js, &m); err != nil {
		t.Fatal(err)
	}
	m.world = strings.TrimSuffix(filepath.Base(manifest), ".json")
	return data, m
}

// fileForm reads the form a saved world's file says it is.
func fileForm(t *testing.T, data []byte) uint64 {
	t.Helper()
	z, err := gzip.NewReader(bytes.NewReader(data[len(saveMagic):]))
	if err != nil {
		t.Fatal(err)
	}
	form, err := binary.ReadUvarint(bufio.NewReader(z))
	if err != nil {
		t.Fatal(err)
	}
	return form
}

// heartColumn reports whether a column is in the Heart.
func heartColumn(l worldgen.Land, x, z int) bool { return l.KindAt(x, z) == worldgen.Heart }

// plotsSame reports the first block, outside the Heart, in the chunks the
// world was saved with, that differs between the world as read and as
// loaded: players' land must be loaded block for block as it was saved.
func plotsSame(l worldgen.Land, read, got *world.World) (diff [3]int, ok bool) {
	n := world.ChunkSize
	for _, c := range read.StoredChunks() {
		for x := c[0] * n; x < (c[0]+1)*n; x++ {
			for z := c[2] * n; z < (c[2]+1)*n; z++ {
				if heartColumn(l, x, z) {
					continue
				}
				for y := c[1] * n; y < (c[1]+1)*n; y++ {
					if read.At(x, y, z) != got.At(x, y, z) || !read.PartAt(x, y, z).Equal(got.PartAt(x, y, z)) || !slices.Equal(read.Fittings(x, y, z), got.Fittings(x, y, z)) {
						return [3]int{x, y, z}, false
					}
				}
			}
		}
	}
	return [3]int{}, true
}

// Every save form from the floor on loads, upgraded to the form written
// now (#441): each form's saved world in testdata/saves, written by the
// build that brought in that form, keeps every player's land block for
// block, their blueprints, own blocks, levels, gear, deeds and finds, and
// gets the game's Keep in the Heart. A newer Keep generator (simulated by
// another Keep Rev) makes only the Heart again.
func TestEverySavedFormLoads(t *testing.T) {
	t.Parallel()
	type saved struct {
		form uint64
		more string
	}
	// The form 18 world of a keeper with perks, a mastery, a loadout and
	// ember-forged gear, for the split of weapon types from families; and the
	// worlds with the Home layout.
	worlds := []saved{{18, "-picks"}, {23, "-home"}, {24, "-home"}, {25, "-home"}}
	for form := uint64(oldestForm); form <= saveForm; form++ {
		worlds = append(worlds, saved{form, ""})
	}
	for _, w := range worlds {
		form := w.form
		t.Run(fmt.Sprintf("form %d%s", form, w.more), func(t *testing.T) {
			t.Parallel()
			data, m := readWorld(t, form, w.more)
			if m.Form != form || fileForm(t, data) != form {
				t.Fatalf("the saved world of form %d is form %d (manifest %d)", form, fileForm(t, data), m.Form)
			}
			for _, newerKeep := range []bool{false, true} {
				l, err := decode(bytes.NewReader(data))
				if err != nil {
					t.Fatal(err)
				}
				if l.form != form {
					t.Fatalf("read as form %d", l.form)
				}
				read, readRev := l.s.world.Clone(), l.keepRev
				if newerKeep {
					// A world saved by a build with another Keep generator.
					l.keepRev, readRev = "an older Keep/heart-0", "an older Keep/heart-0"
				}
				l.upgrade()
				if l.form != saveForm {
					t.Fatalf("upgraded to form %d, not %d", l.form, saveForm)
				}
				s := l.finish(0)
				checkFixture(t, s, m, form)
				if at, ok := plotsSame(s.land, read, s.world); !ok {
					t.Errorf("newer Keep %v: the block at %v outside the Heart changed as the world loaded", newerKeep, at)
				}
				if readRev != s.land.KeepRev() {
					// The Heart was made again: its middle is the game's Keep.
					fresh := madeLand(s.land)
					hx, hz := s.land.Grid().Centre(hexgrid.Hex{})
					x, z := int(hx), int(hz)
					for y := range world.WorldSizeY {
						if s.world.At(x, y, z) != fresh.At(x, y, z) {
							t.Fatalf("newer Keep %v: the Heart's middle at height %d is %v, not the game's Keep's %v", newerKeep, y, s.world.At(x, y, z), fresh.At(x, y, z))
						}
					}
				}
				// It is saved in the form written now, and loads again the same.
				var buf bytes.Buffer
				if _, err := s.Snapshot().WriteTo(&buf); err != nil {
					t.Fatal(err)
				}
				if fileForm(t, buf.Bytes()) != saveForm {
					t.Fatal("an upgraded world is not saved in the form written now")
				}
				again, err := Load(bytes.NewReader(buf.Bytes()), 0)
				if err != nil {
					t.Fatalf("the upgraded world, saved again, does not load: %v", err)
				}
				checkFixture(t, again, m, form)
				if !again.world.Same(s.world) {
					t.Error("the upgraded world, saved and loaded again, is not the same")
				}
			}
		})
	}
}

// checkFixture checks that a loaded server holds what a saved world's
// manifest says it was saved with.
func checkFixture(t *testing.T, s *Server, m fixtureManifest, form uint64) {
	t.Helper()
	if s.land.Seed != m.Seed || s.land.Players != m.Hexes || len(s.players) != len(m.Players) {
		t.Fatalf("seed %d, %d hexagons, %d players; saved %d, %d, %d", s.land.Seed, s.land.Players, len(s.players), m.Seed, m.Hexes, len(m.Players))
	}
	if got := s.land.Zones(); !reflect.DeepEqual(got, m.Zones) || form < 22 && got != nil {
		t.Errorf("the zones with land are %v, not %v", got, m.Zones)
	}
	if s.land.Layout != m.Layout || s.land.KeepStage != m.KeepStage || form < 23 && (m.Layout != hexgrid.Old || m.KeepStage != 0) {
		t.Errorf("the layout is %d with the Keep at stage %d, not %d and %d", s.land.Layout, s.land.KeepStage, m.Layout, m.KeepStage)
	}
	for _, c := range m.Cells {
		if got := s.world.At(c[0], c[1], c[2]); got != world.BlockID(c[3]) {
			t.Errorf("the block at %v is %v, not %v", c[:3], got, c[3])
		}
	}
	for _, c := range m.Fine {
		if got := s.world.CubeAt(c[0], c[1], c[2], c[3], c[4], c[5]); got != world.BlockID(c[6]) {
			t.Errorf("the small cube %v is %v, not %v", c[:6], got, c[6])
		}
	}
	for _, f := range m.Fittings {
		if !slices.Contains(s.world.Fittings(f.In[0], f.In[1], f.In[2]), f.Fitting) {
			t.Errorf("the fitting %+v is not there", f)
		}
	}
	if !slices.Equal(s.firsts, m.Firsts) {
		t.Errorf("the firsts are %v, not %v", s.firsts, m.Firsts)
	}
	if !slices.Equal(s.waystones, m.Waystones) || !reflect.DeepEqual(s.bests, m.Bests) || form < 25 && (s.waystones != nil || s.bests != nil) {
		t.Errorf("lit are %v with the best times %v, not %v and %v", s.waystones, s.bests, m.Waystones, m.Bests)
	}
	if !slices.Equal(s.openRooms(), m.Open) {
		t.Errorf("the open doors are %v, not %v", s.openRooms(), m.Open)
	}
	for _, want := range m.Players {
		p := s.named(want.Name)
		if p == nil {
			t.Errorf("%s is not in the loaded world", want.Name)
			continue
		}
		got := fixturePlayer{Name: p.name, Level: p.char.Level, XP: p.char.XP, Blueprints: map[int]string{}, Blocks: map[int]string{},
			Room: s.workshops[p.number] != nil, Pieces: len(p.kit.Pieces), Essence: p.kit.Essence, Fragments: p.kit.Fragments,
			Embers: p.kit.Embers, Cleared: p.deeds.Cleared, Hearth: p.deeds.Hearth, Keys: p.finds.Keys, Found: p.finds.Found}
		got.Chests, got.Bounties = ledgerIDs(p.ledger)
		if want.Gear == nil { // from before #604: a shield more for each Sword & Shield
			want.Pieces += savedStrength(t)[m.world][want.Name].Swords
		}
		for slot, data := range p.blueprints {
			if data != nil {
				got.Blueprints[slot] = p.names[slot]
			}
		}
		for slot, b := range p.blocks {
			if b != nil {
				got.Blocks[slot] = b.Name
			}
		}
		for _, sl := range p.bar {
			got.Bar = append(got.Bar, [2]int{int(sl.Kind), sl.Index})
		}
		same := got.Level == want.Level && got.XP == want.XP && maps.Equal(got.Blueprints, want.Blueprints) &&
			maps.Equal(got.Blocks, want.Blocks) && got.Room == want.Room && slices.Equal(got.Bar, want.Bar) &&
			got.Pieces == want.Pieces && got.Essence == want.Essence && got.Fragments == want.Fragments &&
			got.Embers == want.Embers && slices.Equal(got.Cleared, want.Cleared) && got.Hearth == want.Hearth &&
			slices.Equal(got.Keys, want.Keys) && slices.Equal(got.Found, want.Found) &&
			slices.Equal(got.Chests, want.Chests) && slices.Equal(got.Bounties, want.Bounties)
		if want.Hand != "" || form >= 19 {
			got.carried(p)
			if form >= 19 {
				got.kept(p)
			}
			want = want.sinceBuilt(got)
			same = same && got.Hand == want.Hand && reflect.DeepEqual(got.Weapons, want.Weapons) && slices.Equal(got.Gear, want.Gear) &&
				slices.Equal(got.Worn, want.Worn) && maps.Equal(got.Types, want.Types) && maps.Equal(got.Keepsakes, want.Keepsakes) &&
				reflect.DeepEqual(got.Journal, want.Journal) && reflect.DeepEqual(got.Known, want.Known) && bytes.Equal(got.Looks, want.Looks)
		}
		if form >= 24 {
			got.form24(p)
			same = same && maps.Equal(got.Materials, want.Materials) && slices.Equal(got.Stands, want.Stands) && got.Dry == want.Dry
		}
		if form < 25 {
			want.Arrival = feats.ArrivalDone // a keeper from before it sees no intro
		}
		got.Arrival = p.arrival
		same = same && got.Arrival == want.Arrival
		if !same {
			t.Errorf("form %d: %s loaded as\n%+v\nnot as saved\n%+v", form, want.Name, got, want)
		}
	}
}

// A world of the form written now is byte for byte the same when it is saved,
// loaded and saved again (#604).
func TestAWorldSavedAgainIsTheSame(t *testing.T) {
	t.Parallel()
	for _, more := range []string{"", "-home"} {
		data, _ := readWorld(t, saveForm, more)
		var saved [2]bytes.Buffer
		for i := range saved {
			s, err := Load(bytes.NewReader(data), 0)
			if err != nil {
				t.Fatal(err)
			}
			if s.UpgradedFrom() != 0 {
				t.Errorf("a world of form %d%s was upgraded from %d", saveForm, more, s.UpgradedFrom())
			}
			if _, err := s.Snapshot().WriteTo(&saved[i]); err != nil {
				t.Fatal(err)
			}
			data = saved[i].Bytes()
		}
		if !bytes.Equal(saved[0].Bytes(), saved[1].Bytes()) {
			t.Errorf("form %d%s, saved, loaded and saved again, is not the same", saveForm, more)
		}
	}
}

// The save form cannot change without an upgrade and a saved world: each
// form from the floor to the form written now has a step in upgrades and
// a saved world in testdata/saves, and the floor never goes up (#441).
// A pull request that changes the save form adds both
// (docs/architecture.md, "Saved worlds carry forward").
func TestTheSaveFormHasAnUpgradeAndAWorldForEachForm(t *testing.T) {
	t.Parallel()
	if oldestForm != floorForm {
		t.Fatalf("the oldest form read is %d: worlds of forms %d on must always load", oldestForm, floorForm)
	}
	if len(upgrades) != saveForm-oldestForm {
		t.Fatalf("%d upgrade steps for forms %d to %d: each form below %d needs one", len(upgrades), oldestForm, saveForm, saveForm)
	}
	for i, u := range upgrades {
		if u.from != oldestForm+uint64(i) || u.step == nil || u.what == "" {
			t.Errorf("upgrade step %d is from form %d, want %d, with a step and what it does", i, u.from, oldestForm+i)
		}
	}
	for form := uint64(oldestForm); form <= saveForm; form++ {
		path, manifest := fixturePath(form)
		for _, p := range []string{path, manifest} {
			if _, err := os.Stat(p); err != nil {
				t.Errorf("form %d has no %s: write it with TestWriteSaveFixture (go test -tags fixturegen)", form, p)
			}
		}
	}
	if newer, _ := fixturePath(saveForm + 1); fileExists(newer) {
		t.Errorf("%s is newer than the form written (%d)", newer, saveForm)
	}
}

func fileExists(path string) bool { _, err := os.Stat(path); return err == nil }

// Making the Heart again never changes players' land (#441): every block
// outside the Heart is the same after a restamp, even blocks built right
// at its edge and inside the box of columns the restamp looks at.
func TestARestampNeverTouchesPlayersLand(t *testing.T) {
	t.Parallel()
	s := newServer(t, 2)
	l := s.land
	// The Heart's land as it was before the Keep, and bricks in every
	// column next to the Heart's edge along one row, on players' land.
	hx, hz := heartMiddle(s)
	ground := l.Ground(hx, hz)
	for x := hx - 30; x < hx+30; x++ {
		for z := hz - 30; z < hz+30; z++ {
			for y := ground - 60; y < world.WorldSizeY; y++ {
				s.world.Set(x, y, z, world.Air)
			}
		}
	}
	edge := 0
	for x := hx; x < world.WorldSizeX-1 && edge < 3; x++ {
		if heartColumn(l, x, hz) && !heartColumn(l, x+1, hz) {
			for dz := -40; dz <= 40; dz++ {
				if z := hz + dz; !heartColumn(l, x+1, z) {
					s.world.Set(x+1, l.Ground(x+1, z)+1, z, world.Brick)
					edge++
				}
			}
			break
		}
	}
	if edge == 0 {
		t.Fatal("no column of players' land next to the Heart")
	}
	before := s.world.Clone()
	x0, z0, x1, z1 := l.Restamp(s.world)
	// Put the Heart's columns of the world before as they are now: then
	// the worlds are the same if nothing outside the Heart changed.
	changed := 0
	for x := x0; x < x1; x++ {
		for z := z0; z < z1; z++ {
			if !heartColumn(l, x, z) {
				continue
			}
			for y := range max(before.Ceiling(x, z), s.world.Ceiling(x, z)) {
				if b := s.world.At(x, y, z); before.At(x, y, z) != b || before.PartAt(x, y, z) != nil {
					before.Set(x, y, z, b)
					changed++
				}
			}
		}
	}
	if changed == 0 {
		t.Fatal("the restamp changed nothing in the Heart")
	}
	if !before.Same(s.world) {
		t.Error("the restamp changed a block outside the Heart")
	}
}

// A world file really saved by an older Emberkeep (form 17, 1.0) is refused
// with ErrOldWorld, and neither it nor its .bak is changed, copied or
// removed (#459).
func TestAWorldFromBeforeFineDetailIsLeftAsItIs(t *testing.T) {
	t.Parallel()
	old, err := os.ReadFile(filepath.Join("testdata", "old", "form-17.emberkeep"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "world.emberkeep")
	for _, p := range []string{path, path + ".bak"} {
		if err := os.WriteFile(p, old, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := LoadFile(path, 0); !errors.Is(err, ErrOldWorld) || !strings.Contains(err.Error(), "start a new world") {
		t.Errorf("an old world: %v", err)
	}
	for _, p := range []string{path, path + ".bak"} {
		if got, _ := os.ReadFile(p); !bytes.Equal(got, old) {
			t.Errorf("%s was changed", p)
		}
	}
	if entries, _ := os.ReadDir(filepath.Dir(path)); len(entries) != 2 {
		t.Errorf("the folder has %d files, not the world and its .bak", len(entries))
	}
}

// The copy LoadFile keeps of an older form's file, before the upgraded
// world is written over it, is that file, and one already there is kept
// (#441).
func TestTheCopyOfAnOlderFormIsMadeOnce(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "world.emberkeep")
	backup := OldFormBackup(path, 18)
	for _, body := range []string{"first", "second"} {
		os.WriteFile(path, []byte(body), 0o644)
		if err := copyOnce(path, backup); err != nil {
			t.Fatal(err)
		}
	}
	if got, _ := os.ReadFile(backup); string(got) != "first" || filepath.Base(backup) != "world.emberkeep.bak-form18" {
		t.Errorf("%s holds %q", backup, got)
	}
	if entries, _ := os.ReadDir(filepath.Dir(path)); len(entries) != 2 {
		t.Errorf("the folder has %d files", len(entries))
	}
}

// A world saved by a newer Emberkeep is refused with ErrNewWorld, and its
// file is left as it is (#441).
func TestAWorldOfANewerFormIsRefused(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "world.emberkeep")
	newer := formOne(saveForm + 1)
	os.WriteFile(path, newer, 0o644)
	_, err := LoadFile(path, 0)
	if !errors.Is(err, ErrNewWorld) || !errors.Is(err, ErrSave) || errors.Is(err, ErrOldWorld) || !strings.Contains(err.Error(), "newer Emberkeep") {
		t.Errorf("a newer world: %v", err)
	}
	if _, err := ReadLand(bytes.NewReader(newer)); !errors.Is(err, ErrNewWorld) {
		t.Errorf("a newer world's land: %v", err)
	}
	if got, _ := os.ReadFile(path); !bytes.Equal(got, newer) {
		t.Error("a newer world's file was changed")
	}
	entries, _ := os.ReadDir(filepath.Dir(path))
	if len(entries) != 1 {
		t.Errorf("the folder has %d files, not the world alone", len(entries))
	}
}

// A form 18 world loads with everything a keeper had (#461): their four
// weapon types are unlocked, their perks are as they were, and each old
// perk leaves its Twist's place open to pick, whatever the weapon's level.
// The file as it was is kept beside it as .bak-form18 before anything is
// written over it.
func TestAFormEighteenWorldIsUpgraded(t *testing.T) {
	t.Parallel()
	data, _ := readWorld(t, 18, "-picks")
	path := filepath.Join(t.TempDir(), "world.emberkeep")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := LoadFile(path, 0)
	if err != nil {
		t.Fatal(err)
	}
	if s.UpgradedFrom() != 18 {
		t.Errorf("upgraded from %d", s.UpgradedFrom())
	}
	if kept, _ := os.ReadFile(path + ".bak-form18"); !bytes.Equal(kept, data) {
		t.Error("the file as it was is not kept")
	}
	p, tu := s.named("Ann"), s.tuning()
	for f := range progress.Type(progress.Basics) {
		for _, o := range s.players {
			if !o.char.Has(f) {
				t.Errorf("%s has no %s", o.name, f.ID())
			}
		}
	}
	// Sword & Shield had every perk and the mastery; the Bow, at level 6,
	// two perks.
	if a, b := p.char.TwistsDue(tu, progress.SwordShield), p.char.TwistsDue(tu, progress.Bow); a != 5 || b != 2 {
		t.Errorf("%d and %d free picks, want 5 and 2", a, b)
	}
	if len(p.journal.Quests) != 0 || p.journal.KnowsAll || len(p.known.Found) != 0 || len(p.looks.Looks) != 0 || len(s.firsts) != 0 {
		t.Error("an old world has quests, a Codex, looks or firsts")
	}
	if err := s.Snapshot().SaveFile(path); err != nil {
		t.Fatal(err)
	}
	if again, err := LoadFile(path, 0); err != nil || again.UpgradedFrom() != 0 || again.named("Ann").char != p.char || !again.named("Ann").kit.Equal(p.kit) {
		t.Errorf("saved as form %d it is not the same: %v", saveForm, err)
	}
}

// A form 19 world, of 2.2 and 2.3, had the first five weapon types in its
// records (#469). It loads with each as it was, the others locked and at level
// 1, and its journal; the file as it was is kept as .bak-form19.
func TestAFormNineteenWorldIsUpgraded(t *testing.T) {
	t.Parallel()
	data, m := readWorld(t, 19, "")
	path := filepath.Join(t.TempDir(), "world.emberkeep")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := LoadFile(path, 0)
	if err != nil {
		t.Fatal(err)
	}
	if s.UpgradedFrom() != 19 {
		t.Errorf("upgraded from %d", s.UpgradedFrom())
	}
	if kept, _ := os.ReadFile(path + ".bak-form19"); !bytes.Equal(kept, data) {
		t.Error("the file as it was is not kept")
	}
	checkFixture(t, s, m, 19)
	for _, p := range s.players {
		for f := progress.HerbSatchel; f < progress.Types; f++ {
			if w := p.char.Weapons[f]; w.Unlocked || w.Level != 1 || w.XP != 0 {
				t.Errorf("%s has %s: %+v", p.name, f.ID(), w)
			}
		}
	}
	if err := s.Snapshot().SaveFile(path); err != nil {
		t.Fatal(err)
	}
	if again, err := LoadFile(path, 0); err != nil || again.UpgradedFrom() != 0 || again.named("Ann").char != s.named("Ann").char || !again.named("Ann").journal.Equal(s.named("Ann").journal) {
		t.Errorf("saved as form %d it is not the same: %v", saveForm, err)
	}
}

// A form 20 world, of 2.4, did not say where what a keeper built for a quest
// is (#472). It loads with its journals as they were and no place in them; the
// file as it was is kept as .bak-form20.
func TestAFormTwentyWorldIsUpgraded(t *testing.T) {
	t.Parallel()
	data, m := readWorld(t, 20, "")
	path := filepath.Join(t.TempDir(), "world.emberkeep")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := LoadFile(path, 0)
	if err != nil {
		t.Fatal(err)
	}
	if s.UpgradedFrom() != 20 {
		t.Errorf("upgraded from %d", s.UpgradedFrom())
	}
	if kept, _ := os.ReadFile(path + ".bak-form20"); !bytes.Equal(kept, data) {
		t.Error("the file as it was is not kept")
	}
	checkFixture(t, s, m, 20)
	ann := s.named("Ann")
	e, ok := ann.journal.Quest("first_lesson")
	if !ok || !e.Done || e.At != [3]int{} {
		t.Errorf("her first lesson is %+v", e)
	}
	e.At = [3]int{1700, 260, 41}
	ann.journal = ann.journal.With(e)
	if err := s.Snapshot().SaveFile(path); err != nil {
		t.Fatal(err)
	}
	if again, err := LoadFile(path, 0); err != nil || again.UpgradedFrom() != 0 || !again.named("Ann").journal.Equal(ann.journal) {
		t.Errorf("saved as form %d it is not the same: %v", saveForm, err)
	}
}

// FuzzDecode: no file stops the reader of saved worlds. What is packed in
// it is fuzzed, not the packing.
func FuzzDecode(f *testing.F) {
	for _, name := range []string{"form-18", "form-18-picks", "form-19", "form-20", "form-21", "form-22", "form-23", "form-23-home", "form-24", "form-24-home", "form-25", "form-25-home"} {
		file, err := os.ReadFile(filepath.Join("testdata", "saves", name+".emberkeep"))
		if err != nil {
			f.Fatal(err)
		}
		z, err := gzip.NewReader(bytes.NewReader(file[len(saveMagic):]))
		if err != nil {
			f.Fatal(err)
		}
		in, err := io.ReadAll(z)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(in)
	}
	f.Fuzz(func(t *testing.T, in []byte) {
		var out bytes.Buffer
		out.WriteString(saveMagic)
		z, _ := gzip.NewWriterLevel(&out, gzip.NoCompression)
		z.Write(in)
		z.Close()
		if l, err := decode(&out); err == nil {
			l.upgrade()
		} else if !errors.Is(err, ErrSave) {
			t.Fatalf("the error is not ErrSave: %v", err)
		}
	})
}
