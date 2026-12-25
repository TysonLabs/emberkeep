package gear

import "github.com/TysonLabs/emberkeep/internal/loot"

// Take gives the kit a piece of package loot's that its keeper found on the
// ground (#604), and what they found. A full pack refuses it with ErrPackFull.
// With over it goes in all the same, over the pack's size: that is how what
// a keeper left lying comes to them, so none is lost. Only a kit with as many
// pieces as its record may hold has it broken down.
func (k Kit) Take(t *Tuning, it loot.Item, over bool) (Kit, Found, error) {
	if !over && k.packFull(t) {
		return k, Found{}, ErrPackFull
	}
	n, p := k.clone(), PieceOf(it)
	if len(n.Pieces) < maxPieces {
		return n, Found{Pieces: []Piece{n.add(p)}}, nil
	}
	b := t.BreakDownGives(n, p)
	f := Found{Essence: b.Essence, Fragments: b.Fragments}
	if b.Stuff.Count > 0 {
		f.Materials = map[string]int{b.Stuff.Material: b.Stuff.Count}
	}
	n.keep(f)
	return n, f, nil
}

// Gather gives the kit some of a tier's material, and what was found.
func (k Kit) Gather(s loot.Stuff) (Kit, Found) {
	if s.Count <= 0 {
		return k, Found{}
	}
	f := Found{Materials: map[string]int{s.Material: s.Count}}
	n := k.clone()
	n.keep(f)
	return n, f
}
