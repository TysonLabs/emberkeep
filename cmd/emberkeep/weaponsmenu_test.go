package main

import (
	"fmt"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// menuSizes are the screens the keeper menus are laid out for, in design
// units, each with its UI scale: the windows of 1024 by 600, 1280 by 720
// and 1920 by 1080, the last at the smallest and the largest UI size.
var menuSizes = []struct{ w, h, scale float32 }{
	{1024, 600, 1}, {1280, 720, 1}, {1920, 1080, 1}, {1280, 720, 1.5}, {1920 / 1.75, 1080 / 1.75, 1.75},
}

// inside says whether a part is in a room, but for a rounding.
func inside(r, room ui.Rect) bool {
	return r.W > 0 && r.H > 0 && r.X >= room.X-0.1 && r.Y >= room.Y-0.1 &&
		r.X+r.W <= room.X+room.W+0.1 && r.Y+r.H <= room.Y+room.H+0.1
}

// withWeapons is a keeper with every weapon at a level.
func withWeapons(level int) progress.Character {
	c := progress.New()
	for f := range progress.AllTypes {
		c.Unlock(f)
		c.Weapons[f].Level = level
	}
	return c
}

// keptAs is a loadout of a weapon's skills by their places: it names them
// by their levels.
func keptAs(f progress.Type, places [progress.BarSlots]int) [progress.BarSlots]uint8 {
	var kept [progress.BarSlots]uint8
	for i, n := range places {
		kept[i] = uint8(combat.Of(f).Pick(n).Level)
	}
	return kept
}

// Every weapon lists its basic attack and keys 1 to 4 at every level: what
// is on the bar, and on an empty key the skill to come with its level.
func TestEveryWeaponListsItsBar(t *testing.T) {
	pt := progress.Built()
	for _, f := range progress.AllBuilt() {
		w := combat.Of(f)
		for level := 1; level <= progress.MaxLevel; level++ {
			c := withWeapons(level)
			rows := skillRows(pt, c, f)
			if len(rows) != 1+progress.BarSlots {
				t.Fatalf("%s: %d rows", f.ID(), len(rows))
			}
			if rows[0].key != "LMB" || rows[0].sk != &w.Basic || rows[0].level != 0 {
				t.Errorf("%s: the first row is %+v, not its basic attack", f.ID(), rows[0])
			}
			seen := map[int]bool{}
			for i, n := range w.Bar(level, c.Loadout[f]) {
				r := rows[i+1]
				if r.key != fmt.Sprint(i+1) || r.sk == nil || r.sk != w.Pick(r.n) || seen[r.n] {
					t.Errorf("%s level %d: key %d is %+v", f.ID(), level, i+1, r)
					continue
				}
				seen[r.n] = true
				if n != 0 && (r.n != n || r.level != 0) {
					t.Errorf("%s level %d: key %d shows skill %d (level %d), the bar has %d", f.ID(), level, i+1, r.n, r.level, n)
				}
				if n == 0 && (r.level <= level || r.level != r.sk.Level) {
					t.Errorf("%s level %d: the empty key %d says level %d, its skill comes at %d", f.ID(), level, i+1, r.level, r.sk.Level)
				}
			}
		}
	}
}

// The rows follow the keeper's own order of a weapon's skills, not another
// weapon's.
func TestTheRowsFollowTheLoadout(t *testing.T) {
	c := withWeapons(progress.MaxLevel)
	order := [progress.BarSlots]int{5, 3, 2, 1}
	c.Loadout[progress.Bow] = keptAs(progress.Bow, order)
	for i, r := range skillRows(progress.Built(), c, progress.Bow)[1:] {
		if want := order[i]; r.n != want {
			t.Errorf("key %d shows skill %d, want %d", i+1, r.n, want)
		}
	}
	if r := skillRows(progress.Built(), c, progress.SwordShield)[1]; r.n != 1 {
		t.Errorf("the sword's key 1 shows skill %d", r.n)
	}
}

// A Twist or a mastery picked is a badge on the row of the skill it
// changes, and on no other.
func TestTheTwistsBadgeIsOnItsSkill(t *testing.T) {
	pt := progress.Built()
	for _, f := range progress.AllBuilt() {
		w := combat.Of(f)
		for at := range progress.TwistMastery + 1 {
			for i, tw := range w.Choices(at) {
				if !tw.Built {
					continue
				}
				c := withWeapons(progress.MaxLevel)
				if at == progress.TwistMastery {
					c.Weapons[f].Twists.Mastery = uint8(i + 1)
				} else {
					c.Weapons[f].Twists.Picks[at] = uint8(i + 1)
				}
				// Its skill is on the bar, whatever its place.
				if tw.Skill > 0 && !w.OnBar(tw.Skill, progress.MaxLevel, c.Loadout[f]) {
					c.Loadout[f] = keptAs(f, [progress.BarSlots]int{tw.Skill, 1, 2, 3})
				}
				found := false
				for _, r := range skillRows(pt, c, f) {
					want := ""
					if r.n == tw.Skill && r.n > 0 {
						want, found = tw.Name, true
					}
					if r.badge != want {
						t.Errorf("%s, %s: the row of %s has the badge %q, want %q", f.ID(), tw.ID, r.sk.Name, r.badge, want)
					}
					// Its line is the Twist's: a Window lets the keeper's
					// shots through, and a Little Wall does not.
					if want != "" && r.line != tw.Line {
						t.Errorf("%s, %s: the row says %q, want %q", f.ID(), tw.ID, r.line, tw.Line)
					}
				}
				if !found && tw.Skill > 0 {
					t.Errorf("%s: no row for %s's skill %d", f.ID(), tw.ID, tw.Skill)
				}
			}
		}
	}
}

// The mastery's bar is the way to its level, and never more than whole.
func TestTheMasteryBar(t *testing.T) {
	pt := progress.Built()
	f, top := progress.Bow, pt.MasteryLevel
	for _, x := range []struct {
		level int
		share float32
	}{{1, 1 / float32(top)}, {top - 1, float32(top-1) / float32(top)}, {top, 1}, {top + 3, 1}} {
		m := masteryOf(pt, withWeapons(x.level), f)
		if m.share != x.share || m.picked || m.due != (x.level >= top) {
			t.Errorf("level %d: %+v, want a share of %v", x.level, m, x.share)
		}
		if want := fmt.Sprintf("Level %d of %d", x.level, top); x.level < top && m.words != want {
			t.Errorf("level %d says %q, want %q", x.level, m.words, want)
		}
	}
	c := withWeapons(top)
	c.Weapons[f].Twists.Mastery = 1
	if m, want := masteryOf(pt, c, f), combat.Of(f).Choices(progress.TwistMastery)[0].Name; !m.picked || m.due || m.words != want {
		t.Errorf("with a mastery picked: %+v, want %q", m, want)
	}
}

// Everything of Weapons fits its room, with and without the offer to bare
// hands, and nothing covers another part.
func TestWeaponsFits(t *testing.T) {
	for _, size := range menuSizes {
		room := rpgRoom(size.w, size.h)
		for _, bare := range []bool{false, true} {
			at := fmt.Sprintf("%vx%v, bare %v", size.w, size.h, bare)
			p := planWeapons(room, bare)
			if !inside(p.grid, room) || !inside(p.card, room) || p.grid.X+p.grid.W > p.card.X {
				t.Fatalf("%s: grid %+v, card %+v in %+v", at, p.grid, p.card, room)
			}
			if bare && (!inside(p.offer, room) || p.offer.Y+p.offer.H > p.grid.Y) {
				t.Errorf("%s: the offer is %+v", at, p.offer)
			}
			below := p.found + float32(ui.Small)
			for m := range p.cells {
				for i, c := range p.cells[m] {
					if !inside(c, p.grid) || c.Y < below || p.names[m].X+p.names[m].W > p.cells[m][0].X {
						t.Errorf("%s: cell %d of family %d is %+v", at, i, m, c)
					}
					if c.H-weaponFootH < iconNative/size.scale || c.W < iconNative/size.scale {
						t.Errorf("%s: a cell of %v by %v is too small for its picture", at, c.W, c.H)
					}
					if i > 0 && c.X < p.cells[m][i-1].X+c.W {
						t.Errorf("%s: cell %d covers the one before", at, i)
					}
				}
				if m > 0 {
					below = p.cells[m-1][0].Y + p.cells[m-1][0].H
					if p.cells[m][0].Y < below {
						t.Errorf("%s: family %d covers the one above", at, m)
					}
				}
			}
			d := planWeaponCard(p.card, size.scale)
			parts := append([]ui.Rect{d.icon, d.level}, d.rows[:]...)
			parts = append(parts, d.mastery, d.button)
			for i, r := range parts {
				if !inside(r, p.card) || i > 0 && r.Y < parts[i-1].Y+parts[i-1].H-0.1 {
					t.Errorf("%s: part %d of the card is %+v, after %+v", at, i, r, parts[max(0, i-1)])
				}
			}
			// A row has two lines when a badge is too long, and its
			// picture whenever the offer does not take the room.
			if h := d.rows[0].H; h < 2*float32(ui.Body) {
				t.Errorf("%s: a skill's row is %v tall", at, h)
			}
			if !bare && !d.pics {
				t.Errorf("%s: no room for the skills' pictures", at)
			}
		}
	}
}
