package creature

import "math"

// Loop is one playing of a creature's movement that joins its own start,
// for a picture that plays over and over (the playground's -out-gif and
// -out-mp4). The gait takes a whole number of strides in it, the breath a
// whole number of breaths and a clip that loops a whole number of rounds,
// so its last moment leads into its first with no jump. The breath's pace
// is changed a little to fit; nothing else is, and no length is rounded.
type Loop struct {
	from    Animator // settled in the movement, the stride and the breath at 0
	clip    *Clip
	length  float64
	strides float64 // in one playing
	breaths float64
}

// The breath may be this much off its own pace before a longer loop is
// looked for, and a loop is made no longer than loopMost seconds for it.
const (
	breathSlack = 0.04
	loopMost    = 8.0
)

// NewLoop gives the loop of a movement, or of a clip laid over it when c
// is not nil. rest is how long an action's last moment is held after it,
// in seconds, before it starts again; a clip that loops has none.
func NewLoop(k *Kind, m Motion, c *Clip, rest float64) *Loop {
	l := &Loop{from: Animator{Kind: k}, clip: c}
	a := &l.from
	a.Settle(m)
	// Exactly in the movement, not still nearing it.
	a.speed, a.moving = math.Abs(a.input(m).Forward), clamp(math.Abs(a.input(m).Forward)/moveAt, 0, 1)
	a.turn = clamp(a.input(m).Turn, -3, 3)
	a.phase, a.breath, a.quiet = 0, 0, true
	breath := 2 * math.Pi / (breathRate * (1 + 1.5*a.run())) // seconds a breath takes

	once, strides := breath, 0.0 // what has to come round whole: a breath when nothing else moves
	switch {
	case c != nil && c.Loop:
		once = c.Length()
	case c != nil:
		l.length = c.Length() + math.Max(0, rest)
		l.breaths = math.Max(1, math.Round(l.length/breath))
		return l
	case (k.Gait || k.Life != nil) && k.Stride > 0 && a.speed > 0:
		once, strides = k.Stride*(1+0.9*a.run())/a.speed, 1
	}
	n, off := 1.0, math.Inf(1)
	for i := 1.0; i == 1 || (i*once <= loopMost && (k.Gait || k.Life != nil)); i++ {
		in := i * once / breath
		whole := math.Max(1, math.Round(in))
		if o := math.Abs(whole/in - 1); o < off-1e-12 {
			n, off, l.breaths = i, o, whole
		}
		if off <= breathSlack {
			break
		}
	}
	l.length, l.strides = n*once, n*strides
	return l
}

// Length is how long one playing lasts, in seconds.
func (l *Loop) Length() float64 { return l.length }

// At gives the creature t seconds into the loop. The loop's end is its
// start again.
func (l *Loop) At(t float64) *Animator {
	a := l.from
	share := t / l.length
	share -= math.Floor(share)
	a.phase = math.Mod(share*l.strides, 1)
	breath := share * l.breaths * 2 * math.Pi
	if a.moving > 0 && a.moving < 1 {
		// A walk too slow for the full stride sways its tail with part of
		// the breath, which is not back where it was after a whole one. The
		// breath runs out and back instead: it looks the same, and the tail
		// comes back too.
		breath = l.breaths * 2 * math.Pi * (0.5 - math.Abs(share-0.5))
	}
	a.breath = breath
	if l.clip != nil {
		a.attacking, a.playing = true, l.clip
		a.attackAt = share * l.length
		if !l.clip.Loop {
			a.attackAt = math.Min(a.attackAt, l.clip.Length()) // its last moment is held
		}
	}
	a.vals, a.touched = nil, nil // room of its own
	a.own, a.last, a.from = nil, nil, nil
	return &a
}
