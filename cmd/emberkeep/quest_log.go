package main

import (
	"fmt"
	"slices"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// The quest book (#464, docs/ui.md "Quests"), opened from the Game Guide's
// Quests row in its frame: the log of every quest, the story so far, and
// the Great Hall. A quest's state is a shape and a word as well as a
// colour, and one that cannot be taken says plainly what is missing.

// The tabs of the quest book.
const (
	bookQuests = iota
	bookStory
	bookHall
	bookTabs
)

var bookTabNames = [bookTabs]string{"Quests", "The story so far", "The Great Hall"}

// questLog is what the quest book shows.
type questLog struct {
	tab    int
	chosen string // the quest whose page shows
	first  [bookTabs]int
	also   int  // the first of the other open steps that shows
	reveal bool // bring the chosen quest into the list
}

// questState is where a keeper is with a quest.
type questState int

const (
	questNotYet questState = iota
	questReady
	questStarted
	questDone
)

var questStateWords = [...]string{questNotYet: "Not yet", questReady: "Ready", questStarted: "Started", questDone: "Done"}

// standing is a quest's state, and for one that is not yet ready what is
// missing, in words.
type standing struct {
	state   questState
	missing []string
}

// standing works out how a quest stands for this keeper. The server
// decides who may take it; this says the same from the same file.
func (g *game) standing(q *quest.Quest) standing {
	if e, ok := g.quests.journal.Quest(q.ID); ok {
		if e.Done {
			return standing{state: questDone}
		}
		return standing{state: questStarted}
	}
	c := &g.progress.Character
	book, journal := g.questBook(), g.quests.journal
	if book.Met(q, journal, quest.Keeper{Level: c.Level, Has: c.Has}) {
		return standing{state: questReady} // as the server says it (Book.Open)
	}
	// What is missing is what alone would keep it shut, by the same rule.
	shut := func(n quest.Needs) bool {
		return !book.Met(&quest.Quest{Needs: n}, journal, quest.Keeper{Level: c.Level, Has: c.Has})
	}
	name := func(id string) string {
		if b := book.Quest(id); b != nil {
			return "\"" + b.Name + "\""
		}
		return "\"" + idWords(id) + "\""
	}
	var miss []string
	for _, id := range q.Needs.Quests {
		if shut(quest.Needs{Quests: []string{id}}) {
			miss = append(miss, "First do "+name(id)+".")
		}
	}
	if shut(quest.Needs{Any: q.Needs.Any}) {
		var names []string
		for _, id := range q.Needs.Any {
			names = append(names, name(id))
		}
		miss = append(miss, "First do "+strings.Join(names, " or ")+".")
	}
	if c.Level < q.Needs.Level {
		miss = append(miss, fmt.Sprintf("Reach Keeper Level %d.", q.Needs.Level))
	}
	if q.Needs.Weapon != "" {
		if t, ok := progress.TypeByID(q.Needs.Weapon); !ok || !c.Has(t) {
			name := idWords(q.Needs.Weapon)
			if ok {
				name = typeName(t)
			}
			miss = append(miss, "Get the "+name+" first.")
		}
	}
	return standing{state: questNotYet, missing: miss}
}

// questLine is a row of the log: a chapter's name, or a quest.
type questLine struct {
	chapter string
	quest   *quest.Quest
}

// questLines gives the log's rows: the quests by chapter, in the order of
// the story. A chapter with none is left out.
func (g *game) questLines() []questLine {
	var out []questLine
	for _, c := range quest.Chapters {
		var in []*quest.Quest
		for _, q := range g.questBook().Quests {
			if q.Chapter == c.ID {
				in = append(in, q)
			}
		}
		if len(in) == 0 {
			continue
		}
		slices.SortStableFunc(in, func(a, b *quest.Quest) int { return a.Order - b.Order })
		out = append(out, questLine{chapter: c.Name})
		for _, q := range in {
			out = append(out, questLine{quest: q})
		}
	}
	return out
}

// openQuests opens the quest book at the quest followed, or the first the
// keeper is on or may take.
func (g *game) openQuests() {
	g.guide.quests = true
	l := &g.quests.log
	l.tab, l.chosen, l.reveal = bookQuests, "", true
	if q := g.questBook().Quest(g.quests.journal.Following); q != nil {
		l.chosen = q.ID
		return
	}
	for _, want := range []questState{questStarted, questReady, questNotYet, questDone} {
		for _, line := range g.questLines() {
			if line.quest != nil && g.standing(line.quest).state == want {
				l.chosen = line.quest.ID
				return
			}
		}
	}
}

// stepQuests moves the log's choice up or down by the arrow keys.
func (g *game) stepQuests(by int) {
	l := &g.quests.log
	if l.tab != bookQuests {
		l.first[l.tab] = max(0, l.first[l.tab]+by)
		return
	}
	var ids []string
	for _, line := range g.questLines() {
		if line.quest != nil {
			ids = append(ids, line.quest.ID)
		}
	}
	if len(ids) == 0 {
		return
	}
	i := slices.Index(ids, l.chosen)
	l.chosen, l.reveal = ids[max(0, min(len(ids)-1, i+by))], true
}

// questBookKeys takes the keys of the open quest book.
func (g *game) questBookKeys() {
	if !g.at.menu || !g.guide.quests {
		return
	}
	if rl.IsKeyPressed(rl.KeyDown) {
		g.stepQuests(1)
	}
	if rl.IsKeyPressed(rl.KeyUp) {
		g.stepQuests(-1)
	}
	turn := 0
	if rl.IsKeyPressed(rl.KeyRight) {
		turn = 1
	}
	if rl.IsKeyPressed(rl.KeyLeft) {
		turn = -1
	}
	g.quests.log.tab = max(0, min(bookTabs-1, g.quests.log.tab+turn))
}

// drawQuestBook draws the quest book in the Guide's frame p.
func (s *scene) drawQuestBook(g *game, p ui.Rect) {
	k := s.hud
	l := &g.quests.log
	k.Label(p.X+codexEdge, p.Y+22, "QUESTS", ui.Title, ui.Display, ui.Gold)
	x := p.X + codexEdge + 150
	for i, name := range bookTabNames {
		w := k.Measure(name, ui.Body, ui.Strong) + 32
		if k.Choice(ui.Rect{X: x, Y: p.Y + 22, W: w, H: 36}, name, ui.Quiet, l.tab == i) {
			l.tab = i
		}
		x += w + 8
	}
	if k.Choice(ui.Rect{X: p.X + p.W - codexEdge - 96, Y: p.Y + 22, W: 96, H: 36}, "Back", ui.Quiet, false) {
		g.guide.quests = false
		return
	}
	// The trail to the gold mark, for every quest: as the dot key in play.
	words := "Trail: on"
	if g.settings.NoTrail {
		words = "Trail: off"
	}
	if k.Choice(ui.Rect{X: p.X + p.W - codexEdge - 96 - 8 - 112, Y: p.Y + 22, W: 112, H: 36}, words, ui.Quiet, !g.settings.NoTrail) {
		g.setTrail(g.settings.NoTrail)
	}
	k.Rule(p.X+codexEdge, p.Y+codexHead+4, p.W-2*codexEdge)
	foot := p.Y + p.H - codexEdge - float32(ui.Small)
	body := ui.Rect{X: p.X + codexEdge, Y: p.Y + codexHead + 16, W: p.W - 2*codexEdge}
	body.H = foot - 12 - body.Y
	switch l.tab {
	case bookQuests:
		s.drawQuestLog(g, body)
	case bookStory:
		s.drawStory(g, body)
	default:
		s.drawHallPage(g, body)
	}
	k.Label(p.X+codexEdge, foot, bookKeys, ui.Small, ui.Plain, ui.TextDim)
}

// wheelTurns gives how many rows the wheel turned over a part.
func wheelTurns(k *ui.Kit, over ui.Rect) int {
	mx, my, _ := k.Pointer()
	w := rl.GetMouseWheelMove()
	if w == 0 || !over.Has(mx, my) {
		return 0
	}
	if w > 0 {
		return -1
	}
	return 1
}

// drawScroll draws a slim bar beside a list that has more than it shows.
func drawScroll(k *ui.Kit, r ui.Rect, first, shown, all int) {
	if shown >= all {
		return
	}
	k.Box(r, ui.Well, ui.Well, 0)
	h := max(24, r.H*float32(shown)/float32(all))
	k.Box(ui.Rect{X: r.X, Y: r.Y + (r.H-h)*float32(first)/float32(all-shown), W: r.W, H: h}, ui.Gold, ui.Gold, 0)
}

const (
	questListW = 380
	questRowH  = 40
	questRowUp = 4
)

// drawQuestLog draws the quests at the left, and the chosen one's page.
func (s *scene) drawQuestLog(g *game, r ui.Rect) {
	k := s.hud
	l := &g.quests.log
	lines := g.questLines()
	if len(lines) == 0 {
		drawQuestPicture(k, "scroll", r.X, r.Y+4, 48, 1, 1)
		k.Label(r.X+64, r.Y+8, "No quests yet.", ui.Heading, ui.Strong, ui.Text)
		k.Label(r.X+64, r.Y+36, "Someone will need your help soon!", ui.Body, ui.Plain, ui.TextDim)
		return
	}
	step := float32(questRowH + questRowUp)
	shown := max(1, int((r.H+questRowUp)/step))
	list := ui.Rect{X: r.X, Y: r.Y, W: questListW, H: r.H}
	first := &l.first[bookQuests]
	*first += wheelTurns(k, list)
	if l.reveal {
		l.reveal = false
		at := slices.IndexFunc(lines, func(q questLine) bool { return q.quest != nil && q.quest.ID == l.chosen })
		if at >= 0 {
			// The chapter's name stays over its first quest.
			if at > 0 && lines[at-1].quest == nil {
				*first = min(*first, at-1)
			}
			*first = max(min(*first, at), at-shown+1)
		}
	}
	*first = max(0, min(*first, len(lines)-shown))
	y := r.Y
	for _, line := range lines[*first:min(len(lines), *first+shown)] {
		row := ui.Rect{X: r.X, Y: y, W: questListW - 14, H: questRowH}
		if line.quest == nil {
			k.Label(row.X+2, row.Y+16, line.chapter, ui.Body, ui.Strong, ui.Gold)
		} else if s.questRow(g, row, line.quest, line.quest.ID == l.chosen) {
			l.chosen = line.quest.ID
		}
		y += step
	}
	drawScroll(k, ui.Rect{X: r.X + questListW - 6, Y: r.Y, W: 4, H: r.H}, *first, shown, len(lines))
	if q := g.questBook().Quest(l.chosen); q != nil {
		s.drawQuestPage(g, q, ui.Rect{X: r.X + questListW + 28, Y: r.Y, W: r.W - questListW - 28, H: r.H})
	}
}

// questRow draws one quest of the log, and says whether it was chosen.
func (s *scene) questRow(g *game, r ui.Rect, q *quest.Quest, chosen bool) bool {
	k := s.hud
	st := g.standing(q)
	press, right := r, r.X+r.W-10
	if st.state == questStarted { // its switch is beside the row's own press
		press.W -= questSwitchW + 10
		right = press.X + press.W - 8
		on := g.quests.journal.Following == q.ID
		defer func() {
			if s.questSwitch(ui.Rect{X: r.X + r.W - questSwitchW - 8, Y: r.Y, W: questSwitchW, H: r.H}, on) {
				g.track(q.ID, !on) // quest_tracker.go
			}
		}()
	}
	used, over := k.Pressed(press, true)
	body, edge, width := ui.PanelRaised, ui.Border, float32(ui.BorderWidth)
	if over || chosen {
		body, edge = ui.PanelActive, ui.Gold
	}
	if chosen {
		width = ui.SelectWidth
	}
	k.Box(r, body, edge, width)
	alpha, ink := float32(1), ui.Text
	if st.state == questNotYet {
		alpha, ink = 0.5, ui.TextDim
	}
	s.drawQuestArt(g, q.Picture(st.state == questDone), "scroll", r.X+8, r.Y+6, 28, alpha)
	word := questStateWords[st.state]
	if g.quests.journal.Following == q.ID && st.state == questStarted {
		word = "Tracked"
	}
	ww := k.Measure(word, ui.Small, ui.Strong)
	k.Label(right-ww, r.Y+12, word, ui.Small, ui.Strong, stateInk(st.state))
	drawQuestState(k, st.state, right-6-ww-18, r.Y+11, 18)
	k.Label(r.X+44, r.Y+10, fitIn(k, q.Name, ui.Body, ui.Strong, right-r.X-ww-80), ui.Body, ui.Strong, ink)
	return used
}

// questSwitchW is how wide the switch is that tracks a quest or does not.
const questSwitchW = 44

// questSwitch draws it: to the right and gold with a star when it is on. It
// says whether it was pressed.
func (s *scene) questSwitch(r ui.Rect, on bool) bool {
	k := s.hud
	used, over := k.Pressed(r, true)
	sc := k.Scale()
	b := ui.Rect{X: r.X + 1, Y: r.Y + (r.H-22)/2, W: r.W - 2, H: 22}
	fill, edge, x := ui.Well, ui.Border, b.X+11
	if on {
		fill, edge, x = ui.WarmGold, ui.Gold, b.X+b.W-11
	}
	if over {
		edge = ui.Cream
	}
	k.Box(b, fill, edge, ui.BorderWidth)
	k.Box(ui.Rect{X: x - 9, Y: b.Y + 2, W: 18, H: 18}, ui.Cream, ui.Ground, 1)
	if on {
		drawStar(sc, x, b.Y+11, 7, ui.Gold)
	}
	return used
}

func stateInk(st questState) rl.Color {
	switch st {
	case questReady, questStarted:
		return ui.WarmGold
	case questDone:
		return ui.Good
	}
	return ui.TextDim
}

// drawQuestState draws a state's own shape, side across: a star for ready,
// an arrow on its way for started, a tick for done and a lock for not yet.
func drawQuestState(k *ui.Kit, st questState, x, y, side float32) {
	sc := k.Scale()
	v := func(u, w float32) rl.Vector2 { return rl.NewVector2((x+u*side)*sc, (y+w*side)*sc) }
	ink := stateInk(st)
	switch st {
	case questReady:
		drawStar(sc, x+side/2, y+side/2, side*0.55, ink)
	case questStarted:
		rl.DrawTriangle(v(0.2, 0.05), v(0.2, 0.95), v(0.95, 0.5), ink)
	case questDone:
		drawTick(k, x, y, side, 1)
	default:
		rl.DrawRing(v(0.5, 0.42), side*0.2*sc, side*0.32*sc, 180, 360, 16, ink)
		rl.DrawRectangleV(v(0.15, 0.42), rl.NewVector2(side*0.7*sc, side*0.5*sc), ink)
	}
}

// drawQuestPage draws the chosen quest: who gave it, how it stands, what to
// do now or what is missing, and what it gives.
func (s *scene) drawQuestPage(g *game, q *quest.Quest, r ui.Rect) {
	k := s.hud
	st := g.standing(q)
	x, y := r.X, r.Y
	say := func(words string, size ui.Size, face ui.Face, ink rl.Color, line float32) {
		for _, l := range ui.Wrap(words, r.X+r.W-x, func(t string) float32 { return k.Measure(t, size, face) }) {
			k.Label(x, y, l, size, face, ink)
			y += line
		}
	}
	s.drawFace(g, q.Giver, ui.Rect{X: r.X, Y: r.Y, W: 96, H: 96})
	x += 112
	say(q.Name, ui.Dialog, ui.Strong, ui.Gold, 28)
	say("For "+g.castName(q.Giver), ui.Body, ui.Plain, ui.Text, 24)
	drawQuestState(k, st.state, x, y+2, 20)
	k.Label(x+28, y+2, questStateWords[st.state], ui.Body, ui.Strong, stateInk(st.state))
	x, y = r.X, max(y+36, r.Y+112)

	row := func(art, or, words string, ink rl.Color) {
		s.drawQuestArt(g, art, or, x, y, 36, 1)
		x += 48
		y += 8
		say(words, ui.Heading, ui.Strong, ink, 24)
		x -= 48
		y += 12
	}
	button := func(words string, kind ui.Kind) bool {
		used := k.Button(ui.Rect{X: r.X, Y: r.Y + r.H - ui.ButtonHeight, W: min(r.W, 260), H: ui.ButtonHeight}, words, kind, true)
		return used
	}
	switch st.state {
	case questNotYet:
		k.Label(x, y, "What is missing:", ui.Body, ui.Strong, ui.Text)
		y += 28
		for _, m := range st.missing {
			drawQuestState(k, questNotYet, x, y, 20)
			x += 32
			say(m, ui.Body, ui.Strong, ui.Text, 22)
			x -= 32
			y += 6
		}
	case questReady:
		row("talk", "", "Talk to "+g.castName(q.OfferedBy(g.quests.journal))+" to begin.", ui.Text)
	case questStarted:
		if o, ok := g.objectiveOf(q.ID); ok {
			words := o.step.Objective
			if o.of > 1 {
				words = fmt.Sprintf("%s  %d / %d", words, o.count, o.of)
			}
			row(o.step.Icon, o.step.Kind, words, ui.Text)
			at := q.Step(o.step.ID)
			for i := range q.Steps {
				dot := ui.Rect{X: x + float32(i)*20, Y: y, W: 14, H: 14}
				switch {
				case i < at:
					drawTick(k, dot.X, dot.Y, 14, 1)
				case i == at:
					k.Dot(dot.X+7, dot.Y+7, 14, ui.WarmGold, ui.WarmGold, 1)
				default:
					k.Dot(dot.X+7, dot.Y+7, 14, ui.Well, ui.Border, 1)
				}
			}
			if g.quests.journal.Following == q.ID { // the key that shows the way
				trail := "Trail on"
				if g.settings.NoTrail {
					trail = "Trail off"
				}
				tx := r.X + r.W - k.Measure(trail, ui.Small, ui.Strong)
				k.Label(tx, y, trail, ui.Small, ui.Strong, ui.TextDim)
				tx -= k.KeyCapWidthIn("  ", ui.Small) + 8
				drawTrailCap(k, tx, y-4)
				drawTrailSign(k, tx-42, y, !g.settings.NoTrail)
			}
			y += 28
			y = s.drawAlsoOpen(g, g.openSteps(o)[1:], ui.Rect{X: x, Y: y, W: r.X + r.W - x, H: r.Y + r.H - ui.ButtonHeight - 12 - 62 - y})
		}
	case questDone:
		for _, m := range q.Memories {
			k.Label(x, y, "Memory: "+m.Name, ui.Body, ui.Strong, ui.Gold)
			y += 22
			say(m.Text, ui.Body, ui.Plain, ui.Text, 22)
			y += 8
		}
	}
	if st.state != questDone && y+44 < r.Y+r.H-ui.ButtonHeight-12 {
		k.Label(x, y, "It gives", ui.Small, ui.Strong, ui.TextDim)
		y += 18
		say(rewardLine(q.Rewards), ui.Body, ui.Strong, ui.Text, 22)
	}
	switch {
	case st.state == questReady:
		if button("Start", ui.Primary) {
			g.tell(proto.QuestAct{Act: proto.QuestTake, Quest: q.ID})
		}
	case st.state == questStarted && g.quests.journal.Following != q.ID:
		if button("Track this quest", ui.Primary) {
			g.track(q.ID, true)
		}
	case st.state == questStarted:
		if button("Stop tracking", ui.Quiet) {
			g.track(q.ID, false)
		}
	}
	if q.Chapter == quest.Chapters[0].ID && !g.quests.journal.KnowsAll && st.state != questDone {
		if k.Button(ui.Rect{X: r.X + r.W - 200, Y: r.Y + r.H - ui.ButtonHeight, W: 200, H: ui.ButtonHeight}, "I know all this!", ui.Quiet, true) {
			g.tell(proto.QuestAct{Act: proto.QuestKnowAll})
		}
	}
}

// rewardLine gives what a quest that is not done gives, in a line.
func rewardLine(w quest.Rewards) string {
	words := ""
	add := func(s string) {
		if words != "" {
			words += " · "
		}
		words += s
	}
	if w.Weapon != "" {
		name := idWords(w.Weapon)
		if t, ok := progress.TypeByID(w.Weapon); ok {
			name = typeName(t)
		}
		add("The " + name)
	}
	switch {
	case w.Keepsake != "" && w.Surprise:
		add("A surprise")
	case w.Keepsake != "":
		add(keepsakeName(w.Keepsake))
	}
	if w.XP > 0 {
		add(fmt.Sprintf("+%d XP", w.XP))
	}
	if w.Essence > 0 {
		add(fmt.Sprintf("%d Ember Essence", w.Essence))
	}
	return words
}

// --- The story so far ---

// storyPiece is a Memory in the order of the story.
type storyPiece struct {
	memory quest.Memory
	who    string
	found  bool
}

// story gives every Memory of the quests in the order of the story, found
// or not.
func (g *game) story() []storyPiece {
	var out []storyPiece
	for _, l := range g.questLines() {
		if l.quest == nil {
			continue
		}
		for _, m := range l.quest.Memories {
			out = append(out, storyPiece{m, l.quest.Teller(), slices.Contains(g.quests.journal.Memories, m.ID)})
		}
	}
	return out
}

const (
	storyCard = 124
	storyGap  = 10
)

// drawStory draws the Memories in two columns, in the order of the story,
// each with the face of the one who told it. One not found yet keeps its
// place, and says nothing of itself.
func (s *scene) drawStory(g *game, r ui.Rect) {
	k := s.hud
	all := g.story()
	found := 0
	for _, p := range all {
		if p.found {
			found++
		}
	}
	k.Label(r.X, r.Y, fmt.Sprintf("Memories found: %d / %d", found, len(all)), ui.Body, ui.Strong, ui.Gold)
	top := r.Y + 30
	rows := (len(all) + 1) / 2
	shown := max(1, int((r.Y+r.H-top+storyGap)/(storyCard+storyGap)))
	first := &g.quests.log.first[bookStory]
	*first += wheelTurns(k, r)
	*first = max(0, min(*first, rows-shown))
	wide := (r.W - 14 - storyGap) / 2
	for i := *first * 2; i < min(len(all), (*first+shown)*2); i++ {
		p := all[i]
		c := ui.Rect{X: r.X + float32(i%2)*(wide+storyGap), Y: top + float32(i/2-*first)*(storyCard+storyGap), W: wide, H: storyCard}
		if !p.found {
			k.Box(c, fadedBy(ui.PanelRaised, 0.5), ui.Border, ui.BorderWidth)
			k.Label(c.X+c.W/2-k.Measure("?", ui.Title, ui.Strong)/2, c.Y+30, "?", ui.Title, ui.Strong, ui.TextDim)
			k.Label(c.X+c.W/2-k.Measure("Not found yet", ui.Small, ui.Strong)/2, c.Y+74, "Not found yet", ui.Small, ui.Strong, ui.TextDim)
			continue
		}
		k.Box(c, ui.PanelRaised, ui.Gold, ui.BorderWidth)
		s.drawFace(g, p.who, ui.Rect{X: c.X + 10, Y: c.Y + 10, W: 64, H: 64})
		x, y := c.X+86, c.Y+9
		k.Label(x, y, fitIn(k, p.memory.Name, ui.Body, ui.Strong, c.X+c.W-10-x), ui.Body, ui.Strong, ui.Gold)
		y += 20
		k.Label(x, y, g.castName(p.who), ui.Small, ui.Strong, ui.TextDim)
		y += 19
		for _, l := range ui.Wrap(p.memory.Text, c.X+c.W-12-x, func(t string) float32 { return k.Measure(t, ui.Small, ui.Strong) }) {
			k.Label(x, y, l, ui.Small, ui.Strong, ui.Text)
			y += 17
		}
	}
	drawScroll(k, ui.Rect{X: r.X + r.W - 6, Y: top, W: 4, H: r.Y + r.H - top}, *first, shown, rows)
}

// questAlsoTall is a line of the other steps that are open.
const questAlsoTall = 28

// alsoShown gives which of n other steps show in a height, from first on: at
// least one, and never past the last.
func alsoShown(n int, tall float32, first int) (from, to int) {
	fit := max(1, min(n, int((tall-22-6)/questAlsoTall)))
	from = max(0, min(first, n-fit))
	return from, min(n, from+fit)
}

// drawAlsoOpen lists the other steps that are open now, and gives where what
// is under them begins. When r has no room for all, the wheel goes through
// them.
func (s *scene) drawAlsoOpen(g *game, others []*quest.Step, r ui.Rect) float32 {
	k := s.hud
	if len(others) == 0 {
		return r.Y
	}
	log := &g.quests.log
	from, to := alsoShown(len(others), r.H, log.also+wheelTurns(k, r))
	log.also = from
	k.Label(r.X, r.Y, "Also open now", ui.Small, ui.Strong, ui.TextDim)
	y := r.Y + 22
	drawScroll(k, ui.Rect{X: r.X + r.W - 4, Y: y, W: 4, H: float32(to-from)*questAlsoTall - 4}, from, to-from, len(others))
	for _, st := range others[from:to] {
		s.drawQuestArt(g, st.Icon, st.Kind, r.X+2, y, 24, 1)
		k.Label(r.X+34, y+4, fitIn(k, st.Objective, ui.Body, ui.Strong, r.W-34-12), ui.Body, ui.Strong, ui.Text)
		y += questAlsoTall
	}
	return y + 6
}
