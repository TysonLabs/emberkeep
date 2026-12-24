package main

import (
	"embed"
	"fmt"
	"image/color"
	"slices"
	"strings"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// How a later weapon looks and what its shapes are drawn as (#469,
// docs/weapons.md): one weaponLook, which the weapon's own file weapon_<id>.go
// puts on the list. Nothing here names a weapon. The first four are where
// they were: this file only adds to their lists.

// weaponLook is what the game draws of one weapon. Every field but tag, about
// and make may be left out.
type weaponLook struct {
	of    progress.Type
	tag   string // its short tag under its name, as "Spin & Chop · Up Close"
	about string // one sentence for who has just got it
	// make gives what a keeper has of it at a level's look.
	make func(n figure.Grown, upload bool) weaponMade
	// holds changes that while a clip plays: a pot in place of the trowel,
	// a second beater, a foot of the crossbow pulled up. act is nil while
	// none does.
	holds func(m weaponMade, act *pose.Action, since float64) weaponMade
	// skills are its skills' effects by skill id; shot and spot are the
	// effects of its basic attack's shot and of a circle with none of its
	// own. They are names of data/effects/weapons/<id>.json.
	skills     map[string]skillLook
	shot, spot string
	// swings are the clips whose strike lays the blade's trail, besides the
	// basic attack's own.
	swings []string
	// drawShot, drawSpot and drawLaid draw one of its things and say so;
	// one they do not know has the plain look. drawLaid's now is 0 to hold
	// still.
	drawShot func(s shotLook) bool
	drawSpot func(s spotLook) bool
	drawLaid func(l laidLook, now float64) bool
	// faces says that its circles look back at the keeper who put them
	// there, as a teapot and a flower do. The server tells no way for one.
	faces bool
	// aims adds the ground of an aimed skill that only its own part knows.
	aims func(g *game, s *combat.Skill, add func(combat.Area))
	// hears takes each event of the server first, and says whether nothing
	// else is to have it.
	hears func(g *game, e proto.Event) bool
	// moves changes what the player's own body is asked to do in a frame:
	// ground that throws it up when it jumps. It is called whatever they
	// hold.
	moves func(g *game, in physics.Input) physics.Input
	// sounds is what is heard of it in another way than its data says
	// (audio_later.go).
	sounds weaponSounds
	// away says that a body has the weapon out of its hands now: a rod that
	// is planted. uses gives the word of the Tab prompt and what the key
	// does for a player who can use something of this weapon's, a friend's
	// too: a hand held out.
	away func(a *pose.Animator) bool
	uses func(g *game) (word string, use func())
	// steps moves the player's own body as a blow of it begins, for a skill
	// whose own part does (g.stepping).
	steps func(g *game, s *combat.Skill)
	// show stages a skill for a picture (-skill-fx), and says whether it
	// did: by default the clip plays to its hit and the shapes of the
	// skill's data are shown (showLater).
	show func(g *game, s *combat.Skill, place int) bool
}

// weaponMade is what a keeper has in hand and on.
type weaponMade struct {
	main, off *figure.Item
	worn      *figure.Outfit
	prop      *figure.Prop
}

// weaponLooks are the later weapons' looks.
var weaponLooks [progress.Types]*weaponLook

// lookAs puts a weapon's look on the lists:
//
//	var _ = lookAs(weaponLook{of: progress.GreatAxe, …})
func lookAs(l weaponLook) bool {
	if l.of < progress.Basics || l.of >= progress.Types || weaponLooks[l.of] != nil || l.tag == "" || l.about == "" || l.make == nil {
		panic(fmt.Sprintf("the look of weapon %q: it needs a tag, an about and make, and is given once", l.of.ID()))
	}
	weaponLooks[l.of], weaponTags[l.of], weaponDoes[l.of] = &l, l.tag, l.about
	for id, s := range l.skills {
		if _, ok := skillLooks[id]; ok {
			panic(fmt.Sprintf("the look of weapon %q: skill %q has a look already", l.of.ID(), id))
		}
		skillLooks[id] = s
	}
	return true
}

// lookAt gives a later weapon's look, or nil.
func lookAt(f progress.Type) *weaponLook {
	if f < 0 || f >= progress.Types {
		return nil
	}
	return weaponLooks[f]
}

// madeKey is one look of one weapon.
type madeKey struct {
	of progress.Type
	n  figure.Grown
}

// weaponsMade are the models made so far. They are made as they are first
// seen, on the drawing thread; withGPU puts them on the graphics card.
var (
	weaponsMade = map[madeKey]weaponMade{}
	withGPU     bool
)

// madeFor gives the models of a later weapon at a level, and says no for a
// weapon with no look.
func madeFor(f progress.Type, level int) (weaponMade, bool) {
	l := lookAt(f)
	if l == nil {
		return weaponMade{}, false
	}
	k := madeKey{f, figure.GrownAt(level)}
	m, ok := weaponsMade[k]
	if !ok {
		m = l.make(k.n, withGPU)
		weaponsMade[k] = m
	}
	return m, true
}

// laterFamily gives the later weapon that has a skill, or -1.
func laterFamily(skill string) progress.Type {
	for _, f := range progress.AllBuilt() {
		if f >= progress.Basics && slices.ContainsFunc(combat.Of(f).Skills, func(s combat.Skill) bool { return s.ID == skill }) {
			return f
		}
	}
	return -1
}

// ownPeg says whether a later weapon's Spot goes with a creature now: that is
// how it shows that it holds it, in place of the Bow's vines.
func (g *game) ownPeg(thing int) bool {
	return slices.ContainsFunc(g.spots, func(s proto.Spot) bool { return s.Chase == thing && lookAt(s.Family) != nil })
}

// shotWide gives how wide a shot is drawn: as the server told of a later
// weapon's (a wind-up's grows with its clicks), or as its family's.
func shotWide(e proto.Shot) float64 {
	if lookAt(e.Family) != nil && e.Width > 0 {
		return e.Width
	}
	return waveWide(e.Family)
}

// carried gives what a keeper carries of a later weapon now, for the clip
// their body plays. It says no for the first four.
func carried(f progress.Type, level int, a *pose.Animator) (weaponMade, bool) {
	m, ok := madeFor(f, level)
	if ok && lookAt(f).holds != nil {
		act, _, _, since := a.Acting()
		m = lookAt(f).holds(m, act, since)
	}
	if m.prop.HidesWeapon() || ok && lookAt(f).away != nil && lookAt(f).away(a) {
		m.main = nil
	}
	return m, ok
}

// ownLevel gives the level of the player's weapon of a type.
func (g *game) ownLevel(f progress.Type) int {
	if f < 0 || f >= progress.Types {
		return 1
	}
	return g.progress.Character.Weapons[f].Level
}

// weaponSwings says whether a clip of a later weapon lays the blade's trail
// now: in the strike of a blow of the basic attack, or of one of its swings.
func weaponSwings(f progress.Type, a *pose.Animator) bool {
	l, w := lookAt(f), combat.Of(f)
	act, phase, _, _ := a.Acting()
	if l == nil || w == nil || act == nil || phase != pose.Striking || a.Tucked() {
		return false
	}
	for _, s := range append([]combat.Skill{w.Basic}, w.Steps...) {
		if act == s.Act && s.Shot == nil && s.Shape().Reach > 0 {
			return true
		}
	}
	return slices.Contains(l.swings, act.Name)
}

// weaponSteps lets the weapon in hand move the player as a blow begins.
func (g *game) weaponSteps(s *combat.Skill) {
	if l := lookAt(g.inHand()); l != nil && l.steps != nil {
		l.steps(g, s)
	}
}

// weaponHears lets the later weapons take an event.
func (g *game) weaponHears(e proto.Event) bool {
	for _, l := range weaponLooks {
		if l != nil && l.hears != nil && l.hears(g, e) {
			return true
		}
	}
	return false
}

// weaponMoves lets the later weapons change how the player's body moves.
func (g *game) weaponMoves(in physics.Input) physics.Input {
	for _, l := range weaponLooks {
		if l != nil && l.moves != nil {
			in = l.moves(g, in)
		}
	}
	return in
}

// weaponUses gives what the Tab key does now with a later weapon's things,
// nil for nothing.
func (g *game) weaponUses() (word string, use func()) {
	for _, l := range weaponLooks {
		if l != nil && l.uses != nil {
			if word, use = l.uses(g); use != nil {
				return word, use
			}
		}
	}
	return "", nil
}

// ownerOf gives the later weapon a skill is of, and its place there.
func ownerOf(skill string) (progress.Type, int) {
	for _, f := range progress.AllBuilt() {
		if f < progress.Basics {
			continue
		}
		if i := slices.IndexFunc(combat.Of(f).Skills, func(s combat.Skill) bool { return s.ID == skill }); i >= 0 {
			return f, i + 1
		}
	}
	return progress.NoWeapon, 0
}

// drawWeaponIcon draws the small icon of a weapon type: the first four have
// one of the menu's, and a later one its shape.
func drawWeaponIcon(k *ui.Kit, x, y, side float32, f progress.Type, ink color.RGBA) {
	if f >= progress.Basics {
		drawWeaponShape(k, x, y, side, f, ink)
		return
	}
	k.Icon(x, y, side, weaponIcon(f), ink)
}

// skillArt holds every skill's picture, art/<name>_48.png.
//
//go:embed art/*_48.png
var skillArt embed.FS

// basicArt holds the pictures of the first four weapons: the quests show them
// too.
//
//go:embed art/quest/sword_and_shield_48.png art/quest/bow_48.png art/quest/fire_staff_48.png art/quest/ember_censer_48.png
var basicArt embed.FS

// weaponArt gives the picture of a weapon type itself, or nil for a type that
// has none.
func weaponArt(f progress.Type) []byte {
	if b, err := skillArt.ReadFile("art/weapon_" + f.ID() + "_48.png"); err == nil {
		return b
	}
	name := f.ID()
	if f == progress.SwordShield {
		name = "sword_and_shield"
	}
	b, _ := basicArt.ReadFile("art/quest/" + name + "_48.png")
	return b
}

// laterIcons gives the pictures of the later weapons' skills by name, as
// iconArt has the first four's: art/<id>_48.png by a skill's id, and
// art/<weapon id>_basic_48.png for the basic attack.
func laterIcons() map[string][]byte {
	out := map[string][]byte{}
	for _, f := range progress.AllBuilt() {
		if f < progress.Basics {
			continue
		}
		w := combat.Of(f)
		for _, s := range append([]combat.Skill{w.Basic}, w.Skills...) {
			if b, err := skillArt.ReadFile("art/" + iconFile(f, s) + "_48.png"); err == nil {
				out[s.Name] = b
			}
		}
	}
	return out
}

// iconFile names the picture of a skill, without _48.png.
func iconFile(f progress.Type, s combat.Skill) string {
	if s.ID != "" {
		return s.ID
	}
	return f.ID() + "_basic"
}

// allWeapons is -all-weapons: the level every weapon starts at, playing alone.
var allWeapons int

// weaponIDs names the weapons there are, for the flags' help.
var weaponIDs = func() string {
	var ids []string
	for _, f := range progress.AllBuilt() {
		ids = append(ids, f.ID())
	}
	return strings.Join(ids, ", ")
}()
