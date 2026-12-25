package gear

import (
	"encoding/binary"
	"errors"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Armour stands (#604). A keeper shows spare gear on a stand on their land.
// The stand is a fitting of the world. The pieces on it stay in the owner's
// kit, marked as on that stand: so a piece is never in two places, and when a
// stand goes its pieces are back in the pack by losing the mark alone.

// MaxStands is the most stands a keeper may have gear on at once. An empty
// stand is a fitting as any other, and does not count.
// placeholder: Design has not given the number.
const MaxStands = 20

// Place is where a stand is: its fitting, and the block that is its home.
type Place struct {
	Home    [3]int
	Fitting world.Fitting
}

// OK says whether there can be a fitting at a place.
func (p Place) OK() bool {
	return world.InWorld(p.Home[0], p.Home[1], p.Home[2]) && p.Fitting.OK()
}

// Stand is a stand with gear on: at least one piece.
type Stand struct {
	Place
	// On is the ID of the piece in each slot, 0 for none, by the rule of
	// Kit.Worn.
	On [loot.Slots]uint32
}

// ErrOnStand and ErrStands are errors a change gives, as ErrWorn is.
var (
	ErrOnStand = errors.New("gear: the piece is on a stand")
	ErrStands  = errors.New("gear: no more stands can have gear on")
)

// OnStand says whether a piece is on a stand.
func (k Kit) OnStand(id uint32) bool {
	return id != 0 && slices.ContainsFunc(k.Stands, func(s Stand) bool { return slices.Contains(s.On[:], id) })
}

// StandAt gives what is on the stand at a place: nothing for a bare one.
func (k Kit) StandAt(at Place) Stand {
	if i := k.standAt(at); i >= 0 {
		return k.Stands[i]
	}
	return Stand{Place: at}
}

func (k Kit) standAt(at Place) int {
	return slices.IndexFunc(k.Stands, func(s Stand) bool { return s.Place == at })
}

// Show puts a piece of the pack on the stand at a place. What the stand has in
// its slot goes back to the pack, a full one too, by the rule of Equip: a
// weapon for both hands and an off-hand piece take each other off. A worn piece
// is not shown, nor one that is on another stand.
func (k Kit) Show(at Place, id uint32) (Kit, error) {
	p, ok := k.Piece(id)
	i := k.standAt(at)
	switch {
	case !ok:
		return k, ErrNoPiece
	case i >= 0 && k.Stands[i].On[p.Slot] == id:
		return k, nil
	case k.IsWorn(id):
		return k, ErrWorn
	case k.OnStand(id):
		return k, ErrOnStand
	case i < 0 && len(k.Stands) >= MaxStands:
		return k, ErrStands
	}
	n := k.clone()
	if i < 0 {
		i, n.Stands = len(n.Stands), append(n.Stands, Stand{Place: at})
	}
	n.Stands[i].On = k.putOn(n.Stands[i].On, p)
	return n, nil
}

// Unshow takes a piece off the stand it is on, back to the pack.
func (k Kit) Unshow(id uint32) (Kit, error) {
	if !k.OnStand(id) {
		return k, ErrNoPiece
	}
	n := k.clone()
	for i := range n.Stands {
		for s, on := range n.Stands[i].On {
			if on == id {
				n.Stands[i].On[s] = 0
			}
		}
	}
	n.Stands = slices.DeleteFunc(n.Stands, Stand.bare)
	return n, nil
}

// KeepStands takes everything off the stands that are not to be kept, back to
// the pack, over its size if need be.
func (k Kit) KeepStands(keep func(Place) bool) Kit {
	goes := func(s Stand) bool { return !keep(s.Place) }
	if !slices.ContainsFunc(k.Stands, goes) {
		return k
	}
	n := k.clone()
	n.Stands = slices.DeleteFunc(n.Stands, goes)
	return n
}

func (s Stand) bare() bool { return s.On == [loot.Slots]uint32{} }

// Seen gives what others see on a stand, by slot.
func (k Kit) Seen(s Stand) (out [loot.Slots]Shown) {
	for slot, id := range s.On {
		if p, ok := k.Piece(id); ok {
			out[slot] = Shown{Tier: p.Tier, Unique: p.Unique}
		}
	}
	return out
}

// appendStands adds the stands: how many, then each one's home, its fitting's
// ID, place, turn and mirror, and the id of the piece in each slot.
func appendStands(dst []byte, stands []Stand) []byte {
	u := binary.AppendUvarint
	dst = u(dst, uint64(len(stands)))
	for _, s := range stands {
		for _, v := range s.Home {
			dst = u(dst, uint64(v))
		}
		f := s.Fitting
		dst = u(dst, uint64(f.ID))
		for _, v := range f.At {
			dst = u(dst, uint64(v))
		}
		dst = u(dst, uint64(f.Turn))
		mirror := uint64(0)
		if f.Mirror {
			mirror = 1
		}
		dst = u(dst, mirror)
		for _, id := range s.On {
			dst = u(dst, uint64(id))
		}
	}
	return dst
}

// stands reads stands for k, whose pieces and worn ids are read: each at a
// place of its own with at least one piece, each piece in its own slot, on one
// stand only and not worn. Whether the world has the stand is the server's to
// see (KeepStands).
func (r *reader) stands(k *Kit) {
	n := int(r.num(MaxStands))
	seen := map[uint32]bool{}
	for i := 0; i < n && r.failed == nil; i++ {
		var s Stand
		for a := range s.Home {
			s.Home[a] = int(r.num(1 << 20))
		}
		s.Fitting.ID = world.FittingID(r.num(uint64(world.FittingEnd)))
		for a := range s.Fitting.At {
			s.Fitting.At[a] = uint8(r.num(world.Voxels))
		}
		s.Fitting.Turn, s.Fitting.Mirror = uint8(r.num(3)), r.num(1) == 1
		for slot := range s.On {
			id := uint32(r.num(maxNext))
			if id == 0 || r.failed != nil {
				continue
			}
			p, ok := k.Piece(id)
			if !ok || p.Slot != loot.Slot(slot) || seen[id] || k.IsWorn(id) {
				r.fail("stand %d has piece %d in slot %s: not one, of another slot, worn or on a stand twice", i+1, id, loot.Slot(slot).ID())
			}
			s.On[slot], seen[id] = id, true
		}
		if r.failed == nil && (!s.OK() || k.standAt(s.Place) >= 0 || s.bare()) {
			r.fail("stand %d is at no place, there twice or bare", i+1)
		}
		// As for what is worn, the catalogue may have changed since.
		if w, ok := k.Piece(s.On[loot.MainHand]); ok && w.TwoHanded() {
			s.On[loot.OffHand] = 0
		}
		k.Stands = append(k.Stands, s)
	}
}
