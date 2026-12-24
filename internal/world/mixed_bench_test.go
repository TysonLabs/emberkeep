package world

import "testing"

// BenchmarkTwelveMixedPlots packs the chunks of 12 plots of 20 houses, every
// block of 4 types (as TestWhatAPlotCosts of internal/server has one). "save"
// is what a snapshot does on the server's own loop, where every player waits
// for it, once a minute; "join" is what a keeper who joins is sent. Both
// have no bytes kept from before; "again" is with every chunk's kept. The
// limits are in docs/fine-building.md, "What the server may spend".
func BenchmarkTwelveMixedPlots(b *testing.B) {
	w, seed := new(World), uint32(1)
	types := []BlockID{Planks, Brick, Stone, Plaster}
	for p := range 12 {
		for h := range 20 {
			x0, z0 := 40+p%4*160+h%5*16, 40+p/4*160+h/5*16
			for i := range 13 * 13 * 9 {
				x, y, z := i%13, i/169, i/13%13
				if x > 0 && x < 12 && z > 0 && z < 12 && y < 8 {
					continue
				}
				c := new(Cubes)
				for k := range c {
					seed = seed*1664525 + 1013904223
					c[k] = types[seed>>30]
				}
				w.PutCubes(x0+x, 200+y, z0+z, c)
			}
		}
	}
	at := w.StoredChunks()
	save := func(c [3]int) { w.AppendRuns(nil, c[0], c[1], c[2]) }
	join := func(c [3]int) { w.AppendChunk(nil, c[0], c[1], c[2]) }
	for _, k := range []struct {
		name string
		pack func(c [3]int)
		cold bool
	}{{"save", save, true}, {"join", join, true}, {"save again", save, false}, {"join again", join, false}} {
		b.Run(k.name, func(b *testing.B) {
			for b.Loop() {
				if k.cold {
					b.StopTimer()
					for _, c := range at {
						w.Chunk(c[0], c[1], c[2]).touch()
					}
					b.StartTimer()
				}
				for _, c := range at {
					k.pack(c)
				}
			}
			b.ReportMetric(float64(len(at)), "chunks")
		})
	}
}
