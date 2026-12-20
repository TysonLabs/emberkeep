package gear

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/progress"
)

// Source is a kind of win that drops loot. Its number is sent: add new
// sources at the end.
type Source int

const (
	FromEnemy       Source = iota // a dungeon enemy defeated
	FromStrongEnemy               // a stronger dungeon enemy
	FromBoss                      // a solo dungeon's boss
	FromChest                     // a chest opened
	FromEndBoss                   // the tier's end boss
	// Sources is how many there are.
	Sources
)

// Found is what one win gave a keeper, for the game's toasts.
type Found struct {
	// Pieces are the pieces got, as they are in the kit now.
	Pieces    []Piece
	Essence   int
	Materials map[string]int
	Fragments int
	Embers    int
}

// Empty says whether nothing was found.
func (f Found) Empty() bool {
	return len(f.Pieces) == 0 && f.Essence == 0 && len(f.Materials) == 0 && f.Fragments == 0 && f.Embers == 0
}

// Loot rolls what a win of a source gives one keeper with a weapon of
// hand in their hands, and gives it to them. Each keeper's loot is their
// own: the server calls it once for each. Loot is for the weapon in hand:
// a weapon that drops is of that family, and armour of its line.
// Fragments forge any piece. Ember essence is more by the worn charm's
// Essence. A piece that finds the pack full is broken down at once, and
// what it gives is found in its place.
func (k Kit) Loot(t *Tuning, from Source, hand progress.Family, r Rand) (Kit, Found) {
	n := k.clone()
	var f Found
	more := 1 + t.Stats(k, hand).Essence/100
	essence := func(rr Range) {
		f.Essence += int(math.Round(float64(between(r, rr)) * more))
	}
	material := func(d MaterialDrop) {
		essence(d.Essence)
		if r.Float64() < d.Chance {
			f.Materials = map[string]int{d.Material: between(r, d.Count)}
		}
	}
	piece := func(q Quality) {
		s := Slot(r.IntN(int(Slots)))
		p := t.roll(s, q, LineOf(hand), r)
		if n.packFull(t) {
			b := t.BreakDownGives(n, p)
			f.Essence += b.Essence
			f.Fragments += b.Fragments
			return
		}
		f.Pieces = append(f.Pieces, n.add(p))
	}
	l := t.Loot
	switch from {
	case FromEnemy:
		material(l.Enemy)
	case FromStrongEnemy:
		material(l.StrongEnemy)
	case FromBoss:
		material(l.Boss)
	case FromChest:
		essence(l.Chest.Essence)
		if r.Float64() < l.Chest.PieceChance {
			q := Common
			if r.Float64() < l.Chest.UncommonShare {
				q = Uncommon
			}
			piece(q)
		}
	case FromEndBoss:
		essence(l.EndBoss.Essence)
		if r.Float64() < l.EndBoss.EmberForgedChance {
			piece(EmberForged)
		} else {
			f.Fragments = l.EndBoss.Fragments
		}
		f.Embers = l.EndBoss.Embers
	default:
		return k, Found{}
	}
	n.Essence = min(maxCount, n.Essence+f.Essence)
	n.Fragments = min(maxCount, n.Fragments+f.Fragments)
	n.Embers = min(maxCount, n.Embers+f.Embers)
	for id, c := range f.Materials {
		n.Materials[id] = min(maxCount, n.Materials[id]+c)
	}
	return n, f
}
