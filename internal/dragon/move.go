package dragon

import "math"

// The movements. Sleep, SleepOpen, Stir and Idle go on until another is
// asked for; the others are made once and then go on into one of those.
const (
	// Sleep: curled up, one arm and the chin over the egg.
	Sleep = "sleep"
	// SleepOpen: still asleep, with the arm and the head drawn aside. The
	// egg and the fire are seen.
	SleepOpen = "sleep_open"
	// Stir: a worried dream. The breath stops and the brow folds.
	Stir = "stir"
	// Hum: it hums a line in its sleep, and its brow goes smooth. Then Sleep.
	Hum = "hum"
	// Pat: a paw comes down softly on the head of one at PatAt. Then SleepOpen.
	Pat = "pat"
	// LookUp: it wakes and lifts its head. Then Idle.
	LookUp = "look_up"
	// Idle: awake. It looks at you, and away, and down at the egg.
	Idle = "idle"
	// HideFace: both paws over its eyes, and one look out between. Then Idle.
	HideFace = "hide_face"
)

// Moves are all of the dragon's movements.
var Moves = []string{Sleep, SleepOpen, Stir, Hum, Pat, LookUp, Idle, HideFace}

// PatAt is where the head it pats is.
var PatAt = V3{-2.2, 0, 12.9}

// key is what some of the stance is at a moment. What it does not name
// stays between the keys that do.
type key struct {
	at    float64
	set   map[int]V3
	eyes  string // from here on
	mouth string
}

type clip struct {
	base  *stance
	long  float64
	then  string  // "" goes round
	fade  float64 // how long it takes to come in
	eyes  string
	mouth string
	blink bool
	keys  []key
}

// How it lies asleep. The others are this with some of it changed.
var asleep = stance{
	sHead:   {1.4, 6.3, 15.6},
	sTurn:   {-16, 9, -5},
	sNeck:   {0.35, 0.62, 1},
	sHandR:  {-4.0, 2.0, 12.6},
	sElbowR: {9, 1.5, 16},
	sPointR: {-1, -0.12, 0.35},
	sBackR:  {-0.1, 1, 0.35},
	sHandL:  {5.4, 1.75, 18.2},
	sElbowL: {21, 1, 16},
	sPointL: {-0.8, -0.05, 0.75},
	sBackL:  {0, 1, 0},
	sTail:   {-5.0, 1.7, 18.6},
	sBend:   {-8, 2.4, 18.6},
	sEarR:   {58, 0, 12},
	sEarL:   {58, 0, 12},
	sBrow:   {0, 0, 0},
	sBreath: {1, 7.5, 0},
}

func with(s *stance, set map[int]V3) *stance {
	out := *s
	for i, v := range set {
		out[i] = v
	}
	return &out
}

var asleepOpen = with(&asleep, map[int]V3{
	sHead:   {9.6, 5.6, 17.0},
	sTurn:   {-24, 8, -9},
	sNeck:   {0.6, 0.5, 1},
	sHandR:  {6.2, 1.75, 12.2},
	sElbowR: {13, 6, 14},
	sPointR: {-1, -0.10, -0.25},
	sHandL:  {8.2, 1.7, 21.0},
	sElbowL: {24, 1, 18},
	sPointL: {-0.9, -0.05, 0.6},
	sTail:   {-9.0, 1.7, 20.6},
	sBend:   {-10, 2.4, 18.2},
})

// awake it sits up over the egg, with both arms before it.
var awake = with(&asleep, map[int]V3{
	sHead:   {4.4, 14.2, 12.4},
	sTurn:   {-10, 13, 3},
	sNeck:   {0.1, 1, 0.35},
	sHandR:  {6.0, 1.75, 12.6},
	sElbowR: {13, 6, 14},
	sPointR: {-1, -0.10, -0.15},
	sHandL:  {6.4, 1.7, 18.4},
	sElbowL: {24, 1, 16},
	sPointL: {-0.8, -0.05, 0.6},
	sTail:   {-8.0, 1.7, 20.0},
	sBend:   {-10, 2.4, 18.2},
	sEarR:   {54, 4, 10},
	sEarL:   {54, 4, 10},
	sBrow:   {0.25, 0.15, 0},
	sGaze:   {0, -0.25, 0},
	sBreath: {0.6, 13, 0},
})

var clips = map[string]*clip{
	Sleep: {
		base: &asleep, long: 24, fade: 2.6, eyes: EyesShut, mouth: MouthSmile,
		keys: []key{
			{at: 0, set: map[int]V3{sEarR: asleep[sEarR], sFoot: {}, sTurn: asleep[sTurn]}},
			{at: 7, set: map[int]V3{sEarR: asleep[sEarR]}},
			{at: 7.18, set: map[int]V3{sEarR: {70, 22, 20}}},
			{at: 7.5, set: map[int]V3{sEarR: asleep[sEarR], sTurn: asleep[sTurn]}},
			{at: 10, set: map[int]V3{sTurn: {-18, 10.5, -7}}},
			{at: 14, set: map[int]V3{sFoot: {}}},
			{at: 14.25, set: map[int]V3{sFoot: {13, 0, 0}}},
			{at: 14.5, set: map[int]V3{sFoot: {2, 0, 0}}},
			{at: 14.75, set: map[int]V3{sFoot: {15, 0, 0}}},
			{at: 15.0, set: map[int]V3{sFoot: {3, 0, 0}}},
			{at: 15.3, set: map[int]V3{sFoot: {9, 0, 0}}},
			{at: 15.9, set: map[int]V3{sFoot: {}, sTurn: {-18, 10.5, -7}}},
			{at: 20, set: map[int]V3{sTurn: asleep[sTurn]}},
		},
	},
	SleepOpen: {
		base: asleepOpen, long: 16, fade: 4.2, eyes: EyesShut, mouth: MouthSmile,
		keys: []key{
			{at: 0, set: map[int]V3{sEarL: asleep[sEarL], sTurn: asleepOpen[sTurn]}},
			{at: 9, set: map[int]V3{sEarL: asleep[sEarL], sTurn: {-25, 9, -11}}},
			{at: 9.2, set: map[int]V3{sEarL: {68, 18, 16}}},
			{at: 9.55, set: map[int]V3{sEarL: asleep[sEarL]}},
		},
	},
	Stir: {
		base: with(&asleep, map[int]V3{
			sHead: {1.6, 6.5, 15.7}, sTurn: {-15, 7, -2}, sBrow: {1, 0.12, 0}, sBreath: {0.12, 5, 0},
			sEarR: {46, -8, 4}, sEarL: {46, -8, 4}, sHandR: {-3.2, 2.1, 12.4},
		}),
		long: 5, fade: 1.6, eyes: EyesShut, mouth: MouthSmall,
		keys: []key{
			{at: 0, set: map[int]V3{sTurn: {-15, 7, -2}}},
			{at: 1.1, set: map[int]V3{sTurn: {-10, 6, 1}}},
			{at: 2.4, set: map[int]V3{sTurn: {-19, 7, -5}}},
			{at: 3.6, set: map[int]V3{sTurn: {-14, 5.5, -1}}},
		},
	},
	Hum: {
		base: &asleep, long: 7.5, then: Sleep, fade: 1.2, eyes: EyesShut, mouth: MouthSmall,
		keys: []key{
			{at: 0, set: map[int]V3{sBrow: {1, 0.12, 0}, sTurn: {-15, 7, -2}, sHead: {1.6, 6.5, 15.7}, sBreath: {0.3, 6, 0}}},
			{at: 1.0, set: map[int]V3{sBrow: {0.8, 0.2, 0}, sTurn: {-14, 1, -1}, sHead: {1.6, 6.9, 15.7}}, mouth: MouthHum},
			{at: 2.4, set: map[int]V3{sBrow: {0.2, 0.3, 0}, sTurn: {-20, 0, -7}}},
			{at: 3.8, set: map[int]V3{sBrow: {0, 0.2, 0}, sTurn: {-11, 1, 2}, sHead: {1.6, 6.9, 15.7}}},
			{at: 5.2, set: map[int]V3{sTurn: {-18, 4, -6}}, mouth: MouthSmile},
			{at: 7.5, set: map[int]V3{sBrow: {}, sTurn: asleep[sTurn], sHead: asleep[sHead], sBreath: asleep[sBreath]}},
		},
	},
	Pat: {
		base: asleepOpen, long: 6.4, then: SleepOpen, fade: 0.8, eyes: EyesShut, mouth: MouthSmile,
		keys: []key{
			{at: 0, set: map[int]V3{sHandR: asleepOpen[sHandR], sPointR: asleepOpen[sPointR], sBackR: asleepOpen[sBackR]}},
			{at: 1.8, set: map[int]V3{sHandR: {2.4, 6.0, 12.7}, sPointR: {-1, 0.05, 0}, sBackR: {0, 1, 0}}},
			{at: 2.6, set: map[int]V3{sHandR: {1.9, 4.95, 12.9}, sPointR: {-1, -0.14, 0}}},
			{at: 3.1, set: map[int]V3{sHandR: {1.9, 5.6, 12.9}, sPointR: {-1, 0, 0}}},
			{at: 3.7, set: map[int]V3{sHandR: {1.9, 4.95, 12.9}, sPointR: {-1, -0.14, 0}}},
			{at: 4.5, set: map[int]V3{sHandR: {2.6, 5.7, 12.7}, sPointR: {-1, 0, 0}, sBackR: {0, 1, 0}}},
			{at: 6.4, set: map[int]V3{sHandR: asleepOpen[sHandR], sPointR: asleepOpen[sPointR], sBackR: asleepOpen[sBackR]}},
		},
	},
	LookUp: {
		base: &asleep, long: 6.2, then: Idle, fade: 1.0, eyes: EyesShut, mouth: MouthSmile,
		keys: []key{
			{at: 0, set: map[int]V3{sHead: asleep[sHead], sTurn: asleep[sTurn], sNeck: asleep[sNeck], sEarR: asleep[sEarR], sEarL: asleep[sEarL], sBrow: {}, sGaze: {0, -0.4, 0},
				sHandR: asleep[sHandR], sElbowR: asleep[sElbowR], sPointR: asleep[sPointR], sHandL: asleep[sHandL], sTail: asleep[sTail], sBreath: asleep[sBreath]}},
			{at: 0.5, set: map[int]V3{sEarL: {72, 24, 20}, sEarR: asleep[sEarR]}},
			{at: 1.1, set: map[int]V3{sEarL: {54, 8, 10}, sEarR: {54, 8, 10}, sHead: asleep[sHead], sTurn: asleep[sTurn]}, eyes: EyesHalf},
			{at: 2.2, set: map[int]V3{sHead: {1.9, 7.6, 15.4}, sTurn: {-8, 2, 4}, sBrow: {0.1, 0.35, 0}, sGaze: {0.2, 0.2, 0}, sHandR: asleep[sHandR]}},
			{at: 2.7, set: map[int]V3{sHead: {2.0, 8.0, 15.2}, sTurn: {-6, 0, 5}}, eyes: EyesOpen, mouth: MouthSmall},
			{at: 4.4, set: map[int]V3{sHead: {4.2, 14.8, 12.2}, sTurn: {-12, 6, -2}, sNeck: awake[sNeck], sEarR: {64, 16, 14}, sEarL: {64, 16, 14}, sBrow: {0.2, 0.5, 0}}},
			{at: 6.2, set: map[int]V3{sHead: awake[sHead], sTurn: awake[sTurn], sNeck: awake[sNeck], sEarR: awake[sEarR], sEarL: awake[sEarL], sBrow: awake[sBrow], sGaze: awake[sGaze],
				sHandR: awake[sHandR], sElbowR: awake[sElbowR], sPointR: awake[sPointR], sHandL: awake[sHandL], sTail: awake[sTail], sBreath: awake[sBreath]}, mouth: MouthSmile},
		},
	},
	Idle: {
		base: awake, long: 18, fade: 1.6, eyes: EyesOpen, mouth: MouthSmile, blink: true,
		keys: []key{
			{at: 0, set: map[int]V3{sHead: awake[sHead], sTurn: awake[sTurn], sGaze: awake[sGaze], sEarR: awake[sEarR], sEarL: awake[sEarL], sTail: awake[sTail]}},
			{at: 3.2, set: map[int]V3{sHead: awake[sHead], sTurn: awake[sTurn], sGaze: awake[sGaze]}},
			// Shy: the eyes go first, then the head.
			{at: 3.5, set: map[int]V3{sGaze: {-0.9, -0.2, 0}}},
			{at: 4.6, set: map[int]V3{sHead: {4.0, 13.4, 12.4}, sTurn: {-24, 17, -8}, sEarL: awake[sEarL]}},
			{at: 6.0, set: map[int]V3{sHead: {4.0, 13.4, 12.4}, sTurn: {-24, 17, -8}, sGaze: {-0.9, -0.2, 0}}},
			{at: 6.2, set: map[int]V3{sGaze: {0.8, 0, 0}}},
			{at: 7.6, set: map[int]V3{sHead: awake[sHead], sTurn: awake[sTurn], sGaze: {0.1, -0.2, 0}, sTail: awake[sTail]}},
			{at: 8.0, set: map[int]V3{sTail: {-7.2, 3.3, 20.0}}},
			{at: 8.6, set: map[int]V3{sTail: awake[sTail]}},
			// Down at the egg.
			{at: 9.4, set: map[int]V3{sHead: awake[sHead], sTurn: awake[sTurn], sGaze: {0, -0.6, 0}}},
			{at: 11.0, set: map[int]V3{sHead: {4.0, 11.4, 12.6}, sTurn: {-34, 36, -10}, sGaze: {-0.4, -1, 0}, sEarR: {48, 12, 6}, sEarL: {48, 12, 6}}},
			{at: 14.2, set: map[int]V3{sHead: {4.0, 11.5, 12.6}, sTurn: {-33, 35, -13}, sGaze: {-0.4, -1, 0}, sEarR: {48, 12, 6}, sEarL: {48, 12, 6}}},
			{at: 15.8, set: map[int]V3{sHead: awake[sHead], sTurn: awake[sTurn], sGaze: awake[sGaze], sEarR: awake[sEarR], sEarL: awake[sEarL]}},
		},
	},
	HideFace: {
		base: awake, long: 9.4, then: Idle, fade: 1.0, eyes: EyesOpen, mouth: MouthSmall,
		keys: []key{
			{at: 0, set: map[int]V3{sHead: awake[sHead], sTurn: awake[sTurn], sFace: {}, sEarR: awake[sEarR], sEarL: awake[sEarL], sBrow: awake[sBrow], sTail: awake[sTail], sGaze: awake[sGaze], sNeck: awake[sNeck], sWing: {}}},
			{at: 0.45, set: map[int]V3{sHead: {4.4, 14.7, 12.0}, sTurn: {-10, 8, 2}, sEarR: {72, 20, 16}, sEarL: {72, 20, 16}, sBrow: {0.7, 0.5, 0}, sFace: {}, sGaze: {0, 0.2, 0}}},
			{at: 1.3, eyes: EyesShut},
			{at: 2.1, set: map[int]V3{sHead: {4.2, 9.6, 14.0}, sTurn: {-12, 20, -6}, sNeck: {0.2, 0.9, 0.7}, sFace: {1, 1, 0}, sEarR: {38, -14, 0}, sEarL: {38, -14, 0}, sBrow: {1, 0, 0}, sWing: {5, 0, 0}, sTail: {-7.4, 1.7, 19.4}, sGaze: {0, 0.3, 0}}},
			{at: 4.2, set: map[int]V3{sHead: {4.2, 9.5, 14.0}, sTurn: {-12, 21, -7}, sFace: {1, 1, 0}, sEarR: {38, -14, 0}}},
			{at: 4.6, set: map[int]V3{sFace: {1, 1, 0}}, eyes: EyesPeek},
			{at: 5.2, set: map[int]V3{sTurn: {-9, 14, -11}, sFace: {1, 1, 2.6}, sEarR: {58, 14, 10}, sEarL: {38, -14, 0}, sBrow: {0.8, 0.3, 0}}},
			{at: 6.6, set: map[int]V3{sTurn: {-9, 14, -11}, sFace: {1, 1, 2.6}, sEarR: {58, 14, 10}, sEarL: {38, -14, 0}, sHead: {4.2, 9.6, 14.0}}, eyes: EyesPeek},
			{at: 7.4, set: map[int]V3{sFace: {0.6, 0.7, 2.2}, sWing: {2, 0, 0}, sNeck: {0.2, 0.9, 0.7}}, eyes: EyesOpen, mouth: MouthSmile},
			{at: 9.4, set: map[int]V3{sHead: awake[sHead], sTurn: awake[sTurn], sNeck: awake[sNeck], sFace: {}, sEarR: awake[sEarR], sEarL: awake[sEarL], sBrow: awake[sBrow], sTail: awake[sTail], sGaze: awake[sGaze], sWing: {}}},
		},
	},
}

// at gives the clip's stance and face at a time.
func (c *clip) at(t float64) (s stance, eyes, mouth string) {
	if c.then == "" {
		t = math.Mod(t, c.long)
	} else {
		t = min(t, c.long)
	}
	s, eyes, mouth = *c.base, c.eyes, c.mouth
	for i := range s {
		var before, after *key
		for k := range c.keys {
			q := &c.keys[k]
			if _, ok := q.set[i]; !ok {
				continue
			}
			if q.at <= t {
				before = q
			} else if after == nil {
				after = q
			}
		}
		end := c.long
		if before != nil && after == nil && c.then == "" { // round to its first key
			for k := range c.keys {
				if _, ok := c.keys[k].set[i]; ok {
					after = &c.keys[k]
					end += after.at
					break
				}
			}
		} else if after != nil {
			end = after.at
		}
		switch {
		case before != nil && after != nil && end > before.at:
			s[i] = mix(before.set[i], after.set[i], ease((t-before.at)/(end-before.at)))
		case before != nil:
			s[i] = before.set[i]
		case after != nil:
			s[i] = after.set[i]
		}
	}
	for k := range c.keys {
		if q := &c.keys[k]; q.at <= t {
			if q.eyes != "" {
				eyes = q.eyes
			}
			if q.mouth != "" {
				mouth = q.mouth
			}
		}
	}
	return s, eyes, mouth
}

// Dragon is the one under the mountain. It is asleep when it is made.
type Dragon struct {
	move  string
	t     float64 // in this movement
	was   stance  // what it left
	fade  float64 // how long it takes to leave it
	phase float64 // of the breath
	age   float64
}

// New gives the dragon, asleep.
func New() *Dragon {
	d := &Dragon{move: Sleep, t: clips[Sleep].fade}
	d.was = asleep
	return d
}

// Play asks for a movement. It goes softly from what it is doing now. An
// unknown name changes nothing and gives false. The same one again starts it
// again when it is one that is made once, and goes on when it is not.
func (d *Dragon) Play(move string) bool {
	c := clips[move]
	if c == nil {
		return false
	}
	if move == d.move && c.then == "" {
		return true
	}
	d.was, _, _ = d.now()
	d.start(move)
	return true
}

// start begins a movement. The further the head and the paws have to go, the
// longer it takes: nothing about it is sudden.
func (d *Dragon) start(move string) {
	c := clips[move]
	to, _, _ := c.at(0)
	far := 14 * length(sub(to[sFace], d.was[sFace]))
	for _, i := range [3]int{sHead, sHandR, sHandL} {
		far = max(far, length(sub(to[i], d.was[i])))
	}
	d.move, d.t, d.fade = move, 0, max(c.fade, far*0.12)
}

// Move is the movement it makes now.
func (d *Dragon) Move() string { return d.move }

// Seconds is how long a movement takes: once, or once round. 0 is none of
// that name.
func Seconds(move string) float64 {
	if c := clips[move]; c != nil {
		return c.long
	}
	return 0
}

// Update moves it on by some seconds.
func (d *Dragon) Update(dt float64) {
	if !(dt > 0) {
		return
	}
	dt = min(dt, 1)
	s, _, _ := d.now()
	d.phase += dt * s[sBreath][1] / 60
	d.phase -= math.Floor(d.phase)
	d.age += dt
	d.t += dt
	if c := clips[d.move]; c.then != "" && d.t >= c.long {
		d.was, _, _ = d.now()
		d.start(c.then)
	}
}

func (d *Dragon) now() (s stance, eyes, mouth string) {
	c := clips[d.move]
	s, eyes, mouth = c.at(d.t)
	if d.t < d.fade {
		k := ease(d.t / d.fade)
		s = d.was.mix(&s, k)
	}
	if c.blink && eyes == EyesOpen {
		// Slow, soft blinks, now and then two.
		b := math.Mod(d.age, 4.7)
		if b < 0.16 || b > 0.42 && b < 0.56 && math.Mod(d.age, 9.4) < 4.7 {
			eyes = EyesShut
		} else if b < 0.24 {
			eyes = EyesHalf
		}
	}
	return s, eyes, mouth
}

// Pose is how it is now.
func (d *Dragon) Pose() Pose {
	s, eyes, mouth := d.now()
	return Pose{Bones: s.place(d.phase), Glow: 1, show: []string{eyes, mouth}}
}
