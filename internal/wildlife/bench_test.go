package wildlife

import "testing"

// BenchmarkAFrame is what the animals cost each frame, at dusk.
func BenchmarkAFrame(b *testing.B) {
	land, centre := landTerrain()
	h := New(Built(), 7)
	h.SetTime(18, false)
	h.SpawnPerFrame = 0
	k := Keeper{Pos: centre, Speed: 9}
	h.Update(land, centre, k, 0, 0.01)
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		h.Update(land, centre, k, float64(i)/60, 1.0/60)
	}
}
