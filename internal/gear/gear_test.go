package gear

import (
	"bytes"
	"errors"
	"math"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// fixed is a Rand that always gives the same: IntN its share of n, and
// Float64 its share.
type fixed float64

func (f fixed) IntN(n int) int   { return min(n-1, int(float64(f)*float64(n))) }
func (f fixed) Float64() float64 { return float64(f) }
func seeded(s uint64) *rand.Rand { return rand.New(rand.NewPCG(s, s)) }
func shipped(t *testing.T) []byte {
	t.Helper()
	b, err := data.Gear.ReadFile(File)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestBuiltReads(t *testing.T) {
	tn := Built()
	if tn.PackSize < 1 || len(tn.Materials) == 0 {
		t.Fatalf("built tuning %+v", tn)
	}
}

// Each fault in a file is refused with the field it is in.
func TestReadRefuses(t *testing.T) {
	good := shipped(t)
	for _, c := range []struct{ from, to, want string }{
		{`"costs": [1, 3, 9, 27, 81]`, `"costs": [1, 3, 9, 27]`, "costs"},
		{`"costs": [1, 3, 9, 27, 81]`, `"costs": [1, 9, 3, 27, 81]`, "gild.costs[3]"},
		{`{"id": "boots", "name"`, `{"id": "legs", "name"`, "slots[4]"},
		{`"id": "epic", "name": "Epic"`, `"id": "ember_forged", "name": "Ember-Forged"`, "qualities[3]"},
		{`"amulet": {"health"`, `"amulet": {"armour": [[1, 1], [1, 1], [1, 1]], "health"`, "stats.amulet.armour"},
		{`"helm": {"armour": [[2, 3], [5, 6], [9, 10]], `, `"helm": {`, "stats.helm.armour: missing"},
		{`"amulet": {"health"`, `"ring": {"health"`, "stats: \"amulet\""},
		{`"amulet": {"health"`, `"charm": {}, "amulet": {"health"`, "stats: \"charm\""},
		{`"id": "bright_sap"`, `"id": "amber_sap"`, "a tier's material"},
		{`"chest": {"armour": [[4, 5], [9, 11]`, `"chest": {"armour": [[4, 5], [11, 9]`, "stats.chest.armour[2]"},
		{`"material": "root_fibre"`, `"material": "root_fiber"`, "loot.enemy.material"},
		{`"bright_sap": 3`, `"bright_sapp": 3`, "craft.uncommon.materials"},
		{`"forge_fragments": 10`, `"off_family": 0.75, "forge_fragments": 10`, "off_family"},
		{`"forge_fragments": 10`, `"forge_fragments": 2`, "break_down.fragments"},
		{`"chance": 0.5, "count": [1, 2]`, `"chance": 1.5, "count": [1, 2]`, "loot.enemy.chance"},
		{`"pack_size": 40`, `"pack_size": 0`, "pack_size"},
		{`"essence": [3, 6]`, `"essence": [0, 6]`, "loot.chest.essence"},
		{`"ember_forged_pity": 10`, `"ember_forged_pity": 0`, "loot.end_boss.ember_forged_pity"},
		{`"ember_forged_pity": 10`, `"ember_forged_pity": 101`, "loot.end_boss.ember_forged_pity"},
		{`"ember_forged_pity": 10, `, ``, "ember_forged_pity"},
	} {
		bad := bytes.Replace(good, []byte(c.from), []byte(c.to), 1)
		if bytes.Equal(bad, good) {
			t.Fatalf("%q is not in the shipped file", c.from)
		}
		_, err := Read("gear.json", bad)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s → %s: err %v, want it to name %q", c.from, c.to, err, c.want)
		}
	}
}

// A new keeper wears the cloth set and holds the weapon of their hand,
// with a common weapon of every family in the pack.
func TestStart(t *testing.T) {
	tn := Built()
	k := Start(tn, progress.Bow)
	for s := loot.Helm; s <= loot.Gloves; s++ {
		p, ok := k.WornIn(s)
		if !ok || p.Line != Cloth || p.Rarity != loot.Common {
			t.Errorf("slot %d wears %+v, %v", s, p, ok)
		}
	}
	if _, ok := k.WornIn(loot.Amulet); ok {
		t.Error("a new keeper wears an amulet")
	}
	w, ok := k.WornIn(loot.MainHand)
	if f, _ := w.WeaponType(); !ok || f != progress.Bow {
		t.Errorf("holds %+v", w)
	}
	got := map[progress.Type]bool{}
	for _, p := range k.Pieces {
		if f, ok := p.WeaponType(); ok {
			got[f] = true
		}
	}
	if len(got) != progress.Basics || len(k.Pack()) != 3 {
		t.Errorf("weapons %v, pack %d", got, len(k.Pack()))
	}
	if tn.Name(w) != "Common Bow" {
		t.Errorf("named %q", tn.Name(w))
	}
}

// Every piece gives all its numbers to everyone; a weapon counts only in
// hand; gilding adds step a level to each number.
func TestStats(t *testing.T) {
	tn := Built()
	hood := Piece{ID: 1, Slot: loot.Helm, Rarity: loot.Uncommon, Line: Ranged, Numbers: loot.Numbers{Defense: 10, Health: 4}}
	for f := range progress.Types {
		if s := tn.Of(hood, f); s != (Stats{Armour: 10, Health: 4}) {
			t.Errorf("a Bramble Hood with a %s gives %+v", f.ID(), s)
		}
	}
	bow := Piece{ID: 3, Slot: loot.MainHand, Rarity: loot.Epic, Line: Ranged, Type: progress.Bow, Numbers: loot.Numbers{Attack: 20}, Gild: 2}
	if s := tn.Of(bow, progress.Bow); s.Damage != 20*(1+2*tn.Gild.Step) {
		t.Errorf("gilded bow %+v", s)
	}
	if s := tn.Of(bow, progress.FireStaff); s != (Stats{}) {
		t.Errorf("a bow not in hand %+v", s)
	}
	if it := tn.Item(bow); it.Attack != 22 || !it.TwoHanded || it.Weapon != progress.Bow {
		t.Errorf("shown as %+v", it)
	}
	ring := Piece{ID: 4, Slot: loot.Ring, Tier: loot.BogHide, Numbers: loot.Numbers{Attack: 4, Defense: 1, Health: 2}}
	if s := tn.Of(ring, progress.Bow); s != (Stats{Damage: 4, Armour: 1, Health: 2}) {
		t.Errorf("a ring gives %+v", s)
	}
	if Harm(10, 25) != 13 || Harm(0, 25) != 0 || Taken(10, 100) != 5 || Taken(1, 1000) != 1 {
		t.Errorf("harm %d %d, taken %d %d", Harm(10, 25), Harm(0, 25), Taken(10, 100), Taken(1, 1000))
	}
}

func rich(k Kit) Kit {
	k = k.clone()
	k.Essence, k.Fragments = 10000, 100
	k.Materials["root_fibre"], k.Materials["bright_sap"] = 100, 100
	return k
}

// The hearth: crafting pays its cost, upgrading keeps the slot and line,
// forging takes fragments, gilding costs 1, 3, 9, 27, 81 units, and the
// pack's limit holds.
func TestHearth(t *testing.T) {
	tn := Built()
	k := rich(Start(tn, progress.SwordShield))
	r := seeded(1)
	k2, hood, err := k.Craft(tn, loot.Helm, Ranged, r)
	if err != nil || hood.Rarity != loot.Common || hood.Line != Ranged || k2.Essence != k.Essence-tn.Craft.Common.Essence || k2.Materials["root_fibre"] != 100-tn.Craft.Common.Materials["root_fibre"] {
		t.Fatalf("craft: %+v, %v, essence %d", hood, err, k2.Essence)
	}
	if k.Essence != 10000 {
		t.Fatal("crafting changed the kit it was given")
	}
	if _, _, err := k.Craft(tn, loot.Helm, Cloth, r); !errors.Is(err, ErrSlot) {
		t.Errorf("crafting cloth: %v", err)
	}
	if _, _, err := Start(tn, 0).Craft(tn, loot.Helm, Ranged, r); !errors.Is(err, ErrCost) {
		t.Errorf("crafting with nothing: %v", err)
	}
	k3, up, err := k2.Upgrade(tn, hood.ID, r)
	if err != nil || up.ID != hood.ID || up.Rarity != loot.Uncommon || up.Slot != loot.Helm || up.Line != Ranged {
		t.Fatalf("upgrade: %+v, %v", up, err)
	}
	if _, _, err := k3.Upgrade(tn, hood.ID, r); !errors.Is(err, ErrQuality) {
		t.Errorf("upgrading twice: %v", err)
	}
	k4, ember, err := k3.Forge(tn, loot.Chest, Magic, r)
	if err != nil || ember.Rarity != loot.Epic || k4.Fragments != 100-tn.ForgeFragments {
		t.Fatalf("forge: %+v, %v", ember, err)
	}
	spent := 0
	for i := range MaxGild {
		before := k4.Essence
		var err error
		k4, ember, err = k4.Gild(tn, ember.ID)
		if err != nil || ember.Gild != i+1 {
			t.Fatalf("gild %d: %v", i+1, err)
		}
		spent += before - k4.Essence
		if before-k4.Essence != []int{1, 3, 9, 27, 81}[i]*tn.Gild.UnitEssence {
			t.Errorf("gild %d cost %d", i+1, before-k4.Essence)
		}
	}
	if _, _, err := k4.Gild(tn, ember.ID); !errors.Is(err, ErrFullyGilded) {
		t.Errorf("a sixth gild: %v", err)
	}
	if _, _, err := k4.Gild(tn, up.ID); !errors.Is(err, ErrQuality) {
		t.Errorf("gilding uncommon: %v", err)
	}
	full := rich(Start(tn, 0))
	for len(full.Pack()) < tn.PackSize {
		full, _, _ = full.Forge(tn, loot.Legs, Melee, r)
		full.Fragments = 100
	}
	if _, _, err := full.Craft(tn, loot.Helm, Ranged, r); !errors.Is(err, ErrPackFull) {
		t.Errorf("crafting into a full pack: %v", err)
	}
}

// Equipping wears a piece and puts the one before in the pack; HoldFamily
// takes the best weapon of a family.
func TestEquip(t *testing.T) {
	tn := Built()
	k := rich(Start(tn, progress.SwordShield))
	k, hood, _ := k.Craft(tn, loot.Helm, Melee, seeded(2))
	old := k.Worn[loot.Helm]
	k2, err := k.Equip(hood.ID)
	if err != nil || k2.Worn[loot.Helm] != hood.ID || k2.IsWorn(old) || k.Worn[loot.Helm] != old {
		t.Fatalf("equip: %v, worn %v", err, k2.Worn)
	}
	if _, err := k.Equip(999); !errors.Is(err, ErrNoPiece) {
		t.Errorf("equip what is not there: %v", err)
	}
	k, bow, _ := k.Forge(tn, loot.MainHand, Ranged, seeded(3))
	k = k.HoldType(tn, progress.Bow)
	if k.Worn[loot.MainHand] != bow.ID {
		t.Errorf("holds %d, want the Epic bow %d", k.Worn[loot.MainHand], bow.ID)
	}
}

// A second Epic piece of a slot and line breaks into fragments;
// another piece into essence by quality; a worn one does not break.
func TestBreakDown(t *testing.T) {
	tn := Built()
	k := rich(Start(tn, 0))
	k, a, _ := k.Forge(tn, loot.Gloves, Support, seeded(4))
	k, b, _ := k.Forge(tn, loot.Gloves, Support, seeded(5))
	frag := k.Fragments
	k2, got, err := k.BreakDown(tn, b.ID)
	if err != nil || got.Fragments != tn.BreakDown.Fragments || k2.Fragments != frag+got.Fragments {
		t.Fatalf("a duplicate: %+v, %v", got, err)
	}
	_, got, _ = k2.BreakDown(tn, a.ID)
	if got.Essence != tn.BreakDown.Essence[quality(loot.Epic)] || got.Fragments != 0 {
		t.Errorf("the last one: %+v", got)
	}
	if _, _, err := k.BreakDown(tn, k.Worn[loot.Helm]); !errors.Is(err, ErrWorn) {
		t.Errorf("a worn piece: %v", err)
	}
}

// Loot is for the weapon in hand, every source gives essence, the end
// boss gives a fragment or rarely a finished piece.
func TestLoot(t *testing.T) {
	tn := Built()
	k := Start(tn, progress.FireStaff)
	for from := Source(0); from < Sources; from++ {
		_, f := k.Loot(tn, from, progress.FireStaff, seeded(uint64(from)))
		if f.Essence < 1 {
			t.Errorf("source %d gave no essence", from)
		}
	}
	// A chest that drops a piece: low rolls drop, and it is the hand's.
	for i := range 50 {
		_, f := k.Loot(tn, FromChest, progress.FireStaff, seeded(uint64(100+i)))
		for _, p := range f.Pieces {
			if p.Line != Magic || p.Rarity == loot.Epic {
				t.Fatalf("a chest gave %+v holding the Fire Staff", p)
			}
		}
	}
	_, f := k.Loot(tn, FromChest, progress.FireStaff, fixed(0))
	if len(f.Pieces) != 1 || f.Pieces[0].ID == 0 {
		t.Errorf("a chest's low roll gave %+v", f)
	}
	_, f = k.Loot(tn, FromEndBoss, progress.Bow, fixed(0.5))
	if f.Fragments != tn.Loot.EndBoss.Fragments || len(f.Pieces) != 0 || f.Embers != tn.Loot.EndBoss.Embers {
		t.Errorf("the end boss usually: %+v", f)
	}
	k2, f := k.Loot(tn, FromEndBoss, progress.Bow, fixed(0))
	if len(f.Pieces) != 1 || f.Pieces[0].Rarity != loot.Epic || f.Pieces[0].Line != Ranged || f.Fragments != 0 {
		t.Errorf("the end boss's rare drop: %+v", f)
	}
	if k2.Embers != k.Embers+f.Embers || k2.Essence != f.Essence {
		t.Errorf("kit after %+v", k2)
	}
	_, f = k.Loot(tn, FromEnemy, progress.Bow, fixed(0))
	if f.Materials["root_fibre"] < 1 {
		t.Errorf("an enemy's low roll: %+v", f)
	}
}

// A full pack breaks a found piece down at once.
func TestLootIntoAFullPack(t *testing.T) {
	tn := Built()
	k := rich(Start(tn, 0))
	for len(k.Pack()) < tn.PackSize {
		k, _, _ = k.Craft(tn, loot.Helm, Melee, seeded(1))
		k.Essence, k.Materials["root_fibre"] = 10000, 100
	}
	n, f := k.Loot(tn, FromChest, progress.SwordShield, fixed(0))
	if len(f.Pieces) != 0 || len(n.Pieces) != len(k.Pieces) || f.Essence <= 0 {
		t.Errorf("found %+v", f)
	}
}

// A record reads back as it was written, and every kind of fault is
// refused.
func TestRecord(t *testing.T) {
	tn := Built()
	k := rich(Start(tn, progress.Bow))
	k, ember, _ := k.Forge(tn, loot.Boots, Ranged, seeded(7))
	k, _, _ = k.Gild(tn, ember.ID)
	k, _ = k.Equip(ember.ID)
	b := k.Append(nil)
	got, err := ReadRecord(b, tn)
	if err != nil || !got.Equal(k) {
		t.Fatalf("read %+v, %v; want %+v", got, err, k)
	}
	if _, err := ReadRecord(append(b, 0), tn); !errors.Is(err, ErrRecord) {
		t.Errorf("a byte after: %v", err)
	}
	if _, err := ReadRecord(b[:len(b)-1], tn); !errors.Is(err, ErrRecord) {
		t.Errorf("cut short: %v", err)
	}
	bad := bytes.Replace(b, []byte("bright_sap"), []byte("bright_sop"), 1)
	if _, err := ReadRecord(bad, tn); err == nil || !strings.Contains(err.Error(), "bright_sop") {
		t.Errorf("an unknown material: %v", err)
	}
	for name, change := range map[string]func(*Kit){
		"worn not held":    func(k *Kit) { k.Worn[loot.Amulet] = 77 },
		"worn wrong slot":  func(k *Kit) { k.Worn[loot.Helm] = k.Worn[loot.Chest] },
		"gilded common":    func(k *Kit) { k.Pieces[0].Gild = 1 },
		"cloth weapon":     func(k *Kit) { k.Pieces[5].Line = Cloth },
		"id twice":         func(k *Kit) { k.Pieces[1].ID = k.Pieces[0].ID },
		"id after next":    func(k *Kit) { k.Pieces[1].ID = k.Next + 3 },
		"stat too big":     func(k *Kit) { k.Pieces[1].Defense = maxStat + 1 },
		"too many gilds":   func(k *Kit) { k.Pieces[len(k.Pieces)-1].Gild = MaxGild + 1 },
		"a slot past them": func(k *Kit) { k.Pieces[1].Slot = loot.Slots },
	} {
		c := k.clone()
		change(&c)
		if _, err := ReadRecord(c.Append(nil), tn); !errors.Is(err, ErrRecord) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestFoundRoundTrip(t *testing.T) {
	tn := Built()
	_, f := Start(tn, 0).Loot(tn, FromEndBoss, progress.Bow, fixed(0))
	f.Materials = map[string]int{"root_fibre": 2}
	b := append(f.Append(nil), 9)
	got, rest, err := ReadFound(b, tn)
	if err != nil || len(rest) != 1 || got.Essence != f.Essence || got.Materials["root_fibre"] != 2 || len(got.Pieces) != 1 || got.Pieces[0] != f.Pieces[0] {
		t.Fatalf("read %+v, rest %v, %v; want %+v", got, rest, err, f)
	}
}

// The end boss's Epic piece is sure after EmberForgedPity defeats
// without one (#367 part 4), and the count starts again when one comes.
func TestEndBossPity(t *testing.T) {
	tn := Built()
	n := tn.Loot.EndBoss.EmberForgedPity
	k := Start(tn, progress.Bow)
	if left := tn.PityLeft(k); left != n+1 {
		t.Fatalf("a new keeper has %d wins left, want %d", left, n+1)
	}
	for i := 1; i <= n; i++ {
		var f Found
		k, f = k.Loot(tn, FromEndBoss, progress.Bow, fixed(0.99))
		if len(f.Pieces) != 0 || k.EndBossDry != i {
			t.Fatalf("defeat %d: found %+v, dry %d", i, f, k.EndBossDry)
		}
	}
	if left := tn.PityLeft(k); left != 1 {
		t.Fatalf("after %d dry defeats, %d left", n, left)
	}
	k, f := k.Loot(tn, FromEndBoss, progress.Bow, fixed(0.99))
	if len(f.Pieces) != 1 || f.Pieces[0].Rarity != loot.Epic || f.Fragments != 0 || k.EndBossDry != 0 {
		t.Fatalf("the sure defeat: found %+v, dry %d", f, k.EndBossDry)
	}
	// A lucky roll starts the count again too, and other wins leave it.
	k.EndBossDry = 3
	k, _ = k.Loot(tn, FromChest, progress.Bow, fixed(0.99))
	if k.EndBossDry != 3 {
		t.Fatalf("a chest changed the count to %d", k.EndBossDry)
	}
	if k, _ = k.Loot(tn, FromEndBoss, progress.Bow, fixed(0)); k.EndBossDry != 0 {
		t.Errorf("a lucky roll left the count at %d", k.EndBossDry)
	}
}

// The count is saved, and a record of a later form is refused.
func TestPityIsSaved(t *testing.T) {
	tn := Built()
	k := Start(tn, progress.Bow)
	k.EndBossDry = 4
	b := k.Append(nil)
	got, err := ReadRecord(b, tn)
	if err != nil || got.EndBossDry != 4 || !got.Equal(k) {
		t.Fatalf("read %+v, %v", got, err)
	}
	if _, err := ReadRecord(append([]byte{recordForm + 1}, b[1:]...), tn); !errors.Is(err, ErrRecord) {
		t.Errorf("a later form: %v", err)
	}
}

// Might is the server's sum of health and harm, and Power rises with the
// keeper level, the weapon level and the gear (#367 part 4).
func TestMightAndPower(t *testing.T) {
	tn, pt := Built(), progress.Built()
	c := progress.New()
	fresh := tn.Might(Kit{}, c, progress.SwordShield, pt)
	if fresh.Health != progress.BaseHealth || fresh.Harm != 1 || fresh.Power() != 100 {
		t.Fatalf("a fresh keeper: %+v, power %d", fresh, fresh.Power())
	}
	last := fresh.Power()
	step := func(name string, c progress.Character, k Kit) {
		t.Helper()
		m := tn.Might(k, c, progress.SwordShield, pt)
		if p := m.Power(); p <= last {
			t.Errorf("%s: power %d, not above %d", name, p, last)
		} else {
			last = p
		}
	}
	c.Level = 5
	step("keeper level 5", c, Kit{})
	if m := tn.Might(Kit{}, c, progress.SwordShield, pt); m.Health != progress.BaseHealth+pt.Health(5) {
		t.Errorf("keeper level 5 health %d", m.Health)
	}
	c.Weapons[progress.SwordShield].Level = 7
	step("weapon level 7", c, Kit{})
	k := rich(Start(tn, progress.SwordShield))
	k, ember, _ := k.Forge(tn, loot.MainHand, Melee, seeded(3))
	k, _ = k.Equip(ember.ID)
	step("an Epic sword", c, k)
	m := tn.Might(k, c, progress.SwordShield, pt)
	st := tn.Stats(k, progress.SwordShield)
	if want := (1 + st.Damage/100) * pt.Harm(c, progress.SwordShield); m.Harm != want {
		t.Errorf("harm %v, want the gear's damage times the levels' %v", m.Harm, want)
	}
	if Harm(100, st.Damage) != int(math.Round(100*DamageTimes(st.Damage))) {
		t.Errorf("Harm and DamageTimes differ")
	}
}
