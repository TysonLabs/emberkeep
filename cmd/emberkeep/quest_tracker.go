package main

import (
	"fmt"
	"slices"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// The quest line (#542, docs/ui.md "Quests"): what the quest a keeper tracks
// asks now, as one line at the top right, with no panel: a gold dot, the
// words, and the count. Under it, only while they matter, come what a build
// still lacks, what is carried, a picture to look at, Pip's hint, and the
// news of quests. The other open steps are in the quest book (quest_log.go).

const (
	questTrackWide = 304 // the column of what is under the line
	questLineWide  = 340 // the line, before it goes on to a second
	questLineStep  = 20  // from one of its lines to the next
	questLineDot   = 18  // the dot, and the room after it
	questTrackEdge = 56  // a picture that shows for a moment
	questTrackHand = 40  // what is carried
	questTrackFace = 40  // Pip's, beside his hint
	questTrackNews = toastTall + toastHint
	questTrackGap  = 10
	trackerGap     = 8 // to what is under the quest line: the bounties, the toasts
	// questTrackFoot is what the column at the right leaves free at the foot
	// of the screen, for the buttons beside the bar.
	questTrackFoot = 130

	questLookTime  = 1.8 // seconds the dot glows for what is new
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
	lookFor float64  // for so long yet the dot glows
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

// trackerPlan is where the line and what is under it are, in design units. A
// part that is not there has no height.
type trackerPlan struct {
	r     ui.Rect // round all of it
	o     objective
	on    bool // there is an objective, or one just done
	lines []string
	count string // "2 / 5", after the last line
	main  ui.Rect

	edge, build, hand, look, hint, news ui.Rect
	hints                               []string
}

// parts gives what is under the line, from the top.
func (p *trackerPlan) parts() []*ui.Rect {
	return []*ui.Rect{&p.edge, &p.build, &p.hand, &p.look, &p.hint, &p.news}
}

// questDivide stands between the line's words and its count.
const questDivide = "  ·  "

// columnTop gives where the column at the right begins: at the top, but under
// a boss's bar.
func (g *game) columnTop() float32 {
	if b, _ := g.bossNow(); b != nil {
		return hudMargin + bossBarDrop
	}
	return hudMargin
}

// planTracker lays the line and what is under it out.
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
	end, y := w-hudMargin, g.columnTop()
	part := func(wide, tall float32) ui.Rect {
		r := ui.Rect{X: end - wide, Y: y, W: wide, H: tall}
		y += tall + questTrackGap
		return r
	}
	words := func(s string) float32 { return measure(s, ui.Body, ui.Strong) }
	if p.on {
		says := p.o.step.Objective
		if p.o.of > 1 {
			p.count = fmt.Sprintf("%d / %d", p.o.count, p.o.of)
			says = strings.TrimSuffix(says, ".") // the count goes on with it
		}
		// Two lines at most: long words get a wider line.
		wide := float32(0)
		for room := float32(questLineWide); ; room += 40 {
			p.lines, wide = ui.Wrap(says, room, words), 0
			if n := len(p.lines); p.count != "" && n > 0 && words(p.lines[n-1]+questDivide+p.count) > room {
				p.lines = append(p.lines, "")
			}
			for i := range p.lines {
				wide = max(wide, words(p.lineWords(i)))
			}
			if len(p.lines) <= 2 || room > w/2 {
				break
			}
		}
		p.main = part(wide+questLineDot, float32(len(p.lines))*questLineStep)
	}
	if g.quests.people.edgeLeft > 0 {
		p.edge = part(questTrackEdge, questTrackEdge)
	}
	if !modal {
		if p.on && g.quests.doneLeft == 0 {
			if n := float32(len(g.buildPictures(p.o))); n > 0 {
				tall := min(buildPic, (questTrackWide+buildGap)/n-buildGap)
				p.build = part(n*(tall+buildGap)-buildGap, tall)
			}
		}
		if _, pr, ok := g.carried(); p.on && ok {
			wide := max(measure(g.carriedTitle(), ui.Small, ui.Strong), words(carriedWords(pr.Name)))
			p.hand = part(min(questTrackWide, wide+questTrackHand+12), questTrackHand)
		}
		if p.on && p.o.step.Picture != "" && !p.o.soft {
			p.look = part(pictureOf, pictureOf)
		}
		if p.on && t.hint != "" {
			const beside = questTrackFace + 12
			p.hints = ui.Wrap(t.hint, questTrackWide-beside, words)
			wide := float32(0)
			for _, l := range p.hints {
				wide = max(wide, words(l))
			}
			p.hint = part(wide+beside, max(questTrackFace, questLineStep*float32(len(p.hints))))
		}
		if n := min(questNewsMost, len(t.news)); n > 0 {
			wide := float32(0)
			for _, n := range t.news[:n] {
				wide = max(wide, words(n.words), measure(n.name, ui.Small, ui.Strong))
			}
			p.news = part(min(questTrackWide, wide+newsWords+16), float32(n)*(questTrackNews+8)-8)
		}
	}
	// Too much for a low screen: what matters least waits.
	least := func(r *ui.Rect, to float32) {
		if r.H == 0 || y-questTrackGap <= h-questTrackFoot {
			return
		}
		by := r.H - to
		if to == 0 {
			by += questTrackGap
		}
		for _, o := range p.parts() {
			if o.Y > r.Y {
				o.Y -= by
			}
		}
		if to > 0 { // it is a square
			r.X, r.W = r.X+r.W-to, to
		}
		r.H = to
		y -= by
	}
	least(&p.news, 0)
	least(&p.look, 72)
	least(&p.hint, 0)
	least(&p.look, 0)
	least(&p.hand, 0)
	for _, r := range append([]*ui.Rect{&p.main}, p.parts()...) {
		if r.H == 0 {
			continue
		}
		if p.r.H == 0 {
			p.r = *r
			continue
		}
		x := min(p.r.X, r.X)
		p.r = ui.Rect{X: x, Y: p.r.Y, W: end - x, H: r.Y + r.H - p.r.Y}
	}
	return p
}

// lineWords gives line i of the objective as it stands, with the count after
// the last.
func (p *trackerPlan) lineWords(i int) string {
	if p.count == "" || i < len(p.lines)-1 {
		return p.lines[i]
	}
	return p.lines[i] + questDivide + p.count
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

// newsWords is from the left of a piece of news to its words.
const newsWords = 52

// drawTracker draws the quest line, and what is under it.
func (s *scene) drawTracker(g *game) {
	k := s.hud
	p := g.planTracker(k)
	g.sawTracker(p)
	if p.on {
		s.drawQuestLine(g, p)
	}
	if r := p.edge; r.H > 0 {
		k.Box(r, ui.PanelActive, ui.Gold, ui.BorderWidth)
		s.drawQuestArt(g, g.quests.people.edge, "keep", r.X+6, r.Y+6, r.W-12, 1)
	}
	if p.build.H > 0 {
		s.drawBuildPictures(g, p.o, p.build) // quest_film.go
	}
	s.drawTrackHand(g, p.hand)
	if r := p.look; r.H > 0 {
		k.Box(r, ui.PanelRaised, ui.Border, ui.BorderWidth)
		s.drawQuestArt(g, p.o.step.Picture, "eyes", r.X+8, r.Y+8, r.W-16, 1)
	}
	if r := p.hint; r.H > 0 {
		s.drawFace(g, "pip", ui.Rect{X: r.X, Y: r.Y, W: questTrackFace, H: questTrackFace})
		y := r.Y + (r.H-questLineStep*float32(len(p.hints)))/2 + 1
		for i, l := range p.hints {
			k.Outline(r.X+questTrackFace+12, y+questLineStep*float32(i), l, ui.Body, ui.Strong, ui.Cream, 2)
		}
	}
	if r := p.news; r.H > 0 {
		news := g.quests.tracked.news
		for i, n := range news[:min(questNewsMost, len(news))] {
			// As a loot toast (gear.go).
			b := ui.Rect{X: r.X, Y: r.Y + float32(i)*(questTrackNews+8), W: r.W, H: questTrackNews}
			alpha := float32(1)
			if !g.settings.ReducedMotion {
				alpha = float32(max(0, min(1, (questNewsTime-n.age)/toastFade)))
			}
			k.Box(b, fadedBy(ui.Panel, alpha), fadedBy(ui.Border, alpha), ui.BorderWidth)
			s.drawQuestArt(g, n.art, "star", b.X+12, b.Y+(b.H-28)/2, 28, alpha)
			k.Label(b.X+newsWords, b.Y+11, fitIn(k, n.words, ui.Body, ui.Strong, b.W-newsWords-12), ui.Body, ui.Strong, fadedBy(ui.Text, alpha))
			k.Label(b.X+newsWords, b.Y+toastTall-6, fitIn(k, n.name, ui.Small, ui.Strong, b.W-newsWords-12), ui.Small, ui.Strong, fadedBy(ui.Gold, alpha))
		}
	}
}

// drawQuestLine draws the line: a gold dot, the objective, and the count in
// gold. A quest that only waits is softer. A step just done has a tick in the
// dot's place, and something new makes the dot glow.
func (s *scene) drawQuestLine(g *game, p trackerPlan) {
	k, q := s.hud, &g.quests
	still, done := g.settings.ReducedMotion, q.doneLeft > 0
	ink, dot := ui.Text, ui.Gold
	switch {
	case done:
		ink = ui.Good
	case p.o.soft:
		ink, dot = ui.TextDim, ui.TextDim
	case q.shown:
		ink = ui.WarmGold
	}
	for i := range p.lines {
		x := p.main.X + p.main.W - k.Measure(p.lineWords(i), ui.Body, ui.Strong)
		y := p.main.Y + float32(i)*questLineStep
		if i == 0 {
			mx, my := x-questLineDot+6, y+9
			switch {
			case done:
				since := questTickTime - q.doneLeft
				drawTick(k, mx-9, my-9, 18, tickGrown(since, still))
			default:
				if fresh := float32(q.tracked.lookFor / questLookTime); fresh > 0 {
					side := float32(20)
					if !still {
						side += 12 * fresh
					}
					in := min(1, 3*fresh)
					k.Dot(mx, my, side, fadedBy(ui.Ground, 0.4*in), fadedBy(ui.WarmGold, in), ui.SelectWidth)
				}
				k.Dot(mx, my, 10, ui.Ground, ui.Ground, 0)
				k.Dot(mx, my, 7, dot, dot, 0)
			}
		}
		k.Outline(x, y, p.lines[i], ui.Body, ui.Strong, ink, 2)
		if p.count == "" || i < len(p.lines)-1 {
			continue
		}
		c := ui.Gold
		if q.popLeft > 0 {
			c = ui.Cream
		}
		x += k.Measure(p.lines[i], ui.Body, ui.Strong)
		k.Outline(x, y, questDivide+p.count, ui.Body, ui.Strong, c, 2)
	}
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
	b := ui.Rect{X: r.X, Y: r.Y, W: r.H, H: r.H}
	k.Box(b, ui.PanelRaised, ui.Border, ui.BorderWidth)
	grown := float32(1)
	if t := (g.quests.age - g.quests.heldAt) / questHandPop; t < 1 && !g.settings.ReducedMotion {
		grown = float32(1 + 0.35*(1-max(0, t)))
	}
	side := (r.H - 8) * grown
	drawQuestPicture(k, g.handArt(p), b.X+(b.W-side)/2, b.Y+(b.H-side)/2, side, 1, 1)
	x := b.X + b.W + 12
	k.Outline(x, r.Y+1, g.carriedTitle(), ui.Small, ui.Strong, ui.TextDim, 2)
	k.Outline(x, r.Y+19, fitIn(k, carriedWords(pr.Name), ui.Body, ui.Strong, r.X+r.W-x+1), ui.Body, ui.Strong, ui.Text, 2)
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
// it, and on the Map. It has no pin and no trail.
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
