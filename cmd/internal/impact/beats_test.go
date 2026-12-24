package impact

import (
	"bytes"
	"math"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// plainGrounds takes the grounds' answers away for a test of what
// emitters.json alone says.
func plainGrounds(t *testing.T) { changeBeats(t, func(f *BeatsFile) { f.Grounds = nil }) }

// changeBeats changes the beats.json in use for a test.
func changeBeats(t *testing.T, change func(*BeatsFile)) {
	t.Helper()
	was := TunedBeats()
	f := was
	change(&f)
	UseBeats(f)
	t.Cleanup(func() { UseBeats(was) })
}

func TestTheShippedBeatsAreReadAndWrittenTheSame(t *testing.T) {
	b, err := data.Effects.ReadFile("effects/beats.json")
	if err != nil {
		t.Fatal(err)
	}
	f, err := ReadBeats("beats.json", b)
	if err != nil {
		t.Fatal(err)
	}
	if got := WriteBeats(f); !bytes.Equal(got, b) {
		t.Error("written back differently")
	}
}

func TestWrongBeatsAreRefused(t *testing.T) {
	good, err := data.Effects.ReadFile("effects/beats.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ from, to, says string }{
		{`"most_a_second": 3`, `"most_a_second": 4`, "flashes.most_a_second is 4: from 0 to 3"},
		{`"from_level": 1,`, `"from_level": 2,`, "growth starts at from_level 1"},
		{`"alpha_share": 0.45`, `"alpha_share": 1.45`, "friend.alpha_share is 1.45"},
		{`"sand": {`, `"custard": {`, `grounds has "custard"`},
		{`"bow": [`, `"banjo": [`, `weapons has "banjo"`},
		{`"release_ms": 100`, `"release_sm": 100`, "release_sm"},
	} {
		if !bytes.Contains(good, []byte(c.from)) {
			t.Fatalf("the file has no %s", c.from)
		}
		_, err := ReadBeats("beats.json", bytes.Replace(good, []byte(c.from), []byte(c.to), 1))
		if err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: got %v, want %q", c.to, err, c.says)
		}
	}
}

// Every shipped emitter says its beat, and every skill with a wind-up has
// something in its gather.
func TestEveryShippedEmitterHasABeat(t *testing.T) {
	seen := map[string]bool{}
	for name, a := range TunedAbilities().Abilities {
		for i, e := range a.Emitters {
			if e.Beat == "" {
				t.Errorf("%s.emitters[%d] has no beat", name, i+1)
			}
			seen[e.Beat] = true
		}
	}
	for _, b := range BeatNames {
		if !seen[b] {
			t.Errorf("no shipped emitter is of the beat %s", b)
		}
	}
	for _, w := range WeaponNames {
		if !HasAbility("gather_" + w) {
			t.Errorf("no gather for %s", w)
		}
	}
}

// beatFile is an ability with one emitter in each beat, each of its own
// kind, so a mote tells its beat.
func beatFile() AbilityFile {
	mk := func(kind, when, beat string) AbilityEmitterFile {
		e := em(kind, "area", when)
		e.Beat = beat
		return e
	}
	flame := mk("flame", whenLoop, BeatRelease)
	flame.Stretch = 1
	return AbilityFile{Emitters: []AbilityEmitterFile{
		mk("mote", whenLoop, BeatGather), flame, mk("sparkle", whenCastStart, BeatHit), mk("ember", whenCastEnd, BeatLeave),
	}}
}

// blow plays a timed run that hits after 0.4 s for some seconds and gives
// when each kind of mote first came.
func blow(e *Effects, seconds float64) map[string]float64 {
	first := map[string]float64{}
	const dt = 1.0 / 60
	for i := 0; float64(i)*dt < seconds; i++ {
		at := float64(i) * dt
		e.Track(AbilityKey{"spin_slash", 1}, Anchor{Radius: 2, Timed: true, Since: at, HitAt: 0.4})
		e.Sweep()
		e.Pass(dt)
		for _, m := range e.Motes() {
			if _, ok := first[m.Kind]; !ok {
				first[m.Kind] = at
			}
		}
	}
	return first
}

func TestATimedBlowPlaysItsFourBeatsInTurn(t *testing.T) {
	useTestAbilities(t, map[string]AbilityFile{"spin_slash": beatFile()})
	var e Effects
	first := blow(&e, 0.8)
	for _, c := range []struct {
		kind string
		at   float64
	}{{"mote", 0}, {"flame", 0.3}, {"sparkle", 0.4}, {"ember", 0.55}} {
		if got, ok := first[c.kind]; !ok || math.Abs(got-c.at) > 0.034 {
			t.Errorf("%s first shows at %v (%v), want about %v", c.kind, got, ok, c.at)
		}
	}
	n := 0
	for _, m := range e.Motes() {
		if m.Kind == "sparkle" {
			n++
		}
	}
	if n != 10 {
		t.Errorf("the hit fired %d sparkles, want its 10 once", n)
	}
}

// A blow given up before its hit (a dodge roll) lands nothing.
func TestABlowGivenUpLandsNothing(t *testing.T) {
	useTestAbilities(t, map[string]AbilityFile{"spin_slash": beatFile()})
	var e Effects
	blow(&e, 0.35)
	e.Sweep()
	e.Sweep()
	for _, m := range e.Motes() {
		if m.Kind == "sparkle" || m.Kind == "ember" {
			t.Fatalf("a blow given up shows its %s", m.Kind)
		}
	}
	if e.Runs() != 0 {
		t.Errorf("%d runs go on", e.Runs())
	}
}

// Told of only once it has hit (a friend's, late), a blow skips its
// wind-up and shows its hit.
func TestABlowToldOfLateShowsItsHit(t *testing.T) {
	useTestAbilities(t, map[string]AbilityFile{"spin_slash": beatFile()})
	var e Effects
	e.Track(AbilityKey{"spin_slash", 1}, Anchor{Radius: 2, Timed: true, Since: 0.45, HitAt: 0.4})
	if n := len(e.Motes()); n != 10 {
		t.Errorf("%d motes, want the hit's 10", n)
	}
}

func TestTheLookGrowsAtLevels5And10(t *testing.T) {
	for _, c := range []struct{ level, from int }{{0, 1}, {1, 1}, {4, 1}, {5, 5}, {9, 5}, {10, 10}} {
		if got := GrowthAt(c.level).FromLevel; got != c.from {
			t.Errorf("level %d is at the stage from %d, want %d", c.level, got, c.from)
		}
	}
	at := func(level int) (motes, shapes int, wave, spark float64) {
		var e Effects
		e.Track(AbilityKey{"spin_slash", 3}, Anchor{Radius: 4.5, Life: 0.35, Level: level})
		for _, m := range e.Motes() {
			motes++
			switch {
			case m.Sprite == SpritePlate:
				shapes++
			case m.Kind == kindRingWave:
				wave = m.Size
			case m.Kind == kindSpark:
				spark = m.Size
			}
		}
		return motes, shapes, wave, spark
	}
	m1, s1, w1, k1 := at(1)
	m5, s5, w5, k5 := at(5)
	m10, s10, w10, k10 := at(10)
	if !(m1 < m5 && m5 < m10) || !(k1 < k5 && k5 < k10) {
		t.Errorf("motes %d, %d, %d of size %v, %v, %v: want more and larger", m1, m5, m10, k1, k5, k10)
	}
	if s1 != 0 || s5 != 1 || s10 != 3 {
		t.Errorf("plates of light %d, %d, %d: want 0, 1, 3", s1, s5, s10)
	}
	if w1 != w5 || w1 != w10 {
		t.Errorf("the wave on the ground grew: %v, %v, %v", w1, w5, w10)
	}
}

// A friend's effect is fainter, half as many, with no halo, flash or
// weapon's shape.
func TestAFriendsEffectIsFainterThanYourOwn(t *testing.T) {
	for _, ability := range []string{"spin_slash", "shield_bang"} {
		t.Run(ability, func(t *testing.T) { friendsFainter(t, ability) })
	}
}

func friendsFainter(t *testing.T, ability string) {
	show := func(friend bool) (e Effects) {
		e.Track(AbilityKey{ability, 3}, Anchor{Radius: 5, Age: 0.1, Life: 0.35, Level: 10, Friend: friend})
		e.Sweep()
		return e
	}
	own, theirs := show(false), show(true)
	if a, b := len(own.Motes()), len(theirs.Motes()); b*2 > a {
		t.Errorf("a friend's has %d motes, your own %d", b, a)
	}
	brightest := func(e *Effects) (a uint8) {
		for _, m := range e.Motes() {
			a = max(a, m.Colour.A)
			if e == &theirs && (m.Halo > 0 || m.Kind == kindPool || m.Sprite == SpriteStar) {
				t.Errorf("a friend's shows a halo, a pool or a star: %+v", m)
			}
			// Shield Bang's own rings are plates; Spin Slash has none, so
			// one there is the weapon's shape.
			if e == &theirs && ability == "spin_slash" && m.Sprite == SpritePlate {
				t.Errorf("a friend's shows the weapon's shape: %+v", m)
			}
		}
		return a
	}
	if a, b := brightest(&own), brightest(&theirs); float64(b) > 0.46*float64(a) {
		t.Errorf("a friend's is %d opaque, your own %d: want 45%%", b, a)
	}
	ownDecals, theirDecals := own.Decals(), theirs.Decals()
	if ability == "spin_slash" && len(ownDecals) == 0 {
		t.Fatal("Spin Slash has no bars of light")
	}
	for i := range ownDecals {
		if a, b := ownDecals[i].Colour.A, theirDecals[i].Colour.A; float64(b) > 0.46*float64(a) {
			t.Errorf("a friend's decal is %d opaque, your own %d", b, a)
		}
	}
}

// Friends' motes never take all the room: the player's own still show.
func TestFriendsLeaveRoomForYourOwn(t *testing.T) {
	t.Cleanup(func() { SetQuality(High) })
	SetQuality(Low)
	var e Effects
	for i := range 60 {
		e.Track(AbilityKey{"spin_slash", i}, Anchor{Radius: 4, Friend: true})
	}
	n, most := e.AbilityMotes()
	if n > most/2 {
		t.Fatalf("friends' motes fill %d of %d", n, most)
	}
	e.Track(AbilityKey{"spin_slash", 100}, Anchor{Radius: 4})
	if after, _ := e.AbilityMotes(); after <= n {
		t.Error("your own effect has no room")
	}
}

// However many hits land, at most three bright flashes start in any
// second, and one of them is kept for the enemies'.
func TestBrightFlashesAreCapped(t *testing.T) {
	var e Effects
	const dt = 1.0 / 60
	var own, danger []float64
	for i := range 600 {
		at := float64(i) * dt
		if i%12 == 0 && e.MayFlash(false) {
			own = append(own, at)
		}
		if i%120 == 60 {
			if !e.MayFlash(true) {
				t.Fatalf("an enemy's flash at %v had no room", at)
			}
			danger = append(danger, at)
		}
		e.Pass(dt)
	}
	all := append(append([]float64(nil), own...), danger...)
	for _, from := range all {
		n := 0
		for _, at := range all {
			if at >= from && at < from+1-1e-6 {
				n++
			}
		}
		if n > 3 {
			t.Fatalf("%d flashes in the second from %v", n, from)
		}
	}
	if len(own) < 10 {
		t.Errorf("only %d of the player's own flashes in 10 s", len(own))
	}
	// Two at the same moment are one flash.
	e = Effects{}
	if !e.MayFlash(false) || !e.MayFlash(false) || len(e.gate.at) != 1 {
		t.Error("two flashes together do not count as one")
	}
}

func TestReducedMotionCalmsTheLanguage(t *testing.T) {
	t.Cleanup(func() { SetReducedMotion(false) })
	run := func(calm bool) (e Effects) {
		SetReducedMotion(calm)
		e.Slam(slamAt(1, world.Grass))
		e.Track(AbilityKey{"shield_bang", 3}, Anchor{Radius: 5, Life: 0.35})
		return e
	}
	full := run(false)
	fullWave := ringSizes(&full)
	calm := run(true)
	if calmWave := ringSizes(&calm); calmWave[0] <= fullWave[0] {
		t.Error("a calm wave still runs out")
	}
	before := ringSizes(&calm)
	calm.Pass(0.1)
	if after := ringSizes(&calm); after[0] != before[0] {
		t.Errorf("a calm wave moved from %v to %v", before[0], after[0])
	}
	if len(full.ripples) != 1 || len(calm.ripples) != 0 {
		t.Errorf("ripples: %d, calm %d; want 1 and 0", len(full.ripples), len(calm.ripples))
	}
	if a, b := full.flashes[0].share, calm.flashes[0].share; b >= a {
		t.Errorf("the calm flash is %v strong, the full one %v", b, a)
	}
	a, b := of(full.Pieces(), kindDebris), of(calm.Pieces(), kindDebris)
	if len(b) == 0 || len(b) > len(a)*6/10 {
		t.Errorf("%d cubes, calm %d: want half", len(a), len(b))
	}
	for i := range calm.parts[poolDebris] {
		if p := calm.parts[poolDebris][i]; p.spin != 0 || len(p.bounces) != 0 {
			t.Fatal("a calm cube spins or hops")
		}
	}
}

func ringSizes(e *Effects) (out []float64) {
	for _, m := range e.Motes() {
		if m.Kind == kindRingWave {
			out = append(out, m.Size)
		}
	}
	return out
}

// Each ground answers in its own way, in its own colour: never gold.
func TestEachGroundAnswersInItsOwnWay(t *testing.T) {
	type answer struct {
		n            int
		size, up     float64
		bounces      int
		red, g, blue float64
	}
	throw := func(b world.BlockID) (a answer) {
		e := Effects{Ground: func(x, y, z float64) world.BlockID { return b }}
		e.Track(AbilityKey{"spin_slash", 5}, Anchor{At: [3]float64{0, 8, 0}, Radius: 4})
		want := atlas.Average(b.Tile(world.FaceTop))
		for _, p := range e.parts[poolDebris] {
			a.n++
			a.size += p.size[0]
			a.up += p.vel[1]
			a.bounces = len(p.bounces)
			for _, c := range [][2]uint8{{p.colour.R, want.R}, {p.colour.G, want.G}, {p.colour.B, want.B}} {
				if d := math.Abs(float64(c[0]) - float64(c[1])); d > 0.09*255 {
					t.Fatalf("%v: a cube of %v, not the ground's %v", b, p.colour, want)
				}
			}
			if math.Hypot(p.pos[0], p.pos[2]) > 4+1e-9 {
				t.Fatalf("%v: a cube starts outside the circle", b)
			}
		}
		a.size /= float64(a.n)
		a.up /= float64(a.n)
		return a
	}
	grass, stone, sand, wood, mud, keep := throw(world.Grass), throw(world.Stone), throw(world.Sand), throw(world.Planks), throw(world.Dirt), throw(world.Flagstone)
	if !(sand.n > grass.n && grass.n > stone.n) {
		t.Errorf("cubes: sand %d, grass %d, stone %d; want many, middle, few", sand.n, grass.n, stone.n)
	}
	if !(stone.size > grass.size && grass.size > sand.size) || !(wood.size > stone.size) {
		t.Errorf("sizes: planks %v, stone %v, grass %v, sand %v", wood.size, stone.size, grass.size, sand.size)
	}
	if !(grass.up > stone.up && stone.up > sand.up) {
		t.Errorf("rise: grass %v, stone %v, sand %v", grass.up, stone.up, sand.up)
	}
	if stone.bounces != 2 || mud.bounces != 0 {
		t.Errorf("stone hops %d times and mud %d; want 2 and 0", stone.bounces, mud.bounces)
	}
	if keep.n != stone.n {
		t.Errorf("the Keep's flagstones throw %d, stone %d", keep.n, stone.n)
	}
	var none Effects
	none.Track(AbilityKey{"spin_slash", 5}, Anchor{Radius: 4})
	if len(none.parts[poolDebris]) != 0 {
		t.Error("cubes with no ground known")
	}
}

// Low keeps a third of the cubes, and an enemy's telegraph thins them.
func TestSkillCubesKeepToTheQualityAndTheDanger(t *testing.T) {
	t.Cleanup(func() { SetQuality(High) })
	throw := func(q Quality, level int, danger bool) int {
		SetQuality(q)
		e := Effects{Ground: func(x, y, z float64) world.BlockID { return world.Grass }}
		if danger {
			e.Danger = func(x, z float64) bool { return true }
		}
		e.Track(AbilityKey{"spin_slash", 5}, Anchor{Radius: 4, Level: level})
		return len(e.parts[poolDebris])
	}
	high, low, off := throw(High, 1, false), throw(Low, 1, false), throw(EffectsOff, 1, false)
	if off != 0 || low*4 < high || low*2 > high {
		t.Errorf("cubes: high %d, low %d, off %d", high, low, off)
	}
	if ten := throw(High, 10, false); ten <= high || ten > 100 {
		t.Errorf("level 10 throws %d cubes, level 1 %d", ten, high)
	}
	if in := throw(High, 1, true); in >= high {
		t.Errorf("%d cubes in a telegraph, %d outside", in, high)
	}
}
