package server

import (
	"bytes"
	"math/rand/v2"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

func gearIn(events []proto.Event) (out []proto.Gear) {
	for _, e := range events {
		if g, ok := e.(proto.Gear); ok {
			out = append(out, g)
		}
	}
	return out
}

// lastGear gives the last Gear a keeper was told, and fails when none was.
func lastGear(t *testing.T, s *Server, who int) proto.Gear {
	t.Helper()
	got := gearIn(s.Events(who))
	if len(got) == 0 {
		t.Fatal("no Gear was told")
	}
	return got[len(got)-1]
}

// give puts a piece in a keeper's pack, as loot would, and gives its id.
func give(s *Server, who int, p gear.Piece) uint32 {
	pl := s.at(who)
	k := pl.kit
	k.Pieces = append(append([]gear.Piece(nil), k.Pieces...), p)
	k.Pieces[len(k.Pieces)-1].ID = k.Next
	k.Next++
	pl.kit = k
	return k.Next - 1
}

// rich gives a keeper plenty of everything the hearth takes.
func rich(s *Server, who int) {
	p := s.at(who)
	k := p.kit
	k.Materials = map[string]int{"root_fibre": 100, "bright_sap": 100}
	k.Essence, k.Fragments = 100000, 100
	p.kit = k
}

// countingRoll makes every draw visible, and gives the next integer in
// order. Head armour's common range is 2..3, so consuming one draw changes
// the next crafted hood.
type countingRoll int

func (r *countingRoll) IntN(n int) int {
	v := int(*r) % n
	*r++
	return v
}

func (r *countingRoll) Float64() float64 {
	*r++
	return 0
}

func TestANewKeeperIsToldTheStartingKit(t *testing.T) {
	s := newServer(t, 1)
	got := gearIn(joinEvents(t, s, "Ann"))
	if len(got) != 1 || !got[0].Kit.Equal(gear.Start(gear.Built(), progress.SwordShield)) || got[0].Act != proto.ActNone {
		t.Fatalf("Ann was told %+v, want the starting kit once", got)
	}
}

// Equipping is refused during a fight with the reason, kept outside one,
// and a weapon worn is the one in hand.
func TestEquipOutsideAFight(t *testing.T) {
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	ann.hear()
	hood := give(s, ann.who, gear.Piece{Slot: gear.Head, Quality: gear.Uncommon, Line: gear.Melee, Armour: 5, Health: 3})
	s.Handle(ann.who, proto.Stance{Fighting: true})
	s.Handle(ann.who, proto.Strike{Skill: 0, Yaw: 0})
	s.Events(ann.who)
	s.Handle(ann.who, proto.Equip{Piece: hood})
	if g := lastGear(t, s, ann.who); g.Refused != proto.NotFighting || g.Act != proto.ActEquip || g.Kit.Worn[gear.Head] == hood {
		t.Fatalf("an equip during a blow: %+v", g)
	}
	pass(s, combat.SwordAndShield.Skills[0].Act.HitTime()+0.05)
	s.Events(ann.who)
	s.Snapshot()
	s.Handle(ann.who, proto.Equip{Piece: hood})
	events := s.Events(ann.who)
	if g := gearIn(events); len(g) != 1 || g[0].Refused != proto.Kept || g[0].Kit.Worn[gear.Head] != hood || !s.Changed() {
		t.Fatalf("an equip outside a fight: %+v, saved %v", g, s.Changed())
	}
	var vitals []proto.Vitals
	for _, e := range events {
		if v, ok := e.(proto.Vitals); ok {
			vitals = append(vitals, v)
		}
	}
	if len(vitals) != 1 || vitals[0].Most != playerMost+3 || vitals[0].Health != playerMost+3 {
		t.Errorf("after a hood with 3 health: %+v", vitals)
	}
	s.Snapshot()
	s.Handle(ann.who, proto.Equip{Piece: hood})
	if s.Changed() {
		t.Error("wearing the worn hood again marked the world to be saved")
	}
	// A weapon: the family in hand follows.
	var bow uint32
	for _, p := range s.at(ann.who).kit.Pack() {
		if f, ok := p.Family(); ok && f == progress.Bow {
			bow = p.ID
		}
	}
	s.Handle(ann.who, proto.Equip{Piece: bow})
	if s.at(ann.who).char.Hand != progress.Bow || lastProgress(t, s, ann.who).Character.Hand != progress.Bow {
		t.Errorf("holding the bow left %v in hand", s.at(ann.who).char.Hand)
	}
	// Nothing the game says is trusted: a piece that is not hers.
	before := s.at(ann.who).kit
	s.Handle(ann.who, proto.Equip{Piece: 999})
	if g := lastGear(t, s, ann.who); g.Refused != proto.NotThat || !s.at(ann.who).kit.Equal(before) {
		t.Errorf("equipping a piece she does not have: %+v", g)
	}
}

// The hearth's requests pay their costs, answer with what they did, and
// are refused with the reason when they cannot be paid.
func TestTheHearth(t *testing.T) {
	s := newServer(t, 1)
	s.rolls = rand.New(rand.NewPCG(1, 2))
	ann := join(t, s, "Ann")
	ann.hear()
	s.Handle(ann.who, proto.Craft{Slot: gear.Head, Line: gear.Ranged})
	if g := lastGear(t, s, ann.who); g.Refused != proto.NotEnough || g.Act != proto.ActCraft || len(g.Kit.Pieces) != 9 {
		t.Fatalf("crafting with nothing: %+v", g)
	}
	rich(s, ann.who)
	s.Handle(ann.who, proto.Craft{Slot: gear.Head, Line: gear.Ranged})
	g := lastGear(t, s, ann.who)
	made, ok := g.Kit.Piece(g.Piece)
	if g.Refused != proto.Kept || !ok || made.Quality != gear.Common || made.Line != gear.Ranged || made.Slot != gear.Head {
		t.Fatalf("crafting: %+v", g)
	}
	s.Handle(ann.who, proto.Craft{Slot: gear.Head, Line: gear.Cloth})
	if g := lastGear(t, s, ann.who); g.Refused != proto.NotThat {
		t.Errorf("crafting cloth: %+v", g)
	}
	s.Handle(ann.who, proto.UpgradePiece{Piece: made.ID})
	if g := lastGear(t, s, ann.who); g.Refused != proto.Kept || g.Act != proto.ActUpgrade {
		t.Errorf("upgrading: %+v", g)
	}
	s.Handle(ann.who, proto.Forge{Slot: gear.Weapon, Line: gear.Ranged})
	g = lastGear(t, s, ann.who)
	bow, _ := g.Kit.Piece(g.Piece)
	if g.Refused != proto.Kept || bow.Quality != gear.EmberForged {
		t.Fatalf("forging: %+v", g)
	}
	s.Handle(ann.who, proto.Gild{Piece: bow.ID})
	if g := lastGear(t, s, ann.who); g.Refused != proto.Kept || func() int { p, _ := g.Kit.Piece(bow.ID); return p.Gild }() != 1 {
		t.Errorf("gilding: %+v", g)
	}
	s.Handle(ann.who, proto.BreakDown{Piece: bow.ID})
	if g := lastGear(t, s, ann.who); g.Refused != proto.Kept || g.Act != proto.ActBreakDown {
		t.Errorf("breaking down: %+v", g)
	}
	if _, ok := s.at(ann.who).kit.Piece(bow.ID); ok {
		t.Error("the bow is still there")
	}
	s.Handle(ann.who, proto.BreakDown{Piece: s.at(ann.who).kit.Worn[gear.Chest]})
	if g := lastGear(t, s, ann.who); g.Refused != proto.NotThat {
		t.Errorf("breaking down a worn piece: %+v", g)
	}
}

// Worn gear changes play: the weapon's damage the harm of a blow, armour
// the harm taken, health the most health.
func TestGearInPlay(t *testing.T) {
	s, who := sparGrounds(t, 1)
	ann := who[0]
	p := s.players[ann-1]
	k := p.kit
	k.Pieces = append(append([]gear.Piece(nil), k.Pieces...),
		gear.Piece{ID: k.Next, Slot: gear.Chest, Quality: gear.EmberForged, Line: gear.Melee, Armour: 100, Health: 20},
		gear.Piece{ID: k.Next + 1, Slot: gear.Weapon, Quality: gear.EmberForged, Line: gear.Melee, Damage: 50})
	k.Worn[gear.Chest], k.Worn[gear.Weapon] = k.Next, k.Next+1
	k.Next += 2
	p.kit = k
	s.refit(p)
	if p.vitals().Most != playerMost+20 || p.health != playerMost+20 {
		t.Fatalf("most health %+v", p.vitals())
	}

	s.Handle(ann, proto.Spar{Act: proto.SparStart})
	passTo(s, sparBanner)
	freeze(s)
	passTo(s, sparBanner+sparCue)
	foe := s.spar.foes[0]
	at := s.now
	before := p.health
	if !s.harm(p, foe, 40, at) || before-p.health != 20 {
		t.Errorf("40 harm through 100 armour took %d", before-p.health)
	}

	s.Handle(ann, proto.Stance{Fighting: true})
	s.Handle(ann, proto.Strike{Skill: 1, Yaw: 0})
	if len(p.blows) != 1 {
		t.Fatal("no blow")
	}
	base := combat.Perked(p.weapon(), p.weapon().Blow(1, 0, fluidity.Tuned()), 1, 0, s.bonus(p, p.char.Hand), false).Harm
	if got := p.blows[0].skill.Harm; got != gear.Harm(base, 50) || got <= base {
		t.Errorf("a slam with +50%% damage harms %d, without %d", got, base)
	}
}

// A keeper's gear is saved with the world, and a world from before gear
// gives each keeper the starting kit, holding their weapon.
func TestGearIsSaved(t *testing.T) {
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	ann.hear()
	rich(s, ann.who)
	s.Handle(ann.who, proto.Forge{Slot: gear.Legs, Line: gear.Magic})
	want := s.at(ann.who).kit
	loaded := saveAndLoad(t, s)
	if !loaded.players[0].kit.Equal(want) {
		t.Fatalf("gear loaded as %+v, want %+v", loaded.players[0].kit, want)
	}
	if g := gearIn(joinEvents(t, loaded, "Ann")); len(g) != 1 || !g[0].Kit.Equal(want) {
		t.Errorf("on joining again Ann was told %+v", g)
	}

	s.Handle(ann.who, proto.SetWeapon{Family: progress.FireStaff})
	var old bytes.Buffer
	if _, err := s.Snapshot().writeForm(&old, 6); err != nil {
		t.Fatal(err)
	}
	from6, err := Load(bytes.NewReader(old.Bytes()), 0)
	if err != nil {
		t.Fatal(err)
	}
	if k := from6.players[0].kit; !k.Equal(gear.Start(gear.Built(), progress.FireStaff)) {
		t.Errorf("a form 6 save loaded gear %+v", k)
	}
	if from6.players[0].char.Hand != progress.FireStaff {
		t.Errorf("a form 6 save lost the progress: %+v", from6.players[0].char)
	}

	// Gear that is not one stops the world from loading.
	bad := s.at(ann.who).kit
	bad.Worn[gear.Charm] = 999
	s.at(ann.who).kit = bad
	var saved bytes.Buffer
	if _, err := s.Snapshot().WriteTo(&saved); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(bytes.NewReader(saved.Bytes()), 0); err == nil {
		t.Error("a save wearing a piece it does not have loaded")
	}
}

// Joining again tells the client the authoritative maximum health. The
// client starts at 100 and only changes it when it hears Vitals.
func TestSavedHealthGearIsToldOnJoiningAgain(t *testing.T) {
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	ann.hear()
	hood := give(s, ann.who, gear.Piece{Slot: gear.Head, Quality: gear.Uncommon, Line: gear.Melee, Health: 7})
	s.Handle(ann.who, proto.Equip{Piece: hood})
	s.Events(ann.who)
	s.Leave(ann.who)

	loaded := saveAndLoad(t, s)
	var got []proto.Vitals
	for _, e := range joinEvents(t, loaded, "Ann") {
		if v, ok := e.(proto.Vitals); ok {
			got = append(got, v)
		}
	}
	want := proto.Vitals{Who: ann.who, Health: playerMost + 7, Most: playerMost + 7}
	if len(got) != 1 || got[0] != want {
		t.Fatalf("joining with health gear told Vitals %+v, want %+v", got, want)
	}
}

// Changing weapon takes the best weapon of that family from the pack.
func TestSetWeaponHoldsTheBestOfTheFamily(t *testing.T) {
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	ann.hear()
	best := give(s, ann.who, gear.Piece{Slot: gear.Weapon, Quality: gear.Uncommon, Line: gear.Magic, Damage: 12})
	s.Handle(ann.who, proto.SetWeapon{Family: progress.FireStaff})
	if g := lastGear(t, s, ann.who); g.Kit.Worn[gear.Weapon] != best {
		t.Errorf("holds %d, want the uncommon staff %d", g.Kit.Worn[gear.Weapon], best)
	}
}

// Loot is personal: one keeper's win gives them, and only them, a Found
// and their gear.
func TestLootIsPersonal(t *testing.T) {
	s := newServer(t, 2)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	ann.hear()
	bob.hear()
	s.rolls = rand.New(rand.NewPCG(3, 4))
	found := s.loot(s.at(ann.who), gear.FromBoss)
	events := s.Events(ann.who)
	var told []proto.Found
	for _, e := range events {
		if f, ok := e.(proto.Found); ok {
			told = append(told, f)
		}
	}
	if found.Essence < 1 || len(told) != 1 || told[0].Found.Essence != found.Essence || len(gearIn(events)) != 1 {
		t.Fatalf("found %+v, told %+v", found, told)
	}
	if s.at(ann.who).kit.Essence != found.Essence || s.at(bob.who).kit.Essence != 0 || len(gearIn(s.Events(bob.who))) != 0 {
		t.Error("loot went to someone else too")
	}
}
