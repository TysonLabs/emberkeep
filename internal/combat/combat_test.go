package combat

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/pose"
)

func TestTheFirstWeapon(t *testing.T) {
	w := SwordAndShield
	if w.Basic.Act != pose.Slash || w.Basic.Wait != 0 {
		t.Errorf("the basic attack is %+v", w.Basic)
	}
	if len(w.Skills) < 1 || w.Skills[0].Act != pose.Slam || !(w.Skills[0].Wait > 0) {
		t.Fatalf("the skills are %+v", w.Skills)
	}
	for _, s := range append([]Skill{w.Basic}, w.Skills...) {
		// An around hit or a raised shield (#371) needs no reach of its clip.
		if s.Name == "" || s.Note == "" || !(s.Act.Reach > 0 || s.Around > 0 || s.Guard != nil) {
			t.Errorf("%q has no name, no note or no reach", s.Name)
		}
		// A wait shorter than the blow would let a skill be aimed before
		// the body can start it again.
		if s.Wait != 0 && s.Wait < s.Act.Length() {
			t.Errorf("%s waits %v s, and its blow takes %v s", s.Name, s.Wait, s.Act.Length())
		}
	}
	// The slam is the shield's: the left arm, and no longer with a longer
	// sword. (Design's re-pose holds the sword arm back too, so the slam
	// takes over both arms.)
	if s := pose.Slam; !s.Arms[1] || s.Armed || s.ReachWith(5) != s.Reach {
		t.Errorf("the slam is %+v", s)
	}
}

func TestAClickWithNothingAimedIsTheBasicAttack(t *testing.T) {
	var f Fighter
	if f.Click(true) != nil || f.Aim(1) || f.Weapon() != nil {
		t.Error("a fighter with no weapon did something")
	}
	if left, share := f.Waiting(1); left != 0 || share != 0 {
		t.Error("a fighter with no weapon waits")
	}
	f.Advance(1)
	f.PutAway()

	f.Hold(SwordAndShield)
	if got := f.Click(true); got == nil || got.Name != "Swing" {
		t.Fatalf("a click gave %+v", got)
	}
	// The basic attack never waits: only the body's own blow holds it back.
	if got := f.Click(true); got == nil || got.Name != "Swing" {
		t.Errorf("a second click gave %+v", got)
	}
	if f.Click(false) != nil {
		t.Error("a blow started while the body could not")
	}
}

func TestASkillIsAimedThenConfirmed(t *testing.T) {
	var f Fighter
	f.Hold(SwordAndShield)
	// Spin Slash (2) is used at once, with no aim (#371).
	for _, n := range []int{0, -1, 2, 99} {
		if f.Aim(n) {
			t.Errorf("skill %d was aimed", n)
		}
	}
	if s, n := f.Aimed(); s != nil || n != 0 {
		t.Fatal("something is aimed at the start")
	}
	if !f.Aim(1) {
		t.Fatal("the slam was not aimed")
	}
	if s, n := f.Aimed(); s == nil || s.Name != "Shield Slam" || n != 1 {
		t.Fatalf("aimed: %+v, %d", s, n)
	}
	// A click while the body is busy starts nothing and keeps the aim.
	if f.Click(false) != nil {
		t.Error("a blow started while the body could not")
	}
	if _, n := f.Aimed(); n != 1 {
		t.Error("the aim was lost by a click that started nothing")
	}
	if left, _ := f.Waiting(1); left != 0 {
		t.Error("a skill that was not used waits")
	}
	// The key again puts it away; so does PutAway.
	if f.Aim(1) {
		t.Error("the key again did not put the skill away")
	}
	if _, n := f.Aimed(); n != 0 {
		t.Error("the skill is still aimed")
	}
	f.Aim(1)
	f.PutAway()
	if got := f.Click(true); got.Name != "Swing" {
		t.Errorf("after putting the skill away a click gave %s", got.Name)
	}
	// A click confirms.
	f.Aim(1)
	got := f.Click(true)
	if got == nil || got.Name != "Shield Slam" {
		t.Fatalf("the click gave %+v", got)
	}
	if _, n := f.Aimed(); n != 0 {
		t.Error("the skill is still aimed after it was used")
	}
	// The next click is the basic attack again.
	if got := f.Click(true); got.Name != "Swing" {
		t.Errorf("the click after a skill gave %s", got.Name)
	}
}

func TestASkillWaitsAfterItIsUsed(t *testing.T) {
	var f Fighter
	f.Hold(SwordAndShield)
	whole := SwordAndShield.Skills[0].Wait
	f.Aim(1)
	f.Click(true)
	if left, share := f.Waiting(1); left != whole || share != 1 {
		t.Fatalf("just used: %v s, %v", left, share)
	}
	if f.Aim(1) {
		t.Error("a skill that waits was aimed")
	}
	f.Advance(whole / 4)
	if left, share := f.Waiting(1); math.Abs(left-whole*3/4) > 1e-9 || math.Abs(share-0.75) > 1e-9 {
		t.Errorf("a quarter through: %v s, %v", left, share)
	}
	for _, dt := range []float64{0, -3, math.NaN()} {
		f.Advance(dt)
	}
	if left, _ := f.Waiting(1); math.Abs(left-whole*3/4) > 1e-9 {
		t.Errorf("time that is no time changed the wait to %v", left)
	}
	f.Advance(whole)
	if left, share := f.Waiting(1); left != 0 || share != 0 {
		t.Errorf("after the wait: %v s, %v", left, share)
	}
	if !f.Aim(1) {
		t.Error("the skill was not aimed after its wait")
	}
	// A new weapon starts with nothing aimed and nothing waiting.
	f.Click(true)
	f.Hold(SwordAndShield)
	if left, _ := f.Waiting(1); left != 0 {
		t.Error("a weapon just taken up waits")
	}
	if left, share := f.Waiting(7); left != 0 || share != 0 {
		t.Error("a skill the weapon does not have waits")
	}
}

func TestTurn(t *testing.T) {
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }
	for _, c := range []struct {
		yaw, f, r, dx, dz float64
	}{
		{0, 1, 0, 1, 0}, {0, 0, 1, 0, 1}, {math.Pi / 2, 1, 0, 0, 1}, {math.Pi / 2, 0, 1, -1, 0}, {math.Pi, 2, 0, -2, 0},
	} {
		if dx, dz := Turn(c.yaw, c.f, c.r); !near(dx, c.dx) || !near(dz, c.dz) {
			t.Errorf("Turn(%v, %v, %v) = %v, %v", c.yaw, c.f, c.r, dx, dz)
		}
	}
	// It is the other way round from what a hit is judged in.
	yaw, dx, dz := 0.7, 1.3, -2.1
	sin, cos := math.Sincos(yaw)
	bx, bz := Turn(yaw, dx*cos+dz*sin, -dx*sin+dz*cos)
	if !near(bx, dx) || !near(bz, dz) {
		t.Errorf("there and back gave %v, %v", bx, bz)
	}
}

func TestTheGroundABlowCovers(t *testing.T) {
	const step = 0.5
	in := func(cells [][2]float64, x, z float64) bool {
		for _, c := range cells {
			if x >= c[0] && x < c[0]+step && z >= c[1] && z < c[1]+step {
				return true
			}
		}
		return false
	}
	// Facing +X from the middle of a square, with a quarter turn each side.
	shape := &pose.Action{Arc: math.Pi / 4}
	cells := Cover(10.25, 20.25, 0, shape, 3, step)
	if len(cells) == 0 {
		t.Fatal("nothing is covered")
	}
	for _, c := range []struct {
		name string
		x, z float64
		want bool
	}{
		{"just in front", 11.25, 20.25, true}, {"at the end of the reach", 13.1, 20.25, true},
		{"past the reach", 13.8, 20.25, false}, {"behind", 9.25, 20.25, false},
		{"inside the arc", 12.25, 21.75, true}, {"outside the arc", 10.75, 22.25, false},
		{"to the other side", 12.25, 18.75, true},
	} {
		if got := in(cells, c.x, c.z); got != c.want {
			t.Errorf("%s: covered %v, want %v", c.name, got, c.want)
		}
	}
	// Every square's middle is where a hit is judged to land, and no
	// square is given twice.
	seen := map[[2]float64]bool{}
	for _, c := range cells {
		if seen[c] {
			t.Errorf("the square %v is given twice", c)
		}
		seen[c] = true
		if !shape.Hits(3, c[0]+step/2-10.25, c[1]+step/2-20.25) {
			t.Errorf("the square %v is covered, and a hit at its middle would miss", c)
		}
	}
	// The area is that of the slice, to within the squares on its edge.
	want := (math.Pi / 4) * 3 * 3 // half the angle both sides, times r squared
	if got := float64(len(cells)) * step * step; math.Abs(got-want) > 0.2*want {
		t.Errorf("the squares cover %v, and the slice is %v", got, want)
	}
	// Turned round, it covers the other side.
	back := Cover(10.25, 20.25, math.Pi, shape, 3, step)
	if !in(back, 9.25, 20.25) || in(back, 11.25, 20.25) {
		t.Error("a blow turned round covers the wrong side")
	}
	// What is no shape covers nothing, and a huge one is refused.
	for _, c := range [][3]float64{{0, 1, step}, {3, 0, step}, {3, 1, 0}, {-1, 1, step}, {math.NaN(), 1, step}, {1e9, 1, step}} {
		if got := Cover(0, 0, 0, &pose.Action{Arc: c[1]}, c[0], c[2]); got != nil {
			t.Errorf("Cover(reach %v, arc %v, step %v) gave %d squares", c[0], c[1], c[2], len(got))
		}
	}
	if Cover(0, 0, 0, nil, 3, step) != nil || Cover(0, 0, 0, &pose.Action{Wide: 3}, 1e9, step) != nil {
		t.Error("no shape, or a huge rectangle, covered ground")
	}
}

func TestTheGroundASlamCovers(t *testing.T) {
	const step = 0.5
	reach := SwordAndShield.Reach(&SwordAndShield.Skills[0])
	// From the corner of a square, facing +X: 12 squares long and 6 wide.
	cells := Cover(10, 20, 0, pose.Slam, reach, step)
	if len(cells) != 12*6 {
		t.Fatalf("the slam covers %d squares, want %d", len(cells), 12*6)
	}
	set := map[[2]float64]bool{}
	cols, rows := map[float64]bool{}, map[float64]bool{}
	for _, c := range cells {
		set[c] = true
		cols[c[0]], rows[c[1]] = true, true
		if c[0] < 10 || c[0]+step > 16 || c[1] < 18.5 || c[1]+step > 21.5 {
			t.Errorf("the square %v is outside the strip", c)
		}
	}
	if len(set) != 72 || len(cols) != 12 || len(rows) != 6 {
		t.Errorf("%d squares in %d columns and %d rows", len(set), len(cols), len(rows))
	}
	// Symmetric about the facing line, z = 20.
	for c := range set {
		if !set[[2]float64{c[0], 40 - c[1] - step}] {
			t.Errorf("the square %v has no twin across the facing line", c)
		}
	}
	// Facing +Z, the strip turns with the body: 6 wide in x, 12 long in z.
	turned := Cover(10, 20, math.Pi/2, pose.Slam, reach, step)
	cols, rows = map[float64]bool{}, map[float64]bool{}
	for _, c := range turned {
		cols[c[0]], rows[c[1]] = true, true
	}
	if len(turned) != 72 || len(cols) != 6 || len(rows) != 12 {
		t.Errorf("facing +Z: %d squares in %d columns and %d rows", len(turned), len(cols), len(rows))
	}
	// At a slant, the squares cover about the strip's 18 square blocks,
	// and every one is in it.
	slant := Cover(10.3, 20.1, 0.6, pose.Slam, reach, step)
	if got := float64(len(slant)) * step * step; math.Abs(got-18) > 0.15*18 {
		t.Errorf("at a slant the squares cover %v, and the strip is 18", got)
	}
	for _, c := range slant {
		dx, dz := c[0]+step/2-10.3, c[1]+step/2-20.1
		sin, cos := math.Sincos(0.6)
		if !pose.Slam.Hits(reach, dx*cos+dz*sin, -dx*sin+dz*cos) {
			t.Errorf("the square %v is covered, and a hit at its middle would miss", c)
		}
	}
}

func TestPickAndUse(t *testing.T) {
	w := SwordAndShield
	if w.Pick(0) != &w.Basic || w.Pick(1) != &w.Skills[0] || w.Pick(len(w.Skills)+1) != nil || w.Pick(-1) != nil {
		t.Error("a skill is not picked by its place")
	}
	var none *Weapon
	if none.Pick(0) != nil {
		t.Error("no weapon has a skill")
	}
	if got, want := w.Reach(&w.Basic), pose.Slash.Reach+w.Length; got != want || got != 4.5 {
		t.Errorf("the sword reaches %v, want %v and 4.5", got, want)
	}
	if got := w.Reach(&w.Skills[0]); got != pose.Slam.Reach || got != 6 {
		t.Errorf("the slam reaches %v, and the sword adds nothing to it", got)
	}
	for _, s := range append([]Skill{w.Basic}, w.Skills...) {
		if s.Harm <= 0 && s.Guard == nil { // Raise Shield harms nothing (#371)
			t.Errorf("%s does no harm", s.Name)
		}
	}
	var f Fighter
	f.Hold(w)
	if s, n := f.Use(true); s != &w.Basic || n != 0 {
		t.Errorf("with nothing aimed: %v, %d", s, n)
	}
	f.Aim(1)
	if s, n := f.Use(false); s != nil || n != 0 {
		t.Errorf("a body that is not free: %v, %d", s, n)
	}
	if s, n := f.Use(true); s != &w.Skills[0] || n != 1 {
		t.Errorf("with the slam aimed: %v, %d", s, n)
	}
}

func TestWhatABlowLandsOn(t *testing.T) {
	from := [3]float64{100, 20, 100}
	act := pose.Slash
	reach := SwordAndShield.Reach(&SwordAndShield.Basic) // 4.5, 65 degrees to each side
	for _, c := range []struct {
		name  string
		yaw   float64
		to    [3]float64
		girth float64
		want  bool
	}{
		{"in front", 0, [3]float64{102, 20, 100}, 0.5, true},
		{"where the old swing fell short", 0, [3]float64{103.8, 20, 100}, 0.5, true},
		{"behind", 0, [3]float64{98, 20, 100}, 0.5, false},
		{"turned to face it", math.Pi, [3]float64{98, 20, 100}, 0.5, true},
		{"just past the reach, and wide enough to be touched", 0, [3]float64{104.9, 20, 100}, 0.5, true},
		{"past the reach", 0, [3]float64{105.1, 20, 100}, 0.5, false},
		{"a thin thing just past the reach", 0, [3]float64{104.6, 20, 100}, 0, false},
		{"to the side, inside the arc", 0, [3]float64{101.5, 20, 102}, 0.3, true},
		{"to the side, out of the arc", 0, [3]float64{100.5, 20, 102}, 0.3, false},
		{"standing in it", 0, [3]float64{99.8, 20, 100.1}, 0.5, true},
		{"a step up", 0, [3]float64{102, 21, 100}, 0.5, true},
		{"a floor above", 0, [3]float64{102, 20 + Tall + 0.1, 100}, 0.5, false},
		{"a floor below", 0, [3]float64{102, 20 - Tall - 0.1, 100}, 0.5, false},
	} {
		if got := Lands(act, reach, from, c.yaw, c.to, c.girth); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
	if Lands(nil, reach, from, 0, from, 1) || Lands(act, 0, from, 0, from, 1) || Lands(act, reach, from, 0, from, math.NaN()) {
		t.Error("what is no blow landed")
	}
}

func TestWhatASlamLandsOn(t *testing.T) {
	from := [3]float64{100, 20, 100}
	act := pose.Slam
	reach := SwordAndShield.Reach(&SwordAndShield.Skills[0]) // a strip 6 long and 3 wide
	const girth = 0.6                                        // the dummy's
	for _, c := range []struct {
		name  string
		yaw   float64
		to    [3]float64
		girth float64
		want  bool
	}{
		{"in front", 0, [3]float64{103, 20, 100}, girth, true},
		{"where the old cone fell short", 0, [3]float64{105.5, 20, 100}, girth, true},
		{"its middle just past the right side, within girth", 0, [3]float64{103, 20, 102.0}, girth, true},
		{"its middle past the right side, beyond girth", 0, [3]float64{103, 20, 102.2}, girth, false},
		{"its middle just past the left side, within girth", 0, [3]float64{103, 20, 98.0}, girth, true},
		{"its middle past the left side, beyond girth", 0, [3]float64{103, 20, 97.8}, girth, false},
		{"its middle just past the end, within girth", 0, [3]float64{106.5, 20, 100}, girth, true},
		{"its middle past the end, beyond girth", 0, [3]float64{106.7, 20, 100}, girth, false},
		{"by the far corner, within girth", 0, [3]float64{106.4, 20, 101.9}, girth, true},
		{"by the far corner, beyond girth", 0, [3]float64{106.5, 20, 102.0}, girth, false},
		{"a thin thing on the side", 0, [3]float64{103, 20, 101.5}, 0, true},
		{"a thin thing just past the side", 0, [3]float64{103, 20, 101.51}, 0, false},
		{"behind the body", 0, [3]float64{98.5, 20, 100}, girth, false},
		{"behind the body, to one side", 0, [3]float64{99.3, 20, 101}, girth, false},
		{"beside the body, where the swing would reach", 0, [3]float64{101, 20, 102.5}, girth, false},
		{"standing in it", 0, [3]float64{99.8, 20, 100.1}, girth, true},
		{"turned to face +Z", math.Pi / 2, [3]float64{100, 20, 105}, girth, true},
		{"turned away to +Z", math.Pi / 2, [3]float64{105, 20, 100}, girth, false},
		{"a step up", 0, [3]float64{103, 21, 100}, girth, true},
		{"a floor above", 0, [3]float64{103, 20 + Tall + 0.1, 100}, girth, false},
		{"a floor below", 0, [3]float64{103, 20 - Tall - 0.1, 100}, girth, false},
	} {
		if got := Lands(act, reach, from, c.yaw, c.to, c.girth); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
	if Lands(act, 0, from, 0, [3]float64{103, 20, 100}, girth) || Lands(act, reach, from, 0, [3]float64{103, 20, 100}, math.NaN()) {
		t.Error("a slam with no reach or no girth landed")
	}
}

// A skill whose blow a dodge roll cancelled costs no wait (#202).
func TestACancelledSkillCostsNoWait(t *testing.T) {
	var f Fighter
	f.Hold(SwordAndShield)
	f.Aim(1)
	if s, n := f.Use(true); s == nil || n != 1 {
		t.Fatal("the slam did not start")
	}
	if left, _ := f.Waiting(1); !(left > 0) {
		t.Fatal("the slam does not wait")
	}
	f.Refund(1)
	if left, _ := f.Waiting(1); left != 0 || !f.Aim(1) {
		t.Errorf("after the refund the slam waits %v s", left)
	}
	f.Refund(0) // no skill: nothing
	f.Refund(9)
	var none Fighter
	none.Refund(1)
}

// The blows keep design's timing with the melee v2 clips (#232): at 60
// frames a second the Swing's hit lands at 332 ms and the body is back
// in Ready at 660 ms, and the Shield slam's hit lands at 362 ms and it
// ends at 800 ms. The server's hit moment (Act.HitTime) and the game's
// (Act.Lands, frame by frame) come from the same clip, so they are the
// same. Damage, reach, shape and the slam's wait do not change.
func TestTheBlowsKeepTheirTiming(t *testing.T) {
	const frame = 1.0 / 60
	for _, c := range []struct {
		skill        *Skill
		hitMs, endMs float64
		harm         int
		reach, wait  float64
	}{
		{&SwordAndShield.Basic, 332, 660, 10, 4.5, 0},
		{&SwordAndShield.Skills[0], 362, 800, 25, 6, 6},
	} {
		a := c.skill.Act
		if got := a.HitTime() * 1000; math.Abs(got-c.hitMs) > 1e-9 {
			t.Errorf("%s: the hit is at %v ms, want %v", c.skill.Name, got, c.hitMs)
		}
		if got := a.Length() * 1000; math.Abs(got-c.endMs) > 1e-9 {
			t.Errorf("%s: it ends at %v ms, want %v", c.skill.Name, got, c.endMs)
		}
		if c.skill.Harm != c.harm || math.Abs(SwordAndShield.Reach(c.skill)-c.reach) > 1e-9 || c.skill.Wait != c.wait {
			t.Errorf("%s: harm %d, reach %v, wait %v", c.skill.Name, c.skill.Harm, SwordAndShield.Reach(c.skill), c.skill.Wait)
		}
		// The game steps its animator a frame at a time: the hit lands
		// once, in the first frame at or after the hit moment, and the
		// action is over in the first frame at or after its end.
		var an pose.Animator
		in := pose.Input{Ground: true, Ready: true}
		if !an.Start(a) {
			t.Fatalf("%s does not start", c.skill.Name)
		}
		lands, landed, ended := 0, -1, -1
		for f := 1; f <= 60 && ended < 0; f++ {
			_, _, _, was := an.Acting()
			an.Advance(in, frame)
			act, _, _, now := an.Acting()
			if act == nil {
				ended = f
				now = a.Length()
			}
			if a.Lands(was, now) {
				lands++
				landed = f
			}
		}
		if want := int(math.Ceil(c.hitMs / 1000 / frame)); lands != 1 || landed != want {
			t.Errorf("%s: the hit landed %d times, in frame %d; want once, in frame %d", c.skill.Name, lands, landed, want)
		}
		if want := int(math.Ceil(c.endMs/1000/frame - 1e-9)); ended != want {
			t.Errorf("%s: over in frame %d, want %d", c.skill.Name, ended, want)
		}
	}
}
