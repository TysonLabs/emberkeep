package main

import (
	"encoding/json"
	"fmt"
	rl "github.com/gen2brain/raylib-go/raylib"
	"image/color"
	"io/fs"
	"sort"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/data"
)

// Achievements and challenges: the last two panes of the game menu. The
// design is issue #90; see "Achievements" and "Challenges" in docs/ui.md.

// achievement is a friendly milestone. It gives no power and nothing to
// build with: that is what challenges are for.
type achievement struct {
	name, todo string
	goal       int
	count      func(*stats) int // how far the player is
}

// achievements are the design's first set, each from a stat the game
// counts.
var achievements = []achievement{
	{"First steps", "Walk 100 steps.", 100, func(s *stats) int { return int(s.walked) }},
	{"Builder", "Place 100 blocks.", 100, func(s *stats) int { return s.placed }},
	{"Chip off the old block", "Chip 50 bits off blocks.", 50, func(s *stats) int { return s.chipped }},
	{"Practice makes perfect", "Hit the training dummy 50 times.", 50, func(s *stats) int { return s.hits }},
	{"Roll with it", "Roll 25 times.", 25, func(s *stats) int { return s.rolls }},
	{"Home sweet home", "Visit the training grounds and come back home.", 1, func(s *stats) int { return s.backs }},
}

// earned says whether an achievement is earned, and how far the player is,
// never past the goal.
func (a *achievement) earned(s *stats) (done bool, at int) {
	at = min(a.count(s), a.goal)
	return at >= a.goal, at
}

// The filters of the achievements.
const (
	showAll = iota
	showEarned
	showNotYet
	filters
)

var filterNames = [filters]string{"All", "Earned", "Not yet"}

// shown gives the achievements a filter shows, in their order.
func shown(filter int, s *stats) []*achievement {
	var out []*achievement
	for i := range achievements {
		a := &achievements[i]
		done, _ := a.earned(s)
		if filter == showAll || (filter == showEarned) == done {
			out = append(out, a)
		}
	}
	return out
}

// challenge is a harder way to play a tier, which unlocks a decoration.
type challenge struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Body    string `json:"body"`
	Unlocks string `json:"unlocks"`
}

// tier is a tier's challenges.
type tier struct {
	ID         string      `json:"id"`
	Name       string      `json:"name"`
	Order      int         `json:"order"`
	Challenges []challenge `json:"-"`
}

// loadTiers reads every tier's challenges. A file that is wrong is left
// out, and why is in the errors.
func loadTiers(files fs.FS, dir string) ([]*tier, []error) {
	names, err := fs.Glob(files, dir+"/*.json")
	if err != nil {
		return nil, []error{err}
	}
	var tiers []*tier
	var errs []error
	for _, name := range names {
		var f struct {
			Version    int         `json:"$schema_version"`
			Tier       *tier       `json:"tier"`
			Challenges []challenge `json:"challenges"`
		}
		b, err := fs.ReadFile(files, name)
		if err == nil {
			err = json.Unmarshal(b, &f)
		}
		switch {
		case err != nil:
		case f.Version != 1:
			err = fmt.Errorf("$schema_version is %d, want 1", f.Version)
		case f.Tier == nil || f.Tier.Name == "":
			err = fmt.Errorf("the tier needs a name")
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %v", name, err))
			continue
		}
		for _, c := range f.Challenges {
			if c.ID == "" || c.Name == "" || c.Body == "" || c.Unlocks == "" {
				errs = append(errs, fmt.Errorf("%s: challenge %q needs an id, a name, words and what it unlocks", name, c.ID))
				continue
			}
			f.Tier.Challenges = append(f.Tier.Challenges, c)
		}
		tiers = append(tiers, f.Tier)
	}
	sort.SliceStable(tiers, func(i, j int) bool { return tiers[i].Order < tiers[j].Order })
	return tiers, errs
}

// The tiers the game is built with, and what was wrong in them.
var gameTiers, tiersWrong = loadTiers(data.Challenges, "challenges")

// done says whether the player has done a challenge. Nothing can be done
// yet: there are no dungeons, and nothing saves it per player.
func (g *game) done(c *challenge) bool { return false }

// goalsView is where the keys are in the Achievements and Challenges panes.
type goalsView struct {
	filter int // achievements: which ones show
	tier   int // challenges: the tier shown
	row    int // challenges: the one whose details show
}

// pressGoals moves the Achievements or Challenges pane by the keys.
func (g *game) pressGoals(k menuKeys) {
	v := &g.menu.goals
	switch g.menu.pane {
	case paneAchievements:
		switch {
		case k.left:
			v.filter = (v.filter + filters - 1) % filters
		case k.right, k.next:
			v.filter = (v.filter + 1) % filters
		}
	case paneChallenges:
		if len(gameTiers) == 0 {
			return
		}
		v.tier = min(max(v.tier, 0), len(gameTiers)-1)
		n := len(gameTiers[v.tier].Challenges)
		switch {
		case k.left && v.tier > 0:
			v.tier, v.row = v.tier-1, 0
		case k.right && v.tier+1 < len(gameTiers):
			v.tier, v.row = v.tier+1, 0
		case k.up && v.row > 0:
			v.row--
		case k.down && v.row+1 < n:
			v.row++
		}
	}
}

// The sizes of the two panes, in design units, from the design.
const (
	cardW, cardH, cardGap = 352, 96, 16
	challengeListW        = 520
	challengeRowH         = 72
)

// drawAchievements draws the Achievements pane.
func (s *scene) drawAchievements(g *game) {
	k := s.hud
	v := &g.menu.goals
	earned := 0
	for i := range achievements {
		if done, _ := achievements[i].earned(&g.stats); done {
			earned++
		}
	}
	p, back := s.paneFrame("ACHIEVEMENTS", fmt.Sprintf("Earned %d of %d", earned, len(achievements)))
	if back {
		g.menu.pane, g.menu.row = paneHub, rowAchievements
		return
	}
	left, top := p.X+codexEdge, p.Y+codexHead+20
	x := left
	for i, name := range filterNames {
		if i == v.filter {
			x += k.Tag(x, top, name, ui.Gold, ui.TextOnLight) + 8 // the one shown is filled
			continue
		}
		if k.ChipButton(x, top, name, true, false) {
			v.filter = i
		}
		x += k.ChipWidth(name) + 8
	}
	list := shown(v.filter, &g.stats)
	y := top + 44
	if len(list) == 0 {
		empty := "No achievements yet. Go and explore!"
		if v.filter == showNotYet {
			empty = "Every achievement is earned."
		}
		k.Label(left, y, empty, ui.Body, ui.Plain, ui.TextDim)
	}
	wide := p.W - 2*codexEdge
	cols := max(1, int((wide+cardGap)/(cardW+cardGap)))
	for i, a := range list {
		r := ui.Rect{X: left + float32(i%cols)*(cardW+cardGap), Y: y + float32(i/cols)*(cardH+cardGap), W: cardW, H: cardH}
		s.drawAchievement(r, a, &g.stats)
	}
	s.drawHintRow([]menuHint{{key: "ESC", words: "Back to Menu"}, {arrows: []ui.Arrow{ui.ArrowLeft, ui.ArrowRight}, words: "Filter"}, {key: "Mouse", words: "Click"}})
}

// drawAchievement draws one card: earned, or not yet with how far.
func (s *scene) drawAchievement(r ui.Rect, a *achievement, st *stats) {
	k := s.hud
	done, at := a.earned(st)
	k.Box(r, ui.PanelRaised, ui.Border, ui.BorderWidth)
	well := ui.Rect{X: r.X + 16, Y: r.Y + (r.H-64)/2, W: 64, H: 64}
	k.Box(well, ui.Well, ui.Border, ui.BorderWidth)
	name, mark := ui.TextDim, ui.TextDim
	if done {
		name, mark = ui.Text, ui.Gold
	}
	k.Icon(well.X+14, well.Y+14, 36, ui.IconTrophy, mark)
	if !done {
		k.Icon(well.X+well.W-18, well.Y+4, 14, ui.IconLock, ui.TextDim)
	}
	x := well.X + well.W + 16
	k.Label(x, r.Y+14, a.name, ui.Body, ui.Strong, name)
	k.Label(x, r.Y+36, a.todo, ui.Small, ui.Plain, ui.TextDim)
	switch {
	case done:
		k.Chip(x, r.Y+60, "Earned", ui.Good)
	case a.goal > 1:
		count := fmt.Sprintf("%d / %d", at, a.goal)
		cw := k.Measure(count, ui.Small, ui.Plain)
		k.Bar(ui.Rect{X: x, Y: r.Y + 68, W: r.X + r.W - 16 - x - cw - 12, H: 8}, float32(at)/float32(a.goal), ui.Gold)
		k.Label(r.X+r.W-16-cw, r.Y+64, count, ui.Small, ui.Plain, ui.TextDim)
	default:
		k.Label(x, r.Y+64, "Not yet", ui.Small, ui.Strong, ui.TextDim)
	}
}

// drawChallenges draws the Challenges pane.
func (s *scene) drawChallenges(g *game) {
	k := s.hud
	v := &g.menu.goals
	right := ""
	if len(gameTiers) > 0 {
		v.tier = min(max(v.tier, 0), len(gameTiers)-1)
		t := gameTiers[v.tier]
		n := 0
		for i := range t.Challenges {
			if g.done(&t.Challenges[i]) {
				n++
			}
		}
		right = fmt.Sprintf("Done %d of %d", n, len(t.Challenges))
	}
	p, back := s.paneFrame("CHALLENGES", right)
	if back {
		g.menu.pane, g.menu.row = paneHub, rowChallenges
		return
	}
	left, top := p.X+codexEdge, p.Y+codexHead+20
	hints := []menuHint{{key: "ESC", words: "Back to Menu"}, {arrows: []ui.Arrow{ui.ArrowUp, ui.ArrowDown}, words: "Move"}, {key: "Mouse", words: "Click"}}
	if len(gameTiers) == 0 || len(gameTiers[v.tier].Challenges) == 0 {
		k.Label(left, top, "No challenges yet.", ui.Body, ui.Plain, ui.TextDim)
		s.drawHintRow(hints)
		return
	}
	t := gameTiers[v.tier]
	v.row = min(max(v.row, 0), len(t.Challenges)-1)
	// The tier: the arrows are dim where there is no other tier that way.
	lw := k.Measure("‹", ui.Heading, ui.Strong)
	k.Label(left, top, "‹", ui.Heading, ui.Strong, dimUnless(v.tier > 0))
	k.Label(left+lw+12, top, t.Name, ui.Heading, ui.Strong, ui.Gold)
	k.Label(left+lw+24+k.Measure(t.Name, ui.Heading, ui.Strong), top, "›", ui.Heading, ui.Strong, dimUnless(v.tier+1 < len(gameTiers)))
	y := top + 40
	fits := max(1, int((p.Y+p.H-codexEdge-y+8)/(challengeRowH+8)))
	first := listStart(v.row, fits, len(t.Challenges))
	for i := first; i < len(t.Challenges) && i < first+fits; i++ {
		c := &t.Challenges[i]
		r := ui.Rect{X: left, Y: y, W: challengeListW, H: challengeRowH}
		if s.challengeRow(r, c, g.done(c), i == v.row, i == v.row && g.menu.keys) {
			v.row = i
		}
		y += challengeRowH + 8
	}
	if first+fits < len(t.Challenges) {
		k.Label(left+challengeListW-k.Measure("More below", ui.Small, ui.Plain), top+4, "More below", ui.Small, ui.Plain, ui.TextDim)
	}
	c := &t.Challenges[v.row]
	x := left + challengeListW + 24
	wide := p.X + p.W - codexEdge - x
	dy := top + 40
	k.Label(x, dy, c.Name, ui.Dialog, ui.Display, ui.Gold)
	dy += 40
	dy += k.Lines(x, dy, wide, c.Body, ui.Body, ui.Plain, ui.Text) + 20
	k.Label(x, dy, "UNLOCKS", ui.Body, ui.Display, ui.Gold)
	dy += 28
	preview := ui.Rect{X: x, Y: dy, W: 96, H: 96}
	k.Box(preview, ui.Well, ui.Border, ui.BorderWidth)
	k.Label(preview.X+(96-k.Measure("?", ui.Title, ui.Display))/2, preview.Y+28, "?", ui.Title, ui.Display, ui.Unknown)
	k.Lines(x+112, dy+8, wide-112, c.Unlocks, ui.Body, ui.Strong, ui.Text)
	dy += 112
	state := comingSoon + "."
	if g.done(c) {
		state = "Done."
	}
	k.Label(x, dy, state, ui.Body, ui.Strong, ui.TextDim)
	dy += 28
	k.Lines(x, dy, wide, "Earned by everyone in the party who was in the run.", ui.Small, ui.Plain, ui.TextDim)
	s.drawHintRow(hints)
}

// challengeRow draws one challenge in the list, and reports whether the
// pointer chose it. Its state shows by a shape and a word, not colour
// alone.
func (s *scene) challengeRow(r ui.Rect, c *challenge, done, selected, focused bool) bool {
	k := s.hud
	used, over := k.Pressed(r, true)
	body, edge, width := ui.PanelRaised, ui.Border, float32(ui.BorderWidth)
	if over || selected {
		body, edge = ui.PanelActive, ui.Gold
	}
	if selected {
		width = ui.SelectWidth
	}
	k.Box(r, body, edge, width)
	mark := ui.Rect{X: r.X + 16, Y: r.Y + (r.H-24)/2, W: 24, H: 24}
	state := ""
	if done {
		k.Box(mark, ui.Good, ui.Good, 0) // filled: done
		state = "Done"
	} else {
		s.ring(mark, ui.Gold) // an empty ring: coming, never a failure
		state = "Coming soon"
	}
	k.Label(r.X+56, r.Y+16, c.Name, ui.Body, ui.Strong, ui.Text)
	k.Label(r.X+56, r.Y+40, "Unlocks: "+c.Unlocks, ui.Small, ui.Plain, ui.TextDim)
	sw := k.Measure(state, ui.Small, ui.Strong)
	k.Label(r.X+r.W-16-sw, r.Y+16, state, ui.Small, ui.Strong, ui.TextDim)
	if focused {
		k.Box(ui.Rect{X: r.X - 3, Y: r.Y - 3, W: r.W + 6, H: r.H + 6}, color.RGBA{}, ui.Gold, ui.SelectWidth)
	}
	return used
}

// dimUnless gives gold when on, and the dim text colour when not.
func dimUnless(on bool) color.RGBA {
	if on {
		return ui.Gold
	}
	return ui.Unknown
}

// listStart gives the first row a list shows, so that the selected row is
// in view: from the top until it would fall off the bottom.
func listStart(selected, fits, rows int) int {
	return max(0, min(selected-fits+1, rows-fits))
}

// comingSoon says why no challenge can be done yet: each needs a dungeon.
// It reads as a promise, not as something the player failed (content
// decision on #90).
const comingSoon = "Coming with the first dungeon"

// ring draws an empty circle in a square.
func (s *scene) ring(r ui.Rect, c color.RGBA) {
	sc := s.hud.Scale()
	cx, cy := (r.X+r.W/2)*sc, (r.Y+r.H/2)*sc
	rl.DrawRing(rl.NewVector2(cx, cy), (r.W/2-3)*sc, (r.W/2)*sc, 0, 360, 36, rl.Color(c))
}
