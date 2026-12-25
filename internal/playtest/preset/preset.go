// Package preset makes the keepers a playtest scene can name (#624), so that
// nobody writes one by hand: Usual is the keeper a player of a level has, Best
// has the best of everything, and Bare what a new keeper starts with.
//
// Usual lives the keeper's life in numbers, by the game's own files and rules:
// the quests in the book's order, and the hardest solo dungeon of their level
// whenever the next quest wants a higher one, as the robot of docs/balance.md,
// "The quests' XP", does it. XP comes from data/progress and data/quests, and
// each win rolls its drops from data/gear. So a change of those files changes
// the preset with them. The dice are fixed: a preset is the same each time.
//
// It does not use the graphics library.
package preset

import (
	"fmt"
	"math/rand/v2"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// The presets a scene can name.
const (
	NameUsual = "usual"
	NameBest  = "best"
	NameBare  = "bare"
)

// Names gives them, the usual first.
func Names() []string { return []string{NameUsual, NameBest, NameBare} }

// Keeper is what a preset gives.
type Keeper struct {
	Character progress.Character
	Kit       gear.Kit
	// Quests are the ids of the quests done on the way, in order, and Runs
	// how many dungeons were cleared. Only Usual has some.
	Quests []string
	Runs   int
}

// Named gives the preset of a name: a keeper of level, with a weapon of type w
// at weaponLevel in their hands.
func Named(name string, level, weaponLevel int, w progress.Type) (Keeper, error) {
	for _, l := range []int{level, weaponLevel} {
		if l < 1 || l > progress.MaxLevel {
			return Keeper{}, fmt.Errorf("a level is from 1 to %d, not %d", progress.MaxLevel, l)
		}
	}
	if !w.Built() {
		return Keeper{}, fmt.Errorf("there is no such weapon in the game")
	}
	switch name {
	case NameUsual:
		return usual(level, weaponLevel, w), nil
	case NameBest:
		return best(level, weaponLevel, w), nil
	case NameBare:
		return bare(level, weaponLevel, w), nil
	}
	return Keeper{}, fmt.Errorf("there is no gear %q: it is one of %v", name, Names())
}

// sure is a Rand for the top of every range: the best rolls. IntN(n) is n-1.
type sure struct{}

func (sure) IntN(n int) int   { return n - 1 }
func (sure) Float64() float64 { return 0 }

// usual lives a keeper's life up to a level.
func usual(level, weaponLevel int, w progress.Type) Keeper {
	pt, gt, tier := progress.Built(), gear.Built(), dungeon.Built()
	roll := rand.New(rand.NewPCG(624, uint64(w)))
	k := Keeper{Character: hold(w), Kit: gear.Start(gt, w)}
	k.Kit, _ = k.Kit.FirstWeapon(gt, w)
	k.Kit = k.Kit.HoldType(gt, w)

	cleared := map[string]bool{}
	run := func() {
		d := tier.Dungeons[0]
		for _, o := range tier.Dungeons {
			if o.Levels[0] <= k.Character.Level {
				d = o
			}
		}
		xp := pt.Awards.DungeonClear
		if !cleared[d.ID] { // all in one day
			xp, cleared[d.ID] = xp+pt.Awards.DailyFirstClear, true
		}
		for _, room := range d.Rooms {
			for _, f := range room.Foes {
				xp += f.Count * pt.Awards.Enemy
				for range f.Count {
					k.Kit, _ = k.Kit.Loot(gt, drops[f.Drops()], w, roll)
				}
			}
			if room.Chest {
				xp += pt.Awards.Chest
				k.Kit, _ = k.Kit.Loot(gt, gear.FromChest, w, roll)
			}
		}
		k.Character.Gain(pt, xp)
		k.Runs++
		k.Kit = tidy(k.Kit, w, roll)
	}
	for _, q := range quest.Built().Quests {
		for k.Character.Level < min(level, q.Needs.Level) {
			run()
		}
		if q.Needs.Level > level || k.Character.Level >= level && level > 1 {
			break
		}
		before := k.Character
		if k.Character.Gain(pt, q.Rewards.XP); k.Character.Level > level {
			k.Character = before // this quest is done at the next level
			break
		}
		k.Quests = append(k.Quests, q.ID)
		k.Kit.Essence += q.Rewards.Essence
		if t, ok := progress.TypeByID(q.Rewards.Weapon); ok && t.Built() {
			k.Character.Unlock(t)
			k.Kit, _ = k.Kit.FirstWeapon(gt, t)
		}
		if q.Rewards.Keepsake != "" {
			k.Kit, _, _ = k.Kit.GiveKeepsake(gt, q.Rewards.Keepsake)
		}
	}
	for k.Character.Level < level {
		run()
	}
	k.Character = at(k.Character, level, weaponLevel, w)
	return k
}

// drops are the gear's sources for a dungeon foe's drops.
var drops = map[string]gear.Source{
	dungeon.LootEnemy:  gear.FromEnemy,
	dungeon.LootStrong: gear.FromStrongEnemy,
	dungeon.LootBoss:   gear.FromBoss,
}

// tidy is what a keeper does at the hearth after a run: they wear what makes
// them stronger, make what they still have cloth in, and make their common
// pieces uncommon, the weapon first, for as long as they can pay.
func tidy(k gear.Kit, w progress.Type, roll gear.Rand) gear.Kit {
	gt := gear.Built()
	line := gear.LineOf(w)
	k = wearBest(k, w)
	for s := range gear.Slots {
		if p, ok := k.WornIn(s); ok && p.Line != gear.Cloth {
			continue
		}
		if n, p, err := k.CraftType(gt, s, line, w, roll); err == nil {
			if n, err = n.Equip(p.ID); err == nil {
				k = n
			}
		}
	}
	for s := range gear.Slots {
		if p, ok := k.WornIn(s); ok && p.Quality == gear.Common {
			if n, _, err := k.Upgrade(gt, p.ID, roll); err == nil {
				k = n
			}
		}
	}
	return k
}

// wearBest wears each piece that makes the keeper's Power more, and the best
// charm, which Power does not count.
func wearBest(k gear.Kit, w progress.Type) gear.Kit {
	gt, pt, c := gear.Built(), progress.Built(), hold(w)
	k = k.HoldType(gt, w)
	for _, p := range k.Pieces {
		if t, ok := p.WeaponType(); ok && t != w {
			continue
		}
		n, err := k.Equip(p.ID)
		if err != nil {
			continue
		}
		was, now := gt.Might(k, c, w, pt), gt.Might(n, c, w, pt)
		if now.Power() > was.Power() || now.Power() == was.Power() && now.Essence > was.Essence {
			k = n
		}
	}
	return k
}

// best has every weapon, each at weaponLevel, and for the one in hand the best
// roll of ember-forged gear in every slot, gilded all the way, with enough left
// over to change it at the hearth.
func best(level, weaponLevel int, w progress.Type) Keeper {
	gt := gear.Built()
	c := progress.New()
	kit := gear.Start(gt, w)
	for _, t := range progress.AllBuilt() {
		c.Unlock(t)
		c = at(c, level, weaponLevel, t)
		kit, _ = kit.FirstWeapon(gt, t)
	}
	c = at(c, level, weaponLevel, w)
	for s := range gear.Slots {
		kit.Fragments = gt.ForgeFragments
		n, p, err := kit.ForgeType(gt, s, gear.LineOf(w), w, sure{})
		if err != nil {
			continue
		}
		for range gear.MaxGild {
			n.Essence = gt.GildCost(p.Gild)
			if g, q, err := n.Gild(gt, p.ID); err == nil {
				n, p = g, q
			}
		}
		if n, err = n.Equip(p.ID); err == nil {
			kit = n
		}
	}
	kit.Essence, kit.Fragments = plenty, plenty
	for _, m := range gt.Materials {
		kit.Materials[m.ID] = plenty
	}
	return Keeper{Character: c, Kit: kit}
}

const plenty = 999 // of what the hearth asks for

// bare has the levels, and a new keeper's cloth and plain weapon.
func bare(level, weaponLevel int, w progress.Type) Keeper {
	gt := gear.Built()
	kit, _ := gear.Start(gt, w).FirstWeapon(gt, w)
	return Keeper{Character: at(hold(w), level, weaponLevel, w), Kit: kit.HoldType(gt, w)}
}

// hold is a new keeper with the four basic weapons and w, and w in hand.
func hold(w progress.Type) progress.Character {
	c := progress.New()
	c.Unlock(w)
	c.Hand = w
	return c
}

// at puts a character at its levels exactly, with w in hand and each of w's
// picks that are open made: the first of each pair, and the first mastery,
// which is what the robots of docs/balance.md play with.
func at(c progress.Character, level, weaponLevel int, w progress.Type) progress.Character {
	pt := progress.Built()
	c.Level, c.XP, c.Hand = level, 0, w
	c.Weapons[w].Level, c.Weapons[w].XP = weaponLevel, 0
	built := combat.Of(w)
	for place := range progress.TwistMastery + 1 {
		for i, t := range built.Choices(place) {
			if t.Built && c.TwistOpen(pt, w, place) {
				_ = c.PickTwist(pt, w, place, i+1)
				break
			}
		}
	}
	return c
}
