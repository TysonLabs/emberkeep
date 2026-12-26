package loot

import (
	"slices"

	"github.com/TysonLabs/emberkeep/internal/progress"
)

// Source is a kind of win that drops loot. Its number may be sent: add new
// sources at the end.
type Source int

const (
	FromEnemy        Source = iota // an ordinary enemy
	FromPackLeader                 // the leader of a pack
	FromBoss                       // a zone's boss
	FromRaidBoss                   // the boss of a raid
	FromHeroicLeader               // the leader of a pack, beaten in its Heroic challenge (#635)
	FromHeroicBoss                 // a zone's boss, beaten in its
	// Sources is how many there are.
	Sources
)

var sourceIDs = [Sources]string{"enemy", "pack_leader", "boss", "raid_boss", "heroic_leader", "heroic_boss"}

// drop gives what a source drops, which is one of Sources.
func (c *Catalogue) drop(from Source) Drop {
	return [Sources]Drop{c.Drops.Enemy, c.Drops.PackLeader, c.Drops.Boss, c.Drops.RaidBoss, c.Drops.HeroicLeader, c.Drops.HeroicBoss}[from]
}

// Rand is where rolls come from: math/rand/v2's *Rand is one.
type Rand interface {
	IntN(n int) int
	Float64() float64
}

// Haul is what one win drops for one keeper.
type Haul struct {
	Items []Item
	Stuff Stuff
}

// Roll rolls what a win in a tier's zone drops for one keeper. Each
// keeper's drops are their own: call it once for each.
//
// weapons are the types the keeper may hold: a main-hand piece is of one of
// them, and with none no ordinary piece is a weapon (#466). A unique is what
// it is, whatever they hold. A zone with no unique that has a model gives
// an Epic piece in its place. An unknown source or tier drops nothing.
func (c *Catalogue) Roll(from Source, t Tier, weapons []progress.Type, r Rand) Haul {
	info, ok := c.Tier(t)
	if from < 0 || from >= Sources || !ok {
		return Haul{}
	}
	weapons = slices.DeleteFunc(slices.Clone(weapons), func(w progress.Type) bool { return !w.Built() })
	var h Haul
	d := c.drop(from)
	if r.Float64() < d.MaterialChance {
		h.Stuff = Stuff{info.Material.ID, d.Materials[0] + r.IntN(d.Materials[1]-d.Materials[0]+1)}
	}
	for range d.Pieces {
		if r.Float64() < d.PieceChance {
			h.Items = append(h.Items, c.rollPiece(t, rollRarity(d.Rarities, r), weapons, r))
		}
	}
	if r.Float64() < d.UniqueChance {
		if all := c.UniquesOf(t); len(all) > 0 {
			h.Items = append(h.Items, all[r.IntN(len(all))])
		} else {
			h.Items = append(h.Items, c.rollPiece(t, Epic, weapons, r))
		}
	}
	return h
}

// rollRarity picks a rarity by its percents, which make 100.
func rollRarity(percents [Rarities]int, r Rand) Rarity {
	n := r.IntN(100)
	for i, p := range percents {
		if n -= p; n < 0 {
			return Rarity(i)
		}
	}
	return Common
}

// rollPiece picks a slot, all as likely, and a weapon type and a perk where
// the piece has one.
func (c *Catalogue) rollPiece(t Tier, rare Rarity, weapons []progress.Type, r Rand) Item {
	var slots []Slot
	for s := range Slots {
		if s != MainHand || len(weapons) > 0 {
			slots = append(slots, s)
		}
	}
	s, w := slots[r.IntN(len(slots))], progress.NoWeapon
	if s == MainHand {
		w = weapons[r.IntN(len(weapons))]
	}
	item, _ := c.Piece(s, t, rare, w)
	chance := map[Rarity]float64{Rare: c.PerkChance.Rare, Epic: c.PerkChance.Epic}[rare]
	if r.Float64() < chance {
		var perks []string
		for _, p := range c.Perks {
			if slices.Contains(p.Slots, s.ID()) {
				perks = append(perks, p.ID)
			}
		}
		if len(perks) > 0 {
			item.Perk = perks[r.IntN(len(perks))]
		}
	}
	return item
}
