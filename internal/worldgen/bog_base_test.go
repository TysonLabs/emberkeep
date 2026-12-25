package worldgen

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"runtime"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// digest is a hash of every block of a world.
func digest(w *world.World) string {
	h := sha256.New()
	buf := make([]byte, 0, 2*world.ChunkSize*world.ChunkSize*world.ChunkSize)
	for cx := range world.WorldChunksX {
		for cy := range world.WorldChunksY {
			for cz := range world.WorldChunksZ {
				c := w.Chunk(cx, cy, cz)
				if c == nil {
					continue
				}
				buf = buf[:0]
				for x := range world.ChunkSize {
					for y := range world.ChunkSize {
						for z := range world.ChunkSize {
							buf = binary.LittleEndian.AppendUint16(buf, uint16(c.At(x, y, z)))
						}
					}
				}
				fmt.Fprint(h, cx, cy, cz)
				h.Write(buf)
			}
		}
	}
	return fmt.Sprintf("%x", h.Sum(nil)[:12])
}

// TestLandAsBeforeTheBog holds a land with no bog, as every world saved
// before there was one has, to the land of main before the bog was added
// (726a6d28), block for block (#567).
func TestLandAsBeforeTheBog(t *testing.T) {
	t.Parallel()
	if runtime.GOARCH != "arm64" {
		t.Skip("the digests are of the arm64 land: other processors round a little differently")
	}
	for _, c := range []struct {
		seed    uint32
		players int
		want    string
	}{
		{1, 1, "dd6ab975ed4c8f1840093a6c"}, {1, 4, "9eace0c7c60d74dfee66473e"}, {7, 2, "a81e746f97b7076beb10d6fb"}, {99, 18, "909e1c31cfbe8c37d177c8f8"}, {4000000000, 9, "b6a95577dd4281476a86c8ad"},
	} {
		if got := digest(New(c.seed, c.players).Generate()); got != c.want {
			t.Errorf("seed %d with %d players: the land is %s, want %s", c.seed, c.players, got, c.want)
		}
	}
}
