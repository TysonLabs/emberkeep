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
	slot      gear.Slot // the slot Gear shows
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
	if !playtesting() || g.menu.open || g.typing() || g.noteOpen() || g.busy() {
		return
	}
	switch {
	case down(panelKey) && g.rpg.open == rpgPlaytest:
		g.closeRPG()
	case down(panelKey) && !g.sparUI.open() && !g.dungeonModal() && !g.echoes.wheel:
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

// hold puts a weapon type in the hand, and adds it when the scene has it not. A
// piece of its kind in the pack is worn.
func (p *playPanel) hold(id string) {
	p.draft = p.draft.WithWeapon(id)
	p.wearWeapon()
}

// wearWeapon wears a piece of the type in hand from the pack, when no weapon is
// worn.
func (p *playPanel) wearWeapon() {
	if len(p.draft.Weapons) == 0 || p.worn(gear.Weapon) >= 0 {
		return
	}
	for i := range p.draft.Gear {
		if q := &p.draft.Gear[i]; q.Slot == gear.Weapon.ID() && q.Weapon == p.draft.Weapons[0].ID {
			q.Pack = false
			return
		}
	}
}

// drop takes a weapon type out of the scene, with its gear.
func (p *playPanel) drop(id string) {
	s := &p.draft
	s.Weapons = slices.DeleteFunc(s.Weapons, func(w playtest.Weapon) bool { return w.ID == id })
	s.Gear = slices.DeleteFunc(s.Gear, func(q playtest.Piece) bool { return q.Weapon == id })
	p.wearWeapon()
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
func slotOf(q playtest.Piece) gear.Slot {
	if k, ok := gear.KeepsakeOf(q.Keepsake); ok {
		return k.Slot
	}
	s, _ := gear.SlotByID(q.Slot)
	return s
}

// worn gives which of the scene's gear is worn in a slot, or -1 for the
// starting piece.
func (p *playPanel) worn(s gear.Slot) int {
	return slices.IndexFunc(p.draft.Gear, func(q playtest.Piece) bool { return !q.Pack && slotOf(q) == s })
}

// plainPiece gives a piece for a slot as a first choice: common, for the
// weapon in hand.
func (p *playPanel) plainPiece(s gear.Slot) playtest.Piece {
	hand := progress.AllBuilt()[0]
	if len(p.draft.Weapons) > 0 {
		if f, ok := progress.TypeByID(p.draft.Weapons[0].ID); ok {
			hand = f
		}
	}
	q := playtest.Piece{Slot: s.ID(), Quality: gear.Common.ID()}
	if s == gear.Weapon {
		q.Weapon = hand.ID()
	} else {
		q.Line = gear.LineOf(hand).ID()
	}
	return q
}

// wearPiece wears a piece in place of the one in its slot, which is gone. A
// weapon of another type comes into the hand with it, and a keepsake is the
// only one of its kind.
func (p *playPanel) wearPiece(q playtest.Piece) {
	q.Pack = false
	if q.Quality != gear.EmberForged.ID() {
		q.Gild = 0
	}
	p.takeOff(slotOf(q))
	if q.Keepsake != "" {
		p.draft.Gear = slices.DeleteFunc(p.draft.Gear, func(o playtest.Piece) bool { return o.Keepsake == q.Keepsake })
	}
	if q.Weapon != "" {
		p.draft = p.draft.WithWeapon(q.Weapon)
	}
	p.draft.Gear = append(p.draft.Gear, q)
}

// takeOff leaves the starting piece in a slot.
func (p *playPanel) takeOff(s gear.Slot) {
	if i := p.worn(s); i >= 0 {
		p.draft.Gear = slices.Delete(p.draft.Gear, i, i+1)
	}
}

// packOne puts one like the piece worn in a slot in the pack.
func (p *playPanel) packOne(s gear.Slot) {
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

// pieceCalled gives a piece's words: its rarity, what it is for and its gild.
func pieceCalled(q playtest.Piece) string {
	if k, ok := gear.KeepsakeOf(q.Keepsake); ok {
		return k.Name
	}
	s, quality, l, w, err := q.Kind()
	if err != nil {
		return "?"
	}
	name := gear.Built().Name(gear.Piece{Slot: s, Quality: quality, Line: l, Type: w})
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
		for i := range gear.Slots {
			q := p.plainPiece(gear.Slot(i))
			q.Quality = (gear.Quality(i) % gear.Qualities).ID()
			p.wearPiece(q)
		}
		if what == "panel-gear" {
			p.slot = gear.Charm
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
