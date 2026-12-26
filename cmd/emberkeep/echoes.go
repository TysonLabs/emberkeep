package main

import (
	"math"
	"slices"
	"strconv"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/echo"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/rig"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The Echoes (#486), as this game shows them: the funny copies of the
// creatures' moves a keeper learns by dodging (docs/echoes.md). The server
// says who does which and from when (Emoted); the body's movement and the
// small things round it are drawn here from that alone, for every keeper the
// same way. Y opens the wheel, or joins in with a friend.

// echoKey is the key of the Echoes.
const echoKey = rl.KeyY

const (
	echoBlend   = 0.18 // seconds from what a body did into an Echo
	echoOut     = 0.3  // and out of it, and for its small things to go
	leavesShown = 3.5  // seconds the leaves show after one lights
	echoAnswer  = 0.8  // seconds the server has to say yes
	echoWalks   = 0.4  // blocks a second at which the player walks away
	hugReach    = 4.0  // blocks a Granny Hug's arms reach
)

// echoesSeen is what this game knows of the Echoes.
type echoesSeen struct {
	known  codex.Known
	bodies map[int]*echoBody
	leaves map[string]int // lit in this fight, by the Echo's id
	leaf   string         // whose leaf was lit last, and when
	leafAt float64
	flower []echoFlower // left on the ground
	wheel  bool         // the wheel is open, at the tile pick
	pick   int
	asked  float64 // when the player last asked for one, 0 for an answer heard
	viewed bool    // the view went to third person for the player's own
}

// echoBody is a keeper who does an Echo, or has just done one.
type echoBody struct {
	do    *echo.Echo
	with  int
	at    float64 // when it starts, on this game's clock
	ended float64 // when it was stopped, 0 for not
	grown bool    // its flowers stand
	// drawn is the pose last drawn, from the one a blend began at, since
	// when, and for which Echo (0 for none).
	drawn, from pose.Pose
	drew        bool
	since, key  float64
}

// echoFlower is a flower an Echo left, from when.
type echoFlower struct {
	at   [3]float64
	kind int
	from float64
}

// over gives when an Echo is over for a body.
func (b *echoBody) over() float64 {
	end := b.at + b.do.Seconds
	if b.ended > 0 {
		end = min(end, b.ended)
	}
	return end
}

// goes says whether the body is at its Echo now.
func (b *echoBody) goes(now float64) bool { return now >= b.at && now < b.over() }

// echoing says whether a keeper does an Echo now, or waits for its beat.
func (g *game) echoing(who int) bool {
	b := g.echoes.bodies[who]
	return b != nil && g.now() < b.over()
}

// echoesHear takes what the server says of the Echoes. The Codex reads the
// same events for its pages.
func (g *game) echoesHear(e proto.Event) {
	s := &g.echoes
	switch e := e.(type) {
	case proto.Emoted:
		g.echoHeard(e)
	case proto.Codex:
		s.known = e.Known
	case proto.CodexNote:
		do := echo.Built().Of(e.Entry)
		switch e.What {
		case proto.CodexFound:
			// The Codex names it on the screen (nameHint).
			s.known, _ = s.known.Find(e.Entry)
			delete(s.leaves, e.Entry)
		case proto.CodexTry:
			s.known, _ = s.known.Tried(e.Entry, e.Leaves)
		case proto.CodexLeaf:
			if do == nil {
				return
			}
			if s.leaves == nil {
				s.leaves = map[string]int{}
			}
			if e.Leaves <= 0 {
				delete(s.leaves, e.Entry)
				return
			}
			s.leaves[e.Entry] = min(e.Leaves, codex.EchoLeaves)
			s.leaf, s.leafAt = e.Entry, g.now()
		}
	case proto.Gone:
		delete(s.bodies, e.Who)
	case proto.Entered:
		s.bodies, s.flower, s.wheel = nil, nil, false // of the old world
	}
}

// echoHeard starts a keeper's Echo, or stops it.
func (g *game) echoHeard(e proto.Emoted) {
	s := &g.echoes
	do := echo.Built().Of(e.Echo)
	b := s.bodies[e.Who]
	// A solo start is sent at the server's present time, and can be the
	// first timed event a remote game hears. Once the clock is known, only
	// our own pending solo reply can improve its estimate. Joined Echoes may
	// name a future beat, so they cannot teach the clock this way.
	if e.With == 0 && (!g.sclock.known || e.Who == me && s.asked > 0) {
		g.sclock.hear(g.now(), e.At)
	}
	if e.Who == me {
		s.asked = 0
	}
	if do == nil || !finite(e.At) {
		if b != nil && b.ended == 0 {
			b.ended = g.now()
		}
		return
	}
	if s.bodies == nil {
		s.bodies = map[int]*echoBody{}
	}
	next := echoBody{do: do, with: e.With, at: g.sclock.local(e.At)}
	if b != nil {
		next.drawn, next.from, next.drew, next.since, next.key = b.drawn, b.from, b.drew, b.since, b.key
	}
	s.bodies[e.Who] = &next
}

// echoPose lays a keeper's Echo over the pose of their body, and blends into
// it and out of it.
func (g *game) echoPose(who int, p pose.Pose) pose.Pose {
	b := g.echoes.bodies[who]
	if b == nil {
		return p
	}
	now, key, blend := g.now(), 0.0, echoOut
	if clip := pose.Moves[b.do.Clip]; clip != nil && b.goes(now) {
		p, key, blend = clip.Over(p, now-b.at), b.at, echoBlend
	}
	if key != b.key {
		b.key, b.from, b.since = key, b.drawn, now
		if !b.drew {
			b.since = now - 1 // never drawn: nothing to come from
		}
	}
	if k := (now - b.since) / blend; k < 1 {
		p = pose.Blended(b.from, p, k*k*(3-2*k))
	}
	b.drawn, b.drew = p, true
	return p
}

// doEcho asks to do an Echo the player has learned: from the wheel, and
// "Do it now" of the Codex. It says whether it asked.
func (g *game) doEcho(id string) bool {
	if !g.echoes.known.Has(id) || g.echoWhy() != "" {
		return false
	}
	g.echoes.wheel = false
	g.askEcho(proto.Emote{Echo: id})
	return true
}

// askEcho asks the server, and waits for its yes.
func (g *game) askEcho(r proto.Emote) {
	g.echoes.asked = max(g.now(), 1e-9)
	g.tell(r)
}

// echoWhy says why the player can do no Echo now, or "".
func (g *game) echoWhy() string {
	switch {
	case g.downed():
		return "Get up first!"
	case g.busy(), g.flying:
		return "Not just now!"
	}
	return ""
}

// echoOffer gives the friend whose Echo the player may join in with now, and
// the Echo, or nil. It may be one the player has not learned.
func (g *game) echoOffer() (who int, do *echo.Echo) {
	if g.echoWhy() != "" {
		return 0, nil
	}
	now, book := g.now(), echo.Built()
	mine, best := 0, math.Inf(1)
	if b := g.echoes.bodies[me]; g.echoing(me) {
		mine = b.with
		if mine == 0 {
			mine = me
		}
	}
	for n, b := range g.echoes.bodies {
		o := g.others[n]
		lead := b.with
		if lead == 0 {
			lead = n
		}
		if n == me || o == nil || lead == mine || now >= b.over() || now > b.at+book.Join {
			continue
		}
		d := math.Hypot(o.pos[0]-g.player.Pos[0], o.pos[2]-g.player.Pos[2])
		if d <= book.Reach && math.Abs(o.pos[1]-g.player.Pos[1]) <= book.Reach && d < best {
			who, do, best = n, b.do, d
		}
	}
	return who, do
}

// echoKeys is what the keyboard asks of the Echoes, once a frame.
func (g *game) echoKeys() {
	ctrl := rl.IsKeyDown(rl.KeyLeftControl) || rl.IsKeyDown(rl.KeyRightControl)
	if rl.IsKeyPressed(echoKey) && !ctrl {
		g.pressEcho()
		return
	}
	if !g.echoes.wheel {
		return
	}
	n := len(echo.Built().Echoes)
	switch {
	case rl.IsKeyPressed(rl.KeyRight):
		g.echoes.pick = (g.echoes.pick + 1) % n
	case rl.IsKeyPressed(rl.KeyLeft):
		g.echoes.pick = (g.echoes.pick + n - 1) % n
	case rl.IsKeyPressed(rl.KeyEnter), rl.IsKeyPressed(rl.KeyKpEnter), rl.IsKeyPressed(rl.KeySpace):
		g.pickEcho(g.echoes.pick)
	}
	for i := range min(n, 10) {
		if rl.IsKeyPressed(int32(rl.KeyZero + (i+1)%10)) {
			g.pickEcho(i)
		}
	}
}

// playKeysFree says whether the world's other keys may act after the Echo
// and Comma keys have had this frame. A wheel is a menu: its keys
// must not also open another menu or change the world behind it.
func (g *game) playKeysFree(free bool) bool {
	return free && !g.echoes.wheel && !g.pings.wheel && !g.pings.used
}

// pressEcho is what Y does: joins in with a friend, closes the wheel or
// opens it.
func (g *game) pressEcho() {
	if g.echoes.wheel {
		g.echoes.wheel = false
		return
	}
	if g.inMenu() {
		return
	}
	if who, do := g.echoOffer(); do != nil {
		g.askEcho(proto.Emote{Echo: do.ID, With: who})
		return
	}
	if why := g.echoWhy(); why != "" {
		g.say(why)
		return
	}
	g.echoes.wheel = true
}

// pickEcho does the Echo of a tile of the wheel; one not learned yet only
// shows its hint.
func (g *game) pickEcho(i int) {
	g.echoes.pick = i
	g.doEcho(echo.Built().Echoes[i].ID)
}

// --- What is drawn ---

// echoLook is what one keeper's Echo shows round their body this frame.
type echoLook struct {
	id    string
	who   int
	t     float64 // seconds since it started
	pop   float64 // and since its small thing happened, below 0 before
	left  float64 // 1 while it goes on, then to 0 as it ends
	bones map[string]rig.Mat
	at    [3]float64 // the feet
	yaw   float64
	still bool

	hug  [3]float64 // the friend in a Granny Hug, when hugs says there is one
	hugs bool
	many int // how many do it together, and round where: only for the first of them
	mid  [3]float64
}

// echoBones are the bones the small things sit on.
var echoBones = []string{"root", "pelvis", "head", "hand_r", "hand_l"}

// passEchoes moves the Echoes on to now: the view, the player who walks
// away, the flowers, which are drawn with the keepsakes' own. It gives what
// to draw.
func (g *game) passEchoes(charms *charmsShown) (out []echoLook) {
	s, now := &g.echoes, g.now()
	if s.asked > 0 && now > s.asked+echoAnswer {
		s.asked = 0
		g.say("Not just now! After the fight.")
	}
	if s.wheel && (g.busy() || g.downed()) {
		s.wheel = false
	}
	if b := s.bodies[me]; g.echoing(me) && math.Hypot(g.player.Vel[0], g.player.Vel[2]) > echoWalks {
		b.ended = now // at once; the server sees the step too
		g.tell(proto.Emote{})
	}
	g.echoView()
	fade := echo.Built().Fade
	for _, k := range g.keepersSeen() {
		b := s.bodies[k.who]
		if b == nil || now < b.at {
			continue
		}
		pop := b.at + b.do.Pop()
		l := echoLook{id: b.do.ID, who: k.who, t: now - b.at, pop: now - pop, left: 1, at: k.at, yaw: k.yaw, still: g.settings.ReducedMotion}
		if over := b.over(); now > over {
			l.left = 1 - (now-over)/echoOut
			if b.do.ID == "mud_pie" && over > pop {
				l.left = min(1, fade-l.pop) // the mud stays on the hat
			}
			if l.left <= 0 {
				delete(s.bodies, k.who)
				continue
			}
		}
		if !b.grown && l.pop >= 0 && b.over() > pop {
			b.grown = true
			g.echoFlowers(b.do.ID, k, pop)
		}
		if !k.body || !b.drew || len(models) == 0 {
			continue
		}
		f := figure.Figure{Model: &models[0], X: float32(k.at[0]), Y: float32(k.at[1]), Z: float32(k.at[2]), Yaw: float32(k.yaw), Pose: b.drawn}
		if k.who == me && g.model >= 0 && g.model < len(models) {
			f.Model = &models[g.model]
		}
		l.bones = map[string]rig.Mat{}
		for _, n := range echoBones {
			l.bones[n], _ = f.Bone(n)
		}
		g.echoTogether(&l, b)
		out = append(out, l)
	}
	s.flower = slices.DeleteFunc(s.flower, func(f echoFlower) bool { return now >= f.from+fade })
	if len(s.flower) > 0 {
		charms.flowers = slices.Clone(charms.flowers)
		for _, f := range s.flower {
			charms.flowers = append(charms.flowers, bloom{at: f.at, kind: f.kind, age: now - f.from, stays: fade})
		}
	}
	return out
}

// echoTogether finds what the others have to do with a keeper's Echo: the
// friend a Granny Hug goes round, and those who joined in.
func (g *game) echoTogether(l *echoLook, b *echoBody) {
	first, n, mid := l.who, 0, [3]float64{}
	near, reach := [3]float64{}, hugReach
	for _, k := range g.keepersSeen() {
		o := g.echoes.bodies[k.who]
		if o != nil && b.with > 0 && o.with == b.with && o.do == b.do && o.goes(g.now()) {
			n++
			first = min(first, k.who)
			for i := range mid {
				mid[i] += k.at[i]
			}
		}
		if d := math.Hypot(k.at[0]-l.at[0], k.at[2]-l.at[2]); k.who != l.who && d < reach && math.Abs(k.at[1]-l.at[1]) < 2 {
			near, reach, l.hugs = k.at, d, true
		}
	}
	l.hug = near
	if n >= 2 && first == l.who {
		for i := range mid {
			mid[i] /= float64(n)
		}
		l.many, l.mid = n, mid
	}
}

// echoFlowers leaves an Echo's flowers on the ground: one where a seed
// lands or a boot stamped, or a ring round the boots.
func (g *game) echoFlowers(id string, k keeperSeen, from float64) {
	put := func(ahead, side float64, kind int, late float64) {
		sin, cos := math.Sincos(k.yaw)
		x, z := k.at[0]+ahead*cos-side*sin, k.at[2]+ahead*sin+side*cos
		at := [3]float64{x, g.markHeight(x, z), z}
		cx, cy, cz := int(math.Floor(x)), int(at[1]), int(math.Floor(z))
		if math.Abs(at[1]-k.at[1]) > 1.6 || g.valley.At(cx, cy, cz) != world.Air {
			return // no open ground there
		}
		g.echoes.flower = append(g.echoes.flower, echoFlower{at: at, kind: kind, from: from + late})
	}
	switch id {
	case "ptoo":
		put(ptooFar, 0, 3, ptooFlies)
	case "grumpy_stomp":
		put(1.1, 0.35, 3, 0)
	case "watering_time":
		for i := range 7 {
			sin, cos := math.Sincos(float64(i)*2*math.Pi/7 + 0.4)
			put(0.95*cos, 0.95*sin, i, 0.18*float64(i))
		}
	}
}

const (
	ptooFar   = 2.6  // blocks the melon seed flies
	ptooFlies = 0.55 // seconds it takes
)

// echoView shows the player their own Echo: the view goes to third person
// for it, and back again. The setting stays as it is.
func (g *game) echoView() {
	goes := g.echoing(me)
	switch {
	case goes && !g.third && !g.flying && !g.echoes.viewed:
		g.echoes.viewed = true
		g.toggleThird()
	case !goes && g.echoes.viewed:
		g.echoes.viewed = false
		if g.third {
			g.toggleThird()
		}
	}
}

// demoEcho sets up a picture of the Echoes (-menu): echo-wheel, some of them
// learned; echo-leaves, two leaves lit; or echo-ID, three
// friends at it, or one alone with :1 after it, at a moment in ms with :MS.
func demoEcho(g *game, what string) bool {
	id, ok := strings.CutPrefix(what, "echo-")
	if !ok {
		return false
	}
	book, now := echo.Built(), g.sclock.server(g.now())
	for i, e := range book.Echoes {
		if i%3 != 2 {
			g.echoes.known, _ = g.echoes.known.Find(e.ID)
		} else if i == 5 {
			g.echoes.known, _ = g.echoes.known.Tried(e.ID, 2)
		}
	}
	switch id {
	case "wheel":
		g.echoes.wheel, g.echoes.pick = true, 5
		return true
	case "leaves":
		g.hear([]proto.Event{proto.CodexNote{What: proto.CodexLeaf, Entry: "mud_pie", Leaves: 2, At: now}})
		return true
	}
	parts := strings.Split(id, ":")
	e := book.Of(parts[0])
	if e == nil {
		return false
	}
	at, friends := e.Pop()+0.35, 3
	for _, p := range parts[1:] {
		if n, err := strconv.Atoi(p); err == nil && n == 1 {
			friends = 0
		} else if err == nil {
			at = float64(n) / 1000
		}
	}
	fx, _, fz := g.cam.Forward()
	d := math.Hypot(float64(fx), float64(fz))
	ax, az := float64(fx)/d, float64(fz)/d
	put := func(on, side float64) [3]float64 {
		x, z := g.player.Pos[0]+ax*on-az*side, g.player.Pos[2]+az*on+ax*side
		return [3]float64{x, g.markHeight(x, z), z}
	}
	events := []proto.Event{}
	for i, spot := range [][2]float64{{4.4, -2.4}, {6.4, 0}, {4.4, 2.4}} {
		if i >= friends {
			// Alone: one friend stands ahead and does it for the picture.
			if i > 0 {
				break
			}
			spot = [2]float64{3.6, 1}
		}
		p := put(spot[0], spot[1])
		events = append(events, proto.Player{Who: me + 1 + i, Name: []string{"Bo", "Cat", "Dee"}[i], Pos: p, Yaw: math.Atan2(-az, -ax) + 0.7, Weapon: progress.NoWeapon},
			proto.Emoted{Who: me + 1 + i, Echo: e.ID, With: friends / 3 * (me + 1), At: now - at + float64(i)*e.Wave()})
	}
	g.hear(events)
	return true
}
