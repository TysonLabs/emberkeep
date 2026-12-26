package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// A keeper who stays in an attack is untouched only in the middle of a
// dodge roll, and that is a clean dodge (#635). A Roll alone, which a dash
// back sends too, gives nothing.
func TestTheMiddleOfARollIsUntouchable(t *testing.T) {
	t.Parallel()
	r := fluidity.Tuned().Roll
	from, to := r.UntouchableStartMS/1000, (r.UntouchableStartMS+r.UntouchableMS)/1000
	for _, c := range []struct {
		name   string
		before float64 // how long before the hit the roll starts; 0 for none
		say    proto.Request
		hurt   bool
	}{
		{"no roll", 0, nil, true},
		{"it just began", from - 0.03, proto.Motion{What: proto.MotionRoll}, true},
		{"early in the middle", from + 0.02, proto.Motion{What: proto.MotionRoll}, false},
		{"late in the middle", to - 0.02, proto.Motion{What: proto.MotionRoll}, false},
		{"getting up", to + 0.02, proto.Motion{What: proto.MotionRoll}, true},
		{"a cancel only", from + 0.05, proto.Roll{}, true},
		{"a jump", from + 0.05, proto.Motion{What: proto.MotionJump}, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			s, who, foe := lone(t, 1, [3]float64{proto.SparX + 0.5, groundsFloor, proto.SparZ - 1})
			ann := who[0]
			w := untilWindUp(t, s, ann, foe.id)
			for range 2 {
				s.Handle(ann, proto.Moved{Pos: [3]float64{w.At[0], groundsFloor, w.At[2]}})
			}
			if c.say != nil {
				pass(s, w.Start+w.WindUp-c.before-s.now)
				s.Handle(ann, c.say)
			}
			passTo(s, w.Start+w.WindUp)
			hurt, dodged := false, false
			for _, e := range fightHeard(s, ann) {
				switch e.(type) {
				case proto.PlayerHurt:
					hurt = true
				case proto.Dodged:
					dodged = true
				}
			}
			if hurt != c.hurt || dodged == c.hurt {
				t.Errorf("hurt %v, a clean dodge %v; want hurt %v", hurt, dodged, c.hurt)
			}
		})
	}
}

// Rolls as fast as the game allows are each untouchable, also when the word
// of one is late. Rolls told faster than that are not.
func TestOnlyRollsTheGameAllowsCount(t *testing.T) {
	t.Parallel()
	s, ann, _, _ := fight(t)
	p := s.at(ann.who)
	roll := func() { s.Handle(ann.who, proto.Motion{What: proto.MotionRoll}) }
	for i, late := range []float64{0, 0.15, 0, 0.1, 0} {
		at := 1 + float64(i)*physics.RollGap + late
		pass(s, at-s.now)
		if roll(); math.Abs(p.rolled-at) > 1e-6 {
			t.Fatalf("honest roll %d, told at %v, did not count: the last is of %v", i, at, p.rolled)
		}
	}
	pass(s, 5)
	start, safe := s.now, 0
	const step = 0.02
	for i := range 500 { // 10 s of rolls, each told as the last one's middle ends
		if i%17 == 0 {
			roll()
		}
		s.Tick(step)
		if p.untouchable(s.now) {
			safe++
		}
	}
	most := math.Ceil((s.now-start)/(physics.RollGap-rollSlack)) * fluidity.Tuned().Roll.UntouchableMS / 1000
	if got := float64(safe) * step; got > most+0.2 {
		t.Errorf("untouchable for %.2f s of %.2f, want %.2f at most", got, s.now-start, most)
	}
	if s.at(ann.who).pos != p.pos || pose.RollTime >= physics.RollGap-rollSlack {
		t.Error("a refused roll moved her, or rolls overlap")
	}
}

// jumping tells the server a way through the air, one place each 0.05 s,
// so that the last is told as a blow lands, and gives what the dummy felt.
// Each is how far over the ground she started from.
func jumping(t *testing.T, s *Server, ann *client, skill int, heights []float64) proto.Hurt {
	t.Helper()
	base := s.at(ann.who).pos
	say := func(h float64) {
		s.Handle(ann.who, proto.Moved{Pos: [3]float64{base[0], base[1] + h, base[2]}, Yaw: 0})
	}
	say(0)
	lands := s.now + max(1, 0.05*float64(len(heights)))
	hit := pose.Slash.HitTime()
	struck := false
	for i, h := range heights {
		at := lands - 0.05*float64(len(heights)-i) + 0.01
		if !struck && at > lands-hit {
			pass(s, lands-hit-s.now)
			s.Handle(ann.who, proto.Strike{Skill: skill, Yaw: 0})
			struck = true
		}
		pass(s, at-s.now)
		say(h)
	}
	if !struck {
		pass(s, max(0, lands-hit-s.now))
		s.Handle(ann.who, proto.Strike{Skill: skill, Yaw: 0})
	}
	s.Events(ann.who)
	pass(s, lands-s.now+0.04)
	hurts := events[proto.Hurt](s, ann.who)
	if len(hurts) != 1 {
		t.Fatalf("the dummy was hurt %d times", len(hurts))
	}
	return hurts[0]
}

// leapOf gives a real jump's heights up to a time, one each 0.05 s.
func leapOf(until float64) (h []float64) {
	for at := 0.05; at <= until+1e-9; at += 0.05 {
		h = append(h, physics.JumpHeight(at))
	}
	return h
}

// A swing that lands in the fall of a jump does a quarter more and says so.
// Any other does not, whatever the game tells of where the keeper is.
func TestAHitInTheFallOfAJumpIsACrit(t *testing.T) {
	t.Parallel()
	flat := func(h float64, n int) (out []float64) {
		for range n {
			out = append(out, h)
		}
		return out
	}
	glide := func(n int) []float64 { // up as a jump, then down far too slowly
		out := leapOf(0.3)
		for i := range n {
			out = append(out, physics.JumpHeight(0.3)-0.02*float64(i+1))
		}
		return out
	}
	for _, c := range []struct {
		name    string
		heights []float64
		crit    bool
	}{
		{"standing", nil, false},
		{"falling", leapOf(0.45), true},
		{"just past the top", leapOf(0.4), true},
		{"on the way up", leapOf(0.25), false},
		{"landed", append(leapOf(0.55), 0), false},
		{"held in the air", append(leapOf(0.3), flat(2.6, 8)...), false},
		{"gliding down", glide(16), false},
		{"a hop as high as a step", []float64{0.5, 0.9, 1, 0.9, 0.6}, false},
		{"down and up in one word each", []float64{2.6, 2.5}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			s, ann, _, dummy := armed(t, progress.SwordShield, 2, 0)
			dummy.health, dummy.most = 1000, 1000
			plain := jumping(t, s, ann, 0, nil)
			pass(s, 2)
			got := jumping(t, s, ann, 0, c.heights)
			want := proto.CritNone
			if c.crit {
				want = proto.CritJump
			}
			if got.Crit != want || (got.Harm > plain.Harm) != c.crit {
				t.Errorf("crit %d, harm %d (%d standing), want crit %d", got.Crit, got.Harm, plain.Harm, want)
			}
		})
	}
}

// Walking off a ledge is no jump, nor is a fall that began in water or on
// nothing the server knows of.
func TestAFallThatIsNoJumpIsNoCrit(t *testing.T) {
	t.Parallel()
	s, ann, _, _ := fight(t)
	p := s.at(ann.who)
	base := p.pos
	say := func(h float64) {
		pass(s, 0.05)
		s.Handle(ann.who, proto.Moved{Pos: [3]float64{base[0], base[1] + h, base[2]}})
	}
	set := func(h int, b world.BlockID) {
		x, y, z := int(math.Floor(base[0])), int(base[1])+h, int(math.Floor(base[2]))
		s.world.Set(x, y, z, b)
	}
	fall := func(from float64) bool {
		for i := 1; i < 8; i++ {
			say(from - 32*math.Pow(float64(i)*0.05, 2))
			if s.jumpFalls(p, s.now) {
				return true
			}
		}
		return false
	}
	leapt := func() bool {
		for _, h := range leapOf(0.45) {
			say(h)
		}
		return s.jumpFalls(p, s.now)
	}
	say(0)
	if !leapt() {
		t.Fatal("a plain jump does not count")
	}
	set(4, world.Stone)
	say(5)
	if set(4, world.Air); fall(5) {
		t.Error("walking off a ledge counts")
	}
	set(0, world.Water)
	say(0)
	if leapt() {
		t.Error("a jump out of water counts")
	}
	set(0, world.Air)
	say(0)
	s.parts.solids = append(s.parts.solids, &solid{in: p.in, from: s.now, until: s.now + 9, height: 3})
	o := s.parts.solids[len(s.parts.solids)-1]
	o.area.At, o.area.Radius = base, 2
	if leapt() {
		t.Error("the way up on a raised thing counts")
	}
	say(3)
	for _, h := range leapOf(0.45) {
		say(3 + h)
	}
	if s.jumpFalls(p, s.now) {
		t.Error("a jump from a raised thing counts")
	}
}

// Only a melee hit: an arrow let go in the fall of a jump is none.
func TestAnArrowIsNoJumpCrit(t *testing.T) {
	t.Parallel()
	s, ann, _, dummy := armed(t, progress.Bow, 2, 0)
	dummy.health, dummy.most = 1000, 1000
	base := s.at(ann.who).pos
	s.Handle(ann.who, proto.Moved{Pos: base})
	s.Handle(ann.who, proto.Strike{Skill: 0, Yaw: 0, Draw: 10000})
	crit, hits := false, 0
	for i := range 40 {
		h := math.Max(0, physics.JumpHeight(math.Mod(float64(i)*0.05, 0.6)))
		s.Handle(ann.who, proto.Moved{Pos: [3]float64{base[0], base[1] + h, base[2]}})
		pass(s, 0.05)
		for _, e := range events[proto.Hurt](s, ann.who) {
			hits++
			crit = crit || e.Crit != proto.CritNone
		}
	}
	if crit || hits == 0 {
		t.Errorf("%d hits, a crit %v", hits, crit)
	}
}

// A roll at the very start of the server's time counts, and its wait too.
func TestUntouchableBeforeFirstTick(t *testing.T) {
	t.Parallel()
	s, ann, _, _ := fight(t)
	p := s.at(ann.who)
	s.Handle(ann.who, proto.Motion{What: proto.MotionRoll})
	s.Tick(0.2)
	if !p.untouchable(s.now) {
		t.Fatal("first roll lost its middle")
	}
	s.Handle(ann.who, proto.Motion{What: proto.MotionRoll})
	if p.untouchable(0.4) {
		t.Fatal("second roll bypassed the wait")
	}
}

// No roll starts in the air, so one told from there counts for nothing.
func TestOnlyRollsOnGroundCount(t *testing.T) {
	t.Parallel()
	s, ann, _, _ := fight(t)
	p := s.at(ann.who)
	pos := p.pos
	pos[1] += 2
	s.Tick(0.2)
	s.Handle(ann.who, proto.Moved{Pos: pos})
	s.Handle(ann.who, proto.Motion{What: proto.MotionRoll})
	if p.untouchable(s.now + 0.2) {
		t.Fatal("a roll reported in midair counted")
	}
}

// A late tick judges the jump at the moment the blow landed.
func TestFallOfAJumpAtHitOnLateTick(t *testing.T) {
	t.Parallel()
	s, ann, _, _ := fight(t)
	pos := s.at(ann.who).pos
	for i, h := range leapOf(0.45) {
		s.Tick(0.05)
		s.Handle(ann.who, proto.Moved{Pos: [3]float64{pos[0], pos[1] + h, pos[2]}})
		if i == 2 {
			s.Handle(ann.who, proto.Strike{})
		}
	}
	s.Tick(0.3)
	if got := events[proto.Hurt](s, ann.who); len(got) != 1 || got[0].Crit != proto.CritJump {
		t.Fatalf("hit due during the fall: %+v", got)
	}
}

// All three ways of a forked chop are the same hit.
func TestFallOfAJumpGreatAxeFork(t *testing.T) {
	t.Parallel()
	r := axeRun(t, 1)
	side := r.other(0, 4*math.Cos(28*math.Pi/180), 4*math.Sin(28*math.Pi/180))
	pos := r.ann.pos
	r.Handle(r.ann.number, proto.Strike{Skill: axeChop})
	lands := r.ann.blows[0].lands
	for i, h := range leapOf(0.45) {
		at := lands - 0.42 + float64(i)*0.05
		pass(r.Server, at-r.now)
		r.Handle(r.ann.number, proto.Moved{Pos: [3]float64{pos[0], pos[1] + h, pos[2]}})
	}
	passTo(r.Server, lands)
	if a, b := hurtBy(r.foe), hurtBy(side); a != 38 || b != a {
		t.Fatalf("middle took %d, side took %d", a, b)
	}
}

// A late tick can leave a second turn due before the next Moved.
func TestFallOfAJumpDoesNotReachAnEarlierSpin(t *testing.T) {
	t.Parallel()
	r := axeRun(t)
	r.Handle(r.ann.number, proto.Strike{Skill: axeSpin})
	start := r.ann.pos
	report := func(age float64) {
		pos := start
		pos[1] += physics.JumpHeight(age)
		r.Handle(r.ann.number, proto.Moved{Pos: pos})
	}
	passTo(r.Server, r.ann.blows[0].lands-0.01)
	report(0.25)
	r.Tick(0.54)
	report(0.5)
	r.Events(r.ann.number)
	r.Tick(0.01)
	if got := events[proto.Hurt](r.Server, r.ann.number); len(got) != 1 || got[0].Crit != proto.CritNone {
		t.Fatalf("overdue turn used a later descent: %+v", got)
	}
}
