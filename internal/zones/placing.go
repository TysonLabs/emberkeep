package zones

import (
	"errors"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/record"
	"github.com/TysonLabs/emberkeep/internal/zones/zonefile"
)

// Placing is a zone's land in one world: the hexagons it was made on. The
// zones file says where a world made now gets it, and it may move there; the
// world, which has the blocks, keeps its own (#567).
type Placing struct {
	ID    string
	Hexes []hexgrid.Hex
}

const (
	placingForm  = 1
	maxPlacings  = 64
	maxPlacingID = 40
	maxAway      = 1 << 10 // how far a hexagon's q or r may be from 0: far more than any land
)

// MaxPlacingBytes is the most bytes a record of placings may take: more than
// a full one needs.
const MaxPlacingBytes = 1 << 12

// ErrPlacing is wrapped by every error about the bytes of a record of
// placings.
var ErrPlacing = errors.New("zones: not a record of a world's zones")

// AppendPlacings adds the record of a world's zones, for its save and for
// the server's Welcome: the form, how many zones, and of each its id, how
// many hexagons and each one's q and r.
func AppendPlacings(dst []byte, all []Placing) []byte {
	dst = record.Num(dst, placingForm, uint64(len(all)))
	for _, p := range all {
		dst = record.Num(record.Text(dst, p.ID), uint64(len(p.Hexes)))
		for _, h := range p.Hexes {
			dst = record.Num(dst, uint64(h.Q+maxAway), uint64(h.R+maxAway))
		}
	}
	return dst
}

// ReadPlacings reads a record AppendPlacings wrote, and gives what is after
// it. It trusts nothing. Whether the game has such a zone and it can lie
// there is for worldgen.Land.WithZones to say.
func ReadPlacings(b []byte) ([]Placing, []byte, error) {
	r := &record.Reader{B: b, Kind: ErrPlacing}
	r.Form(placingForm)
	var all []Placing
	for i, n := uint64(0), r.Num(maxPlacings); i < n && r.Err == nil; i++ {
		p := Placing{ID: r.ID(maxPlacingID, false)}
		for k, n := uint64(0), r.Num(zonefile.MaxHexes); k < n && r.Err == nil; k++ {
			p.Hexes = append(p.Hexes, hexgrid.Hex{Q: int(r.Num(2*maxAway)) - maxAway, R: int(r.Num(2*maxAway)) - maxAway})
		}
		all = append(all, p)
	}
	if r.Err != nil {
		return nil, b, r.Err
	}
	return all, r.B, nil
}
