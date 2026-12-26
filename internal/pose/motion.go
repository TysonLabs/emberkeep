package pose

import (
	"math"
	"sort"
)

// Motion is a movement to look at, by name: what the body does to get into
// it, and then what it does while it is watched. It is for pictures and
// tools, not for play.
type Motion struct {
	Lead Input // what the body does first, for long enough to settle
	Then Input // what it does while it is watched
	// Still is how many frames of Then, at StrikeFrame, show the movement
	// at its clearest in one picture.
	Still int
	// Through is set for a movement that Input.Roll carries from start to
	// end, such as a dodge roll: to watch it, Roll must go from 0 to 1.
	// With an action over it, the roll starts as the action's strike
	// does (RollFrom) and takes RollTime, so the tuck is seen taking the
	// action over.
	Through bool
	// Act is the action the body does while it is watched, if any. It is
	// watched from its start to its end.
	Act *Action
	// Stance is the stance the movement shows, if any: the body holds it,
	// and one playing is one turn of its loop.
	Stance *Action
	// Next is the movement after this one, for a tool's preview of a
	// crossfade (-then): it begins when this one's first part ends
	// (First), and plays its own first part. It may have a Next of its
	// own: a chain of several (Parts). See Chain.
	Next *Motion
	// Fade, when OwnFade is set, is the time every crossfade of the
	// movement takes, in seconds, in place of the blending file's
	// (-blend).
	Fade    float64
	OwnFade bool
	// Spin turns the body where it stands, in radians a second: Loop turns
	// Input.Facing by it. For a tool, to see the feet planted.
	Spin float64
	// Script, when set, is a scripted preview of grounded movement (#235):
	// what the body is asked to do, part after part, its speed changing
	// as the game's movement changes it. One playing goes through every
	// part, and then it starts again. Lead and Then are its first part.
	// Still counts frames from its start.
	Script []Part
}

// Part is one part of a Script.
type Part struct {
	// In is what the body is asked to do. Its Forward and Right are the
	// speeds asked for; the body's own go toward them.
	In  Input
	For float64 // seconds
	// Grip is the share of the gap to the speeds asked for that closes
	// each 1/60 s tick, as in the game's movement (internal/physics): 0.30
	// on the ground, 0.34 to a stop, 0.5 in a dodge roll. 0 or 1 takes the
	// speeds at once.
	Grip float64
	// Roll carries a dodge roll from its start to its end over the part.
	Roll bool
}

// script makes a Script's movement. still is the moment it shows best in
// one picture, in seconds from its start.
func script(still float64, parts ...Part) Motion {
	m := Motion{Script: parts, Still: int(math.Round(still / StrikeFrame))}
	m.Lead = m.scriptAt(0)
	m.Then = m.Lead
	return m
}

// scriptLength is how long one playing of a Script takes, in seconds.
func (m Motion) scriptLength() float64 {
	var t float64
	for _, p := range m.Script {
		t += p.For
	}
	return t
}

// scriptAt gives what the body does a time into a Script's playing, in
// seconds: the speeds asked for by the part it is in, reached as the
// game's movement reaches them, and the change of speed (Input.Accel).
func (m Motion) scriptAt(t float64) Input {
	if len(m.Script) == 0 {
		return Input{}
	}
	first := m.Script[0].In
	vel := [2]float64{first.Forward, first.Right}
	for i, p := range m.Script {
		if t < p.For || i == len(m.Script)-1 {
			s := clamp(t, 0, p.For)
			in := p.In
			var acc [2]float64
			vel, acc = p.speed(vel, s)
			in.Forward, in.Right = vel[0], vel[1]
			in.Accel, in.AccelKnown = acc, true
			if p.Roll && p.For > 0 {
				in.Roll = clamp(s/p.For, 1e-9, 1)
			}
			return in
		}
		vel, _ = p.speed(vel, p.For)
		t -= p.For
	}
	return first
}

// speed gives the body's speed s seconds into the part, from v0 at its
// start, and its change of speed then, in blocks a second per second, as
// the game has them: its movement runs a tick at the part's start and
// one every 1/60 s after, and each tick closes Grip of the gap.
func (p Part) speed(v0 [2]float64, s float64) (vel, acc [2]float64) {
	want := [2]float64{p.In.Forward, p.In.Right}
	if !(p.Grip > 0 && p.Grip < 1) {
		return want, acc
	}
	n := math.Floor(s/scriptTick + 1e-9) // the ticks before this one
	k := math.Pow(1-p.Grip, n)
	for i := range vel {
		vel[i] = want[i] + (v0[i]-want[i])*k*(1-p.Grip)
		acc[i] = (want[i] - v0[i]) * k * p.Grip / scriptTick
	}
	return vel, acc
}

// RollTime is how long a dodge roll takes when an action is shown over
// one, in seconds: as long as the game's roll (internal/physics).
const RollTime = 0.42

// RollFrom is when the dodge roll starts in a preview of an action over
// one, in seconds from the action's start: as its strike starts, or a
// third of the way through a clip that does not hit. The roll takes the
// action over there (issue #202).
func RollFrom(act *Action) float64 {
	if act.NoHit {
		return act.Length() / 3
	}
	return act.WindUp
}

// RollCancels says whether the movement is an action over a dodge roll
// whose roll starts before the action's hit: the roll cancels the hit,
// as it does in the game (#202).
func (m Motion) RollCancels() bool {
	return m.Through && m.Act != nil && m.Act.ShowsHit() && RollFrom(m.Act) < m.Act.HitTime()
}

// chainHold is how long a movement with neither an action nor a stance
// plays before the next one of a chain, in seconds.
const chainHold = 0.6

// First is how long the movement plays before the next one of a chain
// begins, in seconds: its action, one turn of its stance, or chainHold.
func (m Motion) First() float64 {
	switch {
	case m.Act != nil:
		return m.Act.Length()
	case m.Stance != nil && m.Stance.Length() > 0:
		return m.Stance.Length()
	}
	return chainHold
}

// OnBase gives the movement with its action or stance laid over another
// movement, the base, in place of standing (-base): a swing over a walk,
// a sprint or a dodge roll. The body is in fighting mode in the base when
// it is in this movement.
func (m Motion) OnBase(base Motion) Motion {
	out := m
	out.Lead, out.Then, out.Through, out.Still, out.Spin = base.Lead, base.Then, base.Through, base.Still, base.Spin
	out.Lead.Ready, out.Then.Ready = m.Lead.Ready, m.Then.Ready
	return out
}

// Chain gives the movement followed by next, for a preview of the
// crossfade from one to the other (-then). A movement that is a chain
// already gets next after its last movement. fade is the time the
// crossfades take, in seconds, or below 0 for the blending file's.
func (m Motion) Chain(next Motion, fade float64) Motion {
	next.Next = nil
	if m.Next != nil {
		rest := m.Next.Chain(next, fade)
		m.Next = &rest
	} else {
		m.Next = &next
	}
	m.Fade, m.OwnFade = fade, fade >= 0
	if !m.OwnFade {
		m.Fade = 0
	}
	return m
}

var standing = Input{Ground: true}

// The relaxed rest of the open world (#270): standing, running and
// sprinting in Build Mode, and in Fighting Mode.
var (
	buildStanding = Input{Ground: true, Rest: RestRelaxed}
	buildRunning  = Input{Forward: 9, Ground: true, Rest: RestRelaxed}
	buildSprint   = Input{Forward: 14, Ground: true, Rest: RestRelaxed}
	fightStanding = Input{Ground: true, Ready: true, Rest: RestRelaxed}
	fightRunning  = Input{Forward: 9, Ground: true, Ready: true, Rest: RestRelaxed}
	fightSprint   = Input{Forward: 14, Ground: true, Ready: true, Rest: RestRelaxed}
	// The Bow's own rest (#341).
	bowStanding = Input{Ground: true, Ready: true, Rest: RestBow}
	bowRunning  = Input{Forward: 9, Ground: true, Ready: true, Rest: RestBow}
	bowSprint   = Input{Forward: 14, Ground: true, Ready: true, Rest: RestBow}
	// The Fire Staff's own rest (#342).
	staffStanding = Input{Ground: true, Ready: true, Rest: RestStaff}
	staffRunning  = Input{Forward: 9, Ground: true, Ready: true, Rest: RestStaff}
	staffSprint   = Input{Forward: 14, Ground: true, Ready: true, Rest: RestStaff}
	// The Ember Censer's own rest (#343).
	censerStanding = Input{Ground: true, Ready: true, Rest: RestCenser}
	censerRunning  = Input{Forward: 9, Ground: true, Ready: true, Rest: RestCenser}
)

// readyStanding stands in fighting mode: in the Ready stance, as the body
// is when it attacks in the game.
var readyStanding = Input{Ground: true, Ready: true}

// StrikeFrame is the length of one frame of a Motion, in seconds.
const StrikeFrame = 1.0 / 120

// leadFrames is how many frames of Lead settle the body.
const leadFrames = 170

// Motions are the movements that can be asked for by name.
var Motions = map[string]Motion{
	"stand":  {Lead: Input{Ground: true}, Then: Input{Ground: true}, Still: 30},
	"walk":   {Lead: Input{Forward: 3, Ground: true}, Then: Input{Forward: 3, Ground: true}, Still: 30},
	"run":    {Lead: Input{Forward: 9, Ground: true}, Then: Input{Forward: 9, Ground: true}, Still: 30},
	"sprint": {Lead: Input{Forward: 14, Ground: true}, Then: Input{Forward: 14, Ground: true}, Still: 30},
	"back":   {Lead: Input{Forward: -6, Ground: true}, Then: Input{Forward: -6, Ground: true}, Still: 30},
	"strafe": {Lead: Input{Right: 8, Ground: true}, Then: Input{Right: 8, Ground: true}, Still: 30},
	"jump":   {Lead: Input{Forward: 9, Ground: true}, Then: Input{Forward: 9, Up: 14}, Still: 30},
	"fall":   {Lead: Input{Forward: 4, Up: 5}, Then: Input{Forward: 4, Up: -30}, Still: 30},
	"land":   {Lead: Input{Forward: 4, Up: -30}, Then: Input{Forward: 4, Ground: true}, Still: 12}, // the bottom of the crouch
	"roll":   {Lead: Input{Forward: 9, Ground: true}, Then: Input{Forward: 19, Ground: true, Roll: 0.4}, Still: 30, Through: true},
	"swim":   {Lead: Input{Forward: 5, Swim: true}, Then: Input{Forward: 5, Swim: true}, Still: 30},
	"tread":  {Lead: Input{Swim: true}, Then: Input{Swim: true}, Still: 30},
	// Turning where it stands, half a turn a second, with the feet planted.
	"turn in place": {Lead: Input{Ground: true}, Then: Input{Ground: true}, Still: 30, Spin: math.Pi},

	"ready": {Lead: readyStanding, Then: readyStanding, Still: 30, Stance: Ready},
	// On foot and sprinting in fighting mode: Ready held, for the
	// first-person bob.
	"ready run":    {Lead: Input{Forward: 9, Ground: true, Ready: true}, Then: Input{Forward: 9, Ground: true, Ready: true}, Still: 30},
	"ready sprint": {Lead: Input{Forward: 14, Ground: true, Ready: true}, Then: Input{Forward: 14, Ground: true, Ready: true}, Still: 30},
	"slash":        {Lead: readyStanding, Then: readyStanding, Act: Slash},
	"combo":        {Lead: readyStanding, Then: readyStanding, Act: Combo},
	"combo-broken": {Lead: readyStanding, Then: readyStanding, Act: ComboBroken},
	"chop":         {Lead: readyStanding, Then: readyStanding, Act: Chop},
	"thrust":       {Lead: readyStanding, Then: readyStanding, Act: Thrust},
	"block":        {Lead: readyStanding, Then: readyStanding, Act: Block},
	"slam":         {Lead: readyStanding, Then: readyStanding, Act: Slam},
	"cast":         {Lead: readyStanding, Then: readyStanding, Act: Cast},
	// The Bow's shot and volley (#341), from its own rest, as the game
	// plays them.
	"bow-shot":   {Lead: bowStanding, Then: bowStanding, Act: BowShot},
	"volley":     {Lead: bowStanding, Then: bowStanding, Act: Volley},
	"bow idle":   {Lead: bowStanding, Then: bowStanding, Still: 30},
	"bow run":    {Lead: bowRunning, Then: bowRunning, Still: 30},
	"bow sprint": {Lead: bowSprint, Then: bowSprint, Still: 30},
	// The Fire Staff's bolt and cast (#342), from its own rest.
	"staff-bolt":   {Lead: staffStanding, Then: staffStanding, Act: StaffBolt},
	"staff-cast":   {Lead: staffStanding, Then: staffStanding, Act: StaffCast},
	"staff idle":   {Lead: staffStanding, Then: staffStanding, Still: 30},
	"staff run":    {Lead: staffRunning, Then: staffRunning, Still: 30},
	"staff sprint": {Lead: staffSprint, Then: staffSprint, Still: 30},
	// Each weapon stance alone, held in place of Ready, as a tool shows a
	// stance (moveMotion).
	"bow-idle":     {Lead: bowStanding, Then: bowStanding, Still: 30, Stance: Stances["bow-idle"]},
	"bow-ready":    {Lead: bowStanding, Then: bowStanding, Still: 30, Stance: Stances["bow-ready"]},
	"staff-idle":   {Lead: staffStanding, Then: staffStanding, Still: 30, Stance: Stances["staff-idle"]},
	"staff-run":    {Lead: staffStanding, Then: staffStanding, Still: 30, Stance: Stances["staff-run"]},
	"staff-ready":  {Lead: staffStanding, Then: staffStanding, Still: 30, Stance: Stances["staff-ready"]},
	"censer-idle":  {Lead: censerStanding, Then: censerStanding, Still: 30, Stance: Stances["censer-idle"]},
	"censer-ready": {Lead: censerStanding, Then: censerStanding, Still: 30, Stance: Stances["censer-ready"]},
	// The Ember Censer's swing and blessing (#343), from its own rest.
	"censer-swing": {Lead: censerStanding, Then: censerStanding, Act: CenserSwing},
	"blessing":     {Lead: censerStanding, Then: censerStanding, Act: Blessing},
	"censer-hug":   {Lead: censerStanding, Then: censerStanding, Act: CenserHug},
	"censer-spin":  {Lead: censerStanding, Then: censerStanding, Act: CenserSpin},
	"censer-blow":  {Lead: censerStanding, Then: censerStanding, Act: CenserBlow},
	"censer-set":   {Lead: censerStanding, Then: censerStanding, Act: CenserSet},
	"censer-mend":  {Lead: censerStanding, Then: censerStanding, Act: CenserMend},
	"censer-pulse": {Lead: censerStanding, Then: censerStanding, Act: CenserPulse},
	// The weapon skills' own clips (#371 S5).
	"spin":          {Lead: readyStanding, Then: readyStanding, Act: Spin},
	"shield-bang":   {Lead: readyStanding, Then: readyStanding, Act: ShieldBang},
	"shield-charge": {Lead: readyStanding, Then: readyStanding, Act: ShieldCharge},
	"bow-leap":      {Lead: bowStanding, Then: bowStanding, Act: BowLeap},
	"bow-triple":    {Lead: bowStanding, Then: bowStanding, Act: BowTriple},
	"bow-pierce":    {Lead: bowStanding, Then: bowStanding, Act: BowPierce},
	"bow-snare":     {Lead: bowStanding, Then: bowStanding, Act: BowSnare},
	"bow-volley":    {Lead: bowStanding, Then: bowStanding, Act: BowVolley},
	"censer idle":   {Lead: censerStanding, Then: censerStanding, Still: 30},
	"censer run":    {Lead: censerRunning, Then: censerRunning, Still: 30},

	// Scripted previews of grounded movement (#235): the leans and
	// settles, with the speeds changing as the game's movement changes
	// them.
	"start": script(0.5,
		Part{In: Input{Ground: true}, For: 0.4},
		Part{In: Input{Forward: 9, Ground: true}, For: 1, Grip: 0.30}),
	"stop": script(0.55,
		Part{In: Input{Forward: 9, Ground: true}, For: 0.4},
		Part{In: Input{Ground: true}, For: 1, Grip: 0.34}),
	"strafe start": script(0.5,
		Part{In: Input{Ground: true}, For: 0.4},
		Part{In: Input{Right: 9, Ground: true}, For: 0.7, Grip: 0.30},
		Part{In: Input{Forward: 9, Ground: true}, For: 0.8, Grip: 0.30}),
	"combat run": script(1.2,
		Part{In: Input{Ground: true, Ready: true}, For: 0.4},
		Part{In: Input{Forward: 9, Ground: true, Ready: true}, For: 1.2, Grip: 0.30},
		Part{In: Input{Ground: true, Ready: true}, For: 0.8, Grip: 0.34}),
	// The relaxed rest of the open world (#270): the idle and the run of
	// Build Mode (empty hands) and of Fighting Mode (weapon and shield
	// held), the B switch from one mode to the other and back, and a
	// slash from the fighting idle and from the fighting run, which comes
	// up into the Ready guard and goes back down after.
	"build idle":   {Lead: buildStanding, Then: buildStanding, Still: 30},
	"build run":    {Lead: buildRunning, Then: buildRunning, Still: 30},
	"build sprint": {Lead: buildSprint, Then: buildSprint, Still: 30},
	"fight idle":   {Lead: fightStanding, Then: fightStanding, Still: 30},
	"fight run":    {Lead: fightRunning, Then: fightRunning, Still: 30},
	"fight sprint": {Lead: fightSprint, Then: fightSprint, Still: 30},
	"mode switch": script(0.7,
		Part{In: buildStanding, For: 0.6},
		Part{In: fightStanding, For: 0.8},
		Part{In: buildStanding, For: 0.8}),
	"fight idle slash": {Lead: fightStanding, Then: fightStanding, Act: Slash},
	"fight run slash":  {Lead: fightRunning, Then: fightRunning, Act: Slash},
	"land settle": script(0.5,
		Part{In: Input{Up: -30}, For: 0.4},
		Part{In: Input{Ground: true}, For: 0.8}),
	"roll exit": script(0.82,
		Part{In: Input{Ground: true}, For: 0.4},
		Part{In: Input{Forward: 19, Ground: true}, For: RollTime, Grip: 0.5, Roll: true},
		Part{In: Input{Ground: true}, For: 0.8, Grip: 0.34}),
}

// codeMotions are the names of the movements of the code: a new
// movement's clip may not take one.
var codeMotions = func() map[string]bool {
	out := map[string]bool{}
	for n := range Motions {
		out[n] = true
	}
	return out
}()

// moveMotion is how a tool shows a new movement. A loop is held as a
// stance, in place of Ready. A clip that hits is an attack, from the
// Ready stance as the built-in attacks are; one that does not hit (an
// emote, a hit reaction, a death) is from standing. Build Mode's swing
// (BuildSwing, #280) is from the Build Mode stand, as the game plays it.
func moveMotion(a *Action) Motion {
	switch {
	case a.Name == BuildSwing && a.NoHit:
		return Motion{Lead: buildStanding, Then: buildStanding, Act: a}
	case a.Loop:
		return Motion{Lead: readyStanding, Then: readyStanding, Still: 30, Stance: a}
	case a.NoHit:
		return Motion{Lead: standing, Then: standing, Act: a}
	}
	return Motion{Lead: readyStanding, Then: readyStanding, Act: a}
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

// Settle runs the lead of a movement, so that the body is ready to be
// watched doing it.
func (a *Animator) Settle(m Motion) {
	a.loop = nil
	a.SetFade(-1)
	if m.OwnFade {
		a.SetFade(m.Fade)
	}
	if m.Stance != nil && m.Stance != Ready {
		a.loop = m.Stance // a new movement's loop, in place of Ready
	}
	for i := 0; i < leadFrames; i++ {
		a.Advance(m.Lead, StrikeFrame)
	}
	if m.Lead.Ready {
		// Fully in the stance, at the start of its loop, so a playing
		// starts where the stance's clip does.
		a.readyW, a.readyAt = 1, 0
	}
}

// Strike puts the body into a movement at the moment that shows it best in
// one picture. For an action that is the moment its hit lands, or the
// middle of its strike if it hits nothing.
func (a *Animator) Strike(m Motion) {
	a.Settle(m)
	if m.Script != nil {
		t := 0.0
		a.passScript(m, &t, float64(m.Still)*StrikeFrame)
		return
	}
	if m.Next != nil {
		// The middle of the crossfade into the next movement.
		var t float64
		started := 0
		if m.Act != nil {
			a.Start(m.Act)
		}
		a.passChain(m, &t, m.First(), &started)
		a.passChain(m, &t, m.First()+a.crossfade(m.firstName(), m.Next.firstName())/2+StrikeFrame, &started)
		return
	}
	if m.Act != nil {
		a.Start(m.Act)
		till := m.Act.HitTime()
		switch {
		case m.Act.NoHit:
			till = m.Act.Length() / 2
		case !m.Act.ShowsHit():
			till = m.Act.WindUp + m.Act.Strike/2
		}
		if m.Through {
			a.passRolling(m, 0, till)
		} else {
			a.pass(m.Then, till)
		}
		return
	}
	for i := 0; i < m.Still; i++ {
		a.Advance(m.Then, StrikeFrame)
	}
}

// pass moves the body on by a time, a frame at a time.
func (a *Animator) pass(in Input, time float64) {
	steps := int(time / StrikeFrame)
	for s := 0; s < steps; s++ {
		a.Advance(in, StrikeFrame)
	}
	if rest := time - float64(steps)*StrikeFrame; rest > 1e-9 {
		a.Advance(in, rest)
	}
}

// Watch settles the body into a movement and then calls see with the pose
// at each of n moments, every seconds apart. A movement that runs Through
// goes from its start to its end over the n moments.
func (a *Animator) Watch(m Motion, n int, every float64, see func(i int, p Pose)) {
	a.Settle(m)
	if every < StrikeFrame {
		every = StrikeFrame
	}
	if m.Script != nil {
		// From the start of the script, every seconds apart; past its end
		// it starts again.
		t := 0.0
		for i := 0; i < n; i++ {
			a.passScript(m, &t, every*float64(i))
			see(i, a.Pose())
		}
		return
	}
	if m.Next != nil {
		// A chain: from the start of the first to the end of the last's
		// first part, evenly.
		end := m.chainLength() * 0.999
		if m.Act != nil {
			a.Start(m.Act)
		}
		var t float64
		started := 0
		for i := 0; i < n; i++ {
			if n > 1 {
				a.passChain(m, &t, end*float64(i)/float64(n-1), &started)
			}
			see(i, a.Pose())
		}
		return
	}
	var times []float64
	if m.Act != nil {
		a.Start(m.Act)
		times = m.Act.Moments(n)
	}
	for i := 0; i < n; i++ {
		in := m.Then
		if m.Through && times == nil {
			in.Roll = 0
			if n > 1 {
				in.Roll = float64(i) / float64(n-1)
			}
			// Roll says how far through; nothing has to pass between
			// moments for it to move on.
			a.Advance(in, StrikeFrame)
		} else if times != nil {
			if i > 0 {
				if m.Through { // an action over a dodge roll: the roll starts during the action
					a.passRolling(m, times[i-1], times[i])
				} else {
					a.pass(in, times[i]-times[i-1])
				}
			}
		} else if i > 0 {
			a.pass(in, every)
		}
		see(i, a.Pose())
	}
}

// passScript moves a Script on, a frame at a time, from *t to the time
// to, in seconds from its start.
func (a *Animator) passScript(m Motion, t *float64, to float64) {
	for *t < to-1e-12 {
		step := math.Min(StrikeFrame, to-*t)
		a.Advance(m.Loop(*t), step)
		*t += step
	}
}

// ActionRest is how long the body rests between one playing of an action
// and the next, in seconds.
const ActionRest = 0.7

// Play moves a movement on by a time, when it is played over and over.
// clock is how long it has been playing, in seconds. An action is begun
// again each time the body has rested after the last.
func (a *Animator) Play(m Motion, clock, dt float64) {
	if m.Next != nil {
		// A chain starts its action at the start of each playing, and each
		// next movement's when the part before it ends.
		p := m.Period()
		at, was := math.Mod(clock+dt, p), math.Mod(clock, p)
		if at < was { // a new playing
			a.Stop()
			if m.Act != nil {
				a.Start(m.Act)
			}
		} else {
			for i, start := range m.PartStarts() {
				if i > 0 && was < start && at >= start {
					a.StartPart(m, i)
				}
			}
		}
		a.Advance(m.Loop(clock), dt)
		return
	}
	if m.Act != nil && (a.act == nil || a.Held()) {
		if a.rest += dt; a.rest >= ActionRest {
			a.rest = 0
			a.Stop() // a clip that holds holds through the rest
			a.Start(m.Act)
		}
	}
	a.Advance(m.Loop(clock), dt)
}

// How long each part of a movement plays when it is shown over and over.
const (
	loopLead    = 0.9 // seconds of the lead
	loopThen    = 0.7 // seconds of the movement itself
	loopThrough = 0.5 // seconds a movement that runs Through takes
)

// Period is how long a movement takes before it starts again when it is
// played over and over, in seconds: an action and the rest after it, or a
// lead and the movement after it. A movement that is the same all the way
// through, such as a run, does not start again: its Period is 0.
func (m Motion) Period() float64 {
	switch {
	case m.Script != nil:
		return m.scriptLength()
	case m.Next != nil:
		return m.chainLength() + ActionRest
	case m.Act != nil:
		return m.Act.Length() + ActionRest
	case m.Stance != nil:
		return m.Stance.Length()
	case m.Through:
		return loopLead + loopThrough
	case m.Lead != m.Then:
		return loopLead + loopThen
	}
	return 0
}

// Loop gives what the body does at a time, in seconds, when a movement is
// played over and over. A movement that is the same all the way through,
// such as a run, just carries on. One that has a lead, such as a jump,
// plays its lead and then itself, and starts again.
func (m Motion) Loop(t float64) Input {
	in := m.loopAt(t)
	in.Facing = m.Spin * t // a turn in place
	return in
}

// loopAt is Loop, before the spin.
func (m Motion) loopAt(t float64) Input {
	if m.Script != nil {
		at := math.Mod(t, m.scriptLength())
		if at < 0 || math.IsNaN(at) {
			at = 0
		}
		return m.scriptAt(at)
	}
	if m.Next != nil {
		at := math.Mod(t, m.Period())
		if at < 0 || math.IsNaN(at) {
			at = 0
		}
		parts, starts := m.Parts(), m.PartStarts()
		for i := len(parts) - 1; i > 0; i-- {
			if at >= starts[i] {
				return parts[i].partInput(at - starts[i])
			}
		}
		return m.partInput(at)
	}
	if m.Act != nil && m.Through {
		at := math.Mod(t, m.Period())
		if at < 0 || math.IsNaN(at) {
			at = 0
		}
		return m.partInput(at)
	}
	if !m.Through && m.Lead == m.Then {
		return m.Then
	}
	then := loopThen
	if m.Through {
		then = loopThrough
	}
	at := math.Mod(t, loopLead+then)
	if at < 0 || math.IsNaN(at) {
		at = 0
	}
	if at < loopLead {
		return m.Lead
	}
	in := m.Then
	if m.Through {
		in.Roll = (at - loopLead) / then
	}
	return in
}

// partInput is what the body does a time into the movement's own playing,
// in seconds: Then, with an action over a dodge roll rolling from
// RollFrom for RollTime (into the rest if the action ends first).
func (m Motion) partInput(at float64) Input {
	in := m.Then
	if m.Through {
		in.Roll = 0
		if m.Act != nil {
			from := RollFrom(m.Act)
			if at > from && at < from+RollTime {
				in.Roll = clamp((at-from)/RollTime, 1e-9, 1)
			}
		} else {
			in.Roll = clamp(at/chainHold, 0, 1)
		}
	}
	return in
}

// firstName is the name a crossfade knows the movement's first part by:
// its action's or its stance's, or walking or standing.
func (m Motion) firstName() string {
	switch {
	case m.Act != nil:
		return m.Act.Name
	case m.Stance != nil:
		return m.Stance.Name
	case m.Then.Ready:
		return Ready.Name
	case m.Then.Forward != 0 || m.Then.Right != 0:
		return FadeWalk
	}
	return FadeStand
}

// Parts gives the movements of a chain, in order: the movement itself,
// then each Next.
func (m Motion) Parts() []Motion {
	out := []Motion{m}
	for n := m.Next; n != nil && len(out) < maxParts; n = n.Next {
		out = append(out, *n)
	}
	return out
}

// maxParts is the most movements a chain has: more are not played.
const maxParts = 16

// PartStarts gives when each movement of a chain begins, in seconds from
// its start: each when the first part of the one before it ends.
func (m Motion) PartStarts() []float64 {
	parts := m.Parts()
	out := make([]float64, len(parts))
	for i := 1; i < len(parts); i++ {
		out[i] = out[i-1] + parts[i-1].First()
	}
	return out
}

// chainLength is how long a chain plays before its rest: the first parts
// of all its movements.
func (m Motion) chainLength() float64 {
	parts, starts := m.Parts(), m.PartStarts()
	return starts[len(starts)-1] + parts[len(parts)-1].First()
}

// StartNext begins the next movement of a chain after the first's. It is
// exported for the playground's fixed-tick timeline.
func (a *Animator) StartNext(m Motion) { a.StartPart(m, 1) }

// StartPart begins the movement i of a chain (Parts) after the one before
// it. It is exported for the playground's fixed-tick timeline.
func (a *Animator) StartPart(chain Motion, i int) {
	parts := chain.Parts()
	if i < 1 || i >= len(parts) {
		return
	}
	m := parts[i-1]
	if a.act != nil { // a tick's rounding can leave the first a hair from its end
		a.Stop()
	}
	next := parts[i]
	// A stance is itself the source clip when an action follows it.
	// Mark a fade as present even when its old target pair had no time, so
	// fadeInto uses this source rather than inferring the newly selected
	// stance below.
	if m.Act == nil && m.Stance != nil && next.Act != nil {
		a.fade = fade{on: true, from: m.Stance, fromName: m.Stance.Name, at: m.First()}
	}
	a.loop = nil
	if next.Stance != nil && next.Stance != Ready {
		a.loop = next.Stance
	}
	if m.Stance != next.Stance {
		a.readyAt = 0
	}
	if next.Act != nil {
		a.Start(next.Act)
		return
	}
	// An action may have ended naturally just before this handoff. Its
	// ordinary fade guessed from the first movement's input; replace it
	// with the movement that really follows, even when the guessed pair
	// had no fade at all.
	if m.Act != nil {
		at := m.Act.Length()
		if a.fade.from == m.Act {
			at = a.fade.at
		}
		a.fade = fade{from: m.Act, fromName: m.Act.Name, at: at, length: a.crossfade(m.Act.Name, next.firstName())}
		a.fade.on = a.fade.length > 0
	}
}

// passChain moves a chain on, a frame at a time, from *t to the time to,
// in seconds from its start, and begins each next movement as the part
// before it ends. *started counts the movements begun after the first.
func (a *Animator) passChain(m Motion, t *float64, to float64, started *int) {
	starts := m.PartStarts()
	for *t < to-1e-12 {
		for *started+1 < len(starts) && *t >= starts[*started+1]-1e-9 {
			*started++
			a.StartPart(m, *started)
		}
		step := math.Min(StrikeFrame, to-*t)
		if n := *started + 1; n < len(starts) && *t < starts[n] && *t+step > starts[n] {
			step = starts[n] - *t // the next begins exactly when the one before ends
		}
		a.Advance(m.Loop(*t), step)
		*t += step
	}
}

// passRolling moves an action over a dodge roll on from one time to
// another, in seconds from the action's start, a frame at a time, with
// the roll starting during the action (partInput).
func (a *Animator) passRolling(m Motion, from, to float64) {
	for t := from; t < to-1e-12; {
		step := math.Min(StrikeFrame, to-t)
		a.Advance(m.partInput(t+step), step)
		t += step
	}
}
