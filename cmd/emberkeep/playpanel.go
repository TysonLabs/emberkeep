package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/playtest"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// The playtest panel (#624): a screen for the grown-ups who test the game, in
// a playtest world only. It changes a copy of the scene, and Apply hands that
// to the server inside this program (g.applyScene). Nothing here is sent over
// a network. What it does to the scene is in this file, and how it looks in
// playpaneldraw.go. See "Playtest panel" in docs/ui.md.

// The panel's key, and those that take the keeper a level down and up at once.
const (
	panelKey     = rl.KeyF4
	levelDownKey = rl.KeyF7
	levelUpKey   = rl.KeyF8
)

// panelPage is a page of the panel.
type panelPage int

const (
	panelKeeper panelPage = iota
	panelSkills
	panelGear
	panelBag
	panelPlace
	panelFoes
	panelQuest
	panelPages
)

var panelNames = [panelPages]string{
	panelKeeper: "Level & weapons",
	panelSkills: "Skills & Twists",
	panelGear:   "Gear",
	panelBag:    "Essence & more",
	panelPlace:  "Place & time",
	panelFoes:   "Creatures",
	panelQuest:  "Quest & Keep",
}

// playPanel is the state of the panel. It is kept while it is closed.
type playPanel struct {
	first     playtest.Scene // as the panel found it, for "Undo all"
	draft     playtest.Scene // what Apply applies
	have      bool           // the two are filled
	page      panelPage
	slot      loot.Slot // the slot Gear shows
	foes      int       // the first creature its list shows
	siteFirst int       // the first creature shown at the site
	quest     int       // the first quest its list shows
	step      int       // the same of the steps
	name      ui.Field  // what Save as calls it
	over      string    // a file Save as writes over at a second press
	said      string    // what came of the last button
	bad       bool      // it is a refusal
}

// tell puts a line at the panel's foot. The question to write over a file is
// gone with its words.
func (p *playPanel) tell(bad bool, f string, a ...any) {
	p.over = ""
	p.said, p.bad = fmt.Sprintf(f, a...), bad
}

// changed says whether the panel's scene is not the one that applies.
func (p *playPanel) changed() bool {
	a, _ := p.draft.JSON()
	b, _ := playtestScene.JSON()
	return !bytes.Equal(a, b)
}

// playtesting says whether this is a playtest world, inside this program: the
// only place the panel opens.
func playtesting() bool { return playtestServer != nil && joinAddr == "" }

// begin fills the panel with the scene that applies, the first time. F7 and F8
// do it too, so that Undo all goes back to the start of the game.
func (p *playPanel) begin() {
	if !p.have {
		p.first, p.draft, p.have = playtestScene.Clone(), playtestScene.Clone(), true
		p.name = ui.Field{Max: 40, Allow: sceneLetter}
	}
}

// openPanel opens the panel, on the scene that applies now.
func (g *game) openPanel() {
	if !playtesting() {
		return
	}
	p := &g.panel
	p.begin()
	p.said, p.over = "", ""
	p.name.Stop()
	g.openRPG(rpgPlaytest)
	g.rpg.waitDraw = true // the click on the game menu's row is not one on the panel
}

// playtestKeys reads the panel's keys. down says whether a key went down.
func (g *game) playtestKeys(down func(int32) bool) {
	if !playtesting() || g.menu.open || g.typing() || g.noteOpen() || g.busy() || g.stands.pane.open {
		return
	}
	switch {
	case down(panelKey) && g.rpg.open == rpgPlaytest:
		g.closeRPG()
	case down(panelKey) && !g.sparUI.open() && !g.dungeonModal() && !g.echoes.wheel && !g.pings.wheel:
		g.openPanel()
	case down(levelDownKey):
		g.levelBy(-1)
	case down(levelUpKey):
		g.levelBy(1)
	}
}

// levelBy starts the scene again with the keeper and every weapon a level down
// or up. What the panel holds and is not applied goes along.
func (g *game) levelBy(by int) {
	to := playtestScene.Level + by
	if to < 1 || to > progress.MaxLevel {
		return
	}
	g.panel.begin()
	next := playtestScene.AtLevel(to)
	if err := g.applyScene(next); err != nil {
		g.say(err.Error())
		return
	}
	g.panel.draft = g.panel.draft.AtLevel(to)
	g.say(fmt.Sprintf("Keeper level %d", to))
}

// applyPanel hands the scene to the server, and closes the panel when it took
// it. A refusal shows at the foot and changes nothing.
func (g *game) applyPanel() {
	p := &g.panel
	err := p.draft.Check()
	if err == nil {
		err = g.applyScene(p.draft.Clone())
	}
	if err != nil {
		p.tell(true, "%s", firstLine(err.Error()))
		return
	}
	p.said = ""
	if g.rpg.open == rpgPlaytest {
		g.closeRPG()
	}
}

func firstLine(s string) string { s, _, _ = strings.Cut(s, "\n"); return s }

// sceneLetter says what a scene's name may be typed with. Its id is its file's
// name: small letters, digits and "_".
func sceneLetter(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == ' ' || r == '_'
}

// sceneID gives the id of a scene's name.
func sceneID(name string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(name), func(r rune) bool { return r == ' ' || r == '_' }), "_")
}

// sceneDir is where Save as writes: with the game's own scenes when it is run
// from its source, and else a folder where it was started.
func sceneDir() string {
	src := filepath.Join("data", playtest.Dir)
	if st, err := os.Stat(src); err == nil && st.IsDir() {
		return src
	}
	return playtest.Dir
}

// saveScene writes the panel's scene to a file of dir. A file that is there is
// written over only at a second press.
func (p *playPanel) saveScene(dir string) {
	id := sceneID(p.name.Text)
	if id == "" {
		p.tell(true, "Type a name for the scene first.")
		return
	}
	s := p.draft.Clone()
	s.ID, s.Name = id, strings.TrimSpace(p.name.Text)
	err := s.Check()
	var b []byte
	if err == nil {
		b, err = s.JSON()
	}
	path := filepath.Join(dir, id+".json")
	if err == nil && p.over != path {
		if _, there := os.Stat(path); !errors.Is(there, fs.ErrNotExist) {
			p.tell(true, "%s is there already. Press Save as again to write over it.", path)
			p.over = path
			return
		}
	}
	if err == nil {
		err = os.MkdirAll(dir, 0o755)
	}
	if err == nil {
		err = os.WriteFile(path, b, 0o644)
	}
	if err != nil {
		p.tell(true, "%s", firstLine(err.Error()))
		return
	}
	p.tell(false, "Saved as %s", path)
}

// --- What the pages do to the scene ---

// builtWeapons gives the ids of the weapon types there are.
func builtWeapons() (ids []string) {
	for _, f := range progress.AllBuilt() {
		ids = append(ids, f.ID())
	}
	return ids
}

// weaponCalled gives a weapon type's name.
func weaponCalled(id string) string {
	if f, ok := progress.TypeByID(id); ok {
		return combat.Of(f).Name
	}
	return id
}

// weaponOf gives a weapon of a scene, or nil for one it has not.
func weaponOf(s *playtest.Scene, id string) *playtest.Weapon {
	if i := slices.IndexFunc(s.Weapons, func(w playtest.Weapon) bool { return w.ID == id }); i >= 0 {
		return &s.Weapons[i]
	}
	return nil
}

// closePicks takes out the picks and skills that are not open at the level a
// weapon has now, as the server would refuse them.
func closePicks(s *playtest.Scene) {
	t := progress.Built()
	for i := range s.Weapons {
		w := &s.Weapons[i]
		at := s.WeaponLevel(*w)
		for k := range w.Twists {
			if t.TwistLevels[k] > at {
				w.Twists[k] = 0
			}
		}
		if t.MasteryLevel > at {
			w.Mastery = 0
		}
		for k, l := range w.Bar {
			if l > at {
				w.Bar[k] = 0
			}
		}
	}
}

// setLevel sets the keeper's level. A weapon with no level of its own has the
// keeper's.
func (p *playPanel) setLevel(level int) {
	p.draft.Level = level
	closePicks(&p.draft)
}

// setWeaponLevel sets a weapon's own level. The keeper's own is none: it goes
// up and down with the keeper again.
func (p *playPanel) setWeaponLevel(id string, level int) {
	w := weaponOf(&p.draft, id)
	if w == nil || level < 1 || level > progress.MaxLevel {
		return
	}
	if w.Level = level; level == p.draft.Level {
		w.Level = 0
	}
	closePicks(&p.draft)
}

// hold puts a weapon type in the hand, and adds it when the scene has it not.
// What goes with it in the pack is worn.
func (p *playPanel) hold(id string) {
	if p.heldID() == id {
		return
	}
	p.draft = p.draft.WithWeapon(id)
	p.wearAgain()
}

func (p *playPanel) heldID() string {
	if len(p.draft.Weapons) == 0 {
		return ""
	}
	return p.draft.Weapons[0].ID
}

// wearAgain wears a weapon of the type in hand from the pack, and an off-hand
// piece when a hand is free for it, where none is worn.
func (p *playPanel) wearAgain() {
	for _, slot := range []loot.Slot{loot.MainHand, loot.OffHand} {
		if p.worn(slot) >= 0 {
			continue
		}
		for i := range p.draft.Gear {
			q := &p.draft.Gear[i]
			if slotOf(*q) != slot {
				continue
			}
			q.Pack = false
			if p.draft.FitHands(); !q.Pack {
				break
			}
		}
	}
}

// weaponIn gives the id of the weapon type a piece is of, "" for none.
func weaponIn(q playtest.Piece) string {
	made, _ := q.Made()
	if w, ok := made.WeaponType(); ok {
		return w.ID()
	}
	return ""
}

// drop takes a weapon type out of the scene, with its gear.
func (p *playPanel) drop(id string) {
	s := &p.draft
	held := p.heldID() == id
	s.Weapons = slices.DeleteFunc(s.Weapons, func(w playtest.Weapon) bool { return w.ID == id })
	s.Gear = slices.DeleteFunc(s.Gear, func(q playtest.Piece) bool { return weaponIn(q) == id })
	s.FitHands()
	if held {
		p.wearAgain()
	}
}

// own adds a weapon type, not in hand unless it is the only one.
func (p *playPanel) own(id string) {
	if weaponOf(&p.draft, id) == nil {
		p.draft.Weapons = append(p.draft.Weapons, playtest.Weapon{ID: id})
	}
}

// pick picks a Twist or the mastery of a weapon, or takes the pick back when it
// is the one picked. at and choice are as in combat.Pick.
func (p *playPanel) pick(id string, at, choice int) {
	w := weaponOf(&p.draft, id)
	if w == nil {
		return
	}
	if at == progress.TwistMastery {
		if w.Mastery == choice {
			choice = 0
		}
		w.Mastery = choice
	} else {
		for len(w.Twists) <= at {
			w.Twists = append(w.Twists, 0)
		}
		if w.Twists[at] == choice {
			choice = 0
		}
		w.Twists[at] = choice
	}
	closePicks(&p.draft)
}

// panelPick gives the choice of a weapon at a pick place, 0 for none.
func panelPick(w playtest.Weapon, at int) int {
	switch {
	case at == progress.TwistMastery:
		return w.Mastery
	case at < len(w.Twists):
		return w.Twists[at]
	}
	return 0
}

// pickLevel gives the weapon level that opens a pick place.
func pickLevel(at int) int {
	if at == progress.TwistMastery {
		return progress.Built().MasteryLevel
	}
	return progress.Built().TwistLevels[at]
}

// turnBar puts the next skill in a slot of a weapon's bar, one way or the
// other: those open and not in another slot, and "as the game fills it".
func (p *playPanel) turnBar(id string, slot, by int) {
	w := weaponOf(&p.draft, id)
	f, ok := progress.TypeByID(id)
	if w == nil || !ok {
		return
	}
	for len(w.Bar) < progress.BarSlots {
		w.Bar = append(w.Bar, 0)
	}
	of := combat.Of(f)
	for range progress.MaxLevel + 1 {
		w.Bar[slot] = (w.Bar[slot] + by + progress.MaxLevel + 1) % (progress.MaxLevel + 1)
		if bar, ok := w.Slots(); ok && of.CheckLoadout(p.draft.WeaponLevel(*w), bar) == nil {
			return
		}
	}
}

// slotOf gives the slot a piece is worn in.
func slotOf(q playtest.Piece) loot.Slot {
	made, _ := q.Made()
	return made.Slot
}

// worn gives which of the scene's gear is worn in a slot, or -1 for the
// starting piece.
func (p *playPanel) worn(s loot.Slot) int {
	return slices.IndexFunc(p.draft.Gear, func(q playtest.Piece) bool { return !q.Pack && slotOf(q) == s })
}

// inHand gives the weapon type in hand, the first there is for bare hands.
func (p *playPanel) inHand() progress.Type {
	if len(p.draft.Weapons) > 0 {
		if f, ok := progress.TypeByID(p.draft.Weapons[0].ID); ok {
			return f
		}
	}
	return progress.AllBuilt()[0]
}

// lineFor gives the line of a Spring piece for the weapon in hand, "" for a
// weapon.
func (p *playPanel) lineFor(s loot.Slot) string {
	if s == loot.MainHand {
		return ""
	}
	return gear.LineOf(p.inHand()).ID()
}

// plainPiece gives a piece for a slot as a first choice: a common Spring piece
// for the weapon in hand, or one of the first tier where there is no Spring
// one.
func (p *playPanel) plainPiece(s loot.Slot) playtest.Piece {
	q := playtest.Piece{Slot: s.ID(), Rarity: loot.Common.ID()}
	if s == loot.MainHand {
		q.Weapon = p.inHand().ID()
	}
	if gear.Spring(s) {
		q.Line = p.lineFor(s)
	} else {
		q.Tier = loot.MeadowCopper.ID()
	}
	return q
}

// base gives the piece worn in a slot as one to change: a unique as the epic
// piece of its tier, and the plain piece for a keepsake or the starting piece.
func (p *playPanel) base(s loot.Slot) playtest.Piece {
	i := p.worn(s)
	if i < 0 || p.draft.Gear[i].Keepsake != "" {
		return p.plainPiece(s)
	}
	q := p.draft.Gear[i]
	if q.Unique != "" {
		made, _ := q.Made()
		return playtest.Piece{Slot: s.ID(), Tier: made.Tier.ID(), Rarity: loot.Epic.ID(), Weapon: weaponIn(q)}
	}
	return q
}

// ofTier gives a piece as one of a tier, "" for a Spring piece, without what
// that has not.
func (p *playPanel) ofTier(s loot.Slot, q playtest.Piece, tier string) playtest.Piece {
	q.Tier = tier
	if tier != "" {
		q.Line, q.Gild = "", 0
		return q
	}
	if q.Perk = ""; q.Line == "" {
		q.Line = p.lineFor(s)
	}
	if q.Rarity == loot.Rare.ID() {
		q.Rarity = loot.Uncommon.ID()
	}
	return q
}

// uniqueFor gives the unique of a slot and a tier, "" for none.
func uniqueFor(s loot.Slot, tier string) string {
	for _, u := range loot.Built().Uniques {
		if u.Slot == s.ID() && u.Tier == tier {
			return u.ID
		}
	}
	return ""
}

// startCalled gives the words for a slot with none of the scene's gear: a new
// keeper has a weapon and the cloth of the armour slots, and no more.
func (p *playPanel) startCalled(s loot.Slot) string {
	if s == loot.MainHand || gear.Armour(s) {
		return "Starting piece"
	}
	return "Nothing"
}

// gearChoice is a button for the piece in a slot: on when it is what is worn,
// can when it may be chosen, and use wears it.
type gearChoice struct {
	words   string
	on, can bool
	use     func()
}

// gearRow is choices beside each other, across in a row.
type gearRow struct {
	name    string
	across  int
	choices []gearChoice
}

// choose uses a choice. One that is on already changes nothing.
func (p *playPanel) choose(c gearChoice) {
	if c.can && !c.on {
		c.use()
	}
}

// gearRows gives every choice for the piece in a slot: its tier, its rarity,
// what it is for, its perk or its gild, and the slot's keepsakes.
func (p *playPanel) gearRows(sl loot.Slot) []gearRow {
	cat, at, now := loot.Built(), p.worn(sl), p.base(sl)
	plain := at >= 0 && p.draft.Gear[at].Keepsake == "" // now is what is worn, or its unique's tier
	unique := plain && p.draft.Gear[at].Unique != ""
	wear := func(change func(q *playtest.Piece)) func() {
		q := now
		change(&q)
		return func() { p.wearPiece(q) }
	}

	// The tier: none is a Spring piece, and before it the starting one.
	first, _, _ := strings.Cut(p.startCalled(sl), " ")
	tiers := gearRow{across: 4, choices: []gearChoice{
		{first, at < 0, true, func() { p.takeOff(sl) }},
		{"Spring", plain && now.Tier == "", gear.Spring(sl), func() { p.wearPiece(p.ofTier(sl, now, "")) }},
	}}
	for _, one := range cat.TierList {
		tiers.choices = append(tiers.choices, gearChoice{one.Name, plain && now.Tier == one.ID, true, func() { p.wearPiece(p.ofTier(sl, now, one.ID)) }})
	}

	// The rarity. The legendary piece of a slot and a tier is its unique.
	rarities := gearRow{across: int(loot.Rarities)}
	for r := loot.Common; r < loot.Legendary; r++ {
		rarities.choices = append(rarities.choices, gearChoice{r.Name(), plain && !unique && now.Rarity == r.ID(), now.Tier != "" || gear.SpringRarity(r), wear(func(q *playtest.Piece) {
			if q.Rarity = r.ID(); r != loot.Common && q.Line == gear.Cloth.ID() { // cloth is common
				q.Line = p.lineFor(sl)
			}
		})})
	}
	legend := uniqueFor(sl, now.Tier)
	rarities.choices = append(rarities.choices, gearChoice{loot.Legendary.Name(), unique, legend != "", func() { p.wearPiece(playtest.Piece{Unique: legend}) }})

	// What it is for: a weapon's type, or a Spring piece's line.
	var kinds gearRow
	switch {
	case sl == loot.MainHand:
		kinds.across = 4
		for _, id := range builtWeapons() {
			kinds.choices = append(kinds.choices, gearChoice{weaponCalled(id), plain && now.Weapon == id, true, wear(func(q *playtest.Piece) { q.Weapon = id })})
		}
	case now.Tier == "":
		lines := gear.Built().LineList
		kinds.across = len(lines)
		for i, l := range lines {
			line := gear.Line(i)
			can := line != gear.Cloth || gear.Armour(sl) && now.Rarity == loot.Common.ID()
			kinds.choices = append(kinds.choices, gearChoice{l.Word, plain && now.Line == line.ID(), can, wear(func(q *playtest.Piece) { q.Line = line.ID() })})
		}
	}

	// A Spring piece's level, or the perk of a tier's.
	var more gearRow
	if now.Tier == "" {
		more = gearRow{name: "Gilded", across: gear.MaxGild + 1}
		best := plain && now.Rarity == loot.Epic.ID()
		for i := range gear.MaxGild + 1 {
			more.choices = append(more.choices, gearChoice{fmt.Sprintf("+%d", i), best && now.Gild == i, best, wear(func(q *playtest.Piece) { q.Gild = i })})
		}
	} else {
		more.name = "Perk"
		rarity, _ := loot.RarityByID(now.Rarity)
		can := plain && !unique && rarity.HasPerk()
		for _, id := range append([]string{""}, playtest.PerksOf(sl)...) {
			words := "None"
			if one, ok := cat.Perk(id); ok {
				words = one.Name
			}
			more.choices = append(more.choices, gearChoice{words, can && now.Perk == id, can, wear(func(q *playtest.Piece) { q.Perk = id })})
		}
		more.across = len(more.choices)
	}

	keep := gearRow{name: "Keepsakes", across: 4}
	for _, one := range gear.Keepsakes() {
		if one.Slot == sl {
			keep.choices = append(keep.choices, gearChoice{one.Name, at >= 0 && p.draft.Gear[at].Keepsake == one.ID, true, func() { p.wearPiece(playtest.Piece{Keepsake: one.ID}) }})
		}
	}
	return []gearRow{tiers, rarities, kinds, more, keep}
}

// wearPiece wears a piece in place of the one in its slot, which is gone. A
// weapon of another type comes into the hand with it, an off-hand piece brings
// a weapon for one hand, and a keepsake is the only one of its kind.
func (p *playPanel) wearPiece(q playtest.Piece) {
	q.Pack = false
	if q.Rarity != loot.Epic.ID() {
		q.Gild = 0
	}
	if r, _ := loot.RarityByID(q.Rarity); !r.HasPerk() {
		q.Perk = ""
	}
	made, err := q.Made()
	if err != nil {
		p.tell(true, "%s", firstLine(err.Error()))
		return
	}
	p.takeOff(made.Slot)
	if q.Keepsake != "" {
		p.draft.Gear = slices.DeleteFunc(p.draft.Gear, func(o playtest.Piece) bool { return o.Keepsake == q.Keepsake })
	}
	before := p.heldID()
	if id := weaponIn(q); id != "" {
		p.draft = p.draft.WithWeapon(id)
	} else if made.Slot == loot.OffHand && !p.draft.OffHandFree() {
		id := p.oneHanded()
		p.draft = p.draft.WithWeapon(id)
		p.tell(false, "%s is in hand now: the last weapon left no hand free.", weaponCalled(id))
	}
	p.draft.Gear = append(p.draft.Gear, q)
	if p.heldID() != before {
		p.wearAgain()
	}
}

// oneHanded gives a weapon type that leaves the off hand free: one of the
// scene's, else the first there is.
func (p *playPanel) oneHanded() string {
	free := func(id string) bool {
		f, ok := progress.TypeByID(id)
		return ok && !loot.Built().Weapons[f].TwoHanded
	}
	for _, w := range p.draft.Weapons {
		if free(w.ID) {
			return w.ID
		}
	}
	all := builtWeapons()
	return all[slices.IndexFunc(all, free)]
}

// takeOff leaves the starting piece in a slot.
func (p *playPanel) takeOff(s loot.Slot) {
	if i := p.worn(s); i >= 0 {
		p.draft.Gear = slices.Delete(p.draft.Gear, i, i+1)
	}
}

// packOne puts one like the piece worn in a slot in the pack.
func (p *playPanel) packOne(s loot.Slot) {
	if i := p.worn(s); i >= 0 && p.draft.Gear[i].Keepsake == "" {
		q := p.draft.Gear[i]
		q.Pack = true
		p.draft.Gear = append(p.draft.Gear, q)
	}
}

// packed counts the pieces in the pack.
func (p *playPanel) packed() (n int) {
	for _, q := range p.draft.Gear {
		if q.Pack {
			n++
		}
	}
	return n
}

// emptyPack takes every piece out of the pack.
func (p *playPanel) emptyPack() {
	p.draft.Gear = slices.DeleteFunc(p.draft.Gear, func(q playtest.Piece) bool { return q.Pack })
}

// pieceCalled gives a piece's words: its name with its rarity, and its gild.
func pieceCalled(q playtest.Piece) string {
	made, err := q.Made()
	if err != nil {
		return "?"
	}
	name := gear.Built().Name(made)
	if q.Gild > 0 {
		name += fmt.Sprintf(" +%d", q.Gild)
	}
	return name
}

// setPlace sets where the tester starts, nil for where the quest starts. The
// creatures chosen are of an encounter site: they are kept for another site
// only.
func (p *playPanel) setPlace(at *playtest.Place) {
	p.draft.Place = at
	if at == nil || at.Zone == "" {
		p.draft.Creatures = nil
	}
}

// samePlace says whether the scene starts at a place of the list.
func samePlace(at *playtest.Place, w playtest.Somewhere) bool {
	if at == nil {
		return false
	}
	switch w.Kind {
	case playtest.InZone:
		return at.Zone == w.ID
	case playtest.InDungeon:
		return at.Dungeon == w.ID
	}
	return at.Spot == w.ID
}

// addFoe puts one more of a kind of creature out, at its zone's lowest level.
func (p *playPanel) addFoe(k playtest.Kind) {
	if p.draft.Place == nil || p.draft.Place.Zone == "" {
		return
	}
	p.draft.NoCreatures = false
	if i := slices.IndexFunc(p.draft.Creatures, func(c playtest.Creature) bool { return c.ID == k.ID }); i >= 0 {
		p.countFoe(i, 1)
		return
	}
	if p.foesOut() < playtest.MostCreatures {
		p.draft.Creatures = append(p.draft.Creatures, playtest.Creature{ID: k.ID, Level: k.Levels[0], Count: 1})
	}
}

// foesOut counts the creatures the scene puts out.
func (p *playPanel) foesOut() (n int) {
	for _, c := range p.draft.Creatures {
		n += max(1, c.Count)
	}
	return n
}

// countFoe changes how many there are of a creature: none takes it out. The
// last taken out leaves the site as it is.
func (p *playPanel) countFoe(i, by int) {
	c := &p.draft.Creatures[i]
	n := max(1, c.Count) + by
	switch {
	case n < 1:
		p.draft.Creatures = slices.Delete(p.draft.Creatures, i, i+1)
	case by < 0 || n <= encounter.MaxCount && p.foesOut()+by <= playtest.MostCreatures:
		c.Count = n
	}
}

// clearFoes leaves nobody at the sites.
func (p *playPanel) clearFoes() { p.draft.Creatures, p.draft.NoCreatures = nil, true }

// siteRows gives the creatures in view and their levels as the server uses them.
func (p *playPanel) siteRows(kinds []playtest.Kind, shown, turn int) []playtest.Creature {
	all := p.draft.Creatures
	p.siteFirst = min(max(0, p.siteFirst+turn), max(0, len(all)-shown))
	rows := slices.Clone(all[p.siteFirst:min(len(all), p.siteFirst+shown)])
	for i, c := range rows {
		if c.Level == 0 {
			for _, k := range kinds {
				if k.ID == c.ID {
					rows[i].Level = k.Levels[0]
					break
				}
			}
		}
	}
	return rows
}

// foeCalled gives a creature's name.
func foeCalled(id string) string {
	if k := creature.Named(id); k != nil {
		return k.Name
	}
	return titled(id)
}

// titled makes words of an id: "roam_far" is "Roam far".
func titled(id string) string {
	s := strings.ReplaceAll(id, "_", " ")
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// setQuest puts the tester on the first step of a quest, where that step
// starts; "" is no quest.
func (p *playPanel) setQuest(id string) {
	p.draft.Quest, p.draft.Step = id, ""
	p.step = 0
	if id != "" {
		p.setPlace(nil)
	}
}

// stepNow gives the place of the scene's step in a quest, from 0.
func (p *playPanel) stepNow(q *quest.Quest) int {
	n, _ := p.draft.StepNumber(&quest.Book{Quests: []*quest.Quest{q}})
	return n - 1
}

// panelPictures are the -menu names of the panel's pages.
var panelPictures = map[string]panelPage{
	"panel-keeper":    panelKeeper,
	"panel-skills":    panelSkills,
	"panel-gear":      panelGear,
	"panel-weapon":    panelGear,
	"panel-bag":       panelBag,
	"panel-place":     panelPlace,
	"panel-creatures": panelFoes,
	"panel-nowhere":   panelFoes,
	"panel-quest":     panelQuest,
}

// showPanel opens the panel for a picture, with something chosen on its page.
// It gives whether what names one.
func showPanel(g *game, what string) bool {
	page, ok := panelPictures[what]
	if !ok || !playtesting() {
		return ok
	}
	g.openPanel()
	g.rpg.waitDraw = false
	p := &g.panel
	p.page = page
	switch what {
	case "panel-skills":
		if len(p.draft.Weapons) > 0 {
			p.pick(p.draft.Weapons[0].ID, 0, 1)
		}
	case "panel-gear", "panel-weapon":
		// One of each tier and rarity, and a unique.
		for i := loot.Slot(0); i < loot.Slots; i++ {
			q := p.ofTier(i, p.plainPiece(i), loot.Tier(1+int(i)%(int(loot.Tiers)-1)).ID())
			q.Rarity = (loot.Rarity(i) % loot.Legendary).ID()
			if u := uniqueFor(i, q.Tier); u != "" {
				q = playtest.Piece{Unique: u}
			}
			p.wearPiece(q)
		}
		p.slot = loot.MainHand
		if what == "panel-gear" {
			q := p.ofTier(loot.Chest, p.plainPiece(loot.Chest), loot.BogHide.ID())
			q.Rarity, q.Perk = loot.Epic.ID(), playtest.PerksOf(loot.Chest)[0]
			p.wearPiece(q)
			p.slot = loot.Chest
		}
	case "panel-creatures":
		for _, k := range playtest.Creatures()[:3] {
			p.addFoe(k)
			p.addFoe(k)
		}
	case "panel-nowhere":
		p.setPlace(nil)
	case "panel-quest":
		p.setQuest(quest.Written().Quests[3].ID)
	}
	return true
}
