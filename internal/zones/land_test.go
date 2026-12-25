package zones_test

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
	"github.com/TysonLabs/emberkeep/internal/zones/zonefile"
)

// The file's reader has the world's land as numbers of its own, as a tool
// may not reach worldgen: they are the same land.
func TestTheLandIsTheWorlds(t *testing.T) {
	full := worldgen.New(0, worldgen.MaxPlayers)
	for q := -9; q <= 9; q++ {
		for r := -9; r <= 9; r++ {
			want := full.Kind(hexgrid.Hex{Q: q, R: r}) != worldgen.Beyond
			if got := zonefile.InLand(q, r); got != want {
				t.Errorf("[%d, %d] is land: %v, want %v", q, r, got, want)
			}
		}
	}
}
