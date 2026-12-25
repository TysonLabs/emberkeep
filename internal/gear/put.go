package gear

import (
	"slices"

	"github.com/TysonLabs/emberkeep/internal/progress"
)

// SlotByID, QualityByID and LineByID give a slot, a quality and a line by the
// id gear.json has for it, for the playtest scenes (#624).
func SlotByID(id string) (Slot, bool) { i := slices.Index(slotIDs[:], id); return Slot(i), i >= 0 }
func QualityByID(id string) (Quality, bool) {
	i := slices.Index(qualityIDs[:], id)
	return Quality(i), i >= 0
}
func LineByID(id string) (Line, bool) { i := slices.Index(lineIDs[:], id); return Line(i), i >= 0 }

// ID gives the id gear.json has for it.
func (s Slot) ID() string    { return slotIDs[s] }
func (q Quality) ID() string { return qualityIDs[q] }
func (l Line) ID() string    { return lineIDs[l] }

// middle is a roll with no luck in it: every number is in the middle.
type middle struct{}

func (middle) IntN(n int) int   { return n / 2 }
func (middle) Float64() float64 { return 0.5 }

// Put gives the keeper a piece with middle numbers, always the same, and wears
// it if asked: for the playtest scenes (#624). It goes in however full the
// pack is.
func (k Kit) Put(t *Tuning, s Slot, q Quality, l Line, w progress.Type, gild int, wear bool) (Kit, Piece) {
	n := k.clone()
	p := t.roll(s, q, l, w, middle{})
	if l == Cloth && s.Armour() {
		p.Armour, p.Health = between(middle{}, t.Cloth.Armour), between(middle{}, t.Cloth.Health)
	}
	p.Gild = gild
	p = n.add(p)
	if wear {
		n.Worn[s] = p.ID
	}
	return n, p
}
