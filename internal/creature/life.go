package creature

import (
	"errors"
	"fmt"
	"math"

	"github.com/TysonLabs/emberkeep/internal/rig"
)

// Life is the small movement that keeps a creature alive between its
// attacks, made by the code from the numbers in its file: it breathes, its
// ears and nose twitch, it blinks and looks about, it hops along when it
// moves, and what hangs from it trails behind. It is drawn over the gait,
// or over standing still, and fades out under a clip that sets the same
// joints and back in as the clip ends. It changes nothing the server knows.
type Life struct {
	// Breathe is how much the whole body swells with a breath, as a share
	// of its height.
	Breathe  float64
	Waves    []Wave
	Twitches []Twitch
	Trails   []Trail
	// Walk and Run are how it steps along, or nil for a creature that
	// glides. One turns into the other as it nears the kind's Trot.
	Walk, Run *Footing
	// Keeps are the bones that go on stepping under an attack made on the
	// move, and how much of it they keep, by bone; Steady are the bones
	// that stay facing the way it goes while the trunk twists.
	Keeps  []float64
	Steady []bool
	// Acts are clips it plays now and then while it stands: one in each
	// ActEvery seconds.
	Acts     []string
	ActEvery float64
	// Also are clips that a game may play in place of its attack's, for a
	// change: they wind up, hit and end at the same times.
	Also []string
	// joints is the place in the kind's Joints of each bone's turn about
	// each axis, or -1.
	joints [][rig.Yaw + 1]int
}

// Wave turns a bone to and fro with the breath.
type Wave struct {
	Bone  int
	Axis  rig.Axis
	Angle float64 // the most it turns, in radians
	Lag   float64 // how far behind the breath it is, in breaths
}

// Twitch turns bones for a moment, now and then.
type Twitch struct {
	Bones  []int
	Axis   rig.Axis
	Angle  float64
	Long   float64 // seconds it lasts
	Times  float64 // flicks in it, for a flick
	Every  float64 // seconds between two of them, on average
	Shape  string  // flick, hold or snap
	Either bool    // to one side or the other, by chance
	Still  bool    // only when the creature is not moving
}

// Footing is one way of stepping along.
type Footing struct {
	Hops           float64 // times it leaves the ground in a stride
	Height, Squash float64 // how high, in blocks, and how much it stretches
	Swings         []Wave  // bones that swing with it; Lag is in strides
}

// Trail is a bone that is dragged behind, on a spring: it leans by Run at
// a full stride and by Turn for each radian a second of turning, and
// swings past before it settles.
type Trail struct {
	Bone      int
	Axis      rig.Axis
	Run, Turn float64
	Follow    float64 // how fast the spring is, in radians a second
}

const (
	maxTrails   = 12
	trailDamp   = 0.32 // of the damping that would stop it swinging past
	lifeOut     = 0.15 // seconds a clip takes to still it, and
	lifeBack    = 0.30 // before the clip's end that it comes back
	lifeStep    = 1.0 / 120
	lifeEntries = 64 // the most of any list in the file
)

type lifeFile struct {
	Breathe  float64      `json:"breathe,omitempty"`
	Waves    []waveFile   `json:"waves,omitempty"`
	Twitches []twitchFile `json:"twitches,omitempty"`
	Move     *moveFile    `json:"move,omitempty"`
	Acts     *actsFile    `json:"acts,omitempty"`
	Also     []string     `json:"also,omitempty"`
	Trails   []trailFile  `json:"trails,omitempty"`
}

type waveFile struct {
	Bone    string  `json:"bone"`
	Axis    string  `json:"axis"`
	Degrees float64 `json:"degrees"`
	Lag     float64 `json:"lag,omitempty"`
}

type twitchFile struct {
	Bones    []string `json:"bones"`
	Axis     string   `json:"axis"`
	Degrees  float64  `json:"degrees"`
	MS       float64  `json:"ms"`
	Times    float64  `json:"times,omitempty"`
	Every    float64  `json:"every"`
	Shape    string   `json:"shape,omitempty"`
	Either   bool     `json:"either,omitempty"`
	Standing bool     `json:"standing,omitempty"`
}

type moveFile struct {
	Trot   *float64           `json:"trot"`
	Stride *float64           `json:"stride"`
	Walk   *stepFile          `json:"walk"`
	Run    *stepFile          `json:"run"`
	Keeps  map[string]float64 `json:"keeps,omitempty"`
	Steady []string           `json:"steady,omitempty"`
}

type stepFile struct {
	Hops   float64    `json:"hops"`
	Height float64    `json:"height"`
	Squash float64    `json:"squash,omitempty"`
	Swings []waveFile `json:"swings,omitempty"`
}

type actsFile struct {
	Every float64  `json:"every"`
	Clips []string `json:"clips"`
}

type trailFile struct {
	Bone   string  `json:"bone"`
	Axis   string  `json:"axis"`
	Run    float64 `json:"run,omitempty"`
	Turn   float64 `json:"turn,omitempty"`
	Follow float64 `json:"follow"`
}

func (k *Kind) readLife(f *lifeFile) error {
	if len(f.Waves) > lifeEntries || len(f.Twitches) > lifeEntries || len(f.Trails) > maxTrails {
		return fmt.Errorf("too many: the most is %d waves or twitches, and %d trails", lifeEntries, maxTrails)
	}
	if !(f.Breathe >= 0 && f.Breathe <= 0.1) {
		return fmt.Errorf("breathe %v: from 0 to 0.1", f.Breathe)
	}
	l := &Life{Breathe: f.Breathe}
	var err error
	if l.Waves, err = k.readWaves("waves", f.Waves); err != nil {
		return err
	}
	for i, t := range f.Twitches {
		at := fmt.Sprintf("twitches[%d]", i+1)
		w := Twitch{Angle: t.Degrees * math.Pi / 180, Long: t.MS / 1000, Times: t.Times, Every: t.Every, Shape: t.Shape, Either: t.Either, Still: t.Standing}
		if len(t.Bones) == 0 {
			return fmt.Errorf("%s: no bones", at)
		}
		for _, name := range t.Bones {
			b, axis, err := k.lifeJoint(at, name, t.Axis, t.Degrees)
			if err != nil {
				return err
			}
			w.Bones, w.Axis = append(w.Bones, b), axis
		}
		if w.Shape == "" {
			w.Shape = "flick"
		}
		if w.Times == 0 {
			w.Times = 1
		}
		switch {
		case w.Shape != "flick" && w.Shape != "hold" && w.Shape != "snap":
			return fmt.Errorf("%s: shape %q: flick, hold or snap", at, t.Shape)
		case !(w.Times >= 1 && w.Times <= 10 && w.Times == math.Trunc(w.Times)):
			return fmt.Errorf("%s: times %v: a whole number from 1 to 10", at, t.Times)
		case !(w.Long >= 0.03 && w.Long <= 10):
			return fmt.Errorf("%s: ms %v: from 30 to 10000", at, t.MS)
		case !(w.Every >= 2*w.Long && w.Every <= 120):
			return fmt.Errorf("%s: every %v: seconds, at least twice as long as it lasts, at most 120", at, t.Every)
		}
		l.Twitches = append(l.Twitches, w)
	}
	for i, t := range f.Trails {
		at := fmt.Sprintf("trails[%d]", i+1)
		b, axis, err := k.lifeJoint(at, t.Bone, t.Axis, math.Max(math.Abs(t.Run), math.Abs(t.Turn)))
		if err != nil {
			return err
		}
		if !(t.Follow >= 1 && t.Follow <= 40) {
			return fmt.Errorf("%s: follow %v: from 1 to 40", at, t.Follow)
		}
		l.Trails = append(l.Trails, Trail{Bone: b, Axis: axis, Run: t.Run * math.Pi / 180, Turn: t.Turn * math.Pi / 180, Follow: t.Follow})
	}
	l.Keeps, l.Steady = make([]float64, len(k.Bones)), make([]bool, len(k.Bones))
	if m := f.Move; m != nil {
		if k.Gait {
			return errors.New("move: a creature with a gait walks by its gait")
		}
		if k.Trot, err = sized("move: trot", m.Trot, 100); err != nil {
			return err
		}
		if k.Stride, err = sized("move: stride", m.Stride, 32); err != nil {
			return err
		}
		if m.Walk == nil || m.Run == nil {
			return errors.New("move needs a walk and a run")
		}
		if l.Walk, err = k.readStep("move: walk", m.Walk); err != nil {
			return err
		}
		if l.Run, err = k.readStep("move: run", m.Run); err != nil {
			return err
		}
		for name, v := range m.Keeps {
			b, err := k.bone("move: keeps", name)
			if err != nil {
				return err
			}
			if !(v >= 0 && v <= 1) {
				return fmt.Errorf("move: keeps: %s %v: from 0 to 1", name, v)
			}
			l.Keeps[b] = v
		}
		for _, name := range m.Steady {
			b, _, err := k.lifeJoint("move: steady", name, "yaw", 0)
			if err != nil {
				return err
			}
			l.Steady[b] = true
		}
	}
	if a := f.Acts; a != nil {
		if !(a.Every >= 1 && a.Every <= 600) || len(a.Clips) == 0 || len(a.Clips) > lifeEntries {
			return errors.New("acts: every is from 1 to 600 seconds, and clips names at least one clip")
		}
		l.Acts, l.ActEvery = a.Clips, a.Every
	}
	if len(f.Also) > lifeEntries {
		return errors.New("also: too many clips")
	}
	l.Also = f.Also
	k.Life = l
	return nil
}

func (k *Kind) readStep(what string, f *stepFile) (*Footing, error) {
	if !(f.Hops >= 1 && f.Hops <= 4 && f.Hops == math.Trunc(f.Hops)) {
		return nil, fmt.Errorf("%s: hops %v: a whole number from 1 to 4", what, f.Hops)
	}
	if !(f.Height >= 0 && f.Height <= 4 && f.Squash >= 0 && f.Squash <= 0.4) || len(f.Swings) > lifeEntries {
		return nil, fmt.Errorf("%s: height is from 0 to 4 blocks, squash from 0 to 0.4, and it has at most %d swings", what, lifeEntries)
	}
	swings, err := k.readWaves(what+": swings", f.Swings)
	return &Footing{Hops: f.Hops, Height: f.Height, Squash: f.Squash, Swings: swings}, err
}

func (k *Kind) readWaves(what string, fs []waveFile) ([]Wave, error) {
	var out []Wave
	for i, w := range fs {
		at := fmt.Sprintf("%s[%d]", what, i+1)
		b, axis, err := k.lifeJoint(at, w.Bone, w.Axis, w.Degrees)
		if err != nil {
			return nil, err
		}
		if !(w.Lag >= 0 && w.Lag <= 1) {
			return nil, fmt.Errorf("%s: lag %v: from 0 to 1", at, w.Lag)
		}
		out = append(out, Wave{Bone: b, Axis: axis, Angle: w.Degrees * math.Pi / 180, Lag: w.Lag})
	}
	return out, nil
}

// lifeJoint finds a bone and an axis it turns about.
func (k *Kind) lifeJoint(at, bone, axis string, degrees float64) (int, rig.Axis, error) {
	b, err := k.bone(at+": bone", bone)
	if err != nil {
		return 0, 0, err
	}
	a, ok := axisNamed(axis)
	if !ok || !k.turns(b, a) {
		return 0, 0, fmt.Errorf("%s: %s does not turn about %q: give it that axis in its turns", at, bone, axis)
	}
	if lo, hi := k.limits(b, a); !(math.Abs(degrees) <= math.Max(-lo, hi)) {
		return 0, 0, fmt.Errorf("%s: %v degrees: %s's %s is from %v to %v", at, degrees, bone, axis, lo, hi)
	}
	return b, a, nil
}

// place finds the joints the life moves, once the kind has them.
func (l *Life) place(k *Kind) {
	l.joints = make([][rig.Yaw + 1]int, len(k.Bones))
	for b := range l.joints {
		for x := range l.joints[b] {
			l.joints[b][x] = -1
		}
	}
	for i := range k.Joints {
		if j := &k.Joints[i]; j.Move == 0 {
			l.joints[j.Bone][j.Axis] = i
		}
	}
}

// chance gives a number from 0 to 1 that looks random, the same each time
// for the same creature, twitch and turn.
func chance(seed uint64, which, turn, use int) float64 {
	x := seed*0x9e3779b97f4a7c15 + uint64(which)*0xbf58476d1ce4e5b9 + uint64(turn)*0x94d049bb133111eb + uint64(use)*0xd6e8feb86659fd93
	x ^= x >> 30
	x *= 0xbf58476d1ce4e5b9
	x ^= x >> 27
	x *= 0x94d049bb133111eb
	x ^= x >> 31
	return float64(x>>11) / (1 << 53)
}

func smooth(x float64) float64 { x = clamp(x, 0, 1); return x * x * (3 - 2*x) }

// at gives how much of its turn a twitch makes at a time: each stretch of
// Every seconds holds one, at a moment of its own.
func (w *Twitch) at(seed uint64, which int, time float64) float64 {
	n := math.Floor(time / w.Every)
	from := chance(seed, which, int(n), 0) * (w.Every - w.Long)
	x := (time - n*w.Every - from) / w.Long
	if x < 0 || x >= 1 {
		return 0
	}
	v := 1.0
	switch w.Shape {
	case "flick":
		v = 0.5 - 0.5*math.Cos(2*math.Pi*w.Times*x)
	case "hold":
		v = smooth(x/0.2) * smooth((1-x)/0.25)
	}
	if w.Either && chance(seed, which, int(n), 1) < 0.5 {
		v = -v
	}
	return v
}

// trail moves the springs on by dt seconds.
func (a *Animator) trail(dt float64) {
	l := a.Kind.Life
	a.lived += dt
	a.fade = math.Max(0, a.fade-dt/fadeTime)
	for left := dt; left > 1e-9; left -= lifeStep {
		h := math.Min(left, lifeStep)
		for i := range l.Trails {
			t, s := &l.Trails[i], &a.springs[i]
			to := t.Run*a.moving + t.Turn*a.turn
			s[1] += (t.Follow*t.Follow*(to-s[0]) - 2*trailDamp*t.Follow*s[1]) * h
			s[0] += s[1] * h
		}
	}
}

// air is how far off the ground a step is, from 0 to 1.
func (w *Footing) air(phase float64) float64 { return 0.5 - 0.5*math.Cos(2*math.Pi*w.Hops*phase) }

// steps gives the two ways of stepping and how much of each shows now.
func (a *Animator) steps() [2]struct {
	*Footing
	share float64
} {
	l, run := a.Kind.Life, smooth(a.run())
	var out [2]struct {
		*Footing
		share float64
	}
	out[0].Footing, out[0].share = l.Walk, a.moving*(1-run)
	out[1].Footing, out[1].share = l.Run, a.moving*run
	return out
}

// act gives the clip the creature plays of its own accord now, if any,
// and how far into it: one in each stretch of ActEvery seconds.
func (a *Animator) act() (*Clip, float64) {
	l := a.Kind.Life
	if a.quiet || len(l.Acts) == 0 || a.moving > 0.98 {
		return nil, 0
	}
	n := math.Floor(a.lived / l.ActEvery)
	c := a.Kind.Clips[l.Acts[int(chance(a.Seed, 1000, int(n), 0)*float64(len(l.Acts)))%len(l.Acts)]]
	if c == nil || c.Loop || c.Length() > l.ActEvery {
		return nil, 0
	}
	t := a.lived - n*l.ActEvery - chance(a.Seed, 1000, int(n), 1)*(l.ActEvery-c.Length())
	if t < 0 || t >= c.Length() {
		return nil, 0
	}
	return c, t
}

// PlayClip puts the creature since seconds into one of its clips, laid
// over whatever it is doing. Past the clip's end it stops.
func (a *Animator) PlayClip(c *Clip, since float64) {
	a.attacking = c != nil && since >= 0 && since < c.Length()
	if a.attacking {
		a.playing, a.attackAt = c, since
	}
}

// Vary gives the clip an attack plays: its own, or for the kind's ordinary
// attack one of those that Life.Also names, by chance. n is the same
// number in every game for the same attack.
func (k *Kind) Vary(a *Attack, n uint64) *Clip {
	if k.Life == nil || a == nil || a != k.Attack || len(k.Life.Also) == 0 {
		return nil
	}
	i := int(chance(n, 1001, 0, 0) * float64(len(k.Life.Also)+1))
	if i >= len(k.Life.Also) {
		return nil
	}
	c, own := k.Clips[k.Life.Also[i]], k.AttackClip
	if c == nil || own == nil || c.Loop || c.WindUp != own.WindUp || c.Hit != own.Hit || c.Length() != own.Length() {
		return nil
	}
	return c
}

// fadeTime is how long one clip takes to turn into the next, in seconds.
const fadeTime = 0.12

// lively gives the stance of a creature with a life of its own: its small
// movement, its steps, and the clip that plays over them, if one does. An
// attack made on the move leaves the legs stepping and the rest of the
// body riding on them.
func (a *Animator) lively(s rig.Stance) (rig.Stance, float64) {
	k, l := a.Kind, a.Kind.Life
	s, lift := a.gait(s)
	s, lift = a.live(s, lift)
	var c *Clip
	var t float64
	mine := false
	if a.attacking {
		c, t = a.clip(), a.attackAt
	} else if c, t = a.act(); c != nil {
		mine = true
	}
	vals, touched := a.room()
	k.under(s, lift, vals)
	a.own = append(a.own[:0], vals...)
	if c != nil {
		c.lay(k, t, vals, touched)
		w := k.lifeUnder(c, t)
		twist := 0.0
		if b := k.Body; b >= 0 {
			for i := range k.Joints {
				if j := &k.Joints[i]; j.Move == 0 && j.Bone == b && j.Axis == rig.Yaw && touched[i] {
					twist = math.Sin(vals[i]) * 0.9
				}
			}
		}
		for i := range k.Joints {
			j := &k.Joints[i]
			switch {
			case j.Move == 0 && j.Axis == rig.Yaw && l.Steady[j.Bone] && !mine:
				vals[i] -= twist * a.moving
			case !touched[i]:
			case j.Move == 0 && mine:
				v := vals[i] + w*a.own[i]
				vals[i] = v + (a.own[i]-v)*a.moving
			case j.Move == 0:
				ride := math.Max(w, 0.45*a.moving)
				if keep := l.Keeps[j.Bone] * a.moving; keep > 0 {
					vals[i] = vals[i]*(1-keep) + a.own[i]*math.Max(keep, w)
				} else {
					vals[i] += ride * a.own[i]
				}
			case j.Move == MoveUp && mine:
				vals[i] += (a.own[i] - vals[i]) * a.moving
			case j.Move == MoveUp:
				vals[i] += a.own[i] * math.Max(w, a.moving)
			}
		}
	}
	for i := range touched {
		touched[i] = k.Joints[i].Move == 0
	}
	// One clip turns into the next, or into none, over a moment.
	if c != a.lastClip && !a.quiet && len(a.last) == len(vals) {
		a.from, a.fade = append(a.from[:0], a.last...), 1
	}
	a.lastClip = c
	if a.fade > 0 && len(a.from) == len(vals) {
		f := smooth(a.fade)
		for i := range vals {
			off := a.from[i] - vals[i]
			if k.Joints[i].Move == 0 {
				off = math.Remainder(off, 2*math.Pi)
			}
			vals[i] += f * off
		}
	}
	a.last = append(a.last[:0], vals...)
	k.turnTo(s, vals, touched)
	return s, k.Stand + vals[k.move(MoveUp)]
}

// live lays the creature's own small movement over a stance.
func (a *Animator) live(s rig.Stance, lift float64) (rig.Stance, float64) {
	k, l := a.Kind, a.Kind.Life
	vals, touched := a.room()
	k.under(s, lift, vals)
	add := func(bone int, axis rig.Axis, v float64) {
		if i := l.joints[bone][axis]; i >= 0 {
			vals[i] += v
			touched[i] = true
		}
	}
	still := 1 - a.moving
	for _, w := range l.Waves {
		add(w.Bone, w.Axis, w.Angle*math.Sin(a.breath-2*math.Pi*w.Lag)*(0.4+0.6*still))
	}
	if !a.quiet {
		for i := range l.Twitches {
			w := &l.Twitches[i]
			v := w.Angle * w.at(a.Seed, i, a.lived)
			if w.Still {
				v *= still
			}
			for _, b := range w.Bones {
				add(b, w.Axis, v)
			}
		}
	}
	for i, t := range l.Trails {
		add(t.Bone, t.Axis, a.springs[i][0])
	}
	for _, w := range a.steps() {
		if w.Footing == nil || w.share <= 0 {
			continue
		}
		for _, q := range w.Swings {
			add(q.Bone, q.Axis, q.Angle*w.share*math.Sin(2*math.Pi*(a.phase-q.Lag)))
		}
		lift += w.Height * w.share * w.air(a.phase)
	}
	for i := range k.Joints {
		if j := &k.Joints[i]; touched[i] {
			if lo, hi := k.limits(j.Bone, j.Axis); hi > lo {
				vals[i] = clamp(vals[i], lo*math.Pi/180, hi*math.Pi/180)
			}
		}
	}
	k.turnTo(s, vals, touched)
	return s, lift
}

// swell is how much the breath and the hop stretch the whole body: 1 when
// they do not.
func (a *Animator) swell() float64 {
	l := a.Kind.Life
	if l == nil {
		return 1
	}
	v := 1 + l.Breathe*math.Sin(a.breath)
	for _, w := range a.steps() {
		if w.Footing != nil {
			v += w.Squash * w.share * (2*w.air(a.phase) - 1)
		}
	}
	return v
}

// lifeUnder is how much of the creature's own movement still shows under a
// clip in the joints the clip sets, t seconds into it.
func (k *Kind) lifeUnder(c *Clip, t float64) float64 {
	if k.Life == nil || c.Loop {
		return 0
	}
	return 1 - smooth(t/lifeOut) + smooth((t-c.Length()+lifeBack)/lifeBack)
}

// Raised is how far the creature is off the ground, in blocks, as it was
// last drawn.
func (a *Animator) Raised() float64 {
	if a.Kind == nil || len(a.last) == 0 {
		return 0
	}
	return math.Max(0, a.last[a.Kind.move(MoveUp)])
}
