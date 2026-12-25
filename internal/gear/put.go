package gear

import (
	"slices"

	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// LineByID gives a line by its id, and ID the id of one, for the playtest
// scenes (#624).
func LineByID(id string) (Line, bool) { i := slices.Index(lineIDs[:], id); return Line(i), i >= 0 }
func (l Line) ID() string             { return lineIDs[l] }

// SpringRarity says whether there are Spring pieces of a rarity.
func SpringRarity(r loot.Rarity) bool { return slices.Contains(qualities[:], r) }

// middle is a roll with no luck in it: every number is in the middle.
type middle struct{}

func (middle) IntN(n int) int   { return n / 2 }
func (middle) Float64() float64 { return 0.5 }

// Middle gives a Spring piece with middle numbers, always the same, for the
// playtest scenes. w is a weapon's type, and not used for another piece.
func (t *Tuning) Middle(s loot.Slot, r loot.Rarity, l Line, w progress.Type) Piece {
	p := t.roll(s, r, l, w, middle{})
	if l == Cloth && Armour(s) {
		p.Defense, p.Health = between(middle{}, t.Cloth.Armour), between(middle{}, t.Cloth.Health)
	}
	return p
}

// Put gives the keeper a piece as it is, and wears it if asked, by the rule of
// Equip: for the playtest scenes (#624). It goes in however full the pack is.
func (k Kit) Put(p Piece, wear bool) (Kit, Piece) {
	n := k.clone()
	p = n.add(p)
	if wear {
		n, _ = n.Equip(p.ID)
	}
	return n, p
}
