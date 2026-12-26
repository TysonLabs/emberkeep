package main

import (
	"fmt"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The ABILITIES section of Talents & Abilities (K, #371, docs/skills.md
// "The loadout and the bar"): the signature skill and the skills of the
// four skill levels, five tiles, or six (abilityTiles). An unlocked skill says which slot of the
// fighting bar it is in, or has "Put on bar", then four slot buttons;
// a locked one has a padlock and "Reach Level n"; a skill level whose
// skill is not built yet stays "Coming soon!".

// abilityTile is one tile of ABILITIES.
type abilityTile struct {
	level int           // the weapon level that unlocks it
	n     int           // its place in the weapon, from 1; 0 for one not built yet
	sk    *combat.Skill // nil for one not built yet
	open  bool          // unlocked at the weapon's level
	slot  int           // its slot on the bar, from 1; 0 for off the bar
}

// abilityTiles gives the tiles of a weapon: one for the skill of level 1 and
// one for each skill level, in level order. A weapon with a signature skill
// besides (#606: Volley) has it first.
func abilityTiles(w *combat.Weapon, t *progress.Tuning, level int, kept [progress.BarSlots]uint8) []abilityTile {
	bar := w.Bar(level, kept)
	levels := append([]int{1}, t.SkillLevels[:]...)
	var out []abilityTile
	if w.Signature != 0 {
		levels = append([]int{1}, levels...)
	}
	for j, l := range levels {
		a := abilityTile{level: l}
		for i := range w.Skills {
			if w.Skills[i].Level == l && (i+1 == w.Signature) == (w.Signature != 0 && j == 0) {
				a.n, a.sk = i+1, &w.Skills[i]
			}
		}
		a.open = a.sk != nil && w.Unlocked(a.n, level)
		for i, n := range bar {
			if a.n != 0 && n == a.n {
				a.slot = i + 1
			}
		}
		out = append(out, a)
	}
	return out
}

// putOnBar gives the loadout to ask for to put skill n into a slot (from
// 1) of the bar: what was there goes off the bar, or, when n was on the
// bar already, into n's old slot.
func putOnBar(w *combat.Weapon, level int, kept [progress.BarSlots]uint8, n, slot int) [progress.BarSlots]uint8 {
	bar := w.Bar(level, kept)
	if slot >= 1 && slot <= len(bar) {
		for i := range bar {
			if bar[i] == n {
				bar[i] = bar[slot-1]
			}
		}
		bar[slot-1] = n
	}
	return w.Loadout(bar)
}

// abilitiesTall is the height of a tile of ABILITIES.
const abilitiesTall = 120

// drawAbilities draws the tiles of ABILITIES in a row in r, for family f.
// why is why the bar cannot change now ("" when it can): the slot
// buttons are dim then. A slot chosen goes to the server (PickLoadout).
func (s *scene) drawAbilities(g *game, r ui.Rect, f progress.Type, why string) {
	k := s.hud
	t := progress.Built()
	c := g.progress.Character
	on := c.TwistsOn(t, f)
	w := combat.Of(f).Twisted(on)
	level := max(1, c.Weapons[f].Level)
	v := &g.rpg.skills
	tiles := abilityTiles(w, t, level, c.Loadout[f])
	const gap = 10
	tw := (r.W - float32(len(tiles)-1)*gap) / float32(len(tiles))
	for i, a := range tiles {
		box := ui.Rect{X: r.X + float32(i)*(tw+gap), Y: r.Y, W: tw, H: r.H}
		switch {
		case a.sk == nil:
			comingSkill(k, box, a.level)
			continue
		case !a.open:
			s.lockedSkill(box, a)
			continue
		}
		k.Box(box, ui.PanelRaised, ui.Border, ui.BorderWidth)
		// The picture (none until design draws the new skills' icons,
		// docs/skills.md S5) and "Lv n" on the top row; the name and the
		// line under it, across the tile.
		x := box.X + 8
		if draw := s.icons.skill(a.sk.Name); draw != nil {
			// The picture is not drawn smaller than its own 48 pixels.
			draw(pixels(k, ui.Rect{X: x - 2, Y: box.Y + 3, W: 48, H: 48}), ui.White)
			x += 48 + 6
		}
		k.Label(x, box.Y+19, fmt.Sprintf("Lv %d", a.level), ui.Small, ui.Strong, ui.TextDim)
		k.Label(box.X+8, box.Y+52, fitIn(k, a.sk.Name, ui.Body, ui.Strong, box.W-16), ui.Body, ui.Strong, ui.Text)
		if tw := twistNames(w, on, a.n); tw != "" { // its Twist, with a star (#477)
			drawStar(k.Scale(), box.X+15, box.Y+80, 7, ui.Gold)
			k.Label(box.X+28, box.Y+72, fitIn(k, tw, ui.Small, ui.Strong, box.W-36), ui.Small, ui.Strong, ui.Gold)
			k.Tooltip(box, a.sk.Name+" · "+tw, skillLine(w.Twisted(on), a.n))
		} else {
			k.Label(box.X+8, box.Y+72, fitIn(k, a.sk.Note, ui.Small, ui.Plain, box.W-16), ui.Small, ui.Plain, ui.TextDim)
			k.Tooltip(box, a.sk.Name, a.sk.Note)
		}
		foot := ui.Rect{X: box.X + 8, Y: box.Y + box.H - 8 - 22, W: box.W - 16, H: 22}
		switch {
		case a.slot != 0:
			k.Label(foot.X, foot.Y+2, fmt.Sprintf("On bar: %d", a.slot), ui.Small, ui.Strong, ui.Gold)
		case v.putting == a.n && why == "":
			// The four slot buttons: the one chosen takes the skill.
			bw := (foot.W - 3*4) / progress.BarSlots
			for b := range progress.BarSlots {
				btn := ui.Rect{X: foot.X + float32(b)*(bw+4), Y: foot.Y, W: bw, H: foot.H}
				if k.ButtonArt(btn, fmt.Sprint(b+1), ui.Small, ui.Positive, true, 0, nil) {
					g.tell(proto.PickLoadout{Family: f, Slots: putOnBar(w, level, c.Loadout[f], a.n, b+1)})
					v.putting = 0
				}
			}
		default:
			if k.ButtonArt(foot, "Put on bar", ui.Small, ui.Quiet, why == "", 0, nil) && why == "" {
				v.putting = a.n
			}
		}
	}
}

// lockedSkill draws a skill above the weapon's level: a dashed tile with
// a padlock, its name and line, and "Reach Level n".
func (s *scene) lockedSkill(r ui.Rect, a abilityTile) {
	k := s.hud
	dashed(k, r, ui.Border)
	k.Icon(r.X+10, r.Y+14, 18, ui.IconLock, ui.TextDim)
	k.Label(r.X+8, r.Y+52, fitIn(k, a.sk.Name, ui.Body, ui.Strong, r.W-16), ui.Body, ui.Strong, ui.TextDim)
	k.Label(r.X+8, r.Y+72, fitIn(k, a.sk.Note, ui.Small, ui.Plain, r.W-16), ui.Small, ui.Plain, ui.TextDim)
	k.Label(r.X+8, r.Y+r.H-8-20, fmt.Sprintf("Reach Level %d", a.level), ui.Small, ui.Strong, ui.TextDim)
	k.Tooltip(r, a.sk.Name, a.sk.Note)
}
