package pose

import "math"

// An action is a thing the body does on top of how it moves: a swing of a
// sword, a block, a spell. It takes over the arms and the turn of the body
// for a short time, and the legs carry on walking or standing under it.
//
// An action has three parts. In the wind-up the body draws back, which
// tells anyone watching what is coming. In the strike it goes through to
// the end, and at one moment of the strike the hit lands. In the recovery
// it comes back to rest.

// Grip is what an action asks of the upper body at one moment. Angles are
// as in Pose.
type Grip struct {
	Arm, ArmOut, Elbow [2]float64
	Wrist              float64 // the weapon hand: positive raises the blade
	Twist              float64 // of the shoulders, in place of the stride's
	Lean               float64 // added to the body's lean
}

// Action is one action.
type Action struct {
	Name string
	// How long each part lasts, in seconds.
	WindUp, Strike, Recover float64
	// HitAt is how far through the strike the hit lands, from 0 to 1.
	HitAt float64
	// Wound is the body at the end of the wind-up, and Struck at the end of
	// the strike.
	Wound, Struck Grip
	// Arms says which arms the action takes over: right, left.
	Arms [2]bool
	// Reach is how far from the middle of the body the hit reaches with an
	// empty hand, in blocks; what is held adds its length when Armed is
	// set. An action that hits nothing has a Reach of 0.
	//
	// The shape of the hit is a sector or a rectangle. A sector has an Arc:
	// how far to each side of straight ahead it reaches, in radians. A
	// rectangle has a Wide: its whole width in blocks, centred on the way
	// the body faces. It starts at the middle of the body and is Reach
	// long. A Wide of 0 makes a sector.
	Reach, Arc, Wide float64
	Armed            bool
}

// Phase is a part of an action.
type Phase uint8

const (
	Idle Phase = iota // no action
	WindUp
	Striking
	Recovering
)

func (p Phase) String() string {
	return [...]string{"idle", "wind-up", "strike", "recovery"}[p]
}

// Length is how long the whole action lasts, in seconds.
func (a *Action) Length() float64 { return a.WindUp + a.Strike + a.Recover }

// HitTime is when the hit lands, in seconds from the start.
func (a *Action) HitTime() float64 { return a.WindUp + a.Strike*clamp(a.HitAt, 0, 1) }

// Lands says whether the hit lands in the time from was to now, both in
// seconds from the start of the action. Each hit lands once.
func (a *Action) Lands(was, now float64) bool {
	return a.Reach > 0 && was < a.HitTime() && now >= a.HitTime()
}

// Hits says whether the hit reaches something. forward and right are where
// it is from the middle of the body, along the way the body faces and to
// its right, in blocks. reach is how far the hit reaches: see ReachWith.
func (a *Action) Hits(reach, forward, right float64) bool {
	switch {
	case !(reach > 0):
		return false
	case a.Wide > 0:
		return forward >= 0 && forward <= reach && math.Abs(right) <= a.Wide/2
	case a.Arc > 0:
		return math.Hypot(forward, right) <= reach && math.Abs(math.Atan2(right, forward)) <= a.Arc
	}
	return false
}

// ReachWith is how far the hit reaches with something of a length in the
// hand, in blocks.
func (a *Action) ReachWith(length float64) float64 {
	if a.Reach <= 0 {
		return 0
	}
	if a.Armed && length > 0 {
		return a.Reach + length
	}
	return a.Reach
}

// Moments gives n times to look at the action, in seconds from its start:
// from the start to just before the end. When the action hits and there are
// three moments or more, one of them is exactly when the hit lands.
func (a *Action) Moments(n int) []float64 {
	if n < 1 {
		return nil
	}
	end := a.Length() * 0.999
	out := make([]float64, n)
	hit := a.HitTime()
	if a.Reach <= 0 || n < 3 || !(hit > 0 && hit < end) {
		for i := 1; i < n; i++ {
			out[i] = end * float64(i) / float64(n-1)
		}
		return out
	}
	at := int(math.Round(float64(n-1) * hit / end))
	at = max(1, min(n-2, at))
	for i := 1; i < n; i++ {
		switch {
		case i == at:
			out[i] = hit // exactly: hit*3/3 is not always hit
		case i < at:
			out[i] = hit * float64(i) / float64(at)
		default:
			out[i] = hit + (end-hit)*float64(i-at)/float64(n-1-at)
		}
	}
	return out
}

// PhaseAt is the part of the action at a time, in seconds from its start.
func (a *Action) PhaseAt(t float64) Phase {
	phase, _, _, _ := a.at(t)
	return phase
}

// at gives the part of the action at a time, how far through that part,
// what the body is asked for, and how much of the pose it takes over.
func (a *Action) at(t float64) (phase Phase, share float64, g Grip, weight float64) {
	switch {
	case t < 0 || t >= a.Length():
		return Idle, 0, Grip{}, 0
	case t < a.WindUp:
		share = t / a.WindUp
		return WindUp, share, a.Wound, ease(share)
	case t < a.WindUp+a.Strike:
		share = (t - a.WindUp) / a.Strike
		return Striking, share, a.Wound.toward(&a.Struck, ease(share)), 1
	}
	// Rounding can put the first moment of the recovery a hair before it.
	share = clamp((t-a.WindUp-a.Strike)/a.Recover, 0, 1)
	return Recovering, share, a.Struck, 1 - ease(share)
}

// toward gives the grip a share of the way from g to h.
func (g Grip) toward(h *Grip, k float64) Grip {
	mid := func(a, b float64) float64 { return a + (b-a)*k }
	out := Grip{Wrist: mid(g.Wrist, h.Wrist), Twist: mid(g.Twist, h.Twist), Lean: mid(g.Lean, h.Lean)}
	for i := range g.Arm {
		out.Arm[i], out.ArmOut[i], out.Elbow[i] = mid(g.Arm[i], h.Arm[i]), mid(g.ArmOut[i], h.ArmOut[i]), mid(g.Elbow[i], h.Elbow[i])
	}
	return out
}

// Start begins an action. It says no when an action is already going, or
// the action has no length.
func (a *Animator) Start(act *Action) bool {
	if a.act != nil || act == nil || !(act.WindUp > 0 && act.Strike > 0 && act.Recover > 0) {
		return false
	}
	a.act, a.actAt = act, 0
	return true
}

// Acting gives the action that is going, the part of it, how far through
// that part, and how long since it began. With no action, it gives nil and
// Idle.
func (a *Animator) Acting() (act *Action, phase Phase, share, since float64) {
	if a.act == nil {
		return nil, Idle, 0, 0
	}
	phase, share, _, _ = a.act.at(a.actAt)
	return a.act, phase, share, a.actAt
}

// act moves the action on by a time, and ends it when it is over.
func (a *Animator) advanceAction(dt float64) {
	if a.act == nil {
		return
	}
	if a.actAt += dt; a.actAt >= a.act.Length() {
		a.act = nil
	}
}

// overlay lays the action over a pose of the body.
func (a *Animator) overlay(p *Pose) {
	if a.act == nil {
		return
	}
	_, _, g, w := a.act.at(a.actAt)
	if w <= 0 {
		return
	}
	for i, taken := range a.act.Arms {
		if taken {
			p.Arm[i] += (g.Arm[i] - p.Arm[i]) * w
			p.ArmOut[i] += (math.Max(0, g.ArmOut[i]) - p.ArmOut[i]) * w
			p.Elbow[i] += (math.Max(0, g.Elbow[i]) - p.Elbow[i]) * w
		}
	}
	p.Wrist = g.Wrist * w
	p.Twist += (g.Twist - p.Twist) * w
	p.Lean += g.Lean * w
}

// The actions that can be asked for by name.
var (
	Slash = &Action{
		Name: "slash", WindUp: 0.22, Strike: 0.14, Recover: 0.30, HitAt: 0.8, Arms: [2]bool{true, false},
		Wound:  Grip{Arm: [2]float64{0.5, 0}, ArmOut: [2]float64{1.3, 0}, Elbow: [2]float64{1.3, 0}, Wrist: 0.2, Twist: 0.75},
		Struck: Grip{Arm: [2]float64{1.25, 0}, ArmOut: [2]float64{0.1, 0}, Elbow: [2]float64{0.25, 0}, Wrist: -1.5, Twist: -0.45, Lean: 0.12},
		Reach:  3.0, Arc: 65 * math.Pi / 180, Armed: true, // 4.5 blocks with the arming sword
	}
	Chop = &Action{
		Name: "chop", WindUp: 0.30, Strike: 0.13, Recover: 0.38, HitAt: 0.9, Arms: [2]bool{true, false},
		Wound:  Grip{Arm: [2]float64{2.6, 0}, ArmOut: [2]float64{0.15, 0}, Elbow: [2]float64{1.1, 0}, Wrist: 0.5, Twist: 0.15, Lean: -0.12},
		Struck: Grip{Arm: [2]float64{0.95, 0}, ArmOut: [2]float64{0.05, 0}, Elbow: [2]float64{0.2, 0}, Wrist: -1.25, Twist: -0.1, Lean: 0.28},
		Reach:  2.5, Arc: 25 * math.Pi / 180, Armed: true, // 4.0 blocks with the arming sword
	}
	Thrust = &Action{
		Name: "thrust", WindUp: 0.20, Strike: 0.10, Recover: 0.28, HitAt: 0.9, Arms: [2]bool{true, false},
		Wound:  Grip{Arm: [2]float64{-0.55, 0}, ArmOut: [2]float64{0.25, 0}, Elbow: [2]float64{1.9, 0}, Wrist: 0.4, Twist: 0.45},
		Struck: Grip{Arm: [2]float64{1.4, 0}, ArmOut: [2]float64{0.05, 0}, Elbow: [2]float64{0.05, 0}, Wrist: -1.75, Twist: -0.35, Lean: 0.22},
		Reach:  3.5, Arc: 15 * math.Pi / 180, Armed: true, // 5.0 blocks with the arming sword
	}
	Block = &Action{
		Name: "block", WindUp: 0.12, Strike: 0.50, Recover: 0.20, Arms: [2]bool{false, true},
		Wound:  Grip{Arm: [2]float64{0, 1.05}, ArmOut: [2]float64{0, 0.1}, Elbow: [2]float64{0, 1.35}, Twist: 0.3, Lean: 0.08},
		Struck: Grip{Arm: [2]float64{0, 1.05}, ArmOut: [2]float64{0, 0.1}, Elbow: [2]float64{0, 1.35}, Twist: 0.3, Lean: 0.08},
	}
	// Slam drives the shield forward. It is the shield's own blow: the
	// length of the weapon in the other hand adds nothing to its reach. It
	// hits a straight strip of ground in front, 6 blocks long and 3 wide.
	Slam = &Action{
		Name: "slam", WindUp: 0.26, Strike: 0.12, Recover: 0.42, HitAt: 0.85, Arms: [2]bool{false, true},
		Wound:  Grip{Arm: [2]float64{0, 0.35}, ArmOut: [2]float64{0, 0.3}, Elbow: [2]float64{0, 2.0}, Twist: -0.55, Lean: -0.08},
		Struck: Grip{Arm: [2]float64{0, 1.45}, ArmOut: [2]float64{0, 0.05}, Elbow: [2]float64{0, 0.2}, Twist: 0.5, Lean: 0.3},
		Reach:  6, Wide: 3,
	}
	Cast = &Action{
		Name: "cast", WindUp: 0.35, Strike: 0.16, Recover: 0.40, HitAt: 0.6, Arms: [2]bool{true, true},
		Wound:  Grip{Arm: [2]float64{0.45, 0.45}, ArmOut: [2]float64{0.35, 0.35}, Elbow: [2]float64{2.0, 2.0}, Wrist: -0.6, Lean: -0.08},
		Struck: Grip{Arm: [2]float64{1.5, 1.5}, ArmOut: [2]float64{0.12, 0.12}, Elbow: [2]float64{0.15, 0.15}, Wrist: -1.2, Lean: 0.14},
	}
)

// Actions are the actions by name.
var Actions = map[string]*Action{"slash": Slash, "chop": Chop, "thrust": Thrust, "block": Block, "slam": Slam, "cast": Cast}
