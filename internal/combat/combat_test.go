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
	if len(w.Skills) != 1 || w.Skills[0].Act != pose.Slam || !(w.Skills[0].Wait > 0) {
		t.Fatalf("the skills are %+v", w.Skills)
	}
	for _, s := range append([]Skill{w.Basic}, w.Skills...) {
		if s.Name == "" || s.Note == "" || !(s.Act.Reach > 0) {
			t.Errorf("%q has no name, no note or no reach", s.Name)
		}
		// A wait shorter than the blow would let a skill be aimed before
		// the body can start it again.
		if s.Wait != 0 && s.Wait < s.Act.Length() {
			t.Errorf("%s waits %v s, and its blow takes %v s", s.Name, s.Wait, s.Act.Length())
		}
	}
	// The slam is the shield's: the left arm, and no longer with a longer sword.
	if s := pose.Slam; s.Arms != [2]bool{false, true} || s.Armed || s.ReachWith(5) != s.Reach {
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
	if s, n := f.Aimed(); s == nil || s.Name != "Shield slam" || n != 1 {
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
	if got == nil || got.Name != "Shield slam" {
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
	cells := Cover(10.25, 20.25, 0, 3, math.Pi/4, step)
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
	shape := pose.Action{Arc: math.Pi / 4}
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
	back := Cover(10.25, 20.25, math.Pi, 3, math.Pi/4, step)
	if !in(back, 9.25, 20.25) || in(back, 11.25, 20.25) {
		t.Error("a blow turned round covers the wrong side")
	}
	// What is no shape covers nothing, and a huge one is refused.
	for _, c := range [][3]float64{{0, 1, step}, {3, 0, step}, {3, 1, 0}, {-1, 1, step}, {math.NaN(), 1, step}, {1e9, 1, step}} {
		if got := Cover(0, 0, 0, c[0], c[1], c[2]); got != nil {
			t.Errorf("Cover(reach %v, arc %v, step %v) gave %d squares", c[0], c[1], c[2], len(got))
		}
	}
}

func TestPickAndUse(t *testing.T) {
	w := SwordAndShield
	if w.Pick(0) != &w.Basic || w.Pick(1) != &w.Skills[0] || w.Pick(2) != nil || w.Pick(-1) != nil {
		t.Error("a skill is not picked by its place")
	}
	var none *Weapon
	if none.Pick(0) != nil {
		t.Error("no weapon has a skill")
	}
	if got, want := w.Reach(&w.Basic), pose.Slash.Reach+w.Length; got != want {
		t.Errorf("the sword reaches %v, want %v", got, want)
	}
	if got := w.Reach(&w.Skills[0]); got != pose.Slam.Reach {
		t.Errorf("the slam reaches %v, and the sword adds nothing to it", got)
	}
	for _, s := range append([]Skill{w.Basic}, w.Skills...) {
		if s.Harm <= 0 {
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
	const reach = 3.0
	act := pose.Slam // 0.8 to each side
	for _, c := range []struct {
		name  string
		yaw   float64
		to    [3]float64
		girth float64
		want  bool
	}{
		{"in front", 0, [3]float64{102, 20, 100}, 0.5, true},
		{"behind", 0, [3]float64{98, 20, 100}, 0.5, false},
		{"turned to face it", math.Pi, [3]float64{98, 20, 100}, 0.5, true},
		{"just past the reach, and wide enough to be touched", 0, [3]float64{103.4, 20, 100}, 0.5, true},
		{"past the reach", 0, [3]float64{103.6, 20, 100}, 0.5, false},
		{"a thin thing just past the reach", 0, [3]float64{103.1, 20, 100}, 0, false},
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
