// Package questcheck checks a whole set of quests (#465): what the reader of
// one file (package quest) cannot see. It holds that every quest can be
// taken and finished, that every place, creature, block and reward a quest
// names is in the game, that a keeper can walk to each place, and that the
// text keeps the rules of docs/quests.md. It also draws the quest map.
//
// The playground's -validate, cmd/questtool and the tests use it. The game
// does not: a check may take a second or two, as it makes a land to walk in.
package questcheck

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/castmodel"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/fitting"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/questprop"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Finding is one thing found.
type Finding struct {
	// Quest is the quest's id, and At the field, "steps[2].objective".
	Quest, At, Text string
	// Advice is something to look at that stops nothing: a hard word, a
	// long sentence. All else is a fault: the quest is broken.
	Advice bool
}

// String gives the finding as the readers give theirs: the file, the field
// and what is wrong.
func (f Finding) String() string {
	return fmt.Sprintf("%s/%s.json: %s: %s", quest.Dir, f.Quest, f.At, f.Text)
}

// Known is what is in the game, for the names in a quest. A nil list is one
// that has no home in the code yet: names of that kind are not checked, and
// Unchecked says so. The set pieces are files of the book itself:
// quest.Book.CheckStages checks them.
type Known struct {
	Dungeons  []string // the dungeons' ids
	Creatures []string // the kinds of foes
	Blocks    []string // the blocks' names, "_" for a space
	Fittings  []string // the fittings' pieces
	Weapons   []string // the weapon types that are built
	Keepsakes []string // the keepsakes' ids (#466)
	Models    []string // the props' models
	Scenery   []string // the models that only stand there (#467)
	Icons     []string // the pictures of steps and quests (#464)
	Opens     []string // the lasting things a quest may open
	MaxLevel  int      // the highest keeper level
	// Bodies are the figures of the cast, with what each can do (#463).
	Bodies *castmodel.Cast
	// Ground tells whether a keeper can walk to a place, nil to leave that
	// out.
	Ground Ground
}

// Ground says what is wrong with a place for a keeper on foot, "" for
// nothing, and whether that is only advice. The game's is made by
// internal/questcheck/ground.
type Ground interface {
	Look(quest.Place) (wrong string, advice bool)
}

// Game gives what is in the game as it is built, without the Ground: see
// internal/questcheck/ground.
func Game() (Known, error) {
	k := Known{MaxLevel: progress.MaxLevel, Opens: quest.Lasting}
	k.UseTier(dungeon.Built())
	for b := world.BlockID(1); b.Known(); b++ {
		if _, _, own := b.CustomOf(); own {
			break
		}
		if name := strings.ReplaceAll(b.String(), " ", "_"); !b.Liquid() && !slices.Contains(k.Blocks, name) {
			k.Blocks = append(k.Blocks, name)
		}
	}
	bodies, err := castmodel.Shipped()
	if err != nil {
		return k, err
	}
	k.Bodies = bodies
	cat, err := fitting.Shipped()
	if err != nil {
		return k, err
	}
	for _, s := range cat.All() {
		k.Fittings = append(k.Fittings, s.Piece)
	}
	for _, t := range progress.AllBuilt() {
		k.Weapons = append(k.Weapons, t.ID())
	}
	for _, s := range gear.Keepsakes() {
		k.Keepsakes = append(k.Keepsakes, s.ID)
	}
	for id, m := range questprop.Built() {
		if m.Scenery {
			k.Scenery = append(k.Scenery, id)
		}
	}
	return k, nil
}

// UseTier takes the dungeons and the creatures of a dungeons' file.
func (k *Known) UseTier(t *dungeon.Tier) {
	k.Dungeons, k.Creatures = nil, nil
	for _, d := range t.Dungeons {
		k.Dungeons = append(k.Dungeons, d.ID)
	}
	k.Dungeons = append(k.Dungeons, t.End.ID)
	for id := range t.Enemies {
		// A foe needs a body too.
		if creature.Named(id) != nil {
			k.Creatures = append(k.Creatures, id)
		}
	}
	slices.Sort(k.Creatures)
}

// Unchecked names the kinds of names that k has no list for.
func (k Known) Unchecked() []string {
	var out []string
	for _, l := range []struct {
		name string
		list []string
	}{
		{"keepsakes", k.Keepsakes}, {"prop models", k.Models}, {"icons", k.Icons},
		{"lasting things (opens)", k.Opens},
	} {
		if l.list == nil {
			out = append(out, l.name)
		}
	}
	return out
}

// moves gives what a body can do, nil when there is no such body.
func (k Known) moves(model string) []string {
	if k.Bodies == nil {
		return nil
	}
	f := k.Bodies.Figure(model)
	if f == nil {
		return nil
	}
	var out []string
	for _, c := range k.Bodies.Movements[f.Skeleton].Clips {
		out = append(out, c.ID)
	}
	return out
}

// Check checks a book that quest.Load gave. It gives the faults first, then
// the advice, each in the quest log's order.
func Check(b *quest.Book, k Known) []Finding {
	c := &checker{book: b, known: k}
	c.cast()
	c.wholeSet()
	for _, q := range b.Quests {
		c.q = q
		c.offer()
		c.names()
		c.canFinish()
		c.places()
		c.text()
	}
	slices.SortStableFunc(c.out, func(a, b Finding) int { return cmp.Compare(rank(a), rank(b)) })
	return c.out
}

// offer checks that a quest the game offers asks for nothing that is not
// built, and needs no quest that is not offered.
func (c *checker) offer() {
	if quest.Waits(c.q.ID) {
		return
	}
	for _, l := range c.q.Lacks() {
		c.bad("steps", "%s: the engine does not do that yet (docs/quests/needs-2.5.md)", l)
	}
	for i, id := range c.q.Needs.Quests {
		if quest.Waits(id) {
			c.bad(fmt.Sprintf("needs.quests[%d]", i+1), "%s is not offered yet (quest.Waiting)", id)
		}
	}
}

func rank(f Finding) int {
	if f.Advice {
		return 1
	}
	return 0
}

// Faults gives the findings that are not advice.
func Faults(l []Finding) []Finding {
	i := slices.IndexFunc(l, func(f Finding) bool { return f.Advice })
	if i < 0 {
		return l
	}
	return l[:i]
}

type checker struct {
	book  *quest.Book
	known Known
	q     *quest.Quest
	out   []Finding
}

func (c *checker) bad(at, format string, a ...any) {
	c.out = append(c.out, Finding{Quest: c.q.ID, At: at, Text: fmt.Sprintf(format, a...)})
}

func (c *checker) advise(at, format string, a ...any) {
	c.out = append(c.out, Finding{Quest: c.q.ID, At: at, Text: fmt.Sprintf(format, a...), Advice: true})
}

// in checks a name against a list of the game's.
func (c *checker) in(at, what, name string, list []string) {
	if name == "" || list == nil || slices.Contains(list, name) {
		return
	}
	text := fmt.Sprintf("there is no %s %q", what, name)
	if near := nearest(name, list); near != "" {
		text += fmt.Sprintf(" (is it %q?)", near)
	} else if len(list) <= 16 {
		text += ": there are " + strings.Join(list, ", ")
	}
	c.bad(at, "%s", text)
}

// nearest gives the name in list that has name in it or is in it, or is one
// or two letters off, or "".
func nearest(name string, list []string) string {
	best, off := "", 3
	for _, l := range list {
		if strings.Contains(l, name) || strings.Contains(name, l) {
			return l
		}
		if d := distance(name, l); d < off {
			best, off = l, d
		}
	}
	return best
}

// distance is how many letters to add, take away or change.
func distance(a, b string) int {
	row := make([]int, len(b)+1)
	for j := range row {
		row[j] = j
	}
	for i := range len(a) {
		diag := row[0]
		row[0] = i + 1
		for j := range len(b) {
			cost := 1
			if a[i] == b[j] {
				cost = 0
			}
			diag, row[j+1] = row[j+1], min(row[j+1]+1, row[j]+1, diag+cost)
		}
	}
	return row[len(b)]
}

// wholeSet checks the rewards of all the quests together: each is given
// once.
func (c *checker) wholeSet() {
	given := map[string]string{}
	for _, q := range c.book.Quests {
		c.q = q
		once := func(at, kind, id string) {
			if id == "" {
				return
			}
			if by, ok := given[kind+id]; ok {
				c.bad(at, "%s gives %q too, and a keeper has one of each", by, id)
				return
			}
			given[kind+id] = q.ID
		}
		once("rewards.weapon", "weapon ", q.Rewards.Weapon)
		once("rewards.keepsake", "keepsake ", q.Rewards.Keepsake)
		for i, id := range q.Rewards.Opens {
			once(fmt.Sprintf("rewards.opens[%d]", i+1), "opens ", id)
		}
	}
}

// names checks what a quest names against what is in the game.
func (c *checker) names() {
	q, k := c.q, c.known
	built := func(at, id string) {
		if id != "" && !slices.Contains(k.Weapons, id) {
			c.bad(at, "%q is planned, and not built yet", id)
		}
	}
	built("needs.weapon", q.Needs.Weapon)
	built("rewards.weapon", q.Rewards.Weapon)
	c.in("rewards.keepsake", "keepsake", q.Rewards.Keepsake, k.Keepsakes)
	c.in("icon", "icon", q.Icon, k.Icons)
	if q.IconDone != "" {
		c.in("icon_done", "icon", q.IconDone, k.Icons)
	}
	for i, id := range q.Rewards.Opens {
		c.in(fmt.Sprintf("rewards.opens[%d]", i+1), "lasting thing", id, k.Opens)
	}
	for i, id := range q.Rewards.Seats {
		if m, ok := c.book.Cast.Member(id); ok && m.Seat == 0 {
			c.bad(fmt.Sprintf("rewards.seats[%d]", i+1), "%s has no seat in the Great Hall (seat in cast.json)", m.Name)
		}
	}
	for i, p := range q.Props {
		c.in(fmt.Sprintf("props[%d].model", i+1), "prop model", p.Model, k.Models)
	}
	for i, t := range q.Talks {
		for j, l := range t.Lines {
			if m, ok := c.book.Cast.Member(l.Who); ok && l.Clip != "" {
				c.in(fmt.Sprintf("talks[%d].lines[%d].clip", i+1, j+1), "movement of "+m.Name, l.Clip, k.moves(m.Model))
			}
		}
	}
	foes := func(at string, fs []quest.Foe) {
		for i, f := range fs {
			c.in(fmt.Sprintf("%s[%d].kind", at, i+1), "creature", f.Kind, k.Creatures)
		}
	}
	for i, s := range q.Steps {
		at := fmt.Sprintf("steps[%d]", i+1)
		c.in(at+".icon", "icon", s.Icon, k.Icons)
		built(at+".lend", s.Lend)
		switch {
		case s.Defeat != nil:
			foes(at+".defeat.foes", s.Defeat.Foes)
		case s.Protect != nil:
			for j, w := range s.Protect.Waves {
				foes(fmt.Sprintf("%s.protect.waves[%d]", at, j+1), w)
			}
		case s.Scene != nil:
			foes(at+".scene.foes", s.Scene.Foes)
		case s.WearOrHold != nil:
			built(at+".wear_or_hold.weapon", s.WearOrHold.Weapon)
			c.in(at+".wear_or_hold.keepsake", "keepsake", s.WearOrHold.Keepsake, k.Keepsakes)
		case s.Build != nil:
			for j, b := range s.Build.Checks {
				for n, name := range b.Of {
					of := fmt.Sprintf("%s.build.checks[%d].of[%d]", at, j+1, n+1)
					if b.What == "fittings" {
						c.in(of, "fitting", name, k.Fittings)
					} else {
						c.in(of, "block", name, k.Blocks)
					}
				}
			}
		}
	}
}

// canFinish checks that a keeper who may take the quest can finish it with
// what they surely have, and that no part of the file is left over.
func (c *checker) canFinish() {
	q := c.q
	if q.Needs.Level > c.known.MaxLevel {
		c.bad("needs.level", "%d, and the highest keeper level is %d", q.Needs.Level, c.known.MaxLevel)
	}
	weapons, keepsakes, level := map[string]bool{}, map[string]bool{}, q.Needs.Level
	for _, o := range c.book.Before(q) {
		weapons[o.Rewards.Weapon], keepsakes[o.Rewards.Keepsake] = true, true
		weapons[o.Needs.Weapon] = true
		level = max(level, o.Needs.Level)
	}
	// A weapon a quest needs must come from another quest that does not
	// come after this one. The basic ones can also be had by telling Pip
	// "I know all this!".
	if id := q.Needs.Weapon; id != "" && !weapons[id] && !basic(id) {
		if !slices.ContainsFunc(c.book.Quests, func(o *quest.Quest) bool {
			return o.Rewards.Weapon == id && o != q && !slices.Contains(c.book.Before(o), q)
		}) {
			c.bad("needs.weapon", "no quest gives %q before this one: it can never be taken", id)
		}
	}
	weapons[q.Needs.Weapon] = true
	delete(weapons, "")
	for i, s := range q.Steps {
		at := fmt.Sprintf("steps[%d]", i+1)
		fight := s.Defeat != nil || s.Protect != nil || s.Scene != nil && len(s.Scene.Foes) > 0
		if fight && len(weapons) == 0 && s.Lend == "" {
			c.bad(at, "a keeper may have no weapon here: lend one (lend), or need a weapon or a quest that gives one (needs)")
		}
		if w := s.WearOrHold; w != nil {
			if w.Weapon != "" && !weapons[w.Weapon] && w.Weapon != s.Lend {
				c.bad(at+".wear_or_hold.weapon", "a keeper may not have the %q: lend it (lend), or need it (needs)", w.Weapon)
			}
			if w.Keepsake != "" && !keepsakes[w.Keepsake] {
				c.bad(at+".wear_or_hold.keepsake", "a keeper may not have the %q: need the quest that gives it (needs.quests)", w.Keepsake)
			}
		}
		if o := s.Order; o != nil {
			if pr, ok := c.q.Prop(o.Prop); len(o.Spots) == 1 && (!ok || len(pr.Spots) < 2) {
				// With wrong ones beside it, it is one to pick.
				c.advise(at+".order.spots", "one thing is no order: a use step does the same")
			}
		}
	}
	c.leftOver()
	c.talksEnd()
}

func basic(id string) bool {
	t, ok := progress.TypeByID(id)
	return ok && t < progress.Basics
}

// wanted gives the talks and the props the steps of a quest name.
func wanted(q *quest.Quest) (talks, props map[string]bool) {
	talks, props = map[string]bool{}, map[string]bool{}
	for _, s := range q.Steps {
		talks[s.Before], talks[s.After] = true, true
		for _, y := range s.Says {
			talks[y.Talk] = true
		}
		for _, p := range s.People {
			props[p.Prop] = true
		}
		switch {
		case s.Talk != nil:
			talks[s.Talk.Talk] = true
		case s.Choose != nil:
			talks[s.Choose.Talk] = true
		case s.Scene != nil && s.Scene.Mends != nil:
			props[s.Scene.Mends.Prop], talks[s.Scene.Mends.Half] = true, true
		case s.Find != nil:
			props[s.Find.Prop] = true
		case s.Carry != nil:
			props[s.Carry.Prop] = true
		case s.Use != nil:
			props[s.Use.Prop], props[s.Use.Aim] = true, true
		case s.Order != nil:
			props[s.Order.Prop] = true
		case s.Chase != nil:
			props[s.Chase.Prop] = true
		case s.Follow != nil:
			props[s.Follow.Prop] = true
		case s.Go != nil:
			props[s.Go.Lights] = true
		case s.Match != nil:
			for _, p := range s.Match.Pairs {
				props[p.Prop] = true
			}
		}
	}
	return talks, props
}

// leftOver finds the talks nobody says and the props no step has: a wrong
// id in a step shows here.
func (c *checker) leftOver() {
	q := c.q
	talks, props := wanted(q)
	for more := true; more; {
		more = false
		for _, t := range q.Talks {
			for _, ch := range t.Choices {
				if talks[t.ID] && ch.Then != "" && !talks[ch.Then] {
					talks[ch.Then], more = true, true
				}
			}
		}
	}
	for i, t := range q.Talks {
		if !talks[t.ID] {
			c.bad(fmt.Sprintf("talks[%d]", i+1), "nothing opens the talk %q", t.ID)
		}
	}
	for i, p := range q.Props {
		if !props[p.ID] && !slices.Contains(c.known.Scenery, p.Model) {
			c.advise(fmt.Sprintf("props[%d]", i+1), "no step has the prop %q, so it only stands there: is it scenery?", p.ID)
		}
	}
}

// talksEnd checks that every talk can end: that its answers do not lead in
// a circle for ever.
func (c *checker) talksEnd() {
	ends := map[string]bool{"": true}
	for more := true; more; {
		more = false
		for _, t := range c.q.Talks {
			if !ends[t.ID] && (len(t.Choices) == 0 || slices.ContainsFunc(t.Offered(quest.Journal{}), func(ch quest.Choice) bool { return ends[ch.Then] })) {
				ends[t.ID], more = true, true
			}
		}
	}
	for i, t := range c.q.Talks {
		if !ends[t.ID] {
			c.bad(fmt.Sprintf("talks[%d].choices", i+1), "every answer leads back to a talk before it: the talk %q never ends", t.ID)
		}
	}
}
