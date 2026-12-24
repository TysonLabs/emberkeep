package audio

import (
	"math"
	"sync/atomic"

	"github.com/TysonLabs/emberkeep/internal/synth"
)

// MaxVoices is how many sounds play at once. When a further one starts, the
// one of the lowest priority gives way.
const MaxVoices = 64

const (
	// places is how many sounds the audio thread can hold: those that play
	// and those that are giving way, which take a few ms to fade.
	places = MaxVoices + 32
	// quick is how fast a sound that must go goes, in seconds: slow enough
	// not to click.
	quick = 0.008
	// atMost is how many of one event play when it does not say.
	atMost = 8
)

// want is what the game wants of one sound. It is always the whole of it,
// so that the audio thread needs only the newest.
type want struct {
	h      Handle
	sound  *synth.Sound
	group  Group
	placed bool // it has a place: near and far count
	near   float64
	far    float64
	duck   float64
	loud   float64 // the event's own gain
	start  int64   // the sample it starts on; 0 is now
	speed  float64
	fadeIn float64

	pos    [3]float64
	muffle float64
	// gain moves to a new value over a time. gains counts how often it
	// was asked for, so that the audio thread knows a new wish.
	gain     float64
	gainOver float64
	gains    int
	// stop says it must end, over stopOver seconds.
	stop     bool
	stopOver float64
}

// ears is what the game wants of the whole mix.
type ears struct {
	at     Listener // Room is not used: echo is made of it
	echo   *echo
	groups [Groups]float64
	master float64
}

// slot is one of the audio thread's places as the game's thread knows it.
type slot struct {
	want   want
	name   string // the event's
	event  *Event
	prio   int
	serial uint64
	gone   bool // it gave way, and only its last few ms are heard
}

// mixer is the real Mixer. The fields from out on belong to the audio
// thread, those before it to the game's; between them are the mailboxes
// and the atomics.
type mixer struct {
	slots  [places]slot
	serial uint64
	last   map[string]int64 // when each event with a GapMS last started
	ears   ears

	wants  [places]mailbox[want]
	hears  mailbox[ears]
	done   [places]atomic.Uint64 // the last sound of each place that ended
	frames atomic.Int64          // how many were mixed

	out output
}

// NewMixer gives a mixer in which nothing plays, with every loudness at 1.
func NewMixer() Mixer {
	m := &mixer{last: map[string]int64{}}
	m.ears.master = 1
	for g := range m.ears.groups {
		m.ears.groups[g] = 1
	}
	for i := range m.wants {
		m.wants[i].init()
	}
	m.hears.init()
	m.hears.put(m.ears)
	m.out.init()
	return m
}

func (m *mixer) Now() float64 { return float64(m.frames.Load()) / synth.Rate }

// alive says whether a place holds a sound that has not ended, and tidies
// it when it has.
func (m *mixer) alive(i int) bool {
	s := &m.slots[i]
	if s.want.h == 0 {
		return false
	}
	if m.done[i].Load() == uint64(s.want.h) {
		*s = slot{}
		m.wants[i].put(want{}) // let go of its samples
		return false
	}
	return true
}

// find gives the place of a sound that plays, or -1.
func (m *mixer) find(h Handle) int {
	i := int(h % places)
	if h == 0 || m.slots[i].want.h != h || !m.alive(i) {
		return -1
	}
	return i
}

func (m *mixer) Playing(h Handle) bool { return m.find(h) >= 0 }

func (m *mixer) Play(p Play) Handle {
	if p.Sound == nil || len(p.Sound.L) == 0 || p.Event == nil {
		return 0
	}
	e := p.Event
	now := m.frames.Load()
	start := int64(math.Round(finite(p.At, 0) * synth.Rate))
	begins := max(start, now)
	if e.GapMS > 0 {
		if l, ok := m.last[e.name]; ok && math.Abs(float64(begins-l)) < e.GapMS/1000*synth.Rate {
			return 0
		}
	}
	free, room := m.makeRoom(e)
	if !room {
		return 0
	}
	if e.GapMS > 0 {
		m.last[e.name] = begins
	}
	m.serial++
	h := Handle(m.serial*places + uint64(free))
	w := want{h: h, sound: p.Sound, group: e.group, duck: e.Duck, loud: finite(e.Gain, 0), start: max(start, 0),
		speed: min(max(orOne(p.Speed), 0.25), 4), fadeIn: finite(p.FadeIn, 0),
		pos: finite3(p.Pos, [3]float64{}), muffle: share(p.Muffle), gain: max(orOne(p.Gain), 0)}
	if e.Distance != nil {
		w.placed, w.near, w.far = true, e.Distance.Near, e.Distance.Far
	}
	m.slots[free] = slot{want: w, name: e.name, event: e, prio: e.Priority, serial: m.serial}
	m.wants[free].put(w)
	return h
}

// makeRoom finds a place for a sound of an event, and ends what must give
// way to it: the oldest of its own event when there are Most of them, or
// the least of all when the mixer is full. It ends nothing and says false
// when everything that plays matters more.
func (m *mixer) makeRoom(e *Event) (free int, ok bool) {
	free = -1
	total, same, oldest, least := 0, 0, -1, -1
	for i := range m.slots {
		if !m.alive(i) {
			if free < 0 {
				free = i
			}
			continue
		}
		s := &m.slots[i]
		if s.gone {
			continue
		}
		total++
		if least < 0 || s.before(&m.slots[least]) {
			least = i
		}
		if (s.event == e || e.name != "" && s.name == e.name) && !s.want.stop {
			same++
			if oldest < 0 || s.serial < m.slots[oldest].serial {
				oldest = i
			}
		}
	}
	if free < 0 {
		return 0, false // more gave way in a few ms than there is room for
	}
	most := e.Most
	if most <= 0 {
		most = atMost
	}
	switch {
	case same >= most:
		m.giveWay(oldest)
	case total >= MaxVoices:
		l := &m.slots[least]
		if !l.want.stop && (l.prio > e.Priority || l.prio == e.Priority && l.event.Loop && !e.Loop) {
			return 0, false
		}
		m.giveWay(least)
	}
	return free, true
}

// before says that s gives way sooner than o: what is ending in any case,
// then the lowest priority, then what plays once (a loop that went would
// be missed for good), then the oldest.
func (s *slot) before(o *slot) bool {
	switch {
	case s.want.stop != o.want.stop:
		return s.want.stop
	case s.prio != o.prio:
		return s.prio < o.prio
	case s.event.Loop != o.event.Loop:
		return !s.event.Loop
	}
	return s.serial < o.serial
}

func (m *mixer) giveWay(i int) {
	m.slots[i].gone = true
	m.end(i, quick)
}

func (m *mixer) end(i int, over float64) {
	w := &m.slots[i].want
	over = max(finite(over, 0), quick)
	if w.stop && w.stopOver <= over {
		return // it ends sooner already
	}
	w.stop, w.stopOver = true, over
	m.wants[i].put(*w)
}

func (m *mixer) Move(h Handle, pos [3]float64) {
	if i := m.find(h); i >= 0 {
		w := &m.slots[i].want
		if pos = finite3(pos, w.pos); w.placed && pos != w.pos {
			w.pos = pos
			m.wants[i].put(*w)
		}
	}
}

func (m *mixer) Muffle(h Handle, much float64) {
	if i := m.find(h); i >= 0 {
		w := &m.slots[i].want
		if much = share(much); much != w.muffle {
			w.muffle = much
			m.wants[i].put(*w)
		}
	}
}

func (m *mixer) Gain(h Handle, gain, over float64) {
	if i := m.find(h); i >= 0 {
		w := &m.slots[i].want
		if gain = max(finite(gain, w.gain), 0); gain != w.gain {
			w.gain, w.gainOver = gain, max(finite(over, 0), quick)
			w.gains++
			m.wants[i].put(*w)
		}
	}
}

func (m *mixer) Stop(h Handle, over float64) {
	if i := m.find(h); i >= 0 {
		m.end(i, over)
	}
}

func (m *mixer) StopAll(over float64) {
	for i := range m.slots {
		if m.alive(i) {
			m.end(i, over)
		}
	}
}

func (m *mixer) Listen(l Listener) {
	l.Pos, l.Yaw = finite3(l.Pos, m.ears.at.Pos), finite(l.Yaw, m.ears.at.Yaw)
	r := l.Room
	l.Room = nil // the caller's own: it may change it
	switch {
	case r == nil || r.Wet <= 0 || r.Check() != nil:
		m.ears.echo = nil
	case m.ears.echo == nil || m.ears.echo.room != *r:
		m.ears.echo = newEcho(*r)
	}
	m.ears.at = l
	m.hears.put(m.ears)
}

func (m *mixer) SetGroup(g Group, gain float64) {
	if g >= 0 && g < Groups {
		m.ears.groups[g] = share(gain)
		m.hears.put(m.ears)
	}
}

func (m *mixer) SetMaster(gain float64) {
	m.ears.master = share(gain)
	m.hears.put(m.ears)
}

// finite gives x, or instead when x is no number: one such number would
// spread through every sound and never leave.
func finite(x, instead float64) float64 {
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return instead
	}
	return x
}

func finite3(p, instead [3]float64) [3]float64 {
	for _, x := range p {
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return instead
		}
	}
	return p
}

// orOne gives x, or 1 for 0 and for what is no number.
func orOne(x float64) float64 {
	if x = finite(x, 1); x == 0 {
		return 1
	}
	return x
}

func share(x float64) float64 { return min(max(finite(x, 0), 0), 1) }
