package main

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/zones"
)

// The keeper's loot (#604, "The keeper's ten slots" in docs/ui.md): what is
// worn and what is in the pack, making and salvage. The pane knows only a
// keeperLoot, which whoever opens it fills; it holds no gear of its own.

// lootPiece is a piece the keeper has.
type lootPiece struct {
	ID   string // tells it from every other piece the keeper has
	Item loot.Item
	Name string // "" for the catalogue's
	// Keepsake says it is one of a kind: it is never salvaged. Does is what
	// it does, in words, where the catalogue has no perk for it.
	Keepsake bool
	Does     string
	Art      string // the picture of a keepsake, by its id
	Gild     int    // the gold put on it, 0 for none
	// Essence and Fragments are what salvaging a piece from before the tiers
	// gives; the catalogue has the rest.
	Essence, Fragments int
}

// keeperLoot is all the pane shows and may ask for, as it is this frame.
type keeperLoot struct {
	Worn      [loot.Slots]*lootPiece
	Pack      []lootPiece
	Materials map[string]int // by the material's id
	// Weapons are the weapon types that can be made; nil for all of them.
	Weapons []progress.Type
	// Why says why nothing can be changed now ("Wait until the fight is
	// over"), "" when it can. Said is the answer to what was asked last.
	Why, Said string
	// What the keeper asks for. The answer shows in a later view. One that
	// is nil is not offered.
	Equip   func(id string)
	TakeOff func(id string)
	Stand   func(id string)
	Salvage func(id string)
	Craft   func(slot loot.Slot, tier loot.Tier, weapon progress.Type)
}

// lootTab is one of the pane's pages.
type lootTab int

const (
	lootWear  lootTab = iota
	lootStats         // the keeper's levels, stats and weapon (keeperpages.go)
	lootPack          // all of the pack, and the materials
	lootMake
	lootBreak
	lootTabs
)

// lootPane is the pane as it is open.
type lootPane struct {
	view func() keeperLoot
	tab  lootTab
	// slot is the slot chosen, and piece the pack's piece chosen in it, ""
	// for the one worn.
	slot  loot.Slot
	piece string
	page  int
	// tier, makes and weapon are what is to be made.
	tier   loot.Tier
	makes  loot.Slot
	weapon progress.Type
	// broken is the piece chosen to salvage, and asking says that the pane
	// asks once more about it.
	broken  string
	asking  bool
	breakAt int // the page of what can be salvaged
}

func newLootPane(view func() keeperLoot, tab lootTab) lootPane {
	return lootPane{view: view, tab: tab, tier: loot.MeadowCopper, makes: loot.Helm}
}

// openLoot opens the pane on a page, over what view gives every frame. It is
// the Character and Inventory of the keeper's menus (rpg.go), which close it.
func (g *game) openLoot(view func() keeperLoot, tab lootTab) {
	g.openRPG(tab.menu())
	p := &g.lootPane
	p.view, p.tab = view, tab
}

// menu is the keeper's menu a page belongs to: its key closes the page.
func (t lootTab) menu() rpgPane {
	if t == lootPack {
		return rpgInventory
	}
	return rpgCharacter
}

// lootEscape is Esc in the pane: No to its question. It reports false when
// there was none, and the pane is to close.
func (g *game) lootEscape() bool {
	asking := g.lootPane.asking
	g.lootPane.asking = false
	return asking
}

// turn goes to a page.
func (p *lootPane) turn(to lootTab) { p.tab, p.page, p.asking = to, 0, false }

// pick chooses a slot, and what is worn there.
func (p *lootPane) pick(slot loot.Slot) { p.slot, p.piece, p.page = slot, "", 0 }

// show goes to a piece of the pack, on the page of its slot.
func (p *lootPane) show(it *lootPiece) {
	p.turn(lootWear)
	p.pick(it.Item.Slot)
	p.piece = it.ID
}

func (p *lootPane) wear(v *keeperLoot, it *lootPiece) {
	// Keep the card on the requested piece until the server equips it.
	if p.tab == lootWear {
		p.piece = it.ID
	}
	v.Equip(it.ID)
}

// name is a piece's name on screen.
func (p *lootPiece) name() string {
	if p.Name != "" {
		return p.Name
	}
	return loot.Built().Name(p.Item)
}

// worn is the worn set, by the rules' own type.
func (v *keeperLoot) worn() (w loot.Worn) {
	for i, p := range v.Worn {
		if p != nil {
			w[i] = &p.Item
		}
	}
	return w
}

// card puts a piece in words: what it is, what it changes and what it does.
func (v *keeperLoot) card(p *lootPiece) lootCard {
	c := cardAgainst(v.worn(), p.Item, func(it loot.Item) string {
		if w := v.Worn[it.Slot]; w != nil {
			return w.name()
		}
		return loot.Built().Name(it)
	})
	c.name = p.name()
	if p.Keepsake {
		c.kind = "Keepsake"
	}
	if p.Does != "" {
		c.perk, c.does = "What it does", p.Does
	}
	if v.wears(p.ID) {
		c.instead = "You wear this"
		for i := range c.rows {
			c.rows[i].by = 0
		}
	}
	return c
}

func (v *keeperLoot) wears(id string) bool {
	return slices.ContainsFunc(v.Worn[:], func(p *lootPiece) bool { return p != nil && p.ID == id })
}

// packed gives a piece of the pack by its id.
func (v *keeperLoot) packed(id string) *lootPiece {
	for i := range v.Pack {
		if v.Pack[i].ID == id {
			return &v.Pack[i]
		}
	}
	return nil
}

// lootGain says how a piece compares with what comes off for it.
type lootGain int

const (
	lootNotBetter lootGain = iota
	lootMixed              // some numbers go up and some down
	lootBetter             // numbers go up and none goes down
)

func gainOf(by loot.Numbers) lootGain {
	up, down := max(by.Attack, by.Defense, by.Health) > 0, min(by.Attack, by.Defense, by.Health) < 0
	switch {
	case up && down:
		return lootMixed
	case up:
		return lootBetter
	}
	return lootNotBetter
}

func numbersSum(n loot.Numbers) int { return n.Attack + n.Defense + n.Health }

// packIn gives the pack's pieces of a slot, the best first.
func (v *keeperLoot) packIn(slot loot.Slot) (out []*lootPiece) {
	worn := v.worn()
	for i := range v.Pack {
		if v.Pack[i].Item.Slot == slot {
			out = append(out, &v.Pack[i])
		}
	}
	slices.SortStableFunc(out, func(a, b *lootPiece) int {
		x, y := worn.Change(a.Item), worn.Change(b.Item)
		return cmp.Or(cmp.Compare(gainOf(y), gainOf(x)), cmp.Compare(numbersSum(y), numbersSum(x)),
			cmp.Compare(b.Item.Rarity, a.Item.Rarity), cmp.Compare(a.ID, b.ID))
	})
	return out
}

// betterIn says whether the pack has a better piece for a slot.
func (v *keeperLoot) betterIn(slot loot.Slot) bool {
	worn := v.worn()
	return slices.ContainsFunc(v.Pack, func(p lootPiece) bool {
		return p.Item.Slot == slot && gainOf(worn.Change(p.Item)) == lootBetter
	})
}

// handsFull gives the weapon that leaves no hand for the off hand, or nil.
func (v *keeperLoot) handsFull() *lootPiece {
	if m := v.Worn[loot.MainHand]; m != nil && m.Item.TwoHanded && v.Worn[loot.OffHand] == nil {
		return m
	}
	return nil
}

// goesHere says what an empty slot is for.
var goesHere = [loot.Slots]string{
	loot.Helm:     "A helm goes here. It keeps your head safe.",
	loot.Chest:    "A coat goes here. It guards you the most.",
	loot.Legs:     "Trousers go here. They guard your legs.",
	loot.Boots:    "Boots go here. Good boots for long walks!",
	loot.Gloves:   "Gloves go here. They keep your hands safe.",
	loot.Cape:     "A cape goes here. It hangs down your back.",
	loot.Amulet:   "An amulet goes here. You wear it round your neck.",
	loot.Ring:     "A ring goes here. Small, but strong!",
	loot.MainHand: "Your weapon goes here.",
	loot.OffHand:  "A shield goes here, for your other hand.",
}

// emptyWords say why a slot is empty, and what to do.
func (v *keeperLoot) emptyWords(slot loot.Slot) (head, body string) {
	if m := v.handsFull(); slot == loot.OffHand && m != nil {
		return "Both hands are busy", "Your " + m.name() + " needs two hands. Wear a shield, and the weapon goes back in your pack."
	}
	body = goesHere[slot]
	if len(v.packIn(slot)) > 0 {
		return "Nothing here yet", body + " You have one in your pack!"
	}
	return "Nothing here yet", body + " Find one, or make one."
}

// lootGives is what salvaging a piece gives: some of a tier's material, or for
// a piece from before the tiers essence or fragments.
type lootGives struct {
	loot.Stuff
	Essence, Fragments int
}

// words puts it in words: "3 Meadow Copper".
func (l lootGives) words() string {
	switch {
	case l.Fragments == 1:
		return "1 Fragment"
	case l.Fragments > 0:
		return strconv.Itoa(l.Fragments) + " Fragments"
	case l.Essence > 0:
		return strconv.Itoa(l.Essence) + " Ember Essence"
	}
	for _, t := range loot.Built().TierList {
		if t.Material.ID == l.Material {
			return strconv.Itoa(l.Count) + " " + t.Material.Name
		}
	}
	return ""
}

// gives is what salvaging a piece gives, and whether it can be done: never
// with a keepsake or a piece that is worn.
func (v *keeperLoot) gives(p *lootPiece) (lootGives, bool) {
	if p == nil || p.Keepsake || v.wears(p.ID) || v.Salvage == nil {
		return lootGives{}, false
	}
	stuff, ok := loot.Built().Salvage(p.Item)
	return lootGives{Stuff: stuff, Essence: p.Essence, Fragments: p.Fragments}, ok || p.Essence > 0 || p.Fragments > 0
}

// breakable gives the pack's pieces that can be salvaged, slot by slot, the
// weakest first.
func (v *keeperLoot) breakable() (out []*lootPiece) {
	for i := range v.Pack {
		if _, ok := v.gives(&v.Pack[i]); ok {
			out = append(out, &v.Pack[i])
		}
	}
	slices.SortStableFunc(out, func(a, b *lootPiece) int {
		return cmp.Or(cmp.Compare(a.Item.Slot, b.Item.Slot), cmp.Compare(a.Item.Rarity, b.Item.Rarity),
			cmp.Compare(numbersSum(a.Item.Numbers), numbersSum(b.Item.Numbers)), cmp.Compare(a.ID, b.ID))
	})
	return out
}

// salvage salvages the piece chosen. For a Rare one and above it only asks,
// until sure.
func (p *lootPane) salvage(v *keeperLoot, sure bool) {
	it := v.packed(p.broken)
	if _, ok := v.gives(it); !ok || v.Why != "" {
		p.asking = false
		return
	}
	if it.Item.Rarity >= loot.Rare && !sure {
		p.asking = true
		return
	}
	p.asking, p.broken = false, ""
	v.Salvage(it.ID)
}

// lootMaking is what the pane would make: the piece, what it takes of what,
// what the keeper has of it, and whether it can be made now.
type lootMaking struct {
	item       loot.Item
	stuff      loot.Material
	have, take int
	ok         bool
}

func (v *keeperLoot) making(slot loot.Slot, tier loot.Tier, weapon progress.Type) (m lootMaking, known bool) {
	all := loot.Built()
	item, cost, known := all.Recipe(slot, tier, weapon)
	if !known {
		return m, false
	}
	t, _ := all.Tier(tier)
	have := v.Materials[cost.Material]
	return lootMaking{item: item, stuff: t.Material, have: have, take: cost.Count, ok: have >= cost.Count && v.Why == "" && v.Craft != nil}, true
}

// make asks for the piece chosen.
func (p *lootPane) make(v *keeperLoot) {
	if m, known := v.making(p.makes, p.tier, p.madeWith()); known && m.ok {
		v.Craft(p.makes, p.tier, p.madeWith())
	}
}

// madeWith is the weapon type of what is to be made, none for a piece that
// is no weapon.
func (p *lootPane) madeWith() progress.Type {
	if p.makes != loot.MainHand {
		return progress.NoWeapon
	}
	return p.weapon
}

// weapons are the weapon types that can be made.
func (v *keeperLoot) weapons() (out []progress.Type) {
	if v.Weapons != nil {
		return v.Weapons
	}
	for t := range loot.Built().Weapons {
		out = append(out, progress.Type(t))
	}
	return out
}

// nextWeapon goes on by a number of types, round and round.
func (p *lootPane) nextWeapon(v *keeperLoot, by int) {
	all := v.weapons()
	if len(all) == 0 {
		return
	}
	p.weapon = all[(max(0, slices.Index(all, p.weapon))+by+len(all))%len(all)]
}

// foundIn says where a tier's material is found, in a few words.
func foundIn(t loot.TierInfo) string {
	if t.Raid {
		words := strings.Fields(strings.ReplaceAll(t.Zone, "_", " "))
		for i, w := range words {
			words[i] = strings.ToUpper(w[:1]) + w[1:]
		}
		return "The " + strings.Join(words, " ")
	}
	for _, z := range zones.Built().All() {
		if z.ID == t.Zone {
			return z.Name
		}
	}
	return "Not found yet"
}

// lookOf is the look of a worn set. A piece with no model of its own looks as
// its tier's.
func (v *keeperLoot) lookOf() (l figure.Look) {
	for _, slot := range figure.ShownSlots() {
		p := v.Worn[slot]
		if p == nil {
			continue
		}
		if u := modelOfUnique(p.Item.Unique); u == "" || l.Put(slot, u) != nil {
			if l.Put(slot, p.Item.Tier.ID()) != nil {
				continue // it has no model: the keeper's own clothes show
			}
		}
	}
	return l
}

func lootPreview(keys, over, ringed bool) bool {
	return ringed || (!keys && over)
}

func (p *lootPane) salvagePage(all []*lootPiece, per, pages int) int {
	// Keep the selected row in view even when the window changes size.
	if p.broken != "" {
		for i, it := range all {
			if it.ID == p.broken {
				return i / per
			}
		}
		p.broken, p.asking = "", false
	}
	return min(p.breakAt, pages-1)
}

func (p *lootPane) changeSalvagePage(page int) {
	p.breakAt, p.broken, p.asking = page, "", false
}
