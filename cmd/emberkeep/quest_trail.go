package main

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The trail to the gold mark (#502): small gold embers on the ground, from
// the keeper to the goal of the quest they track, for as long as they track
// it. It stays while the goal is in sight, through talks and menus, and while
// another way is looked for: the old way stays until the new one is there.
// Each ember belongs to a place of the land and comes and goes softly, so
// that nothing jumps or flickers.

const (
	questEyesEvery = 0.15 // how often it is looked where the keeper is on the way, in seconds
	questSeenFar   = 220  // the furthest a place is in sight, in blocks
	questSeenHold  = 1.0  // so long a place is still in sight after a tree came before it
	questAgain     = 0.25 // the least time between two searches for the way
	questOff       = 3.0  // how far off the way a keeper is before it is led back to them
	questStray     = 40.0 // how far off it is still the way to go back to
	questDetour    = 48   // so many blocks of ways back, and it is worked out anew
	trailMoved     = 24.0 // a goal that moved no further than this is walked on to from the old way
	questTail      = 20   // and so far before its end the way on begins
	questAhead     = 48   // how far along the way the pin looks for a place in sight

	// The embers lie one a block near the keeper, and one every other block
	// from there on.
	trailClose = 30
	trailLong  = 130
	trailFade  = 0.35 // seconds an ember takes to come or go
	trailUnder = 200  // how far under one who flies the ground is looked for

	// Where no way was found it is looked for again, as a wall may be open
	// now: soon after a short search, and later after a long one, so that
	// most frames search nothing.
	trailRetry     = 2.0
	trailRetryRest = 8.0 // times as long as the search took
	trailRetryMost = 30.0
)

// questTrail is the way to the nearest gold mark.
type questTrail struct {
	on    bool
	quest string // whose mark it is
	goal  [3]float64
	seen  bool    // the goal is in sight
	hold  float64 // for so long still, whatever is before it
	path  *questPath
	next  *questPath // the search under way
	join  int        // where on path next goes on from, or -1
	at    int        // where on the way the keeper is
	lead  [3]float64 // where the pin stands while the goal is not in sight
	leads bool
	ledAt int // and where on the way that is

	eyesIn float64
	since  float64    // since the last search began
	tried  [3]float64 // where the last one from the keeper began
	failed bool       // and it found no way
	again  float64    // so long after it began it is looked for once more
	ready  bool       // it is to one who has a quest to give (quest_ready.go)
	quiet  bool       // and the keeper said not now: only the star is left

	dots  []trailDot
	pin   [3]float64 // where the pin is drawn, on its way to where it should be
	stars []giverStar
}

// trailDot is an ember of the trail.
type trailDot struct {
	of    pathSpot
	at    [3]float64
	n     int     // its number along the way: a wave of light runs by it
	ahead int     // how far along the way it is from the keeper
	share float64 // how much of it is there
	want  bool    // it is to be there
	own   bool    // it is of the way to the keeper's waypoint, and sky blue
}

// passTrail keeps the way to the gold mark up to date. It reads the world,
// so it is called on the frame thread.
func (g *game) passTrail(dt float64) {
	t := &g.quests.trail
	if g.valley == nil || g.quests.entered != g.entered {
		*t = questTrail{} // of the world just left
		return
	}
	if g.busy() {
		return // it stays as it is on the way to another world
	}
	defer t.passDots(dt)
	eyes := false
	if t.eyesIn -= dt; t.eyesIn <= 0 {
		eyes, t.eyesIn = true, questEyesEvery
		t.stars = g.giverStars() // quest_tracker.go
	}
	marks, whose, ready := g.questPlaces()
	if g.waypointLeads() {
		marks, whose, ready = [][3]float64{g.waypoint.at}, waypointWay, false
	}
	if len(marks) == 0 {
		// The way is kept: the mark may come back in a moment.
		t.on, t.seen, t.leads, t.hold = false, false, false, 0
		t.wantDots(nil, 0)
		return
	}
	if best := t.nearest(marks, g.player.Pos); !t.on || best != t.goal || whose != t.quest {
		newPin := best != t.goal && (whose == waypointWay || t.quest == waypointWay)
		if newPin || whose != t.quest && best != t.goal {
			t.path = nil // that way leads to something else
		}
		if newPin {
			// A replacement pin is a different destination, even nearby.
			t.next, t.hold, t.failed = nil, 0, false
			t.pin = [3]float64{}
		}
		if t.next != nil && dist3(t.next.goal, best) > trailMoved {
			t.next = nil
		}
		if dist3(t.goal, best) > trailMoved {
			t.hold, t.failed = 0, false
		}
		t.on, t.quest, t.goal = true, whose, best
		t.since, eyes = max(t.since, questAgain), true
	}
	t.ready, t.quiet = ready, ready && g.hushed()
	t.since += dt
	if t.next != nil {
		most := pathPerFrame
		if len(t.dots) == 0 && !t.failed {
			most *= 2 // nothing shows until it is found
		}
		if t.next.search(g.valley, most); t.next.done {
			t.take()
			eyes = true
		}
	}
	if eyes {
		t.hold -= questEyesEvery
		if g.inSight(t.goal) {
			t.hold = questSeenHold
		}
		t.seen = t.hold > 0
		g.followPath()
	}
	if to, _, ok := g.pinTo(); ok {
		if t.pin == ([3]float64{}) || dist3(t.pin, to) > 60 || g.settings.ReducedMotion {
			t.pin = to
		}
		for i := range to {
			t.pin[i] += (to[i] - t.pin[i]) * (1 - math.Exp(-9*dt))
		}
	}
}

// questPlaces gives the places the quests lead to now, whose they are, and
// whether it is to one who has a quest to give (quest_ready.go).
func (g *game) questPlaces() (marks [][3]float64, whose string, ready bool) {
	if m := g.quests.marker; len(m.Marks) > 0 {
		return m.Marks, m.Quest, false
	}
	if next, ok := g.pointed(); ok && next.quest == nil {
		return [][3]float64{next.at}, rackWay, true
	} else if ok {
		return [][3]float64{next.at}, next.quest.ID, true
	}
	return nil, "", false
}

// questGoal gives the place of the Map's gold star: the quests', also while
// the trail leads to the keeper's waypoint.
func (g *game) questGoal() (at [3]float64, ok bool) {
	t := &g.quests.trail
	if !g.waypointLeads() && t.quest != waypointWay {
		return t.goal, t.on
	}
	marks, _, _ := g.questPlaces()
	if len(marks) == 0 {
		return at, false
	}
	return new(questTrail).nearest(marks, g.player.Pos), true
}

// nearest gives the mark to lead to: the nearest one, but the one already led
// to until another is a good deal nearer.
func (t *questTrail) nearest(marks [][3]float64, p [3]float64) [3]float64 {
	best, far := marks[0], math.Inf(1)
	for _, m := range marks {
		if d := dist3(m, p); d < far {
			best, far = m, d
		}
	}
	if t.on && slices.Contains(marks, t.goal) && far > 0.7*dist3(t.goal, p)-3 {
		return t.goal
	}
	return best
}

// inSight says whether a mark's place can be seen from where the camera is.
func (g *game) inSight(m [3]float64) bool {
	return dist3(m, g.player.Pos) <= questSeenFar && (g.sees3(g.markTop(m)) || g.sees3([3]float64{m[0], m[1] + 1.2, m[2]}))
}

// take puts the way that was just found in the place of the old one. While
// none is found from where the keeper is, the old one stays.
func (t *questTrail) take() {
	n, old := t.next, t.path
	t.next = nil
	short := n.most == pathShort
	switch {
	case short && !n.whole:
		// No short way on from the old one, or back to it: all of it anew.
		// A door at its end that is still shut is tried again later.
		if t.since = questAgain; old != nil {
			if t.join >= 0 && !old.whole {
				t.since = -1.5
			}
			old.mended = questDetour + 1
		}
	case t.join >= 0:
		if old != nil {
			t.path = old.joined(t.join, n)
		}
	default:
		if !short {
			t.failed = !n.leads(n.goal)
			t.again = min(trailRetryMost, trailRetry+trailRetryRest*t.since)
		}
		if t.failed && old.leads(t.goal) && dist3(old.goal, t.goal) <= 1.5 {
			old.mended = 0
			return
		}
		t.path, t.at = n, 0
	}
}

// begin starts a search for a way.
func (t *questTrail) begin(q *questPath, goal [3]float64, join int) {
	q.goal = goal
	t.next, t.join, t.since = q, join, 0
}

// trailFrom is where a keeper is for the trail: on the ground under them when
// they jump or fly.
func (g *game) trailFrom() [3]float64 {
	p := g.player.Pos
	under := 6
	if g.flying {
		under = trailUnder
	}
	for y := range under {
		at := pathSpot{int(math.Floor(p[0])), int(math.Floor(p[1]+0.01)) - y, int(math.Floor(p[2]))}
		if free, stands := pathOpen(g.valley, at); free && stands {
			return [3]float64{p[0], min(p[1], float64(at[1])), p[2]}
		} else if !free && y > 0 {
			break
		}
	}
	return p
}

// followPath finds where on the way the keeper is, begins the searches that
// keep it whole, and says where the pin stands.
func (g *game) followPath() {
	t := &g.quests.trail
	if t.quiet {
		t.leads = false
		t.wantDots(nil, 0)
		return
	}
	p := g.trailFrom()
	off := math.Inf(1)
	if t.path != nil {
		if t.at, off = t.path.nearBy(p, t.at); off > questOff {
			t.at, off = t.path.near(p)
		}
	}
	if t.next == nil && t.since >= questAgain {
		g.searchOn(p, off)
	}
	t.leads = false
	if !t.path.leads(t.goal) {
		t.wantDots(nil, 0)
		return
	}
	if g.settings.NoTrail {
		t.wantDots(nil, 0)
	} else {
		t.wantDots(t.path, t.at)
	}
	g.leadOn(t)
}

// searchOn begins a search when the way does not lead from the keeper, or not
// to the goal.
func (g *game) searchOn(p [3]float64, off float64) {
	t := &g.quests.trail
	w, q := g.valley, t.path
	anew := func() {
		if t.failed && t.since < t.again && math.Hypot(t.tried[0]-p[0], t.tried[2]-p[2]) < questStray {
			return // there was no way from here a moment ago
		}
		t.begin(g.wayTo(p, t.goal), t.goal, -1)
		t.tried = p
	}
	if q == nil {
		anew()
		return
	}
	last := len(q.way) - 1
	moved, leads := dist3(q.goal, t.goal), q.leads(q.goal)
	switch {
	case !leads, moved > trailMoved, moved > 1.5 && (!q.whole || q.mended > questDetour):
		anew()
	case moved > 1.5, !q.whole && dist3(q.way[last].middle(), p) < trailMoved:
		// It goes a little further, or the shut door at its end is open now.
		j := last
		if q.whole {
			j = max(min(t.at, last), last-questTail)
		}
		n := startPath(w, q.way[j].middle(), t.goal)
		n.most = pathShort
		t.begin(n, t.goal, j)
	case off > questStray, q.mended > questDetour, !q.open3(w, t.at):
		anew()
	case off > questOff:
		t.begin(q.rejoin(w, p, t.at), t.goal, -1)
	}
}

// wayTo begins the search for the way to a place in the world the keeper is in.
func (g *game) wayTo(from, to [3]float64) *questPath {
	if g.at.realm != proto.Land {
		return startPath(g.valley, from, to) // the Keep's door is in the land
	}
	return questWay(g.valley, g.land, from, to)
}

// leadOn finds how far along the way the keeper can see: there the pin is.
// Where it was it stays, while that is ahead, so that it does not hop about
// behind the trees.
func (g *game) leadOn(t *questTrail) {
	over := func(i int) [3]float64 {
		m := t.path.way[i].middle()
		m[1] += 1.6
		return m
	}
	last := len(t.path.way) - 1
	for i := min(last, t.at+questAhead); i > t.at+2; i-- {
		if m := over(i); g.sees3(m) {
			if t.ledAt > t.at+4 && t.ledAt < i && i-t.ledAt < 8 && t.ledAt <= last {
				i, m = t.ledAt, over(t.ledAt)
			}
			t.lead, t.leads, t.ledAt = m, true, i
			return
		}
	}
	t.ledAt = 0
}

// pinTo gives where the gold pin is to be, and whether that is only the way
// there; ok is false for none.
func (g *game) pinTo() (at [3]float64, way, ok bool) {
	t := &g.quests.trail
	switch {
	case !t.on || t.quiet && !t.seen:
		return at, false, false
	case t.seen || g.flying:
		return g.markTop(t.goal), false, true
	case t.leads:
		return t.lead, true, true
	case t.path == nil:
		// The way is being worked out: no pin that could mislead.
		return at, false, false
	case !t.path.leads(t.path.goal) || t.at >= len(t.path.way)-4:
		// No way was found, or it ends here: where the place is after all.
		return g.markTop(t.goal), false, true
	}
	// Off the way, or its next bend is out of sight: the trail leads.
	at = t.path.way[min(t.at+4, len(t.path.way)-1)].middle()
	at[1] += 1.6
	return at, true, true
}

// --- The embers ---

// wantDots says which embers are to be there: those of the way from where the
// keeper is on it, or none.
func (t *questTrail) wantDots(q *questPath, at int) {
	old := map[pathSpot]trailDot{}
	for _, d := range t.dots {
		old[d.of] = d
	}
	t.dots = t.dots[:0:0]
	if q != nil {
		for i := at + 2; i < len(q.way) && i-at <= trailLong; i++ {
			n := q.base + i
			if i-at > trailClose && n%2 != 0 {
				continue
			}
			of := q.way[i]
			d := trailDot{of: of, at: trailPoint(q.way, i), n: n}
			if was, ok := old[of]; ok {
				d.n, d.share = was.n, was.share
				delete(old, of)
			}
			d.ahead, d.want, d.own = i-at, true, t.quest == waypointWay
			t.dots = append(t.dots, d)
		}
	}
	// Those that go do so softly, after the others.
	var going []trailDot
	for _, d := range old {
		if d.want = false; d.share > 0 {
			going = append(going, d)
		}
	}
	slices.SortFunc(going, func(a, b trailDot) int { return a.n - b.n })
	t.dots = append(t.dots, going...)
}

// passDots lets the embers come and go for dt seconds.
func (t *questTrail) passDots(dt float64) {
	for i := range t.dots {
		d := &t.dots[i]
		if d.want {
			d.share = min(1, d.share+dt/trailFade)
		} else {
			d.share -= dt / trailFade
		}
	}
	t.dots = slices.DeleteFunc(t.dots, func(d trailDot) bool { return !d.want && d.share <= 0 })
}

// trailPoint gives where an ember of the way is: a little over it, and the
// way is made smooth, as one over blocks turns only square. The height is the
// place's own, so that none is in a stair.
func trailPoint(way []pathSpot, i int) [3]float64 {
	var x, z, n float64
	for j := max(0, i-3); j <= min(len(way)-1, i+3); j++ {
		m := way[j].middle()
		x, z, n = x+m[0], z+m[2], n+1
	}
	return [3]float64{x / n, float64(way[i][1]) + 0.35, z / n}
}

// --- Ways that change ---

// nearBy is near for a keeper who was at a place of the way a moment ago: a
// way that passes the same spot twice does not take them to its other end.
func (q *questPath) nearBy(at [3]float64, was int) (i int, far float64) {
	from, to := max(0, min(was, len(q.way))-12), min(len(q.way), was+60)
	i, far = (&questPath{way: q.way[from:max(from, to)]}).near(at)
	return from + i, far
}

// joined gives the way up to its place j, and on by another from there. Where
// the two cross, what is between is left out.
func (q *questPath) joined(j int, on *questPath) *questPath {
	out := *q
	out.goal, out.whole = on.goal, on.whole
	at := map[pathSpot]int{}
	for i := max(0, j-2*questTail); i <= j; i++ {
		at[q.way[i]] = i
	}
	cut, from := j, 0
	for i, p := range on.way {
		if k, ok := at[p]; ok && k <= cut {
			cut, from = k, i
		}
	}
	out.way = append(slices.Clone(q.way[:cut]), on.way[from:]...)
	return &out
}

// open3 says whether the part of the way just ahead can still be walked:
// somebody may have built there.
func (q *questPath) open3(w *world.World, at int) bool {
	for i := at + 1; i < min(len(q.way), at+trailClose); i++ {
		if free, stands := pathOpen(w, q.way[i]); !free || !stands {
			return false
		}
	}
	return true
}
