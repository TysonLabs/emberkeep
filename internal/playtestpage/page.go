package playtestpage

import (
	"cmp"
	_ "embed"
	"fmt"
	"html/template"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/TysonLabs/emberkeep/internal/journal"
)

// The page. Everything that is written in it goes through html/template,
// which escapes it: names and notes are what somebody typed.

//go:embed page.html
var pageText string

var pageHTML = template.Must(template.New("page").Parse(pageText))

const (
	quietMost   = 120.0 // seconds with nothing written that are a quiet stretch
	stepLong    = 300.0 // seconds on one step that are long
	beforeMark  = 60.0  // seconds before a mark whose lines are shown with it
	beforeLines = 6
	storyMost   = 3000 // the lines of a session's story
	idleLong    = 10.0 // seconds of a fight with no attack that are worth a line
	strongFoe   = 3    // levels over the keepers that make a win worth a line
)

type page struct {
	Made     string
	Since    string
	Folders  []string
	Bad      int
	Marks    int
	Sessions []sessionPart
	// Alone are the marks, and AloneSlow the slow places, of worlds whose
	// journal is not here.
	Alone     []markPart
	AloneSlow []slowPart
}

type sessionPart struct {
	When, Long, Version string
	Seed                uint32
	Lost                bool // its first lines are gone
	Keepers             []keeperPart
	Wins                []string // how somebody won over a much stronger creature
	Idle                []string // fights in which no creature attacked
	Table               []fightRow
	Fights              []fightPart
	Falls               []fallPart
	Scenes              []scenePart
	Quiet               []quietPart
	Steps               []stepPart
	Slow                []slowPart
	Marks               []markPart
	Story               []storyLine
	StoryCut            int
}

type keeperPart struct {
	Name, Levels, Here           string
	Fights, Won, Falls           int
	XP, PerHour                  int
	From, Between, Loot, Weapons string
}

// fightRow is every fight of keepers of the same levels and weapons against
// the same creatures.
type fightRow struct {
	Level, Weapons, Foes   string
	Fights, Won, Fell      int
	Left                   int
	Long, Lost, Least      string
	Dodges, Blocks, Landed string
	Made, Stood            string
	low, high              int
	secs, lost, least      float64
	dodges, blocks         int
	attacks, landed        int
	away, above            float64
	hits                   int
}

type fightPart struct {
	At, Place, Foes, Long, End string
	Keepers                    []fighterPart
	Creatures                  []string
}

type fighterPart struct {
	Who, Gave, Took, Lowest, Stood, Skills string
	Dodges, Blocks, Falls                  int
}

type fallPart struct{ At, Who, By, Place, Harm string }
type quietPart struct{ At, Who, Long, After, Before string }
type stepPart struct {
	Who, Quest, Step, Long, Hints, End string
	secs                               float64
}
type slowPart struct {
	Place, Who          string
	Times, FPS, WorstMS int
}
type markPart struct {
	At, Who, Place, State, Quest, Note string
	Picture                            template.URL
	Near                               []string
	Before                             []storyLine
}
type storyLine struct {
	At, Text, Kind string
	t              float64
}

// scenePart is a playtest scene, over every try of it.
type scenePart struct {
	Name, Level, Weapon, Long string
	Tries, Fights, Won, Falls int
	Ask                       []string
	secs                      float64
}

// scenes gives the scenes that were played. A try is from a scene's start to
// the next one's, if there was a fight, a fall or a step in it.
func (s *session) scenes() []scenePart {
	all := map[string]*scenePart{}
	var order []*scenePart
	var now *scenePart
	fresh := false
	try := func() {
		if fresh {
			now.Tries++
			fresh = false
		}
	}
	for _, e := range s.events {
		if l, ok := e.line.(journal.SceneLine); ok {
			key := fmt.Sprintf("%s\x00%d\x00%s", l.Scene.ID, l.Scene.Level, l.Scene.Weapon)
			if now = all[key]; now == nil {
				now = &scenePart{Name: l.Scene.Name, Level: strconv.Itoa(l.Scene.Level), Weapon: words(l.Scene.Weapon), Ask: l.Scene.Ask}
				all[key] = now
				order = append(order, now)
			}
			fresh = true
			continue
		}
		if now == nil {
			continue
		}
		switch l := e.line.(type) {
		case journal.Fight:
			try()
			now.Fights++
			now.secs += l.Secs
			if l.End == journal.EndWon {
				now.Won++
			}
		case journal.Fall:
			try()
			now.Falls++
		case journal.Quest:
			if l.Act == journal.QuestStep || l.Act == journal.QuestDone {
				try()
			}
		}
	}
	var out []scenePart
	for _, p := range order {
		p.Long = "-"
		if p.Fights > 0 {
			p.Long = clock(p.secs / float64(p.Fights))
		}
		out = append(out, *p)
	}
	return out
}

// makePage reckons the page of what was kept since a time.
func makePage(k *kept, since, now time.Time) page {
	p := page{Made: now.Format("2 January 2006, 15:04"), Folders: k.folders, Bad: k.bad}
	if !since.IsZero() {
		p.Since = since.Format("2 January 2006")
	}
	for _, s := range k.sessions {
		if s.ended().Before(since) {
			continue
		}
		part := s.part()
		p.Marks += len(part.Marks)
		p.Sessions = append(p.Sessions, part)
	}
	for _, m := range k.marks {
		if !m.At.Before(since) {
			p.Alone = append(p.Alone, m.part(m.At.Local().Format("2 Jan, 15:04:05")))
		}
	}
	p.Marks += len(p.Alone)
	p.AloneSlow = slowParts(slices.DeleteFunc(slices.Clone(k.slow), func(s journal.Slow) bool { return s.At.Before(since) }))
	return p
}

// clock writes seconds as minutes, and hours when there are any.
func clock(secs float64) string {
	n := int(math.Round(max(0, secs)))
	if n >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", n/3600, n/60%60, n%60)
	}
	return fmt.Sprintf("%d:%02d", n/60, n%60)
}

func tenths(v float64) string { return strconv.FormatFloat(v, 'f', 1, 64) }

// words gives an id as words.
func words(id string) string { return strings.ReplaceAll(id, "_", " ") }

func plural(n int, one string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + one + "s"
}

func stood(away, above float64) string {
	out := tenths(away) + " away"
	switch {
	case above >= 0.5:
		out += ", " + tenths(above) + " above"
	case above <= -0.5:
		out += ", " + tenths(-above) + " below"
	}
	return out
}

func foesOf(f journal.Fight) string {
	var out []string
	for _, x := range f.Foes {
		name := fmt.Sprintf("%s, level %d", x.Name, x.Level)
		if x.Count > 1 {
			name = fmt.Sprintf("%d x %s", x.Count, name)
		}
		out = append(out, name)
	}
	return strings.Join(out, " + ")
}

func endOf(end string) string {
	switch end {
	case journal.EndWon:
		return "won"
	case journal.EndFell:
		return "fell"
	case journal.EndAway:
		return "one got away"
	}
	return "broken off"
}

func (s *session) part() sessionPart {
	out := sessionPart{
		When: s.began.Local().Format("Monday 2 January 2006, 15:04"), Long: clock(s.length()),
		Version: s.version, Seed: s.seed, Lost: s.missingStart,
	}
	out.Story = s.story()
	preceding := slices.DeleteFunc(slices.Clone(out.Story), func(l storyLine) bool { return l.Kind == "mark" })
	for _, m := range s.marks {
		at := s.clock(m.At, m.Server)
		part := m.part(clock(at))
		// Only journal events precede the mark. Bound the search even
		// when thousands of events have the same timestamp.
		end, _ := slices.BinarySearchFunc(preceding, at, func(l storyLine, t float64) int {
			if l.t <= t {
				return -1
			}
			return 1
		})
		for i := end - 1; i >= 0 && len(part.Before) < beforeLines; i-- {
			l := preceding[i]
			if at-l.t > beforeMark {
				break
			}
			part.Before = append(part.Before, l)
		}
		slices.Reverse(part.Before)
		out.Marks = append(out.Marks, part)
	}
	if n := len(out.Story) - storyMost; n > 0 {
		out.Story, out.StoryCut = out.Story[n:], n
	}
	for _, e := range s.events {
		switch l := e.line.(type) {
		case journal.Fight:
			out.Fights = append(out.Fights, fightOf(l))
			if w := winOf(l); w != "" {
				out.Wins = append(out.Wins, w)
			}
			if w := peaceful(l); w != "" {
				out.Idle = append(out.Idle, w)
			}
		case journal.Fall:
			out.Falls = append(out.Falls, fallPart{clock(e.T), whoIs(l.Who), fmt.Sprintf("%s, level %d", l.By, l.ByLevel), l.Place, strconv.Itoa(l.Harm)})
		}
	}
	out.Table, out.Scenes = s.table(), s.scenes()
	out.Keepers, out.Quiet, out.Steps = s.keepers()
	out.Slow = slowParts(s.slow)
	return out
}

func whoIs(w journal.Who) string {
	return fmt.Sprintf("%s (level %d, %s)", w.Keeper, w.Level, words(w.Weapon))
}

func fightOf(f journal.Fight) fightPart {
	out := fightPart{At: clock(f.T - f.Secs), Place: f.Place, Foes: foesOf(f), Long: clock(f.Secs), End: endOf(f.End)}
	for _, k := range f.Keepers {
		part := fighterPart{
			Who: whoIs(k.Who), Gave: strconv.Itoa(k.Gave), Took: strconv.Itoa(k.Took), Lowest: fmt.Sprintf("%d of %d", k.Lowest, k.Most),
			Stood: "no hit", Dodges: k.Dodges, Blocks: k.Blocks, Falls: k.Falls, Skills: counts(k.Skills),
		}
		if k.Hits > 0 {
			part.Stood = stood(k.Away, k.Above)
		}
		out.Keepers = append(out.Keepers, part)
	}
	for _, x := range f.Foes {
		out.Creatures = append(out.Creatures, fmt.Sprintf("%s, level %d: %d of %d beaten, %d of %d health left; attacks made %d, that hit %d",
			x.Name, x.Level, x.Beaten, x.Count, x.Left, x.Health, x.Attacks, x.Landed))
	}
	return out
}

// counts writes how often each thing was, the most first.
func counts(m map[string]int) string {
	var names []string
	for name := range m {
		names = append(names, name)
	}
	slices.SortFunc(names, func(a, b string) int {
		if m[a] != m[b] {
			return m[b] - m[a]
		}
		return strings.Compare(a, b)
	})
	for i, name := range names {
		names[i] = fmt.Sprintf("%s %d", words(name), m[name])
	}
	return strings.Join(names, ", ")
}

// winOf tells how keepers beat a creature far over their level, or "".
func winOf(f journal.Fight) string {
	if f.End != journal.EndWon || len(f.Keepers) == 0 {
		return ""
	}
	high, foe := 0, 0
	for _, k := range f.Keepers {
		high = max(high, k.Level)
	}
	for _, x := range f.Foes {
		foe = max(foe, x.Level)
	}
	if foe < high+strongFoe {
		return ""
	}
	var how []string
	for _, k := range f.Keepers {
		part := fmt.Sprintf("%s lost %d of %d health, dodged %s and blocked %d", whoIs(k.Who), k.Took, k.Most, times(k.Dodges), k.Blocks)
		if k.Hits > 0 {
			part += ", and stood " + stood(k.Away, k.Above) + " on average (blocks)"
		}
		if k.Falls > 0 {
			part += ", and fell " + times(k.Falls)
		}
		how = append(how, part)
	}
	return fmt.Sprintf("%s beaten in %s at %s, %s. %s. %s", foesOf(f), clock(f.Secs), clock(f.T-f.Secs), f.Place, strings.Join(how, "; "), attacked(f))
}

// attacked says how often the creatures of a fight attacked.
func attacked(f journal.Fight) string {
	attacks, landed, count := 0, 0, 0
	for _, x := range f.Foes {
		attacks, landed, count = attacks+x.Attacks, landed+x.Landed, count+x.Count
	}
	who := "It"
	if count > 1 {
		who = "They"
	}
	if attacks == 0 {
		return who + " never attacked."
	}
	return fmt.Sprintf("%s made %s, and %d hit.", who, plural(attacks, "attack"), landed)
}

// peaceful tells of a fight of idleLong seconds or more in which no creature
// attacked, or "".
func peaceful(f journal.Fight) string {
	for _, x := range f.Foes {
		if x.Attacks > 0 || x.Landed > 0 {
			return ""
		}
	}
	if f.Secs < idleLong {
		return ""
	}
	var who []string
	for _, k := range f.Keepers {
		part := whoIs(k.Who)
		if k.Hits > 0 {
			part += ", " + stood(k.Away, k.Above)
		}
		who = append(who, part)
	}
	return fmt.Sprintf("The creatures never attacked: %s against %s, for %s at %s, %s, %s.", strings.Join(who, "; "), foesOf(f), clock(f.Secs), clock(f.T-f.Secs), f.Place, endOf(f.End))
}

func times(n int) string {
	if n == 1 {
		return "once"
	}
	return plural(n, "time")
}

func (s *session) table() []fightRow {
	rows := map[string]*fightRow{}
	var order []*fightRow
	for _, e := range s.events {
		f, ok := e.line.(journal.Fight)
		if !ok || len(f.Keepers) == 0 {
			continue
		}
		var levels []int
		var with []string
		least := 1.0
		r := fightRow{Foes: foesOf(f)}
		for _, k := range f.Keepers {
			levels = append(levels, k.Level)
			with = append(with, words(k.Weapon))
			if k.Most > 0 {
				r.lost += 100 * float64(k.Took) / float64(k.Most)
				least = min(least, float64(k.Lowest)/float64(k.Most))
			}
			r.dodges, r.blocks, r.hits = r.dodges+k.Dodges, r.blocks+k.Blocks, r.hits+k.Hits
			r.away, r.above = r.away+k.Away*float64(k.Hits), r.above+k.Above*float64(k.Hits)
		}
		r.lost /= float64(len(f.Keepers))
		slices.Sort(levels)
		slices.Sort(with)
		var lv []string
		for _, l := range levels {
			lv = append(lv, strconv.Itoa(l))
		}
		r.Level, r.Weapons = strings.Join(lv, " + "), strings.Join(slices.Compact(with), ", ")
		r.low = levels[0]
		for _, x := range f.Foes {
			r.high, r.attacks, r.landed = max(r.high, x.Level), r.attacks+x.Attacks, r.landed+x.Landed
		}
		key := strings.Join([]string{r.Level, r.Weapons, r.Foes}, "\x00")
		at := rows[key]
		if at == nil {
			at = &fightRow{Level: r.Level, Weapons: r.Weapons, Foes: r.Foes, low: r.low, high: r.high, least: 1}
			rows[key] = at
			order = append(order, at)
		}
		at.Fights++
		switch f.End {
		case journal.EndWon:
			at.Won++
		case journal.EndFell:
			at.Fell++
		default:
			at.Left++
		}
		at.secs, at.lost, at.least = at.secs+f.Secs, at.lost+r.lost, min(at.least, least)
		at.dodges, at.blocks, at.hits = at.dodges+r.dodges, at.blocks+r.blocks, at.hits+r.hits
		at.away, at.above = at.away+r.away, at.above+r.above
		at.attacks, at.landed = at.attacks+r.attacks, at.landed+r.landed
	}
	slices.SortStableFunc(order, func(a, b *fightRow) int {
		if a.low != b.low {
			return a.low - b.low
		}
		return b.high - a.high
	})
	var out []fightRow
	for _, r := range order {
		n := float64(r.Fights)
		r.Long, r.Lost, r.Least = clock(r.secs/n), fmt.Sprintf("%.0f%%", r.lost/n), fmt.Sprintf("%.0f%%", 100*r.least)
		r.Dodges, r.Blocks = tenths(float64(r.dodges)/n), tenths(float64(r.blocks)/n)
		r.Made, r.Landed, r.Stood = strconv.Itoa(r.attacks), strconv.Itoa(r.landed), "no hit"
		if r.hits > 0 {
			r.Stood = stood(r.away/float64(r.hits), r.above/float64(r.hits))
		}
		out = append(out, *r)
	}
	return out
}

// keeperTime is what is reckoned for one keeper as the lines go by.
type keeperTime struct {
	name        string
	here        bool
	since, long float64 // when they came, and how long they were here before
	first, last int     // their level
	fights, won int
	falls, xp   int
	from        map[string]int
	weapons     map[string]int
	loot        int
	fightEnd    float64 // of their last fight, less than 0 for none
	between     float64
	gaps        int
	busy        float64 // when something of theirs was last written
	did         string  // and what it was
	steps       map[string]*openStep
}

type openStep struct {
	step   string
	since  float64
	before float64 // the time on it before they last went
	hints  []string
}

// keepers gives each keeper's evening, their quiet stretches and the steps
// that were open long.
func (s *session) keepers() (parts []keeperPart, quiet []quietPart, steps []stepPart) {
	all := map[string]*keeperTime{}
	var order []*keeperTime
	of := func(w journal.Who, t float64) *keeperTime {
		k := all[w.Keeper]
		if k == nil {
			k = &keeperTime{name: w.Keeper, first: w.Level, fightEnd: -1, from: map[string]int{}, weapons: map[string]int{}, steps: map[string]*openStep{}}
			all[w.Keeper] = k
			order = append(order, k)
		}
		if !k.here { // came, or the line that says so is gone
			k.here, k.since, k.busy, k.did, k.fightEnd = true, t, t, "came", -1
			for _, st := range k.steps {
				st.since = t
			}
		}
		k.last = max(k.last, w.Level)
		return k
	}
	// did notes something a keeper did, from a time to a time.
	did := func(k *keeperTime, from, to float64, what string) {
		if from-k.busy >= quietMost {
			quiet = append(quiet, quietPart{clock(k.busy), k.name, clock(from - k.busy), k.did, what})
		}
		if to >= k.busy {
			k.busy, k.did = to, what
		}
	}
	over := func(k *keeperTime, quest string, t float64, end string) {
		st := k.steps[quest]
		if st == nil {
			return
		}
		delete(k.steps, quest)
		if long := st.before + t - st.since; long >= stepLong || slices.Contains(st.hints, journal.QuestShow) {
			hints := "none"
			if len(st.hints) > 0 {
				hints = "the first"
			}
			if slices.Contains(st.hints, journal.QuestShow) {
				hints = "the answer"
			}
			steps = append(steps, stepPart{k.name, words(quest), words(st.step), clock(long), hints, end, long})
		}
	}
	away := func(k *keeperTime, t float64) {
		if !k.here {
			return
		}
		did(k, t, t, "left")
		k.here = false
		k.long += t - k.since
		for _, st := range k.steps {
			st.before += t - st.since
		}
	}
	// A fight's line comes at its end, after what happened in it.
	events := slices.Clone(s.events)
	slices.SortStableFunc(events, func(a, b event) int { return cmp.Compare(a.from(), b.from()) })
	for _, e := range events {
		switch l := e.line.(type) {
		case journal.Presence:
			if e.Event == journal.EventLeave {
				away(of(l.Who, e.T), e.T)
			} else {
				of(l.Who, e.T)
			}
		case journal.Fight:
			from := e.T - l.Secs
			what := "fought " + foesOf(l)
			for _, f := range l.Keepers {
				k := of(f.Who, from)
				did(k, from, e.T, what)
				k.fights++
				k.weapons[f.Weapon]++
				if l.End == journal.EndWon {
					k.won++
				}
				if k.fightEnd >= 0 && from > k.fightEnd {
					k.between, k.gaps = k.between+from-k.fightEnd, k.gaps+1
				}
				k.fightEnd = max(k.fightEnd, e.T)
			}
		case journal.Fall:
			k := of(l.Who, e.T)
			k.falls++
			did(k, e.T, e.T, "fell to "+l.By)
		case journal.XP:
			k := of(l.Who, e.T)
			k.xp += l.XP
			k.from[l.For] += l.XP
			did(k, e.T, e.T, "got XP for "+l.For)
		case journal.Loot:
			k := of(l.Who, e.T)
			k.loot++
			did(k, e.T, e.T, "got loot")
		case journal.Quest:
			k := of(l.Who, e.T)
			switch l.Act {
			case journal.QuestNudge, journal.QuestShow:
				if st := k.steps[l.Quest]; st != nil {
					st.hints = append(st.hints, l.Act)
				}
				continue // a hint is nothing they did
			case journal.QuestOn:
				if k.steps[l.Quest] != nil {
					continue // they came back to it
				}
			default:
				did(k, e.T, e.T, "went on in "+words(l.Quest))
			}
			over(k, l.Quest, e.T, "done")
			if l.Act != journal.QuestDone {
				k.steps[l.Quest] = &openStep{step: l.Step, since: e.T}
			}
		}
	}
	end := s.length()
	for _, k := range order {
		away(k, end)
		for quest, st := range k.steps {
			st.since = end
			over(k, quest, end, "still open")
		}
		p := keeperPart{
			Name: k.name, Levels: strconv.Itoa(k.first), Here: clock(k.long), Fights: k.fights, Won: k.won, Falls: k.falls,
			XP: k.xp, From: counts(k.from), Loot: times(k.loot), Weapons: counts(k.weapons), Between: "-",
		}
		if k.last != k.first {
			p.Levels += " to " + strconv.Itoa(k.last)
		}
		if k.long >= 60 {
			p.PerHour = int(math.Round(float64(k.xp) * 3600 / k.long))
		}
		if k.gaps > 0 {
			p.Between = clock(k.between / float64(k.gaps))
		}
		parts = append(parts, p)
	}
	slices.SortStableFunc(steps, func(a, b stepPart) int {
		return cmp.Or(cmp.Compare(b.secs, a.secs), strings.Compare(a.Who+a.Quest, b.Who+b.Quest))
	})
	return parts, quiet, steps
}

// slowParts gives the slow moments by place, the slowest first.
func slowParts(list []journal.Slow) []slowPart {
	type key struct{ place, who string }
	at := map[key]*slowPart{}
	var order []*slowPart
	for _, s := range list {
		p := at[key{s.Place, s.Keeper}]
		if p == nil {
			p = &slowPart{Place: s.Place, Who: s.Keeper, FPS: s.FPS}
			at[key{s.Place, s.Keeper}] = p
			order = append(order, p)
		}
		p.Times++
		p.FPS, p.WorstMS = min(p.FPS, s.FPS), max(p.WorstMS, s.WorstMS)
	}
	slices.SortStableFunc(order, func(a, b *slowPart) int { return a.FPS - b.FPS })
	var out []slowPart
	for _, p := range order {
		out = append(out, *p)
	}
	return out
}

func (m *mark) part(at string) markPart {
	p := markPart{
		At: at, Who: m.Keeper, Place: m.Place, Note: m.note, Picture: m.picture,
		State: fmt.Sprintf("level %d, %s, %d of %d health, %d frames a second", m.Level, words(m.Weapon), m.Health, m.Most, m.FPS),
	}
	if m.Fight {
		p.State += ", in a fight"
	}
	if m.Scene != nil {
		p.State += fmt.Sprintf(", in the scene %s (level %d, %s)", m.Scene.Name, m.Scene.Level, words(m.Scene.Weapon))
	}
	if m.Quest != "" {
		p.Quest = words(m.Quest) + ", " + words(m.Step)
		if m.Objective != "" {
			p.Quest += ": " + m.Objective
		}
	}
	for _, n := range m.Near {
		p.Near = append(p.Near, fmt.Sprintf("%s, level %d, %d of %d health, %s away", n.Name, n.Level, n.Health, n.Most, tenths(n.Away)))
	}
	return p
}

// story tells every line in a few words, in the order of the clock.
func (s *session) story() []storyLine {
	var out []storyLine
	add := func(t float64, kind, text string) { out = append(out, storyLine{clock(t), text, kind, t}) }
	for _, e := range s.events {
		switch l := e.line.(type) {
		case journal.Presence:
			add(e.T, "", l.Keeper+map[bool]string{true: " came", false: " left"}[e.Event == journal.EventJoin])
		case journal.Fight:
			var who []string
			for _, k := range l.Keepers {
				who = append(who, k.Keeper)
			}
			add(e.T, "fight", fmt.Sprintf("%s fought %s for %s: %s", strings.Join(who, " and "), foesOf(l), clock(l.Secs), endOf(l.End)))
		case journal.Fall:
			add(e.T, "fall", fmt.Sprintf("%s fell to %s, level %d, at %s", l.Keeper, l.By, l.ByLevel, l.Place))
		case journal.XP:
			text := fmt.Sprintf("%s got %d XP for %s", l.Keeper, l.XP, words(l.For))
			if l.Up {
				text += fmt.Sprintf(", and is level %d", l.Level)
			}
			add(e.T, "", text)
		case journal.Loot:
			add(e.T, "", l.Keeper+" got "+strings.Join(l.Items, ", "))
		case journal.SceneLine:
			add(e.T, "quest", fmt.Sprintf("%s started the scene %s, level %d, %s", l.Keeper, l.Scene.Name, l.Scene.Level, words(l.Scene.Weapon)))
		case journal.Quest:
			add(e.T, "quest", l.Keeper+": "+questWords(l))
		}
	}
	for _, m := range s.marks {
		add(s.clock(m.At, m.Server), "mark", m.Keeper+" marked this: "+m.note)
	}
	slices.SortStableFunc(out, func(a, b storyLine) int { return cmp.Compare(a.t, b.t) })
	return out
}

func questWords(q journal.Quest) string {
	quest, step := words(q.Quest), words(q.Step)
	switch q.Act {
	case journal.QuestOn:
		return "is on " + quest + ", " + step
	case journal.QuestTaken:
		return "took " + quest + ", " + step
	case journal.QuestStep:
		return "went on in " + quest + " to " + step
	case journal.QuestDone:
		return "ended " + quest
	case journal.QuestNudge:
		return "saw the first hint of " + quest + ", " + step
	case journal.QuestShow:
		return "was shown the answer of " + quest + ", " + step
	}
	return quest + ", " + step
}
