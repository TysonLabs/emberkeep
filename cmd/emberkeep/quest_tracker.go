package main

import (
	"fmt"
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// The quest tracker (#503, docs/ui.md "Quests"): all there is to know of the
// quest a keeper tracks is in this one place, at the right under the small
// map. Its picture comes first, for who cannot read: then its words and its
// count, what a build still lacks, the other steps that are open, what is
// carried, a picture to look at, Pip's hint, and the news of quests. When
// something new comes a gold arrow points at it, once.

const (
	questTrackWide = 304
	questTrackPad  = 10
	questTrackHead = 22 // the quest's name and the key of the trail
	questTrackPic  = 64 // the step's picture
	questTrackAlso = 28 // the line of another open step
	questTrackHand = 46 // of what is carried
	questTrackNews = 42 // of a piece of news
	questTrackGap  = 6
	// questTrackFoot is what the column at the right leaves free at the foot
	// of the screen, for the buttons beside the bar.
	questTrackFoot = 160

	questLookTime  = 1.8 // seconds the arrow says "look here"
	questNewsTime  = 5.0 // seconds a piece of news shows
	questNewsMost  = 2   // and how many at once
	questHintLeast = 8.0
	questStarFar   = 160 // how far off the star over a giver is seen, in blocks

	// questLineTall is how much of the top the lines over a view stay clear of.
	questLineTall = 60
)

// questTracked is what the tracker keeps from frame to frame.
type questTracked struct {
	shows   []string // what was in it, to know what is new
	lookFor float64  // for so long yet the arrow points at it
	hint    string   // Pip's hint for the step
	hintFor float64

	hintVoice string  // the recording of it
	hintAge   float64 // for so long it has shown
	news      []questNews
	newsOn    bool // the news was seen in the last frame
}

// questNews is a word about quests that goes by itself: a new one, or a
// friend who came along.
type questNews struct {
	art, words, name string
	age              float64
}

// addNews puts a word about a quest in the tracker.
func (g *game) addNews(q *quest.Quest, words string) {
	n := questNews{art: "star", words: words}
	if q != nil {
		n.name = q.Name
		if q.Icon != "" {
			n.art = q.Icon
		}
	}
	t := &g.quests.tracked
	t.news = append(t.news, n)
}

// giveHint shows Pip's hint in the tracker, and lets it be heard: voice is the
// id of its recording.
func (g *game) giveHint(words, voice string) {
	t := &g.quests.tracked
	t.hint, t.hintFor = words, max(questHintLeast, bubbleTime(words))
	t.hintVoice, t.hintAge = voice, 0
}

// questLineShown says whether the tracker shows: in play, in every world a
// quest may lead to.
func (g *game) questLineShown() bool {
	return !g.busy() && !g.menu.open && g.spar == nil && !g.dungeonModal()
}

// passTracker lets dt seconds pass for it, and sees what is new.
func (g *game) passTracker(dt float64) {
	t := &g.quests.tracked
	seen := t.newsOn
	t.newsOn = false // until it is drawn again
	if !g.questLineShown() {
		return // it waits, and nothing is missed
	}
	t.lookFor = max(0, t.lookFor-dt)
	if !g.inMenu() { // a talk covers what is under the first line, and a book all of it
		t.hintAge += dt
		if t.hintFor = max(0, t.hintFor-dt); t.hintFor == 0 && !g.snd.stillHints(g) {
			t.hint, t.hintVoice = "", ""
		}
		if seen {
			for i := range min(questNewsMost, len(t.news)) {
				t.news[i].age += dt
			}
		}
		t.news = slices.DeleteFunc(t.news, func(n questNews) bool { return n.age >= questNewsTime })
	}
	var now []string
	if o, ok := g.lineNow(); ok {
		if o.quest != nil {
			now = append(now, "quest "+o.quest.ID+" "+o.step.ID+o.step.Objective)
		}
		if !g.questModal() {
			for _, s := range g.openSteps(o)[1:] {
				now = append(now, "also "+s.ID)
			}
			if p, _, ok := g.carried(); ok {
				now = append(now, "hand "+p.Prop)
			}
			if t.hint != "" {
				now = append(now, "hint "+t.hint)
			}
		}
	}
	if p := &g.quests.people; p.edgeLeft > 0 {
		now = append(now, fmt.Sprint("picture ", p.edge, p.edges))
	}
	if len(t.news) > 0 && !g.questModal() {
		now = append(now, "news "+t.news[0].words+t.news[0].name)
	}
	if slices.ContainsFunc(now, func(s string) bool { return !slices.Contains(t.shows, s) }) {
		t.lookFor = questLookTime
	}
	if !g.questModal() || len(now) > 0 {
		t.shows = now
	}
}

// --- Where it all is ---

// trackerPlan is where the tracker and its parts are, in design units. A part
// that is not there has no height.
type trackerPlan struct {
	r                 ui.Rect
	o                 objective
	on                bool // there is an objective, or one just done
	lines             []string
	size              ui.Size
	line              float32
	main, build, also ui.Rect
	hand, look, hint  ui.Rect
	news              ui.Rect
	others            []*quest.Step
	tiles             bool // the others are pictures side by side
	hints             []string
	count             bool
}

// columnTop gives where the column at the right begins: under the small map,
// and where there is none at the top, but under a boss's bar.
func (g *game) columnTop() float32 {
	if g.at.realm == proto.Land {
		return hudMargin + smallSide + trackerGap
	}
	if b, _ := g.bossNow(); b != nil {
		return hudMargin + bossBarDrop
	}
	return hudMargin
}

// planTracker lays the tracker out.
func (g *game) planTracker(k *ui.Kit) trackerPlan {
	return g.planTrackerIn(k.W(), k.H(), k.Measure)
}

func (g *game) planTrackerIn(w, h float32, measure measurer) (p trackerPlan) {
	if !g.questLineShown() {
		return p
	}
	t := &g.quests.tracked
	modal := g.questModal()
	p.o, p.on = g.lineNow()
	picture := g.quests.people.edgeLeft > 0
	if !p.on && !picture && (modal || len(t.news) == 0) {
		return p
	}
	const in = questTrackWide - 2*questTrackPad
	p.r = ui.Rect{X: w - hudMargin - questTrackWide, Y: g.columnTop(), W: questTrackWide}
	x, y := p.r.X+questTrackPad, p.r.Y+questTrackPad-2
	part := func(tall float32) ui.Rect {
		r := ui.Rect{X: x, Y: y, W: in, H: tall}
		y += tall + questTrackGap
		return r
	}
	if p.on || picture {
		y += questTrackHead
		tall := float32(questTrackPic)
		if p.on {
			wrap := func(size ui.Size) []string {
				return ui.Wrap(p.o.step.Objective, in-questTrackPic-12, func(s string) float32 { return measure(s, size, ui.Strong) })
			}
			p.size, p.line, p.count = ui.Heading, 24, p.o.of > 1
			if p.lines = wrap(p.size); len(p.lines) > 2 {
				p.size, p.line = ui.Body, 20
				p.lines = wrap(p.size)
			}
			words := float32(len(p.lines)) * p.line
			if p.count {
				words += 22
			}
			tall = max(tall, words)
		}
		p.main = part(tall)
	}
	if modal {
		p.r.H = y - questTrackGap + questTrackPad - p.r.Y
		return p
	}
	if p.on {
		if n := len(g.buildPictures(p.o)); n > 0 && g.quests.doneLeft == 0 {
			p.build = part(min(buildPic, (in+buildGap)/float32(n)-buildGap))
		}
		if p.others = g.openSteps(p.o)[1:]; len(p.others) > 0 {
			p.also = part(questTrackAlso * float32(len(p.others)))
		}
		if _, _, ok := g.carried(); ok {
			p.hand = part(questTrackHand)
		}
		if p.o.step.Picture != "" && !p.o.soft {
			p.look = part(pictureOf)
		}
		if t.hint != "" {
			p.hints = ui.Wrap(t.hint, in-56, func(s string) float32 { return measure(s, ui.Body, ui.Strong) })
			p.hint = part(max(46, 20*float32(len(p.hints))))
		}
	}
	if n := min(questNewsMost, len(t.news)); n > 0 {
		p.news = part(questTrackNews * float32(n))
	}
	// Too much for a low screen: the other steps are only pictures, and what
	// matters least waits.
	least := func(r *ui.Rect, to float32) {
		if r.H == 0 || y-questTrackGap+questTrackPad <= h-questTrackFoot {
			return
		}
		by := r.H - to
		if to == 0 {
			by += questTrackGap
		}
		for _, o := range []*ui.Rect{&p.build, &p.also, &p.hand, &p.look, &p.hint, &p.news} {
			if o.Y > r.Y {
				o.Y -= by
			}
		}
		r.H = to
		y -= by
	}
	least(&p.news, 0)
	if was := p.also.H; was > 38 {
		least(&p.also, 38)
		p.tiles = p.also.H != was
	}
	least(&p.look, 72)
	least(&p.hint, 0)
	least(&p.look, 0)
	least(&p.hand, 0)
	p.r.H = y - questTrackGap + questTrackPad - p.r.Y
	return p
}

// columnUnder gives where what comes under the tracker begins.
func (g *game) columnUnder(k *ui.Kit) float32 {
	if p := g.planTracker(k); p.r.H > 0 {
		return p.r.Y + p.r.H + trackerGap
	}
	return g.columnTop()
}

// --- As drawn ---

// sawTracker notes what of a plan the player sees: news waits while it has no
// room, or is behind a menu.
func (g *game) sawTracker(p trackerPlan) {
	g.quests.tracked.newsOn = p.news.H > 0 && !g.inMenu()
}

// drawTracker draws the tracker.
func (s *scene) drawTracker(g *game) {
	k := s.hud
	p := g.planTracker(k)
	g.sawTracker(p)
	if p.r.H == 0 {
		return
	}
	q, t := &g.quests, &g.quests.tracked
	still, done := g.settings.ReducedMotion, q.doneLeft > 0
	since := questTickTime - q.doneLeft

	edge, width := ui.Gold, float32(ui.BorderWidth)
	if p.o.soft || !p.on {
		edge = ui.Border // an offer, and not a task
	}
	if done || q.shown {
		edge, width = ui.WarmGold, ui.SelectWidth
	}
	fresh := float32(0)
	if t.lookFor > 0 {
		fresh = float32(t.lookFor / questLookTime)
		edge, width = ui.WarmGold, ui.SelectWidth
		glow := p.r.Inset(-5)
		k.Box(glow, fadedBy(ui.WarmGold, 0.35*fresh), fadedBy(ui.WarmGold, 0.35*fresh), 0)
	}
	k.Box(p.r, fadedBy(ui.Panel, 0.94), edge, width)
	if fresh > 0 {
		s.drawLookHere(p.r, t.lookFor, still)
	}

	if p.main.H > 0 {
		s.drawTrackHead(g, p)
		// The picture comes first, and it is large.
		tile := ui.Rect{X: p.main.X, Y: p.main.Y + (p.main.H-questTrackPic)/2, W: questTrackPic, H: questTrackPic}
		if done {
			s.drawQuestBurst(tile.X+tile.W/2, tile.Y+tile.H/2, since, still)
		}
		k.Box(tile, ui.PanelRaised, ui.PanelRaised, 1)
		side := float32(questTrackPic - 8)
		if !still {
			side *= 1 + 0.2*fresh*fresh
		}
		art, or := "star", "star"
		if p.on {
			art, or = p.o.step.Icon, p.o.step.Kind
		}
		if e := &q.people; e.edgeLeft > 0 {
			art, or = e.edge, "keep" // it takes the picture's place for a moment
			k.Box(tile, ui.PanelActive, ui.Gold, ui.SelectWidth)
		}
		s.drawQuestArt(g, art, or, tile.X+(tile.W-side)/2, tile.Y+(tile.H-side)/2, side, 1)
		if done {
			drawTick(k, tile.X+tile.W-24, tile.Y+tile.H-24, 28, tickGrown(since, still))
		}
	}
	if p.on {
		s.drawTrackWords(g, p, done)
	}
	if p.build.H > 0 {
		s.drawBuildPictures(g, p.o, p.build) // quest_film.go
	}
	for i, st := range p.others {
		if p.also.H == 0 {
			break
		}
		if p.tiles {
			b := ui.Rect{X: p.also.X + float32(i)*44, Y: p.also.Y, W: 38, H: 38}
			k.Box(b, ui.PanelRaised, ui.Border, 1)
			s.drawQuestArt(g, st.Icon, st.Kind, b.X+3, b.Y+3, 32, 1)
			continue
		}
		y := p.also.Y + float32(i)*questTrackAlso
		s.drawQuestArt(g, st.Icon, st.Kind, p.also.X+2, y+1, 24, 1)
		k.Label(p.also.X+34, y+5, fitIn(k, st.Objective, ui.Body, ui.Strong, p.also.W-34), ui.Body, ui.Strong, ui.Text)
	}
	s.drawTrackHand(g, p.hand)
	if r := p.look; r.H > 0 {
		b := ui.Rect{X: r.X + (r.W-r.H)/2, Y: r.Y, W: r.H, H: r.H}
		k.Box(b, ui.PanelRaised, ui.Gold, ui.BorderWidth)
		s.drawQuestArt(g, p.o.step.Picture, "eyes", b.X+8, b.Y+8, b.W-16, 1)
	}
	if r := p.hint; r.H > 0 {
		k.Rule(r.X, r.Y-questTrackGap/2, r.W)
		s.drawFace(g, "pip", ui.Rect{X: r.X, Y: r.Y + (r.H-44)/2, W: 44, H: 44})
		y := r.Y + (r.H-20*float32(len(p.hints)))/2 + 1
		for i, l := range p.hints {
			k.Label(r.X+56, y+20*float32(i), l, ui.Body, ui.Strong, ui.Cream)
		}
	}
	if r := p.news; r.H > 0 {
		for i, n := range t.news[:min(questNewsMost, len(t.news))] {
			y := r.Y + float32(i)*questTrackNews
			s.drawQuestArt(g, n.art, "star", r.X+2, y+3, 34, 1)
			k.Label(r.X+48, y+2, fitIn(k, n.words, ui.Body, ui.Strong, r.W-48), ui.Body, ui.Strong, ui.WarmGold)
			k.Label(r.X+48, y+21, fitIn(k, n.name, ui.Small, ui.Strong, r.W-48), ui.Small, ui.Strong, ui.Text)
		}
	}
}

// drawTrackHead draws the quest's name, and the key that turns the trail on
// and off with what it does: three embers, lit or dark.
func (s *scene) drawTrackHead(g *game, p trackerPlan) {
	k := s.hud
	y := p.r.Y + 7
	room := p.main.W - 74
	name := ""
	if p.o.quest != nil {
		name = p.o.quest.Name
	}
	k.Label(p.main.X, y+2, fitIn(k, name, ui.Small, ui.Strong, room), ui.Small, ui.Strong, ui.Gold)
	x := p.main.X + p.main.W
	x -= k.KeyCapWidthIn("  ", ui.Small)
	drawTrailCap(k, x, y-1)
	drawTrailSign(k, x-40, y+2, !g.settings.NoTrail)
}

// drawTrailCap draws the key of the trail: the one with a dot.
func drawTrailCap(k *ui.Kit, x, y float32) float32 {
	w := k.KeyCapIn(x, y, "  ", ui.Small, false)
	sc := k.Scale()
	rl.DrawCircleV(rl.NewVector2((x+w/2)*sc, (y+13)*sc), 2.6*sc, ui.Text)
	return w
}

// drawTrailSign draws three embers: bright, or dark with a line through them.
func drawTrailSign(k *ui.Kit, x, y float32, on bool) {
	sc := k.Scale()
	for i := range 3 {
		c := rl.NewVector2((x+5+float32(i)*11)*sc, (y+9-float32(i)*2)*sc)
		if on {
			rl.DrawCircleV(c, 5*sc, fadedBy(ui.WarmGold, 0.35))
			rl.DrawCircleV(c, 3.2*sc, ui.WarmGold)
		} else {
			rl.DrawCircleV(c, 3.2*sc, ui.Unknown)
		}
	}
	if !on {
		rl.DrawLineEx(rl.NewVector2((x-1)*sc, (y+1)*sc), rl.NewVector2((x+33)*sc, (y+13)*sc), 2*sc, ui.TextDim)
	}
}

// drawTrackWords draws the objective's words and its count.
func (s *scene) drawTrackWords(g *game, p trackerPlan, done bool) {
	k := s.hud
	ink := ui.Text
	if done {
		ink = ui.Good
	}
	tall := float32(len(p.lines)) * p.line
	if p.count {
		tall += 22
	}
	x, y := p.main.X+questTrackPic+12, p.main.Y+(p.main.H-tall)/2+1
	for i, l := range p.lines {
		k.Label(x, y+float32(i)*p.line, l, p.size, ui.Strong, ink)
	}
	if !p.count {
		return
	}
	y += float32(len(p.lines))*p.line + 3
	c := ui.Gold
	if g.quests.popLeft > 0 {
		c = ui.Cream
	}
	words := fmt.Sprintf("%d / %d", p.o.count, p.o.of)
	k.Label(x, y, words, ui.Body, ui.Strong, c)
	x += k.Measure(words, ui.Body, ui.Strong) + 12
	if p.build.H > 0 {
		return // its own pictures count
	}
	if p.o.of <= 8 {
		for i := range p.o.of {
			fill, edge := ui.Well, ui.Border
			if i < p.o.count {
				fill, edge = ui.WarmGold, ui.WarmGold
			}
			k.Dot(x+6+float32(i)*16, y+9, 12, fill, edge, 1)
		}
		return
	}
	k.Bar(ui.Rect{X: x, Y: y + 5, W: p.main.X + p.main.W - x, H: 8}, float32(p.o.count)/float32(p.o.of), ui.WarmGold)
}

// drawTrackHand draws what is carried: it pops up as it is taken.
func (s *scene) drawTrackHand(g *game, r ui.Rect) {
	p, pr, ok := g.carried()
	if !ok {
		g.quests.heldAt = 0
		return
	}
	if g.quests.heldAt == 0 {
		g.quests.heldAt = g.quests.age
	}
	if r.H == 0 {
		return
	}
	k := s.hud
	b := ui.Rect{X: r.X, Y: r.Y, W: 46, H: 46}
	k.Box(b, ui.PanelRaised, ui.Gold, ui.BorderWidth)
	grown := float32(1)
	if t := (g.quests.age - g.quests.heldAt) / questHandPop; t < 1 && !g.settings.ReducedMotion {
		grown = float32(1 + 0.35*(1-max(0, t)))
	}
	side := 38 * grown
	drawQuestPicture(k, g.handArt(p), b.X+(b.W-side)/2, b.Y+(b.H-side)/2, side, 1, 1)
	k.Label(b.X+58, r.Y+5, g.carriedTitle(), ui.Small, ui.Plain, ui.TextDim)
	k.Label(b.X+58, r.Y+22, fitIn(k, carriedWords(pr.Name), ui.Body, ui.Strong, r.W-58), ui.Body, ui.Strong, ui.Text)
}

// drawLookHere draws the gold arrow that points at the tracker, from its left.
// It nods twice and goes; with reduced motion it stands.
func (s *scene) drawLookHere(r ui.Rect, left float64, still bool) {
	sc := s.hud.Scale()
	age := questLookTime - left
	alpha := float32(min(1, age/0.15, left/0.35))
	x, y := r.X-14, r.Y+questTrackHead+questTrackPic/2+questTrackPad
	if !still {
		x -= 10 * float32(math.Abs(math.Sin(age*2*math.Pi/questLookTime)))
	}
	arrow := func(more float32, c rl.Color) {
		tip, up, down := rl.NewVector2((x+more)*sc, y*sc), rl.NewVector2((x-24-more)*sc, (y-18-1.6*more)*sc), rl.NewVector2((x-24-more)*sc, (y+18+1.6*more)*sc)
		rl.DrawTriangle(tip, up, down, c)
		rl.DrawTriangle(tip, down, up, c)
		rl.DrawRectangleRec(rl.NewRectangle((x-40-more)*sc, (y-7-more)*sc, (18+more)*sc, (14+2*more)*sc), c)
	}
	arrow(3, fadedBy(ui.Ground, alpha))
	arrow(0, fadedBy(ui.WarmGold, alpha))
}

// --- Which quest is tracked, and the trail ---

// trailKey turns the trail on and off: the key with the dot.
const trailKey = rl.KeyPeriod

// setTrail turns the trail on or off, and keeps it on this computer.
func (g *game) setTrail(on bool) {
	g.settings.NoTrail = !on
	if err := saveSettings(g.keepAt, g.settings); err != nil {
		glog.Printf("could not keep the settings: %v", err)
	}
	g.quests.trail.eyesIn = 0
}

// pressTrail is the key in play.
func (g *game) pressTrail() {
	on := g.settings.NoTrail
	g.setTrail(on)
	if on {
		g.say("The trail is on.")
	} else {
		g.say("The trail is off.")
	}
}

// track asks the server to track a quest, or with on false none: one quest is
// tracked at a time.
func (g *game) track(id string, on bool) {
	if !on {
		id = ""
	}
	g.tell(proto.QuestAct{Act: proto.QuestFollow, Quest: id})
}

// untracked gives the first quest of one of the cast that the keeper is on and
// does not track, or nil.
func (g *game) untracked(who string) *quest.Quest {
	for _, e := range g.quests.journal.Quests {
		if e.Done || e.ID == g.quests.journal.Following {
			continue
		}
		if q := g.questBook().Quest(e.ID); q != nil && q.Giver == who {
			return q
		}
	}
	return nil
}

// giverStar is the star of a quest that is not tracked: over the one who gave
// it, and on the small map. It has no pin and no trail.
type giverStar struct {
	at, top [3]float64
	seen    bool
}

// giverStars gives them, but for one the tracked quest leads to already.
func (g *game) giverStars() (out []giverStar) {
	if g.at.realm != proto.Land {
		return nil
	}
	o, on := g.objective()
	for _, c := range g.folk {
		if c.Asleep || g.untracked(c.Key) == nil || on && g.talksNow(o, c.Key) {
			continue
		}
		top := [3]float64{c.At[0], c.At[1] + castHead(c) + 1, c.At[2]}
		out = append(out, giverStar{c.At, top, dist3(c.At, g.player.Pos) <= questStarFar && g.sees3(top)})
	}
	return out
}
