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

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
	"github.com/TysonLabs/emberkeep/internal/vox"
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

// Kind is a kind of creature, read from its files (file.go).
type Kind struct {
	Name   string
	Note   string // one line to show the player
	Folder string // the name of its folder: cinderhound
	Rig    *rig.Rig
	// Bones say what each bone of the rig carries and how it turns, in
	// the order of the rig.
	Bones []Bone
	// Parts are the .vox files its bones carry, by file name, and the
	// voxels in a block, whether shades vary, and the colours that vary
	// little, as a character's model.json has them.
	Parts          map[string]*vox.File
	VoxelsPerBlock int
	VaryShades     bool
	Smooth         []string
	// Layers are sets of bones a clip can move alone, by name; Looks are
	// the parts it swaps, hides and shows, by the name of the look.
	Layers map[string][]bool
	Looks  map[string]Look
	// Joints are the values its clips can set, and Clips its clips by name.
	Joints []Joint
	Clips  map[string]*Clip

	// Stand is the height of the rig's root above the ground when the
	// creature stands.
	Stand float64
	// Long, Tall and Wide are the box the creature fits in, for a camera.
	Long, Tall, Wide float64

	// Gait says it walks by its legs and its trunk, as drawn by the code
	// (Stance), not by a clip. Legs are its legs.
	Gait bool
	Legs []Leg
	// The bones the gait moves, found by their names: body, head, jaw and
	// tail, and the bones that hang in a line from the tail. -1 or none
	// when it has no such bone.
	Body int
	Head int
	Jaw  int
	Tail []int

	// Life is its small movement between attacks, or nil for none.
	Life *Life

	// Trot is the speed at which the walk has become a run, in blocks a
	// second, and Stride is how far a full stride carries it at a walk.
	Trot, Stride float64
	// Over is where the open cue's stars circle: how far ahead of the
	// creature's middle and how high above the ground, in blocks.
	Over [2]float64

	// Attack is the creature's attack in a sparring run, or nil for none,
	// and AttackClip the clip it is played from. Act is the attack's
	// timeline as an action, for showing it moment by moment: the wind-up
	// up to the hit, then the open time, then the recovery. Set all three
	// with arm.
	Attack     *Attack
	AttackClip *Clip
	Act        *pose.Action
	// Special is a second attack with a clip of its own, SpecialClip, or
	// nil for none (#567). The server starts it now and then in place of
	// Attack. Set both with armSpecial.
	Special     *Attack
	SpecialClip *Clip
	// Wild is the attack the creature makes on the open land in place of
	// Attack, with a clip of its own, WildClip, or nil for one that has the
	// same attack everywhere (#570). Set both with armWild.
	Wild     *Attack
	WildClip *Clip
	// Tricks are the attacks it has beside those, each with a clip of its
	// own. The server says when it makes one. Add each with armTrick.
	Tricks []Trick
}

// Trick is an attack of a kind and the clip it is played from.
type Trick struct {
	Attack *Attack
	Clip   *Clip
}

// Played gives the attack and the clip that one of the creature's attacks
// is played from: its special's and its wild attack's own, and its Attack's
// for every other (see Attack.Own). Both are nil for a kind with no attack.
func (k *Kind) Played(a *Attack) (*Attack, *Clip) {
	if a != nil && a == k.Special {
		return k.Special, k.SpecialClip
	}
	if a != nil && a == k.Wild {
		return k.Wild, k.WildClip
	}
	for _, t := range k.Tricks {
		if a != nil && a == t.Attack {
			return t.Attack, t.Clip
		}
	}
	return k.Attack, k.AttackClip
}

// armSpecial gives a kind its special, played from one of its clips.
func (k *Kind) armSpecial(a *Attack, c *Clip) error {
	if err := a.fromClip(k, c); err != nil {
		return err
	}
	k.Special, k.SpecialClip = a, c
	return nil
}

// armWild gives a kind its attack of the open land, played from one of its
// clips.
func (k *Kind) armWild(a *Attack, c *Clip) error {
	if err := a.fromClip(k, c); err != nil {
		return err
	}
	k.Wild, k.WildClip = a, c
	return nil
}

// armTrick gives a kind one more attack, played from one of its clips, or
// that attack's clip again.
func (k *Kind) armTrick(a *Attack, c *Clip) error {
	if err := a.fromClip(k, c); err != nil {
		return err
	}
	for i := range k.Tricks {
		if k.Tricks[i].Attack == a {
			k.Tricks[i].Clip = c
			return nil
		}
	}
	k.Tricks = append(k.Tricks, Trick{a, c})
	return nil
}

// arm gives a kind its attack, played from one of its clips.
func (k *Kind) arm(a *Attack, c *Clip) error {
	if err := a.fromClip(k, c); err != nil {
		return err
	}
	k.Attack, k.AttackClip = a, c
	// Its reach is the far edge of its ground, ahead of the creature, so
	// that a sheet of moments finds the hit. The server judges a hit with
	// the Attack's Area, not with this.
	reach, wide := a.Length, a.Width
	switch a.Form {
	case combat.Circle:
		reach, wide = a.Radius, 2*a.Radius
		if len(a.Path) > 0 {
			reach += a.Path[len(a.Path)-1].Forward
		}
	case combat.Sector, combat.Ring:
		reach, wide = a.Radius, 2*a.Radius
	}
	k.Act = &pose.Action{
		Name: c.Name,
		// The phases from the ends of each, so that they add up to the
		// attack's own times.
		WindUp: a.WindUp, Strike: a.OpenEnd - a.WindUp, Recover: a.RecoverEnd - a.OpenEnd,
		Hit: a.WindUp, Reach: reach, Wide: wide,
	}
	return nil
}

// Check says what is wrong with a kind, if anything: every bone it names
// must be in its rig, and its sizes and times must make sense.
func (k *Kind) Check() error {
	if k.Rig == nil || len(k.Rig.Bones) == 0 || len(k.Bones) != len(k.Rig.Bones) {
		return fmt.Errorf("creature %q has no skeleton", k.Name)
	}
	n := len(k.Rig.Bones)
	in := func(what string, i int, optional bool) error {
		if i >= 0 && i < n || (optional && i == -1) {
			return nil
		}
		return fmt.Errorf("creature %q: its %s is bone %d, and it has %d bones", k.Name, what, i, n)
	}
	if err := in("body", k.Body, !k.Gait); err != nil {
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
			!(math.Abs(l.Rest[0]) <= math.Pi && math.Abs(l.Rest[1]) <= math.Pi) {
			return fmt.Errorf("creature %q: leg %d has a wrong time or fold", k.Name, i+1)
		}
	}
	if !(k.Stand > 0 && k.Long > 0 && k.Tall > 0 && k.Wide > 0) || k.Gait && !(k.Trot > 0 && k.Stride > 0) {
		return fmt.Errorf("creature %q: its sizes and speeds must be above zero", k.Name)
	}
	if (k.Attack == nil) != (k.AttackClip == nil) || (k.Attack == nil) != (k.Act == nil) {
		return fmt.Errorf("creature %q: an attack needs its clip, and a clip its attack: give it with arm", k.Name)
	}
	if k.Attack != nil {
		if err := k.Attack.Check(); err != nil {
			return fmt.Errorf("creature %q: %w", k.Name, err)
		}
		if k.Clips[k.AttackClip.Name] != k.AttackClip {
			return fmt.Errorf("creature %q: its attack's clip %q is not one of its clips", k.Name, k.AttackClip.Name)
		}
	}
	if err := k.checkOwn("special", "armSpecial", k.Special, k.SpecialClip); err != nil {
		return err
	}
	if err := k.checkOwn("wild attack", "armWild", k.Wild, k.WildClip); err != nil {
		return err
	}
	if k.Wild != nil && (k.Wild == k.Special || k.WildClip == k.SpecialClip) {
		return fmt.Errorf("creature %q: its wild attack is its special", k.Name)
	}
	for i, t := range k.Tricks {
		if t.Attack == nil {
			return fmt.Errorf("creature %q: trick %d has no attack", k.Name, i+1)
		}
		if err := k.checkOwn("trick", "armTrick", t.Attack, t.Clip); err != nil {
			return err
		}
		if t.Attack == k.Special || t.Clip == k.SpecialClip || t.Attack == k.Wild || t.Clip == k.WildClip {
			return fmt.Errorf("creature %q: its trick %q is another of its attacks", k.Name, t.Attack.Name)
		}
	}
	return nil
}

// checkOwn checks an attack a kind has beside its Attack, with a clip of
// its own.
func (k *Kind) checkOwn(what, arm string, a *Attack, c *Clip) error {
	switch {
	case (a == nil) != (c == nil):
		return fmt.Errorf("creature %q: a %s needs its clip, and a clip its %s: give it with %s", k.Name, what, what, arm)
	case a == nil:
		return nil
	case k.Attack == nil || a == k.Attack || c == k.AttackClip:
		return fmt.Errorf("creature %q: a %s is a second attack with a clip of its own, beside its attack", k.Name, what)
	case k.Clips[c.Name] != c:
		return fmt.Errorf("creature %q: its %s's clip %q is not one of its clips", k.Name, what, c.Name)
	}
	if err := a.Check(); err != nil {
		return fmt.Errorf("creature %q: %w", k.Name, err)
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

	// Seed sets this creature apart from others of its kind: when it
	// twitches, blinks and looks about.
	Seed            uint64
	lived           float64   // seconds, for its twitches
	own, last, from []float64 // the values under the clip, those last shown, and those faded from
	lastClip        *Clip
	fade            float64
	// Eases says that one clip turns into the next over a moment (ease.go).
	Eases   bool
	easing  []float64
	lastAt  float64
	quiet   bool                  // no twitches: a picture that must join its own start
	springs [maxTrails][2]float64 // how far each trail leans, and how fast that changes

	attacking bool
	attackAt  float64 // seconds since the wind-up began
	// playing is a clip Show lays over the gait in place of the attack's,
	// or nil. attacking and attackAt then say it is laid, and how far in.
	playing *Clip
	// flinching says a flinch lies over all of it, flinchAt seconds in
	// (react.go).
	flinching bool
	flinchAt  float64
	slump     float64 // how much of a held stagger shows (Slump)
	// Room that is used again each time a clip is laid.
	vals, first, now []float64
	touched          []bool
	// toArea is how far the middle of the attack's ground was when the
	// wind-up began: how far a leap goes. 0 takes the leap the Path is
	// drawn for.
	toArea float64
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
	if stride > 0 {
		a.phase = math.Mod(a.phase+back*a.speed/stride*dt+1, 1)
	}
	a.breath = math.Mod(a.breath+breathRate*(1+1.5*a.run())*dt, 2*math.Pi)
	if k.Life != nil {
		a.trail(dt)
	} else {
		a.fade = math.Max(0, a.fade-dt/fadeTime)
	}
	if a.attacking {
		a.attackAt += dt
		if c := a.clip(); !c.Loop && a.attackAt >= c.Length() {
			a.attacking = false
		}
	}
}

// run is how much of the stride is a run and not a walk, from 0 to 1.
func (a *Animator) run() float64 {
	if !(a.Kind.Trot > 0) {
		return 0
	}
	return clamp(a.speed/a.Kind.Trot-0.5, 0, 1)
}

// StartAttack begins the creature's attack, as if its wind-up began now.
// It says no when one is going, or the kind has none.
func (a *Animator) StartAttack() bool {
	if a.Kind == nil || a.attacking || a.Kind.Attack == nil || a.Kind.AttackClip == nil {
		return false
	}
	a.attacking, a.attackAt, a.toArea, a.playing = true, 0, 0, nil
	return true
}

// AttackAt puts the creature since seconds into its attack, for a game
// that follows the server's clock. toArea is how far the middle of the
// attack's ground was from the creature's middle when the wind-up began.
// A time outside the attack ends it.
func (a *Animator) AttackAt(since, toArea float64) {
	if a.Kind == nil || a.Kind.Attack == nil || a.Kind.AttackClip == nil || !(since >= 0 && since < a.Kind.Attack.RecoverEnd) {
		a.attacking = false
		return
	}
	a.attacking, a.attackAt, a.playing = true, since, nil
	if toArea >= 0 && !math.IsInf(toArea, 0) {
		a.toArea = toArea
	}
}

// PlayAttackAt is AttackAt for whichever of its attacks the creature makes:
// its special, its wild attack and its tricks play their own clips, and every other its
// attack's. since is in
// that clip's own time.
func (a *Animator) PlayAttackAt(which *Attack, since, toArea float64) {
	a.AttackAt(since, toArea)
	if a.Kind == nil || which == nil || which == a.Kind.Attack {
		return
	}
	own, clip := a.Kind.Played(which)
	if own != which {
		return
	}
	a.attacking = since >= 0 && since < which.RecoverEnd
	if a.attacking {
		a.attackAt, a.playing = since, clip
	}
}

// Attacking gives the attack that is going as an action, or nil, the part
// of it the creature is in, and how long since its wind-up began.
func (a *Animator) Attacking() (act *pose.Action, phase pose.Phase, since float64) {
	if !a.attacking || !a.isAttack() {
		return nil, pose.Idle, 0
	}
	return a.Kind.Act, a.Kind.Act.PhaseAt(a.attackAt), a.attackAt
}

// Squash is how far the attack and a flinch squash or stretch the whole
// body, up and down about the ground: 1 when they do not.
func (a *Animator) Squash() float64 {
	if a.Kind == nil {
		return 1
	}
	more := a.flinchSquash()
	swell := a.swell()
	k := a.Kind
	if !a.attacking {
		if k.Life != nil {
			if c, t := a.act(); c != nil {
				vals, touched := a.room()
				vals[k.move(MoveSquash)] = 1
				c.lay(k, t, vals, touched)
				return more * (swell + (vals[k.move(MoveSquash)]-1)*(1-a.moving))
			}
		}
		return more * swell
	}
	sq := k.move(MoveSquash)
	vals, touched := a.room()
	vals[sq] = 1
	a.clip().lay(k, a.attackAt, vals, touched)
	return more * (vals[sq] + (swell-1)*math.Max(k.lifeUnder(a.clip(), a.attackAt), a.moving))
}

// room gives the room to lay a clip in, cleared.
func (a *Animator) room() ([]float64, []bool) {
	n := len(a.Kind.Joints)
	if len(a.vals) != n {
		a.vals, a.touched = make([]float64, n), make([]bool, n)
	}
	clear(a.vals)
	clear(a.touched)
	return a.vals, a.touched
}

// Stars gives how much the open cue's stars show, 0 to 1, and how far
// round they have gone, in turns, from the attack's own times.
func (a *Animator) Stars() (show, turn float64) {
	if !a.attacking || !a.isAttack() {
		return 0, 0
	}
	at := a.Kind.Attack
	since := a.attackAt - at.WindUp
	return StarsShow(since, a.attackAt-at.OpenEnd), math.Max(0, since) / StarsTurn
}

// Stance gives how far each bone is turned, and how high the rig's root is
// above the ground. It writes into s, which is made longer if it is too
// short, and gives it back.
func (a *Animator) Stance(s rig.Stance) (rig.Stance, float64) {
	fallen := a.attacking && a.playing != nil && a.playing == a.Kind.DeathClip() // no life in it
	if a.Kind.Life != nil && !fallen {
		return a.flinched(a.lively(s))
	}
	s, lift := a.gait(s)
	if a.attacking {
		s, lift = a.Kind.Laid(a.clip(), a.attackAt, s, lift, a)
	}
	if a.Eases && !fallen {
		s, lift = a.eased(s, lift)
	}
	return a.flinched(s, lift)
}

// Laid lays a clip over a stance and the root's height above the ground,
// t seconds from the clip's start, and gives them back: each joint a key
// sets is put in place, and a joint the keys leave out follows the stance
// under. A bone the clip turns has its turns made in the order of its
// file's turns. room, if not nil, is an Animator whose room is used.
func (k *Kind) Laid(c *Clip, t float64, s rig.Stance, lift float64, room *Animator) (rig.Stance, float64) {
	if room == nil {
		room = &Animator{Kind: k}
	}
	vals, touched := room.room()
	k.under(s, lift, vals)
	c.lay(k, t, vals, touched)
	return k.set(s, lift, vals, touched)
}

// set puts the values touched in a stance and the root's height.
func (k *Kind) set(s rig.Stance, lift float64, vals []float64, touched []bool) (rig.Stance, float64) {
	k.turnTo(s, vals, touched)
	if up := k.move(MoveUp); touched[up] {
		lift = k.Stand + vals[up]
	}
	return s, lift
}

// turnTo turns the bones that have a joint touched, from the values, each
// bone's turns in its file's order.
func (k *Kind) turnTo(s rig.Stance, vals []float64, touched []bool) {
	for i := range k.Joints {
		j := &k.Joints[i]
		if !touched[i] || j.Move != 0 {
			continue
		}
		// The bone's turns, made again in its order from the values.
		var turns rig.Turns
		p := 0
		for q := range k.Joints {
			if o := &k.Joints[q]; o.Bone == j.Bone && o.Move == 0 && p < len(turns) {
				turns[p] = rig.Turn{Axis: o.Axis, Angle: vals[q]}
				p++
			}
		}
		s[j.Bone] = turns
	}
}

// gait gives the stance of the creature's own movement, with no clip: the
// legs and the trunk as drawn by the code, for a kind with a gait, and
// standing still for one without. A bone is turned only about the axes
// its file gives it.
func (a *Animator) gait(s rig.Stance) (rig.Stance, float64) {
	k := a.Kind
	n := len(k.Rig.Bones)
	if cap(s) < n {
		s = make(rig.Stance, n)
	}
	s = s[:n]
	clear(s)
	if !k.Gait {
		return s, k.Stand
	}
	run := a.run()
	size := (swing + gallopMore*run) * a.moving
	for _, l := range k.Legs {
		at := l.Walk + (l.Gallop-l.Walk)*run
		p := 2 * math.Pi * (a.phase - at)
		// The leg swings forwards through the air and back along the ground.
		s[l.Upper] = rig.Turns{{Axis: rig.Pitch, Angle: l.Rest[0] + size*math.Sin(p)}}
		// It folds while it is coming forwards.
		lift := math.Max(0, math.Cos(p)) * a.moving
		s[l.Lower] = rig.Turns{{Axis: rig.Pitch, Angle: l.Rest[1] - l.Fold*fold*lift*(0.6+0.4*run)}}
	}
	breathe := 0.5 - 0.5*math.Cos(a.breath)
	// The trunk rocks a little at a run, and bends into a turn.
	rock := 0.07 * run * a.moving * math.Sin(4*math.Pi*a.phase)
	s[k.Body] = rig.Turns{{Axis: rig.Pitch, Angle: rock}, {Axis: rig.Yaw, Angle: 0.12 * a.turn}}
	if k.Head >= 0 {
		nod := 0.05*math.Sin(4*math.Pi*a.phase)*a.moving + 0.03*breathe
		s[k.Head] = rig.Turns{{Axis: rig.Yaw, Angle: 0.22 * a.turn}, {Axis: rig.Pitch, Angle: nod}}
	}
	if k.Jaw >= 0 {
		pant := 0.10 * breathe * (0.3 + 0.7*run)
		s[k.Jaw] = rig.Turns{{Axis: rig.Pitch, Angle: -pant}}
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
	for b := range s {
		for i, t := range s[b] {
			if t.Axis != rig.None && !k.turns(b, t.Axis) {
				s[b][i] = rig.Turn{}
			}
		}
	}
	lift := k.Stand + bob*a.moving*(0.4+0.6*run)*math.Sin(4*math.Pi*a.phase)
	return s, lift
}

// Shift is how far the attack has carried the creature's middle forwards,
// in blocks: its Path, stretched for a leap to how far the ground was.
func (a *Animator) Shift() float64 {
	if !a.attacking {
		return 0
	}
	if !a.isAttack() {
		// A clip that is not the attack carries the creature as its
		// root.forward keys draw it.
		k := a.Kind
		f := k.move(MoveForward)
		vals, touched := a.room()
		a.playing.lay(k, a.attackAt, vals, touched)
		return vals[f]
	}
	at := a.Kind.Attack
	to := a.toArea
	if to <= 0 && at.Leap {
		to = at.Path[len(at.Path)-1].Forward
	}
	return at.Forward(a.attackAt, to)
}

// Side is how far a clip has carried the creature's middle to its right,
// in blocks. Clips that hit cannot move sideways, so an attack has none.
func (a *Animator) Side() float64 {
	if !a.attacking || a.isAttack() {
		return 0
	}
	k := a.Kind
	side := k.move(MoveSide)
	vals, touched := a.room()
	a.playing.lay(k, a.attackAt, vals, touched)
	return vals[side]
}

// Motion is a movement of a creature to look at, by name.
type Motion struct {
	In     Input
	Attack bool // it attacks while it is watched, from start to end
}

// Motions are the movements every creature can be asked for by name. The
// speeds are shares of the kind's Trot.
var Motions = map[string]Motion{
	"stand":  {},
	"walk":   {In: Input{Forward: 0.45}},
	"run":    {In: Input{Forward: 1.6}},
	"turn":   {In: Input{Forward: 0.45, Turn: 1.6}},
	"attack": {Attack: true},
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
// in one picture: for an attack, the moment the hit lands.
func (a *Animator) Strike(m Motion) {
	a.Settle(m)
	if m.Attack && a.StartAttack() {
		a.pass(m, a.Kind.Attack.WindUp)
		a.attackAt = a.Kind.Attack.WindUp // exactly, whatever the frames add up to
	}
}

// At puts the creature into a movement at a time: for an attack, that
// long after its wind-up began, so one moment of it can be pictured.
func (a *Animator) At(m Motion, t float64) {
	k := a.Kind
	*a = Animator{Kind: k}
	a.Settle(m)
	if m.Attack && a.StartAttack() {
		a.pass(m, math.Max(0, t))
		if a.attacking {
			a.attackAt = math.Max(0, t)
		}
	}
}

// Watch settles the creature into a movement and calls see at each of n
// moments, every seconds apart. An attack is watched from its start to
// just before its end, whatever every is, and one moment is when its hit
// lands.
func (a *Animator) Watch(m Motion, n int, every float64, see func(i int)) {
	a.Settle(m)
	every = math.Max(every, frame)
	var times []float64
	if m.Attack && a.StartAttack() {
		times = a.Kind.Act.Moments(n)
	}
	for i := 0; i < n; i++ {
		switch {
		case i == 0:
		case times != nil:
			a.pass(m, times[i]-times[i-1])
			if a.attacking {
				a.attackAt = times[i]
			}
		default:
			a.pass(m, every)
		}
		see(i)
	}
}

// AttackRest is how long a creature rests between attacks when one is
// played over and over, in seconds.
const AttackRest = 0.8

// Play moves a movement on by a time when it is played over and over. rest
// is the caller's count of the seconds since the last attack ended; Play
// gives it back.
func (a *Animator) Play(m Motion, rest, dt float64) float64 {
	if m.Attack && !a.attacking {
		if rest += dt; rest >= AttackRest {
			rest = 0
			a.StartAttack()
		}
	}
	a.Advance(a.input(m), dt)
	return rest
}
