package wildlife

import (
	"flag"
	"math"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

var manyLands = flag.Int("many-lands", 0, "how many lands TestFamiliesOfManyLands makes")

func TestHoursMayRunOverMidnight(t *testing.T) {
	k := &Kind{When: ByHours, Hours: []Hours{{From: 17, To: 9, Share: 1}, {From: 9, To: 17, Share: 0.25}}}
	for hour, want := range map[float64]float64{0: 1, 8.9: 1, 9: 0.25, 12: 0.25, 17: 1, 23: 1} {
		if got := k.Share(hour, false); got != want {
			t.Errorf("at %g the share is %g, want %g", hour, got, want)
		}
	}
}

func TestMistakesInHabitsAreRefused(t *testing.T) {
	for _, c := range []struct{ name, from, to, want string }{
		{"hours without the hours", `"when": "hours"`, `"when": "any"`, "hours"},
		{"an hour past the day", `"from": 16.5`, `"from": 26`, "hours"},
		{"an unknown fright", `"fright": "curl"`, `"fright": "bite"`, "fright"},
		{"curling with no ball", `"role": "ball"`, `"role": "tail"`, "ball"},
		{"an unknown habit", `"do": "sit"`, `"do": "hunt"`, "habits"},
		{"habits more often than always", `"do": "sit", "share": 0.4`, `"do": "sit", "share": 0.9`, "habits"},
		{"a row with no gap", `"gap_blocks": 0.8`, `"gap_blocks": 0`, "row"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if _, err := Read(File, edited(t, c.from, c.to)); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("got %v, want an error about %s", err, c.want)
			}
		})
	}
}

// The groups that keep hours stay when night comes, come out in the evening
// from further off when somebody is near, and leave when nobody is.
func TestVisitorsComeAndGoUnseen(t *testing.T) {
	land, centre := landTerrain()
	h := New(Built(), 7)
	h.SpawnPerFrame = 0
	far := Keeper{Pos: [3]float64{math.Inf(1), 0, math.Inf(1)}}
	count := func() (n int, nearest float64) {
		nearest = math.Inf(1)
		h.each(func(a *Animal) {
			if a.Kind.ID == "hedgehog" {
				n++
				nearest = math.Min(nearest, math.Hypot(a.Pos[0]-centre[0], a.Pos[2]-centre[2]))
			}
		})
		return
	}
	h.SetTime(12, false)
	h.Update(land, centre, far, 0, 0.01)
	if n, _ := count(); n != 0 {
		t.Fatalf("%d hedgehogs at noon", n)
	}
	h.SetTime(18, false)
	h.Update(land, centre, far, 0, 0.01)
	n, nearest := count()
	if n == 0 || nearest < h.t.DrawBlocks {
		t.Fatalf("at dusk %d hedgehogs came, the nearest %.0f blocks away: want them from %.0f or more", n, nearest, h.t.DrawBlocks)
	}
	for range 60 * 10 { // a minute: they come home
		h.Update(land, centre, far, 0, 0.1)
	}
	h.SetTime(20, true)
	h.Update(land, centre, far, 0, 0.01)
	if m, _ := count(); m < n {
		t.Fatalf("%d hedgehogs in the evening, %d after nightfall", n, m)
	}
	h.SetTime(12, false)
	h.Update(land, centre, far, 0, 0.01)
	if m, nearest := count(); m > 0 && nearest > 2*unseenBlocks {
		t.Fatalf("%d hedgehogs stayed at noon with nobody near, the nearest %.0f blocks off", m, nearest)
	}
	away := centre
	away[0] += unseenBlocks + 40
	h.Update(land, away, far, 0, 0.01)
	if m, nearest := count(); m > 0 && nearest < 20 {
		t.Fatalf("%d hedgehogs stayed at noon when the camera left", m)
	}
}

// Somebody who stands and looks over open ground sees none come out of
// nothing when its hour comes, and none vanish when its hours are over. Yet
// they come, and they go.
func TestNoVisitorAppearsOrVanishesInView(t *testing.T) {
	land, centre := landTerrain()
	came, stayed, left := 0, 0, 0
	for seed := range uint32(6) {
		h := New(Built(), seed+1)
		h.SpawnPerFrame = 0
		h.Ahead = [3]float64{math.Cos(float64(seed)), 0, math.Sin(float64(seed))}
		was := map[*Animal]bool{}
		look := func(hour float64, check bool) (changed int) {
			h.SetTime(hour, false)
			h.Update(land, centre, nobody, 0, 0.1)
			is := map[*Animal]bool{}
			h.each(func(a *Animal) { is[a] = a.Kind.When == ByHours })
			for _, m := range [2][2]map[*Animal]bool{{is, was}, {was, is}} {
				for a, visitor := range m[0] {
					if !visitor || m[1][a] || !check {
						continue
					}
					changed++
					dx, dz := a.Pos[0]-centre[0], a.Pos[2]-centre[2]
					if d := math.Hypot(dx, dz); d < unseenBlocks || d < h.t.DrawBlocks && dx*h.Ahead[0]+dz*h.Ahead[2] > 0 {
						t.Errorf("seed %d, %.2f h: a %s came or went %.0f blocks away in plain view", seed, hour, a.Kind.ID, d)
					}
				}
			}
			was = is
			return changed
		}
		look(16.4, false)
		for s := 0.0; s < 120; s += 0.1 {
			came += look(16.5+s/75, true)
		}
		h.each(func(a *Animal) { stayed += int(boolTo(a.Kind.ID == "hedgehog")) })
		for s := 0.0; s < 240; s += 0.1 {
			look(10+s/75, true)
		}
		h.each(func(a *Animal) { left += int(boolTo(a.Kind.ID == "hedgehog")) })
	}
	t.Logf("%d came at dusk; %d hedgehogs were out, and %d still were 4 minutes after their hours", came, stayed, left)
	if came == 0 || left*4 > stayed {
		t.Errorf("%d came at dusk; of %d hedgehogs %d did not go", came, stayed, left)
	}
}

// firstTen walks a keeper about the hearth of a new player's plot for the
// ten minutes from an hour of the day and says when each kind is first seen:
// within 20 blocks of the keeper and before their eyes.
func firstTen(land Terrain, hearth [2]float64, seed uint32, hour float64) map[string]float64 {
	const dt, minutes = 0.1, 10.0
	h := New(Built(), seed)
	h.SpawnPerFrame = 0
	r := rnd{uint64(seed)}
	at, to, yaw, wait := hearth, hearth, 0.0, 0.0
	first := map[string]float64{}
	var seen []*Animal
	for s := 0.0; s < minutes*60; s += dt {
		// An hour of the day is 75 s (daytime.json).
		h.SetTime(hour+s/75, false)
		speed := 0.0
		if wait -= dt; wait <= 0 {
			dx, dz := to[0]-at[0], to[1]-at[1]
			if d := math.Hypot(dx, dz); d < 1 {
				// It builds a while, and goes somewhere else near the hearth.
				a, far := r.in(0, 2*math.Pi), r.in(0, 25)
				to = [2]float64{hearth[0] + far*math.Cos(a), hearth[1] + far*math.Sin(a)}
				wait = r.in(5, 30)
			} else {
				speed = 9
				yaw = math.Atan2(dz, dx)
				at[0], at[1] = at[0]+dx/d*speed*dt, at[1]+dz/d*speed*dt
			}
		} else {
			yaw += r.in(-0.1, 0.1)
		}
		y := float64(land.Column(int(at[0]), int(at[1])).Ground)
		eye := [3]float64{at[0], y, at[1]}
		h.Ahead = [3]float64{math.Cos(yaw), 0, math.Sin(yaw)}
		h.Update(land, eye, Keeper{Pos: eye, Speed: speed}, s, dt)
		seen = h.Visible(eye, seen)
		for _, a := range seen {
			if first[a.Kind.ID] > 0 {
				continue
			}
			dx, dz := a.Pos[0]-at[0], a.Pos[2]-at[1]
			if math.Hypot(dx, dz) < 20 && math.Abs(math.Remainder(math.Atan2(dz, dx)-yaw, 2*math.Pi)) < math.Pi/4 {
				first[a.Kind.ID] = s/60 + 0.01
			}
		}
	}
	return first
}

// A family meets a hedgehog or a fox in the first ten minutes near its
// hearth, in nearly every world (#504).
func TestAFamilyMeetsOneInItsFirstTenMinutes(t *testing.T) {
	l, w := valley()
	hearths := l.Placed()[hexgrid.Old.HeartHexes():]
	land := Terrain{W: w, Hearths: hearths, Allowed: func(x, z int) bool { return l.Mist(float64(x)+0.5, float64(z)+0.5) == 0 }}
	tally(t, land, hearths, 40, 8, 0.9) // a new world starts at 8:00
}

func tally(t *testing.T, land Terrain, hearths [][2]float64, seeds int, hour, want float64) {
	t.Helper()
	fox, hog, either, late := 0, 0, 0, 0.0
	for seed := range seeds {
		f := firstTen(land, hearths[seed%len(hearths)], uint32(seed+1), hour)
		if f["fox"] > 0 {
			fox++
		}
		if f["hedgehog"] > 0 {
			hog++
		}
		if f["fox"]+f["hedgehog"] > 0 {
			either++
			m := math.Inf(1)
			for _, id := range []string{"fox", "hedgehog"} {
				if f[id] > 0 {
					m = math.Min(m, f[id])
				}
			}
			late += m
		}
	}
	t.Logf("of %d: a hedgehog in %d, a fox in %d, one or the other in %d, the first after %.1f minutes on average", seeds, hog, fox, either, late/float64(max(either, 1)))
	if got := float64(either) / float64(seeds); got < want {
		t.Errorf("a hedgehog or a fox in %.0f%% of worlds, want %.0f%%", got*100, want*100)
	}
}

// The same over the land of several seeds. It makes each land, so it runs
// only when it is asked for: -run FamiliesOfManyLands -many-lands 8.
func TestFamiliesOfManyLands(t *testing.T) {
	if *manyLands == 0 {
		t.Skip("-many-lands 0")
	}
	for seed := range *manyLands {
		l := worldgen.New(uint32(seed+1), 1)
		hearths := l.Placed()[hexgrid.Old.HeartHexes():]
		land := Terrain{W: l.Generate(), Hearths: hearths, Allowed: func(x, z int) bool { return l.Mist(float64(x)+0.5, float64(z)+0.5) == 0 }}
		tally(t, land, hearths, 20, 8, 0)
	}
}
