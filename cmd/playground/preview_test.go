package main

import (
	"fmt"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/world"
)

var onGrass = preview{on: true, block: world.Grass}

// Every blow of the sword and shield reaches the dummy, so each shows its
// hit on it; the basic attack lands light and a skill heavy, and a skill
// is felt in the ground too, as the game's slam is.
func TestEveryBlowReachesTheDummyAndLandsAsTheGameFeelsIt(t *testing.T) {
	basic := combat.SwordAndShield.Basic.Act
	if k := onGrass.kicks(basic); len(k) != 1 || k[0] != impact.Light {
		t.Errorf("the basic attack lands as %v, want light on the dummy", k)
	}
	for _, s := range combat.SwordAndShield.Skills {
		if s.Act == basic || s.Act.Reach == 0 {
			// A stand-in clip (#371): the preview shows clips, and this one
			// is the basic attack's, or the block's, which reaches nothing
			// (Raise Shield and Shield Bang until S5).
			continue
		}
		if k := onGrass.kicks(s.Act); len(k) != 2 || k[0] != impact.Ground || k[1] != impact.Heavy {
			t.Errorf("%s lands as %v, want the ground then heavy on the dummy", s.Name, k)
		}
	}
	for name, m := range pose.Motions {
		if a := m.Act; a != nil && a.Reach > 0 && !onGrass.reaches(a) {
			t.Errorf("%s does not reach the dummy", name)
		}
	}
}

// With the preview the body holds at the hit for as long as the game
// holds it, and everything after the hit comes that much later; with
// Reduced motion nothing holds.
func TestTheBodyHoldsAtTheHitAsInTheGame(t *testing.T) {
	m := pose.Motions["slash"]
	a := m.Act
	plain := newClip(m, pose.Standard)
	held := newClipWith(m, pose.Standard, onGrass)
	hold := impact.Feels[impact.Light].Hold
	if got := held.fx.hold(a); got != hold {
		t.Fatalf("the slash holds %v s, want the light hold %v s", got, hold)
	}
	hit := a.HitTime()
	if !samePose(poseAt(held, hit), poseAt(plain, hit)) {
		t.Error("up to the hit, the preview changed the pose")
	}
	// The hit lands in a tick; the body ends that tick, as the game's frame
	// does, and holds there.
	tickEnd := math.Ceil(hit/tick-nearly) * tick
	for _, mid := range []float64{tickEnd, hit + hold/2, hit + hold - tick} {
		if !samePose(poseAt(held, mid), poseAt(plain, tickEnd)) {
			t.Errorf("at %.4f s, while the body holds, it is not where the hit landed", mid)
		}
	}
	after := hit + hold + 0.1
	if !samePose(poseAt(held, after), poseAt(plain, after-hold)) {
		t.Error("after the hold, the body is not that much behind")
	}
	if ph, _ := held.phaseAt(a.Length() + hold/2); ph == "rest" {
		t.Error("the end of the action came before the hold was made up")
	}
	ends := held.phaseEnds()
	if ends != [3]float64{a.WindUp, a.WindUp + a.Strike + hold, a.Length() + hold} {
		t.Errorf("the time bar's phase ends are %v", ends)
	}
	calm := newClipWith(m, pose.Standard, preview{on: true, reduced: true, block: world.Grass})
	if !samePose(poseAt(calm, after), poseAt(plain, after)) {
		t.Error("with Reduced motion the body held")
	}
}

func TestTheDocsGiveTheGamesHoldTimes(t *testing.T) {
	doc, err := os.ReadFile("../../docs/playground.md")
	if err != nil {
		t.Fatal(err)
	}
	want := fmt.Sprintf("(%.2f s light, %.2f s heavy)", impact.Feels[impact.Light].Hold, impact.Feels[impact.Heavy].Hold)
	if !strings.Contains(string(doc), want) {
		t.Errorf("the playground guide does not give the game's hold times %s", want)
	}
}

// The hit's look comes on the hit's frame: the dummy is struck and dust
// is thrown up, and before the hit there is none. A slam throws up the
// ground too, in the ground's colour; with Reduced motion there is no
// shake, but the debris is thrown up all the same.
func TestTheHitIsSeenOnItsFrame(t *testing.T) {
	for _, name := range []string{"slash", "slam"} {
		c := newClipWith(pose.Motions[name], pose.Standard, onGrass)
		hit := c.m.Act.HitTime()
		before := c.at(hit - 2*tick)
		if before.struck != neverStruck {
			t.Errorf("%s: the dummy was struck before the hit", name)
		}
		if p, u, f := before.thrown.Counts(); p+u+f != 0 {
			t.Errorf("%s: something was thrown up before the hit", name)
		}
		on := c.at(hit + tick)
		if on.struck > 2*tick {
			t.Errorf("%s: the dummy was not struck on the hit's frame (%v s ago)", name, on.struck)
		}
		pieces, puffs, _ := on.thrown.Counts()
		if puffs == 0 {
			t.Errorf("%s: no dust on the hit", name)
		}
		if name == "slam" {
			if pieces == 0 {
				t.Error("the slam threw up no ground")
			}
			want := groundColour(world.Grass)
			for _, pc := range on.thrown.Pieces() {
				if pc.Kind != "debris" {
					continue
				}
				col := pc.Colour
				got := [3]float32{float32(col.R) / 255, float32(col.G) / 255, float32(col.B) / 255}
				if math.Abs(float64(got[0]-want[0])) > 0.25 || math.Abs(float64(got[1]-want[1])) > 0.25 {
					t.Errorf("a piece of grass is %v, the grass is %v", col, want)
					break
				}
			}
			if side, up := on.felt.Sway(fieldOfView); side == 0 && up == 0 {
				t.Error("the slam did not shake the view")
			}
			calm := newClipWith(pose.Motions[name], pose.Standard, preview{on: true, reduced: true, block: world.Grass}).at(hit + tick)
			if side, up := calm.felt.Sway(fieldOfView); side != 0 || up != 0 {
				t.Error("with Reduced motion the view shook")
			}
			if p, _, _ := calm.thrown.Counts(); p == 0 {
				t.Error("with Reduced motion the ground was not thrown up")
			}
		}
	}
}

// The preview draws in the game's order: the cracks and the flash before
// the translucent ground shape, or they fail the depth test and
// disappear; what is thrown up after it; an enemy's telegraph last, over
// everything (spec section 4).
func TestThePreviewDrawsTheLayersInTheGamesOrder(t *testing.T) {
	var order []string
	note := func(s string) func() { return func() { order = append(order, s) } }
	drawPreviewLayers(note("cracks"), note("flash"), note("shape"), note("thrown"), note("telegraph"))
	if strings.Join(order, ",") != "cracks,flash,shape,thrown,telegraph" {
		t.Errorf("the preview drew %v", order)
	}
}

// A moment of the preview is the same however it is reached: played on,
// gone back to, or jumped to.
func TestThePreviewIsTheSameHoweverItIsReached(t *testing.T) {
	m := pose.Motions["slam"]
	c := newClipWith(m, pose.Standard, onGrass)
	t1 := m.Act.HitTime() + 0.05
	c.at(t1 + 1.7) // on past it, then back
	back := c.at(t1).clone()
	fresh := newClipWith(m, pose.Standard, onGrass).at(t1)
	bp, bu, bf := back.thrown.Counts()
	fp, fu, ff := fresh.thrown.Counts()
	if bp != fp || bu != fu || bf != ff || back.struck != fresh.struck || back.felt != fresh.felt {
		t.Errorf("going back gives %d %d %d, coming fresh %d %d %d", bp, bu, bf, fp, fu, ff)
	}
	if !samePose(back.anim.Pose(), fresh.anim.Pose()) {
		t.Error("going back gives another pose")
	}
}

// -at takes the marks by name and times in ms, and says no to the rest.
func TestAtTakesMarksByNameAndTimesInMs(t *testing.T) {
	m := pose.Motions["slash"]
	a := m.Act
	c := newClipWith(m, pose.Standard, onGrass)
	hold := c.fx.hold(a)
	for asked, want := range map[string]float64{
		"start": 0, "windup": a.WindUp, " Hit ": a.HitTime(), "strike": a.WindUp + a.Strike + hold,
		"end": a.Length() + hold, "250": 0.25, "0": 0,
	} {
		got, _, err := c.timeNamed(asked)
		if err != nil || math.Abs(got-want) > 1e-12 {
			t.Errorf("-at %q gives %v (%v), want %v", asked, got, err, want)
		}
	}
	for _, bad := range []string{"", "middle", "-5", "1e3", "99999", "12ms"} {
		if _, _, err := c.timeNamed(bad); err == nil {
			t.Errorf("-at %q was taken", bad)
		}
	}
	stand := newClip(pose.Motions["stand"], pose.Standard)
	if _, _, err := stand.timeNamed("hit"); err == nil || !strings.Contains(err.Error(), "not an action") {
		t.Errorf("-at hit on standing gave %v", err)
	}
}

// A sheet of moments picked with -at labels each with its time and part,
// and HIT on the hit.
func TestASheetOfPickedMoments(t *testing.T) {
	r := request{kind: "motion", motion: "slash", angle: 90, item: -1, at: []string{"start", "hit", "strike"}, fx: onGrass}
	cells, title, err := r.cells([]string{"Wayfarer"}, nil, pose.Standard)
	if err != nil {
		t.Fatal(err)
	}
	if len(cells) != 3 || !strings.Contains(title, "slash at start, hit, strike") || !strings.Contains(title, "grass") {
		t.Fatalf("%d cells, title %q", len(cells), title)
	}
	if !cells[1].hit || !strings.Contains(cells[1].label, "HIT") || cells[0].hit || cells[2].hit {
		t.Errorf("labels %q, %q, %q", cells[0].label, cells[1].label, cells[2].label)
	}
	if cells[1].mo == nil || cells[1].mo.struck > 2*tick {
		t.Error("the hit's cell does not show the dummy struck")
	}
	r.fx, r.at = onGrass, nil
	if _, _, err := r.cells([]string{"Wayfarer"}, nil, pose.Standard); err == nil {
		t.Error("-effects without -at made a sheet")
	}
}

// The preview lights the stage as the game lights the land: the slam from
// the middle of its shape, at its peak just after the hit and gone 120 ms
// later; the swing from the dummy.
func TestTheHitLightsTheStage(t *testing.T) {
	slam := newClipWith(pose.Motions["slam"], pose.Standard, onGrass)
	a := pose.Motions["slam"].Act
	hold := slam.fx.hold(a)
	if got := slam.at(a.HitTime() - 0.01).glows.Shown(); len(got) != 0 {
		t.Errorf("before the hit %d lights shine", len(got))
	}
	// The hit lands in a tick, and the light follows the game's frame.
	peak := slam.at(a.HitTime() + 0.02)
	shown := peak.glows.Shown()
	if len(shown) != 1 || shown[0].Reach != 5 || shown[0].Strength < 0.5 {
		t.Fatalf("just after the slam's hit the lights are %+v, want the slam's", shown)
	}
	if mid := shapeMiddle(onGrass.shape(a, a.HitTime())); shown[0].At[0] != float32(mid[0]) || shown[0].At[2] != float32(mid[2]) {
		t.Errorf("the slam's light is at %v, want over the middle of its shape %v", shown[0].At, mid)
	}
	if got := slam.at(a.HitTime() + hold + 0.2).glows.Count(); got != 0 {
		t.Errorf("long after the hit %d lights shine", got)
	}
	swing := newClipWith(pose.Motions["slash"], pose.Standard, onGrass)
	b := pose.Motions["slash"].Act
	if s := swing.at(b.HitTime() + 0.01).glows.Shown(); len(s) != 1 || s[0].At[0] != float32(dummyAt[0]) {
		t.Errorf("just after the swing's hit the lights are %+v, want one at the dummy", s)
	}
}
