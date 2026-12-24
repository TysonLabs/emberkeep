package castmodel

import (
	"math"
	"slices"
)

// Turn is a rotation, and how a bone is stretched: its columns are where x,
// y and z go.
type Turn [3][3]float64

var straight = Turn{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}

func (a Turn) times(b Turn) (c Turn) {
	for i := range 3 {
		c[i] = a.of(b[i])
	}
	return c
}

func (a Turn) of(v [3]float64) (o [3]float64) {
	for i := range 3 {
		o[i] = a[0][i]*v[0] + a[1][i]*v[1] + a[2][i]*v[2]
	}
	return o
}

// back turns v the other way.
func (a Turn) back(v [3]float64) (o [3]float64) {
	for i := range 3 {
		o[i] = a[i][0]*v[0] + a[i][1]*v[1] + a[i][2]*v[2]
	}
	return o
}

// turned is a turn by degrees: first z, then x, then y.
func turned(d [3]float64) Turn {
	sx, cx := math.Sincos(d[0] * math.Pi / 180)
	sy, cy := math.Sincos(d[1] * math.Pi / 180)
	sz, cz := math.Sincos(d[2] * math.Pi / 180)
	x := Turn{{1, 0, 0}, {0, cx, sx}, {0, -sx, cx}}
	y := Turn{{cy, 0, -sy}, {0, 1, 0}, {sy, 0, cy}}
	z := Turn{{cz, sz, 0}, {-sz, cz, 0}, {0, 0, 1}}
	return y.times(x).times(z)
}

// Placed is where a bone is: its joint, in blocks from the ground between
// the figure's feet, and how it is turned.
type Placed struct {
	At   [3]float64
	Turn Turn
}

// To gives where a place of the bone is, in blocks from its joint.
func (p Placed) To(v [3]float64) [3]float64 {
	o := p.Turn.of(v)
	for i := range 3 {
		o[i] += p.At[i]
	}
	return o
}

// Pose is a body at a moment.
type Pose struct {
	Bones []Placed // as Figure.Bones
	Glow  float64  // 1 as it is
	Eyes  string
	Mouth string
	Holds []string // what it carries, when it has that with it
	// Eye is the middle of the eyes.
	Eye [3]float64
}

// Shows says whether a part shows in this pose, by its Show. The extras are
// the caller's choice.
func (p *Pose) Shows(show string) bool {
	return show == "" || show == p.Eyes || show == p.Mouth || slices.Contains(p.Holds, show)
}

// what a track moves
const (
	trackTurn = iota
	trackSize
	trackMove
	trackGlow
)

// track is one bone's keys in a clip.
type track struct {
	what  int
	bone  int
	add   bool
	times []float64
	to    [][3]float64
}

func (c *Clip) makeTracks(s *Skeleton) {
	c.tracks = nil
	type key struct{ what, bone int }
	at := map[key]int{}
	put := func(what, bone int, add bool, t float64, v [3]float64) {
		k := key{what, bone}
		i, ok := at[k]
		if !ok {
			i = len(c.tracks)
			at[k] = i
			c.tracks = append(c.tracks, track{what: what, bone: bone, add: add})
		}
		c.tracks[i].times = append(c.tracks[i].times, t)
		c.tracks[i].to = append(c.tracks[i].to, v)
	}
	for _, k := range c.Keys {
		for i, b := range s.Bones {
			if v, ok := k.Bones[b.Name]; ok {
				put(trackTurn, i, slices.Contains(c.Adds, b.Name), k.At, v)
			}
			if v, ok := k.Size[b.Name]; ok {
				put(trackSize, i, false, k.At, v)
			}
		}
		if k.Move != nil {
			put(trackMove, 0, true, k.At, *k.Move)
		}
		if k.Glow != nil {
			put(trackGlow, 0, false, k.At, [3]float64{*k.Glow})
		}
	}
}

// at gives the track's value at t: smooth through its keys, and round the
// end of a loop.
func (k *track) at(t, seconds float64, loop bool) (out [3]float64) {
	n := len(k.times)
	if n == 1 {
		return k.to[0]
	}
	// The key i, and those before the first and after the last.
	key := func(i int) (float64, [3]float64) {
		switch {
		case i >= 0 && i < n:
			return k.times[i], k.to[i]
		case loop:
			// A key at the very end is the first one again.
			m := n
			if k.times[0] == 0 && k.times[n-1] == seconds {
				m = n - 1
			}
			r := ((i % m) + m) % m
			return k.times[r] + seconds*math.Floor(float64(i)/float64(m)), k.to[r]
		case i < 0:
			return k.times[0] + float64(i), k.to[0]
		}
		return k.times[n-1] + float64(i-n+1), k.to[n-1]
	}
	i := -1
	for i+1 < n && k.times[i+1] <= t {
		i++
	}
	if !loop && i == n-1 {
		return k.to[n-1]
	}
	if loop && i == n-1 && k.times[n-1] == seconds {
		return k.to[n-1]
	}
	t0, a := key(i)
	t1, b := key(i + 1)
	tb, before := key(i - 1)
	ta, after := key(i + 2)
	x := (t - t0) / (t1 - t0)
	h := t1 - t0
	for c := range 3 {
		// Hermite, with the slope of the keys round each key, and none
		// where the way turns: nothing swings past a key.
		d := (b[c] - a[c]) / h
		m0 := slope((a[c]-before[c])/(t0-tb), d)
		m1 := slope(d, (after[c]-b[c])/(ta-t1))
		x2, x3 := x*x, x*x*x
		out[c] = (2*x3-3*x2+1)*a[c] + (x3-2*x2+x)*h*m0 + (3*x2-2*x3)*b[c] + (x3-x2)*h*m1
	}
	return out
}

func slope(a, b float64) float64 {
	if a*b <= 0 {
		return 0
	}
	return 2 * a * b / (a + b)
}

// faceAt gives the eyes and the mouth of a clip at t, "" for one it does
// not say.
func (c *Clip) faceAt(t float64) (eyes, mouth string) {
	for _, k := range c.Keys {
		if k.At > t {
			break
		}
		for _, f := range k.Face {
			if f == EyesOpen || f == EyesShut {
				eyes = f
			} else {
				mouth = f
			}
		}
	}
	return eyes, mouth
}

// playing is a clip under way.
type playing struct {
	clip *Clip
	t    float64
	in   float64 // how far it has come in, 0 to 1
	out  bool    // it is going
}

// Actor is a figure that moves. Make one with New.
type Actor struct {
	Figure *Figure
	moves  *Movement
	// Look is where the figure looks, in blocks as Pose's places; nil looks
	// ahead.
	Look *[3]float64
	// Asleep keeps its eyes shut.
	Asleep bool

	from, to *Posture
	share    float64 // how far it has come from one to the other
	play     []playing
	now      float64
	yaw, nod float64 // the gaze, in degrees
	blink    float64 // phase, so that no two blink together
}

// New stands a figure up. seed sets its breath and its blinks off from the
// others'.
func (c *Cast) New(id string, seed uint32) *Actor {
	f := c.Figure(id)
	if f == nil {
		return nil
	}
	m := c.Movements[f.Skeleton]
	p := m.Posture(Stand)
	return &Actor{Figure: f, moves: m, from: p, to: p, share: 1, now: float64(seed%997) * 0.137, blink: float64(seed%89) * 0.31}
}

// Rest has the figure stand, kneel or sit. now does it at once.
func (a *Actor) Rest(posture string, now bool) bool {
	p := a.moves.Posture(posture)
	if p == nil {
		return false
	}
	if p != a.to {
		// From where the body is now, which may be half way.
		now := &Posture{Bones: map[string][3]float64{}}
		for _, b := range a.Figure.Bones.Bones {
			now.Bones[b.Name] = a.resting(b.Name)
		}
		a.from, a.to, a.share = now, p, 0
	}
	if now {
		a.from, a.share = p, 1
	}
	return true
}

// resting gives how the posture turns a bone now.
func (a *Actor) resting(bone string) (v [3]float64) {
	p, q, x := a.from.Bones[bone], a.to.Bones[bone], ease(a.share)
	for c := range 3 {
		v[c] = p[c] + (q[c]-p[c])*x
	}
	return v
}

// Resting gives the posture the figure is in, or going to.
func (a *Actor) Resting() string { return a.to.ID }

// Play starts a clip over the posture; the one going fades. A clip that
// does not loop ends by itself, and Idle or "" ends what is going.
func (a *Actor) Play(clip string) bool {
	for i := range a.play {
		a.play[i].out = true
	}
	if clip == Idle || clip == "" {
		return true
	}
	c := a.moves.Clip(clip)
	if c == nil {
		return false
	}
	a.play = append(a.play, playing{clip: c})
	return true
}

// Playing gives the clip going, or "".
func (a *Actor) Playing() string {
	if n := len(a.play); n > 0 && !a.play[n-1].out {
		return a.play[n-1].clip.ID
	}
	return ""
}

// The gaze turns at most this fast, in degrees a second: a giant's head is
// heavy.
const gazeRate = 70

// Update moves the body on.
func (a *Actor) Update(dt float64) {
	if !(dt > 0) {
		return
	}
	a.now += dt
	slow := a.moves.PostureS
	if a.to.Seconds > 0 {
		slow = a.to.Seconds
	}
	a.share = min(1, a.share+dt/slow)
	keep := a.play[:0]
	for _, p := range a.play {
		p.t += dt
		if !p.clip.Loop && p.t >= p.clip.Seconds-p.clip.FadeS {
			p.out = true
		}
		step := 1.0
		if p.clip.FadeS > 0 {
			step = dt / p.clip.FadeS
		}
		if p.out {
			p.in -= step
		} else {
			p.in = min(1, p.in+step)
		}
		if p.in > 0 {
			keep = append(keep, p)
		}
	}
	a.play = keep
	yaw, nod := a.gazeWanted()
	step := gazeRate * dt
	a.yaw += min(max(yaw-a.yaw, -step), step)
	a.nod += min(max(nod-a.nod, -step), step)
}

// Settle ends what is under way: the posture is reached, the gaze is on
// whom it looks at and the clip has come in. For pictures.
func (a *Actor) Settle() {
	a.from, a.share = a.to, 1
	keep := a.play[:0]
	for _, p := range a.play {
		if !p.out {
			p.in = 1
			keep = append(keep, p)
		}
	}
	a.play = keep
	a.yaw, a.nod = a.gazeWanted()
}

func ease(x float64) float64 { return x * x * (3 - 2*x) }

// local is the turns of the bones, before they are put together.
type local struct {
	turn  [][3]float64
	gaze  [3]float64 // what the clips add to the gaze bone
	size  [][3]float64
	move  [3]float64
	glow  float64
	eyes  string
	mouth string
}

func (a *Actor) local() local {
	s := a.Figure.Bones
	l := local{turn: make([][3]float64, len(s.Bones)), size: make([][3]float64, len(s.Bones)), glow: 1, eyes: EyesOpen, mouth: MouthShut}
	for i, b := range s.Bones {
		l.turn[i], l.size[i] = a.resting(b.Name), [3]float64{1, 1, 1}
	}
	if math.Mod(a.now+a.blink, 4.7) < 0.14 {
		l.eyes = EyesShut
	}
	idle := a.moves.Clip(Idle)
	a.lay(&l, idle, math.Mod(a.now, idle.Seconds), 1)
	for _, p := range a.play {
		t := min(p.t, p.clip.Seconds)
		if p.clip.Loop {
			t = math.Mod(p.t, p.clip.Seconds)
		}
		a.lay(&l, p.clip, t, ease(p.in))
	}
	if a.Asleep {
		l.eyes = EyesShut
	}
	return l
}

func (a *Actor) lay(l *local, c *Clip, t, w float64) {
	gaze := a.Figure.Bones.index[a.Figure.Bones.Gaze]
	for i := range c.tracks {
		k := &c.tracks[i]
		v := k.at(t, c.Seconds, c.Loop)
		for x := range 3 {
			switch k.what {
			case trackTurn:
				switch {
				case k.bone == gaze:
					l.gaze[x] += v[x] * w
				case k.add:
					l.turn[k.bone][x] += v[x] * w
				default:
					l.turn[k.bone][x] += (v[x] - l.turn[k.bone][x]) * w
				}
			case trackSize:
				l.size[k.bone][x] *= 1 + (v[x]-1)*w
			case trackMove:
				l.move[x] += v[x] * w
			}
		}
		if k.what == trackGlow {
			l.glow *= 1 + (v[0]-1)*w
		}
	}
	if w >= 0.5 {
		eyes, mouth := c.faceAt(t)
		if eyes != "" {
			l.eyes = eyes
		}
		if mouth != "" {
			l.mouth = mouth
		}
	}
}

// put puts the bones together. yaw and nod are the gaze; look nil leaves
// the gaze bone as the posture has it.
func (a *Actor) put(l *local, look bool) []Placed {
	s, f := a.Figure.Bones, a.Figure
	out := make([]Placed, len(s.Bones))
	gaze := s.index[s.Gaze]
	for i, b := range s.Bones {
		r := turned(l.turn[i])
		if i == gaze {
			if look {
				r = r.times(turned([3]float64{0, a.yaw, 0})).times(turned([3]float64{a.nod, 0, 0}))
			}
			r = r.times(turned(l.gaze))
		}
		at := [3]float64{b.At[0] / f.PerBlock, b.At[1] / f.PerBlock, b.At[2] / f.PerBlock}
		if i > 0 {
			up := s.index[b.Parent]
			p := out[up]
			from := s.Bones[up].At
			at = p.To([3]float64{(b.At[0] - from[0]) / f.PerBlock, (b.At[1] - from[1]) / f.PerBlock, (b.At[2] - from[2]) / f.PerBlock})
			if !slices.Contains(f.Level, b.Name) {
				r = p.Turn.times(r)
			}
		}
		own := f.Sizes[b.Name]
		if own == 0 {
			own = 1
		}
		for c := range 3 {
			for d := range 3 {
				r[c][d] *= l.size[i][c] * own
			}
		}
		out[i] = Placed{at, r}
	}
	// The lowest contact rests on the ground.
	low := math.Inf(1)
	for _, c := range s.Contacts {
		p := out[s.index[c.Bone]].To([3]float64{c.From[0] / f.PerBlock, c.From[1] / f.PerBlock, c.From[2] / f.PerBlock})
		low = min(low, p[1]-c.R/f.PerBlock)
	}
	for i := range out {
		out[i].At[0] += l.move[0] / f.PerBlock
		out[i].At[1] += l.move[1]/f.PerBlock - low
		out[i].At[2] += l.move[2] / f.PerBlock
	}
	return out
}

func (a *Actor) eyeFrom() [3]float64 {
	e, n := a.Figure.Bones.GazeFrom, a.Figure.PerBlock
	return [3]float64{e[0] / n, e[1] / n, e[2] / n}
}

// gazeWanted works out how the gaze bone turns to look at Look.
func (a *Actor) gazeWanted() (yaw, nod float64) {
	if a.Look == nil || a.Asleep {
		return 0, 0
	}
	l := a.local()
	l.gaze = [3]float64{}
	s := a.Figure.Bones
	p := a.put(&l, false)[s.index[s.Gaze]]
	eye := p.To(a.eyeFrom())
	d := p.Turn.back([3]float64{a.Look[0] - eye[0], a.Look[1] - eye[1], a.Look[2] - eye[2]})
	yaw = math.Atan2(d[0], d[2]) * 180 / math.Pi
	nod = -math.Atan2(d[1], math.Hypot(d[0], d[2])) * 180 / math.Pi
	return min(max(yaw, -s.Turn), s.Turn), min(max(nod, -s.Nod), s.Nod)
}

// putsBy is how far a figure has come into Ease when it puts by what it
// carries.
const putsBy = 0.15

// Pose gives the body as it is now.
func (a *Actor) Pose() Pose {
	l := a.local()
	b := a.put(&l, true)
	holds := a.Figure.Carries
	if a.to.ID == Ease && a.share > putsBy {
		holds = nil
	}
	return Pose{Holds: holds, Bones: b, Glow: l.glow, Eyes: l.eyes, Mouth: l.mouth, Eye: b[a.Figure.Bones.index[a.Figure.Bones.Gaze]].To(a.eyeFrom())}
}
