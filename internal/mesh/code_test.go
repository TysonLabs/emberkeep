package mesh

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// dayAt is the colour of vertex i of a lit mesh by full day (Decode).
func dayAt(m *Mesh, i int) [3]uint8 {
	return Decode([3]uint8(m.Colors[i*4:i*4+3]), day, day)
}

// The hour changes a lit chunk's light without meshing it again (#400):
// the sky's, the sun's and the glow's light are kept apart in the vertex
// colours, and the full day reads back as the light always was.
func TestTheLightIsKeptInParts(t *testing.T) {
	// By day, a code gives what the old one-colour light gave.
	for _, c := range []struct{ sky, sun, lamp float32 }{{1, 0.8, 0}, {0.6, 0, 0}, {0.3, 0.2, 0.5}, {1.06, 1.06, 0.75}} {
		got := Decode(code(c.sky, c.sun, c.lamp), day, day)
		for ch := range got {
			l := skyLight[ch]*c.sky + sunLight[ch]*c.sun + glowLight[ch]/glowLight[0]*c.lamp
			want := int(min(max(l, 0), 1)*255 + 0.5)
			if d := int(got[ch]) - want; d < -2 || d > 2 {
				t.Fatalf("%+v: by day channel %d is %d, want %d", c, ch, got[ch], want)
			}
		}
	}
	// A grey stays grey.
	g := Decode(codeGrey(0.7, 0), day, day)
	if g[0] < 172 || g[0] > 185 || absDiff(g[0], g[2]) > 3 || absDiff(g[0], g[1]) > 3 {
		t.Fatalf("a grey of 0.7 reads as %v", g)
	}
	// At night the sky and sun give less, and the glow the same.
	night := [3]float32{0.3, 0.35, 0.5}
	lit, dark := code(0.5, 0.5, 0.6), code(0.5, 0.5, 0)
	if a, b := Decode(lit, night, night), Decode(lit, day, day); a[0] >= b[0] {
		t.Fatalf("at night a lit face is %v and by day %v: want darker", a, b)
	}
	glowOnly := Decode(lit, night, night)[0] - Decode(dark, night, night)[0]
	byDay := min(255, int(Decode(lit, day, day)[0])) - int(Decode(dark, day, day)[0])
	if int(glowOnly) < byDay-2 {
		t.Fatalf("the glow adds %d at night and %d by day: want at least as much", glowOnly, byDay)
	}
	// A face that glows itself glows at every hour.
	if Decode(selfLit, night, night) != glowFace {
		t.Fatal("a glowing face dims at night")
	}
}

func absDiff(a, b uint8) uint8 {
	if a > b {
		return a - b
	}
	return b - a
}

func TestTopLightIsTheFullDay(t *testing.T) {
	w := ground(t, world.Grass, 10)
	got := TopLight(w, 150, 10, 150)
	if got[0] < 215 {
		t.Fatalf("an open, sunlit top is %v by day: want near full", got)
	}
}

func TestToDayGivesTheFullDaysColours(t *testing.T) {
	w := ground(t, world.Grass, 10)
	m := BuildLit(w, 3, 0, 3).Opaque
	want := make([][3]uint8, m.VertexCount())
	for i := range want {
		want[i] = dayAt(&m, i)
	}
	ToDay(&m)
	for i := range want {
		if got := [3]uint8(m.Colors[i*4 : i*4+3]); got != want[i] || m.Colors[i*4+3] != 255 {
			t.Fatalf("vertex %d is %v, want %v", i, m.Colors[i*4:i*4+4], want[i])
		}
	}
}
