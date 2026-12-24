package pose

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/rig"
)

// The Ember Censer's chain (#478): three links between the handle in the
// fist and the lantern. It bends at every joint, trails the hand, swings
// on once when the hand stops, and hangs slack over the lantern while the
// lantern stands on the ground.
//
// The chain is a row of points moved a small fixed step at a time from the
// hand's own movement, so the same clip at the same times gives the same
// chain. A clip may guide it with a chain block ("chain" in the clip file,
// docs/animation.md): which way the lantern is thrown and how hard, and
// where it is stood down. It is drawn only: no hit reads it.

// The points of the chain, from the hand down.
const (
	ChainFoot   = 0 // the handle's low end, where the first link hangs
	ChainRing   = 3 // the lantern's ring, where the last link ends
	ChainBottom = 4 // the lantern's underside
	chainPoints = 5
)

// Lengths of the censer, in blocks: the model is sculpted to them
// (figure.censerGrid).
const (
	ChainHandle  = 1.0 / 16  // the handle's low end below the grip
	ChainLink    = 2.75 / 16 // from one joint to the next: three links are 8.25 voxels
	ChainLantern = 12.0 / 16 // the lantern, from its ring to its underside
	lanternHalf  = 3.5 / 16  // half the lantern's width
)

// Chain is where the hanging chain of a pose is.
type Chain struct {
	On bool // false for a body whose rest is not the Ember Censer's
	// At are the points in the frame of the ground under the body: x the
	// way it faces, y up from its feet, z to its right, in blocks.
	At [chainPoints][3]float64
	// Held is 1 while the fist holds the handle and 0 when it has let go.
	Held float64
	// Stood is how far the lantern stands on the ground, from 0 to 1.
	Stood float64
}

// Straight gives a chain hanging straight down from a point.
func (Chain) Straight(from [3]float64) Chain {
	c := Chain{On: true, Held: 1}
	for i := range c.At {
		c.At[i] = [3]float64{from[0], from[1] - chainDown(i), from[2]}
	}
	return c
}

// chainDown is how far along the straight chain a point is.
func chainDown(i int) float64 {
	if i == ChainBottom {
		return ChainRing*ChainLink + ChainLantern
	}
	return float64(i) * ChainLink
}

// ChainKey is one key of a clip's chain block: what the lantern is made to
// do at a moment. Between keys every number moves with the key's easing.
type ChainKey struct {
	At   float64 // seconds from the start of the clip
	Ease Ease
	// Turn and Up are the way the lantern is thrown from the hand, in
	// degrees: Turn to the right of the way the body faces, and Up above
	// level (-90 is straight down). They may go past a half turn, so a
	// whirl goes the way it is written.
	Turn, Up float64
	Pull     float64 // how hard it is thrown that way, 0 (it only hangs) to 1
	// Stand is how far the lantern is stood on the ground, 0 to 1, at
	// Ahead and Right of the body's middle, in blocks.
	Stand, Ahead, Right float64
	Free                bool // the fist lets go of the handle, from this key to the next
}

// chainFile and chainKeyFile are the block as it is read. A number left
// out keeps the key before's; the first key's are the defaults.
type chainFile struct {
	Keys []chainKeyFile `json:"keys"`
}

type chainKeyFile struct {
	MS    *float64 `json:"ms"`
	Ease  *string  `json:"ease,omitempty"`
	Turn  *float64 `json:"turn,omitempty"`
	Up    *float64 `json:"up,omitempty"`
	Pull  *float64 `json:"pull,omitempty"`
	Stand *float64 `json:"stand,omitempty"`
	Ahead *float64 `json:"ahead,omitempty"`
	Right *float64 `json:"right,omitempty"`
	Free  bool     `json:"free,omitempty"`
}

// readChain reads a clip's chain block into a.
func readChain(a *Action, f *chainFile) error {
	if f == nil {
		return nil
	}
	if len(f.Keys) < 2 {
		return errors.New("chain: it needs at least two keys")
	}
	was := ChainKey{Up: -90}
	keys := make([]ChainKey, 0, len(f.Keys))
	for i, kf := range f.Keys {
		k := was
		k.Ease, k.Free = InOut, kf.Free
		switch {
		case kf.MS == nil:
			return fmt.Errorf("chain key %d: no ms", i+1)
		case !(*kf.MS >= 0) || math.IsInf(*kf.MS, 0) || i == 0 && *kf.MS != 0:
			return fmt.Errorf("chain key %d: ms %v: the first is at 0 and the others after it", i+1, *kf.MS)
		case i > 0 && !(*kf.MS/1000 > was.At):
			return fmt.Errorf("chain key %d: at %v ms, not after the key before", i+1, *kf.MS)
		case *kf.MS/1000 > a.Length()+1e-9:
			return fmt.Errorf("chain key %d: at %v ms, after the end of the clip", i+1, *kf.MS)
		}
		k.At = *kf.MS / 1000
		if kf.Ease != nil {
			e, ok := easeNamed(*kf.Ease)
			if !ok || e == Curve {
				return fmt.Errorf("chain key %d: ease %q: in-out, linear, in, out or hold", i+1, *kf.Ease)
			}
			k.Ease = e
		}
		for _, n := range []struct {
			name   string
			v      *float64
			to     *float64
			lo, hi float64
		}{{"turn", kf.Turn, &k.Turn, -1080, 1080}, {"up", kf.Up, &k.Up, -360, 360}, {"pull", kf.Pull, &k.Pull, 0, 1},
			{"stand", kf.Stand, &k.Stand, 0, 1}, {"ahead", kf.Ahead, &k.Ahead, -3, 3}, {"right", kf.Right, &k.Right, -3, 3}} {
			if n.v == nil {
				continue
			}
			if !(*n.v >= n.lo && *n.v <= n.hi) {
				return fmt.Errorf("chain key %d: %s is %v: it is from %v to %v", i+1, n.name, *n.v, n.lo, n.hi)
			}
			*n.to = *n.v
		}
		keys, was = append(keys, k), k
	}
	a.Chain = keys
	return nil
}

// writeChain writes the block, every number of every key, as WriteClip
// writes the first-person block.
func writeChain(b *bytes.Buffer, a *Action, ms func(float64) string) {
	b.WriteString("  \"chain\": {\n    \"keys\": [\n")
	num := func(v float64) string { return shortest(v, func(x float64) float64 { return x }, v) }
	for i, k := range a.Chain {
		f := []string{"\"ms\": " + ms(k.At), fmt.Sprintf("\"ease\": %q", k.Ease.String()), "\"turn\": " + num(k.Turn), "\"up\": " + num(k.Up), "\"pull\": " + num(k.Pull),
			"\"stand\": " + num(k.Stand), "\"ahead\": " + num(k.Ahead), "\"right\": " + num(k.Right)}
		if k.Free {
			f = append(f, "\"free\": true")
		}
		fmt.Fprintf(b, "      {%s}", strings.Join(f, ", "))
		if i < len(a.Chain)-1 {
			b.WriteByte(',')
		}
		b.WriteByte('\n')
	}
	b.WriteString("    ]\n  }")
}

// chainAt gives what a clip asks of the chain at a time.
func (a *Action) chainAt(t float64) ChainKey {
	n := len(a.Chain)
	if n == 0 {
		return ChainKey{Up: -90}
	}
	for i := n - 1; i >= 0; i-- {
		k := a.Chain[i]
		if t < k.At && i > 0 {
			continue
		}
		if i == n-1 {
			return k
		}
		to := a.Chain[i+1]
		s := k.Ease.share(clamp((t-k.At)/(to.At-k.At), 0, 1))
		for _, p := range [][2]*float64{{&k.Turn, &to.Turn}, {&k.Up, &to.Up}, {&k.Pull, &to.Pull}, {&k.Stand, &to.Stand}, {&k.Ahead, &to.Ahead}, {&k.Right, &to.Right}} {
			*p[0] += (*p[1] - *p[0]) * s
		}
		return k
	}
	return a.Chain[0]
}

// Tuning of the swing. A block is 0.5 m.
const (
	chainStep    = 1.0 / 240 // seconds
	chainFall    = 19.6      // blocks a second per second
	chainAir     = 3.0       // the drag of the air, a second: it swings on about once
	chainLegs    = 0.46      // how near the body's middle the lantern swings, in blocks: outside the legs
	chainSpring  = 48.0      // how fast a throw takes the ring, radians a second: the lantern is 2 to 3 frames late
	chainLate    = 40.0      // the same for the lantern's underside, the last of all
	chainDamp    = 0.5       // below 1, so a throw goes a little past and comes back
	chainPuts    = 38.0      // how fast the lantern is stood down, with no bounce
	chainRegrab  = 0.09      // seconds for the fist to take the handle back
	chainSmooth  = 10.0      // how fast the change of speed is felt, a second
	chainThrow   = 30.0      // the most a change of speed swings it, blocks a second per second
	chainSolves  = 14        // passes over the links in a step
	chainOnFloor = 0.5 / 16  // half a link's width: how near the ground a joint lies
)

// chainState is the moving chain.
type chainState struct {
	out  Chain
	was  [chainPoints][3]float64 // the points a step ago
	hand [3]float64              // the handle's low end last frame
	free [3]float64              // where the fist took the handle back
	vel  [2]float64              // the body's speed, smoothed
}

// chainHand gives the handle's low end in the ground's frame of a pose.
func chainHand(p *Pose) [3]float64 {
	root := rig.Shift(0, p.Hips, 0)
	if p.Tumble != 0 { // as the figure turns it over
		ball := p.Body.Torso * 0.4
		root = root.Then(rig.Shift(0, ball, 0)).Then(rig.Turned(rig.Turn{Axis: rig.Pitch, Angle: -p.Tumble})).Then(rig.Shift(0, -ball, 0))
	}
	grip := rigOf(p.Body).Place(p.Stance(nil), root, nil)[BoneGripR]
	// A weapon's +Y is a quarter turn up from the hanging forearm, so
	// down the handle is back along the grip's x.
	return grip.Apply([3]float64{-ChainHandle, 0, 0})
}

// advanceChain moves the chain on after the rest of the body.
func (a *Animator) advanceChain(in Input, turn, dt float64) {
	c := &a.chain
	if a.resting != RestCenser {
		*c = chainState{}
		return
	}
	pose := a.Pose()
	hand := chainHand(&pose)
	if !c.out.On {
		c.out = Chain{}.Straight(hand)
		c.was, c.hand, c.vel = c.out.At, hand, [2]float64{in.Forward, in.Right}
	}
	if turn != 0 {
		// The body turns over the ground: in its frame the chain stays back.
		r := rig.Turned(rig.Turn{Axis: rig.Yaw, Angle: -turn})
		for i := range c.out.At {
			c.out.At[i], c.was[i] = r.Apply(c.out.At[i]), r.Apply(c.was[i])
		}
		c.free = r.Apply(c.free)
	}
	want := ChainKey{Up: -90}
	if a.act != nil && a.tucked != a.act {
		want = a.act.chainAt(a.actAt)
	}
	// A body on the move keeps the lantern in the hand.
	want.Stand *= 1 - clamp(math.Max(a.layerMove, a.air), 0, 1)
	var push [3]float64
	for i, v := range [2]float64{in.Forward, in.Right} {
		d := (v - c.vel[i]) * chainSmooth
		c.vel[i] = toward(c.vel[i], v, chainSmooth, dt)
		push[2*i] = -clamp(d, -chainThrow, chainThrow)
	}
	n := max(1, int(math.Ceil(dt/chainStep-1e-9)))
	h := dt / float64(n)
	from := c.hand
	for s := 1; s <= n; s++ {
		var at, v [3]float64
		for k := range at {
			at[k] = from[k] + (hand[k]-from[k])*float64(s)/float64(n)
			v[k] = (hand[k] - from[k]) / dt
		}
		c.step(at, v, push, want, h)
	}
	c.hand = hand
	c.out.Stood = want.Stand
	if !c.sound() {
		c.out = Chain{}.Straight(hand)
		c.was = c.out.At
	}
}

func (c *chainState) sound() bool {
	for i := range c.out.At {
		if !finite(c.out.At[i][0], c.out.At[i][1], c.out.At[i][2]) || distance(c.out.At[i], c.hand) > 8 {
			return false
		}
	}
	return true
}

// step moves the chain on by a small time: at is the handle's low end and
// v its speed.
func (c *chainState) step(at, v, push [3]float64, want ChainKey, h float64) {
	p := &c.out.At
	open := want.Free && want.Stand > 0.5
	switch {
	case open:
		c.out.Held = 0
	case c.out.Held == 0:
		c.free, c.out.Held = p[ChainFoot], math.Min(1, h/chainRegrab)
	default:
		c.out.Held = math.Min(1, c.out.Held+h/chainRegrab)
	}
	turn, up := want.Turn*math.Pi/180, want.Up*math.Pi/180
	way := [3]float64{math.Cos(up) * math.Cos(turn), math.Sin(up), math.Cos(up) * math.Sin(turn)}
	for i := range p {
		if i == ChainFoot && !open {
			continue
		}
		thrown, put := want.Pull*(1-want.Stand), 0.0
		if i >= ChainRing {
			put = want.Stand
		}
		if want.Stand > 0 && i < ChainRing {
			thrown = 0
		}
		freq := chainSpring
		if i == ChainBottom {
			freq = chainLate
		}
		stand := [3]float64{want.Ahead, 0, want.Right}
		if i == ChainRing {
			stand[1] = ChainLantern
		}
		for k := range 3 {
			speed := (p[i][k] - c.was[i][k]) / h
			acc := push[k]*(1-put) - chainAir*(speed-v[k]*thrown)
			if k == 1 {
				acc -= chainFall * (1 - thrown) * (1 - put)
			}
			acc += thrown * (freq*freq*(at[k]+way[k]*chainDown(i)-p[i][k]) - 2*chainDamp*freq*(speed-v[k]))
			acc += put * (chainPuts*chainPuts*(stand[k]-p[i][k]) - 2*chainPuts*speed)
			c.was[i][k] = p[i][k]
			p[i][k] += (speed + acc*h) * h
		}
	}
	if !open {
		c.was[ChainFoot] = p[ChainFoot]
		w := ease(c.out.Held)
		for k := range 3 {
			p[ChainFoot][k] = c.free[k] + (at[k]-c.free[k])*w
		}
		if c.out.Held >= 1 {
			p[ChainFoot] = at
		}
	}
	for range chainSolves {
		for i := 1; i < chainPoints; i++ {
			far := ChainLink
			if i == ChainBottom {
				far = ChainLantern
			}
			c.tie(i-1, i, far, open)
		}
		c.keepOut(want.Stand, open)
		if want.Pull < 0.5 {
			c.offLegs()
		}
	}
	if !open && want.Stand < 0.5 {
		c.taut()
	}
}

// taut gives every link its exact length, from the hand down: a hand as
// fast as the spin's would stretch them otherwise.
func (c *chainState) taut() {
	p := &c.out.At
	for i := 1; i < chainPoints; i++ {
		k := (chainDown(i) - chainDown(i-1)) / math.Max(1e-9, distance(p[i-1], p[i]))
		for a := range 3 {
			p[i][a] = p[i-1][a] + (p[i][a]-p[i-1][a])*k
		}
	}
}

// chainGive is how easily a point is moved by a link.
func chainGive(i int, open bool) float64 {
	switch {
	case i == ChainFoot && !open:
		return 0 // the fist
	case i >= ChainRing:
		return 0.12 // the lantern is heavy
	}
	return 1
}

// tie brings two neighbours to their distance.
func (c *chainState) tie(i, j int, far float64, open bool) {
	p := &c.out.At
	d := distance(p[i], p[j])
	wi, wj := chainGive(i, open), chainGive(j, open)
	if d < 1e-9 || wi+wj == 0 {
		return
	}
	k := (d - far) / d / (wi + wj)
	for a := range 3 {
		m := (p[j][a] - p[i][a]) * k
		p[i][a] += m * wi
		p[j][a] -= m * wj
	}
}

// keepOut keeps the points above the ground, and the slack links off the
// lantern that stands under them.
func (c *chainState) keepOut(stood float64, open bool) {
	p := &c.out.At
	for i := range p {
		if i == ChainFoot && !open {
			continue
		}
		low := chainOnFloor
		if i == ChainBottom {
			low = 0
		}
		if p[i][1] < low {
			p[i][1] = low
			c.was[i][0], c.was[i][2] = p[i][0]+(c.was[i][0]-p[i][0])*0.8, p[i][2]+(c.was[i][2]-p[i][2])*0.8
		}
	}
	if stood < 0.5 {
		return
	}
	const half = lanternHalf + chainOnFloor
	mid := p[ChainBottom]
	for i := range ChainRing {
		if i == ChainFoot && !open {
			continue
		}
		top := mid[1] + ChainLantern + chainOnFloor - p[i][1]
		dx, dz := p[i][0]-mid[0], p[i][2]-mid[2]
		if top <= 0 || math.Abs(dx) >= half || math.Abs(dz) >= half {
			continue
		}
		// Out by the nearest side, the lid first.
		switch side := math.Min(half-math.Abs(dx), half-math.Abs(dz)); {
		case top <= side:
			p[i][1] += top
		case half-math.Abs(dx) <= half-math.Abs(dz):
			p[i][0] = mid[0] + math.Copysign(half, dx)
		default:
			p[i][2] = mid[2] + math.Copysign(half, dz)
		}
	}
}

// offLegs keeps the lantern outside the legs as it swings past them.
func (c *chainState) offLegs() {
	for i := ChainRing; i <= ChainBottom; i++ {
		p := &c.out.At[i]
		if d := math.Hypot(p[0], p[2]); d < chainLegs && d > 1e-6 && p[1] < 1.2 {
			p[0], p[2] = p[0]*chainLegs/d, p[2]*chainLegs/d
		}
	}
}
