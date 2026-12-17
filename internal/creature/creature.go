// Package creature animates bodies that are not people: a beast on four
// legs, a spider on eight. A Kind says what a creature's skeleton is and
// which of its bones are legs, a tail, a head and a jaw. An Animator turns
// how the creature moves into how far each bone is turned.
//
// The movement is drawn, not simulated, as a person's is: each leg swings
// through a cycle, and the legs are set apart in time to make a walk or a
// gallop. It does no drawing and does not use the graphics library.
//
// An Attack is a creature's attack in a sparring run: the ground it covers,
// its times and how far it travels. The server and the game both read it.
//
// Lengths are in blocks. A creature faces +X, up is +Y, and its right is +Z.
package creature

import (
	"fmt"
	"math"
	"sort"

	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// Leg is one leg of two bones.
type Leg struct {
	Upper, Lower int // the places of its bones in the rig
	// Walk and Gallop are when in the stride the leg swings forwards, from
	// 0 to 1, at a walk and at a run.
	Walk, Gallop float64
	// Fold is the way the lower bone folds as the leg lifts: 1 folds it
	// back, as a knee does, and -1 forwards, as a hind leg's hock does.
	Fold float64
	// Rest is how far the upper and the lower bone are turned when the
	// leg stands, in radians: the bend that gives a hind leg its shape.
	Rest [2]float64
}

// Kind is a kind of creature.
type Kind struct {
	Name string
	Note string // one line to show the player
	Rig  *rig.Rig
	// Stand is the height of the rig's root above the ground when the
	// creature stands.
	Stand float64
	// Long, Tall and Wide are the box the creature fits in, for a camera.
	Long, Tall, Wide float64

	Legs []Leg
	Body int   // the bone the trunk is on
	Head int   // the head, which looks about; -1 for none
	Jaw  int   // the lower jaw, which opens; -1 for none
	Tail []int // the bones of the tail, from the body out

	// Trot is the speed at which the walk has become a run, in blocks a
	// second, and Stride is how far a full stride carries it at a walk.
	Trot, Stride float64
	// Bite is the creature's attack, or nil for none: it draws back, snaps
	// forwards with its jaw open, and recovers. It is an action as a
	// person's slash is, so one piece of code judges every hit. Its Reach
	// is from the middle of the body.
	Bite *pose.Action
}

// Check says what is wrong with a kind, if anything: every bone it names
// must be in its rig, and its sizes and times must make sense.
func (k *Kind) Check() error {
	if k.Rig == nil || len(k.Rig.Bones) == 0 {
		return fmt.Errorf("creature %q has no skeleton", k.Name)
	}
	n := len(k.Rig.Bones)
	in := func(what string, i int, optional bool) error {
		if i >= 0 && i < n || (optional && i == -1) {
			return nil
		}
		return fmt.Errorf("creature %q: its %s is bone %d, and it has %d bones", k.Name, what, i, n)
	}
	if err := in("body", k.Body, false); err != nil {
		return err
	}
	if err := in("head", k.Head, true); err != nil {
		return err
	}
	if err := in("jaw", k.Jaw, true); err != nil {
		return err
	}
	for _, t := range k.Tail {
		if err := in("tail", t, false); err != nil {
			return err
		}
	}
	for i, l := range k.Legs {
		if err := in(fmt.Sprintf("leg %d", i+1), l.Upper, false); err != nil {
			return err
		}
		if err := in(fmt.Sprintf("leg %d", i+1), l.Lower, false); err != nil {
			return err
		}
		if !(l.Walk >= 0 && l.Walk <= 1 && l.Gallop >= 0 && l.Gallop <= 1) || (l.Fold != 1 && l.Fold != -1) ||
			!(math.Abs(l.Rest[0]) <= 1.5 && math.Abs(l.Rest[1]) <= 1.5) {
			return fmt.Errorf("creature %q: leg %d has a wrong time or fold", k.Name, i+1)
		}
	}
	if !(k.Stand > 0 && k.Trot > 0 && k.Stride > 0 && k.Long > 0 && k.Tall > 0 && k.Wide > 0) {
		return fmt.Errorf("creature %q: its sizes and speeds must be above zero", k.Name)
	}
	if b := k.Bite; b != nil && !(b.WindUp > 0 && b.Strike > 0 && b.Recover > 0) {
		return fmt.Errorf("creature %q: each part of its bite must take some time", k.Name)
	}
	return nil
}

// Input is how a creature is moving, for one frame.
type Input struct {
	Forward float64 // speed along the way it faces, in blocks a second
	Turn    float64 // how fast it is turning to its right, in radians a second
}

// Animator keeps the state that carries a creature's movement from one
// frame to the next. Kind must be set.
type Animator struct {
	Kind *Kind

	phase  float64 // through the stride, 0 to 1
	speed  float64 // smoothed speed
	moving float64 // 0 standing, 1 striding
	turn   float64 // smoothed turning
	breath float64 // radians through a breath
	biting bool
	biteAt float64 // seconds since the bite began
}

// Tuning. Rates are per second.
const (
	blendRate  = 9.0  // how fast the speed and the turn follow what is asked
	moveAt     = 0.6  // at this speed and above, the stride is at full size
	breathRate = 1.9  // radians a second standing
	swing      = 0.40 // how far a leg swings each way at a walk, in radians
	gallopMore = 0.30 // and how much further at a run
	fold       = 0.95 // how far a lower leg folds as it lifts
	bob        = 0.05 // how far the body rises and falls, in blocks
)

func toward(v, to, rate, dt float64) float64 { return v + (to-v)*(1-math.Exp(-rate*dt)) }
func clamp(v, lo, hi float64) float64        { return math.Max(lo, math.Min(hi, v)) }

// Advance moves the animation on by dt seconds.
func (a *Animator) Advance(in Input, dt float64) {
	if a.Kind == nil || math.IsNaN(in.Forward+in.Turn+dt) || math.IsInf(in.Forward+in.Turn+dt, 0) || dt <= 0 {
		return
	}
	dt = math.Min(dt, 0.1)
	k := a.Kind
	a.speed = toward(a.speed, math.Abs(in.Forward), blendRate, dt)
	a.turn = toward(a.turn, clamp(in.Turn, -3, 3), blendRate, dt)
	a.moving = toward(a.moving, clamp(math.Abs(in.Forward)/moveAt, 0, 1), blendRate, dt)
	// The stride runs with the ground covered, so feet do not slide much,
	// and lengthens with speed.
	stride := k.Stride * (1 + 0.9*a.run())
	back := 1.0
	if in.Forward < 0 {
		back = -1
	}
	a.phase = math.Mod(a.phase+back*a.speed/stride*dt+1, 1)
	a.breath = math.Mod(a.breath+breathRate*(1+1.5*a.run())*dt, 2*math.Pi)
	if a.biting {
		if a.biteAt += dt; a.biteAt >= k.Bite.Length() {
			a.biting = false
		}
	}
}

// run is how much of the stride is a run and not a walk, from 0 to 1.
func (a *Animator) run() float64 { return clamp(a.speed/a.Kind.Trot-0.5, 0, 1) }

// StartBite begins the creature's attack. It says no when one is going, or
// the kind has none.
func (a *Animator) StartBite() bool {
	if a.Kind == nil || a.biting || a.Kind.Bite == nil || a.Kind.Bite.Length() <= 0 {
		return false
	}
	a.biting, a.biteAt = true, 0
	return true
}

// Biting gives the bite that is going, or nil, the part of it the creature
// is in, and how long since it began.
func (a *Animator) Biting() (bite *pose.Action, phase pose.Phase, since float64) {
	if !a.biting {
		return nil, pose.Idle, 0
	}
	return a.Kind.Bite, a.Kind.Bite.PhaseAt(a.biteAt), a.biteAt
}

// lunge is how far the bite has thrown the creature forwards, from -1
// (drawn back) to 1 (at full stretch), and how far its jaw is open, 0 to 1.
func (a *Animator) lunge() (reach, jaw float64) {
	if !a.biting {
		return 0, 0
	}
	b, t := a.Kind.Bite, a.biteAt
	ease := func(x float64) float64 { x = clamp(x, 0, 1); return x * x * (3 - 2*x) }
	switch {
	case t < b.WindUp:
		u := ease(t / b.WindUp)
		return -0.6 * u, 0.5 * u
	case t < b.WindUp+b.Strike:
		u := ease((t - b.WindUp) / b.Strike)
		return -0.6 + 1.6*u, 0.5 + 0.5*u
	}
	u := ease((t - b.WindUp - b.Strike) / b.Recover)
	return 1 - u, math.Max(0, 1-2.5*u) // the jaw snaps shut first
}

// Stance gives how far each bone is turned, and how high the rig's root is
// above the ground. It writes into s, which is made longer if it is too
// short, and gives it back.
func (a *Animator) Stance(s rig.Stance) (rig.Stance, float64) {
	k := a.Kind
	n := len(k.Rig.Bones)
	if cap(s) < n {
		s = make(rig.Stance, n)
	}
	s = s[:n]
	clear(s)
	run := a.run()
	reach, jaw := a.lunge()
	size := (swing + gallopMore*run) * a.moving
	for _, l := range k.Legs {
		at := l.Walk + (l.Gallop-l.Walk)*run
		p := 2 * math.Pi * (a.phase - at)
		// The leg swings forwards through the air and back along the ground.
		s[l.Upper] = rig.Turns{{Axis: rig.Pitch, Angle: l.Rest[0] + size*math.Sin(p) - 0.25*reach}}
		// It folds while it is coming forwards.
		lift := math.Max(0, math.Cos(p)) * a.moving
		s[l.Lower] = rig.Turns{{Axis: rig.Pitch, Angle: l.Rest[1] - l.Fold*(fold*lift*(0.6+0.4*run)+0.3*math.Max(0, -reach))}}
	}
	breathe := 0.5 - 0.5*math.Cos(a.breath)
	// The trunk rocks a little at a run, bends into a turn, and is thrown
	// forwards by a bite.
	rock := 0.07 * run * a.moving * math.Sin(4*math.Pi*a.phase)
	s[k.Body] = rig.Turns{{Axis: rig.Pitch, Angle: rock - 0.10*reach}, {Axis: rig.Yaw, Angle: 0.12 * a.turn}}
	if k.Head >= 0 {
		nod := 0.05*math.Sin(4*math.Pi*a.phase)*a.moving + 0.03*breathe
		s[k.Head] = rig.Turns{{Axis: rig.Yaw, Angle: 0.22 * a.turn}, {Axis: rig.Pitch, Angle: nod + 0.30*math.Max(0, -reach) - 0.18*math.Max(0, reach)}}
	}
	if k.Jaw >= 0 {
		pant := 0.10 * breathe * (0.3 + 0.7*run)
		s[k.Jaw] = rig.Turns{{Axis: rig.Pitch, Angle: -(pant + 0.75*jaw)}}
	}
	for i, t := range k.Tail {
		// The tail streams out at a run and sways behind a walk; each bone
		// follows the one before it.
		sway := (0.28 - 0.16*run) * math.Sin(2*math.Pi*a.phase*2-float64(i)*0.9+a.breath*(1-a.moving))
		droop := -0.35 + 0.45*run
		if i > 0 {
			droop *= 0.5
		}
		s[t] = rig.Turns{{Axis: rig.Yaw, Angle: sway - 0.3*a.turn}, {Axis: rig.Pitch, Angle: -droop}}
	}
	lift := k.Stand + bob*a.moving*(0.4+0.6*run)*math.Sin(4*math.Pi*a.phase) - 0.10*math.Max(0, -reach)*k.Stand
	return s, lift
}

// Shift is how far the bite throws the whole creature forwards, in blocks.
func (a *Animator) Shift() float64 {
	reach, _ := a.lunge()
	return 0.35 * reach
}

// Motion is a movement of a creature to look at, by name.
type Motion struct {
	In   Input
	Bite bool // it bites while it is watched, from start to end
}

// Motions are the movements every creature can be asked for by name. The
// speeds are shares of the kind's Trot.
var Motions = map[string]Motion{
	"stand": {},
	"walk":  {In: Input{Forward: 0.45}},
	"run":   {In: Input{Forward: 1.6}},
	"turn":  {In: Input{Forward: 0.45, Turn: 1.6}},
	"bite":  {Bite: true},
}

// MotionNames returns the names of the Motions, in order.
func MotionNames() []string {
	names := make([]string, 0, len(Motions))
	for n := range Motions {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

const frame = 1.0 / 120

// input gives a motion's input for this kind.
func (a *Animator) input(m Motion) Input {
	return Input{Forward: m.In.Forward * a.Kind.Trot, Turn: m.In.Turn}
}

// Settle runs a movement for long enough that the creature is in it.
func (a *Animator) Settle(m Motion) {
	for i := 0; i < 240; i++ {
		a.Advance(a.input(m), frame)
	}
}

// pass moves the creature on by a time, a frame at a time.
func (a *Animator) pass(m Motion, time float64) {
	steps := int(time / frame)
	for i := 0; i < steps; i++ {
		a.Advance(a.input(m), frame)
	}
	if rest := time - float64(steps)*frame; rest > 1e-9 {
		a.Advance(a.input(m), rest)
	}
}

// Strike puts the creature into a movement at a moment that shows it well
// in one picture: for a bite, the moment the hit lands.
func (a *Animator) Strike(m Motion) {
	a.Settle(m)
	if m.Bite && a.StartBite() {
		a.pass(m, a.Kind.Bite.HitTime())
	}
}

// At puts the creature into a movement at a time: for a bite, that long
// after the bite began, so one moment of it can be pictured.
func (a *Animator) At(m Motion, t float64) {
	k := a.Kind
	*a = Animator{Kind: k}
	a.Settle(m)
	if m.Bite && a.StartBite() {
		a.pass(m, math.Max(0, t))
	}
}

// Watch settles the creature into a movement and calls see at each of n
// moments, every seconds apart. A bite is watched from its start to just
// before its end, whatever every is, and one moment is when its hit lands.
func (a *Animator) Watch(m Motion, n int, every float64, see func(i int)) {
	a.Settle(m)
	every = math.Max(every, frame)
	var times []float64
	if m.Bite && a.StartBite() {
		times = a.Kind.Bite.Moments(n)
	}
	for i := 0; i < n; i++ {
		switch {
		case i == 0:
		case times != nil:
			a.pass(m, times[i]-times[i-1])
		default:
			a.pass(m, every)
		}
		see(i)
	}
}

// biteRest is how long a creature rests between bites when one is played
// over and over, in seconds.
const biteRest = 0.8

// Play moves a movement on by a time when it is played over and over. rest
// is the caller's count of the seconds since the last bite ended; Play
// gives it back.
func (a *Animator) Play(m Motion, rest, dt float64) float64 {
	if m.Bite && !a.biting {
		if rest += dt; rest >= biteRest {
			rest = 0
			a.StartBite()
		}
	}
	a.Advance(a.input(m), dt)
	return rest
}
