package quest

import (
	"fmt"
	"math"
	"regexp"
	"slices"
)

// MaxHitSkill is the last skill a Hit may name: the cast bar's fourth.
const MaxHitSkill = 4

// faults keeps the first fault found.
type faults struct{ err error }

func (f *faults) add(err error) {
	if f.err == nil {
		f.err = err
	}
}

func (f *faults) bad(at, format string, a ...any) {
	f.add(fmt.Errorf("%s: %s", at, fmt.Sprintf(format, a...)))
}

func (f *faults) id(at, id string) {
	if !IDOK(id) {
		f.bad(at, "%q is not an id: 1 to %d of a to z, 0 to 9 and _, starting with a letter", id, MaxID)
	}
}

func (f *faults) count(at string, n, least, most int) {
	if n < least || n > most {
		f.bad(at, "%d is not from %d to %d", n, least, most)
	}
}

// spotEnd is the end of a prop's id that Prop.Mark could have made.
var spotEnd = regexp.MustCompile(`_[0-9]+$`)

// check checks what a type cannot: names, ranges, and that what the file
// names in itself is there.
func (q *Quest) check() error {
	f := &faults{}
	f.id("id", q.ID)
	f.add(text("name", q.Name, maxName))
	if chapterAt(q.Chapter) < 0 {
		f.bad("chapter", "%q is not one", q.Chapter)
	}
	f.count("order", q.Order, 1, 99)
	f.id("giver", q.Giver)
	f.id("icon", q.Icon)
	if q.IconDone != "" {
		f.id("icon_done", q.IconDone)
	}
	if q.Rewards.Surprise && q.Rewards.Keepsake == "" {
		f.bad("rewards.surprise", "it is for a keepsake")
	}
	if q.LeadsTo != "" {
		f.id("leads_to", q.LeadsTo)
	}
	for i, id := range q.Needs.Quests {
		f.id(fmt.Sprintf("needs.quests[%d]", i+1), id)
	}
	for i, id := range q.Needs.Any {
		f.id(fmt.Sprintf("needs.any[%d]", i+1), id)
	}
	if len(q.Needs.Any) == 1 {
		f.bad("needs.any", "one quest: put it in needs.quests")
	}
	f.count("needs.level", q.Needs.Level, 0, 99)
	f.add(weapon("needs.weapon", q.Needs.Weapon))

	ids := map[string]bool{}
	once := func(at, id string) {
		f.id(at+".id", id)
		if ids[id] {
			f.bad(at, "%q is there twice", id)
		}
		ids[id] = true
	}
	for i, p := range q.Props {
		at := fmt.Sprintf("props[%d]", i+1)
		once(at, p.ID)
		if spotEnd.MatchString(p.ID) {
			f.bad(at, "%q ends in a number, as the names of a prop's things do", p.ID)
		}
		f.add(text(at+".name", p.Name, maxName))
		f.home(at+".home", p.Home, p.Name, maxName)
		f.id(at+".model", p.Model)
		if p.Keep != "" && !slices.Contains(keepThings, p.Keep) {
			f.bad(at+".keep", "%q is not one of %v", p.Keep, keepThings)
		}
		f.count(at+".spots", len(p.Spots), 1, MaxMarks)
		for j, s := range p.Spots {
			if s.Does != "" && !slices.Contains(propDoes, s.Does) {
				f.bad(fmt.Sprintf("%s.spots[%d].does", at, j+1), "%q is not one of %v", s.Does, propDoes)
			}
		}
	}
	clear(ids)
	for i, t := range q.Talks {
		at := fmt.Sprintf("talks[%d]", i+1)
		once(at, t.ID)
		q.checkTalk(f, at, t)
	}
	clear(ids)
	f.count("steps", len(q.Steps), 1, MaxSteps)
	for i, s := range q.Steps {
		at := fmt.Sprintf("steps[%d]", i+1)
		once(at, s.ID)
		q.checkStep(f, at, s)
		q.checkPeople(f, at, s)
		q.checkThings(f, at, s)
		q.checkScenes(f, at, i)
		q.checkBuilds(f, at, i)
		q.checkTrail(f, at, &q.Steps[i])
		q.checkFeast(f, at, &q.Steps[i])
	}
	q.checkWhens(f)
	q.places(func(at string, p *Place) { p.check(f, at) })
	r := q.Rewards
	f.count("rewards.xp", r.XP, 0, 1e5)
	f.count("rewards.essence", r.Essence, 0, 1e5)
	f.add(weapon("rewards.weapon", r.Weapon))
	if r.Keepsake != "" {
		f.id("rewards.keepsake", r.Keepsake)
	}
	for i, id := range r.Opens {
		f.id(fmt.Sprintf("rewards.opens[%d]", i+1), id)
	}
	for i, id := range r.Seats {
		f.id(fmt.Sprintf("rewards.seats[%d]", i+1), id)
	}
	f.count("memories", len(q.Memories), 1, maxMemories)
	clear(ids)
	for i, m := range q.Memories {
		at := fmt.Sprintf("memories[%d]", i+1)
		once(at, m.ID)
		f.add(text(at+".name", m.Name, maxName))
		f.add(text(at+".text", m.Text, MaxText))
	}
	return f.err
}

func (q *Quest) checkTalk(f *faults, at string, t Talk) {
	f.count(at+".lines", len(t.Lines), 1, 30)
	for i, l := range t.Lines {
		at := fmt.Sprintf("%s.lines[%d]", at, i+1)
		f.id(at+".who", l.Who)
		f.add(text(at+".text", l.Text, MaxText))
		f.home(at+".home", l.Home, l.Text, MaxText)
		if l.Clip != "" {
			f.id(at+".clip", l.Clip)
		}
		if l.Speech != "" {
			f.id(at+".speech", l.Speech)
		}
		if !(l.Wait >= 0 && l.Wait <= 10) {
			f.bad(at+".wait", "%v is not from 0 to 10", l.Wait)
		}
		if l.Picture != "" {
			f.id(at+".picture", l.Picture)
		}
	}
	t.checkOffered(f, at)
	if len(t.Choices) == 1 || len(t.Choices) > MaxChoices {
		f.bad(at+".choices", "%d, and a talk has none, or 2 to %d", len(t.Choices), MaxChoices)
	}
	seen := map[string]bool{}
	for i, c := range t.Choices {
		at := fmt.Sprintf("%s.choices[%d]", at, i+1)
		f.id(at+".id", c.ID)
		if seen[c.ID] {
			f.bad(at, "%q is there twice", c.ID)
		}
		seen[c.ID] = true
		f.add(text(at+".text", c.Text, MaxAnswer))
		if c.Then != "" {
			q.talk(f, at+".then", c.Then)
		}
		if c.If != "" {
			f.id(at+".if", c.If)
		}
	}
}

func (q *Quest) talk(f *faults, at, id string) Talk {
	t, ok := q.Talk(id)
	if !ok {
		f.bad(at, "there is no talk %q", id)
	}
	return t
}

// some checks a prop and how many of its things a step wants.
func (q *Quest) some(f *faults, at, id string, count int) {
	p, ok := q.Prop(id)
	if !ok {
		f.bad(at+".prop", "there is no prop %q", id)
		return
	}
	f.count(at+".count", count, 1, len(p.Spots))
}

func foes(f *faults, at string, fs []Foe) {
	f.count(at, len(fs), 1, 8)
	for i, e := range fs {
		at := fmt.Sprintf("%s[%d]", at, i+1)
		f.id(at+".kind", e.Kind)
		f.count(at+".count", e.Count, 1, 20)
		if e.Name != "" {
			f.add(text(at+".name", e.Name, maxName))
		}
		if !(e.Tough >= 0 && e.Tough <= maxTough) {
			f.bad(at+".tough", "%v is not from 0 to %d", e.Tough, maxTough)
		}
		if !(e.Barks >= 0 && e.Barks <= maxBarks) {
			f.bad(at+".barks", "%v is not from 0 to %d", e.Barks, maxBarks)
		}
	}
}

func (q *Quest) checkStep(f *faults, at string, s Step) {
	f.add(text(at+".objective", s.Objective, maxObjectiveText))
	f.objective(at+".objective", s.Objective)
	s.checkHome(f, at+".home")
	f.id(at+".icon", s.Icon)
	f.add(text(at+".hints.nudge", s.Hints.Nudge, MaxText))
	f.add(text(at+".hints.show", s.Hints.Show, MaxText))
	f.add(weapon(at+".lend", s.Lend))
	if s.In != "" {
		f.id(at+".in", s.In)
		if s.Kind == KindScene {
			f.bad(at+".in", "a scene step is in its own scene")
		}
	}
	for _, t := range []struct{ at, id string }{{"before", s.Before}, {"after", s.After}} {
		if t.id != "" {
			q.talk(f, at+"."+t.at, t.id)
		}
	}
	if !slices.Contains(Kinds, s.Kind) {
		f.bad(at+".kind", "%q is not one of %v", s.Kind, Kinds)
		return
	}
	for _, k := range []struct {
		kind  string
		there bool
	}{
		{KindTalk, s.Talk != nil}, {KindGo, s.Go != nil}, {KindFind, s.Find != nil}, {KindCarry, s.Carry != nil}, {KindUse, s.Use != nil},
		{KindOrder, s.Order != nil}, {KindMatch, s.Match != nil}, {KindDefeat, s.Defeat != nil}, {KindProtect, s.Protect != nil},
		{KindFollow, s.Follow != nil}, {KindChase, s.Chase != nil}, {KindWearOrHold, s.WearOrHold != nil}, {KindBuild, s.Build != nil},
		{KindChoose, s.Choose != nil}, {KindScene, s.Scene != nil},
	} {
		switch {
		case k.kind == s.Kind && !k.there:
			f.bad(at, "a %s step needs its %q", s.Kind, s.Kind)
			return
		case k.kind != s.Kind && k.there:
			f.bad(at, "a %s step has a %q", s.Kind, k.kind)
		}
	}
	at += "." + s.Kind
	switch s.Kind {
	case KindTalk:
		f.id(at+".who", s.Talk.Who)
		q.talk(f, at+".talk", s.Talk.Talk)
	case KindFind:
		q.some(f, at, s.Find.Prop, s.Find.Count)
	case KindCarry:
		q.some(f, at, s.Carry.Prop, s.Carry.Count)
	case KindUse:
		q.some(f, at, s.Use.Prop, s.Use.Count)
		if s.Use.Calls && (s.Use.Hit != nil || s.Use.Count != 1 || s.In == "" || q.Steps[q.Calls()].ID != s.ID) {
			f.bad(at+".calls", "a lantern that calls is one thing in a set piece, wants no hit, and is there once in a quest")
		}
		if s.Use.Wakes != "" {
			f.id(at+".wakes", s.Use.Wakes)
		}
		if h := s.Use.Hit; h != nil {
			h.check(f, at+".hit")
		}
	case KindOrder:
		q.some(f, at, s.Order.Prop, len(s.Order.Spots))
		p, _ := q.Prop(s.Order.Prop)
		if s.Order.Keeps && s.Order.Back {
			f.bad(at+".back", "a wrong one undoes one, or none (keeps): not both")
		}
		seen := map[int]bool{}
		for i, n := range s.Order.Spots {
			f.count(fmt.Sprintf("%s.spots[%d]", at, i+1), n, 1, len(p.Spots))
			if seen[n] {
				f.bad(at+".spots", "spot %d is there twice", n)
			}
			seen[n] = true
		}
	case KindMatch:
		f.count(at+".pairs", len(s.Match.Pairs), 2, 12)
		seen := map[string]bool{}
		for i, p := range s.Match.Pairs {
			at := fmt.Sprintf("%s.pairs[%d]", at, i+1)
			q.some(f, at, p.Prop, 1)
			if seen[p.Prop] {
				f.bad(at, "%q is there twice", p.Prop)
			}
			seen[p.Prop] = true
		}
	case KindDefeat:
		foes(f, at+".foes", s.Defeat.Foes)
		f.count(at+".dodges", s.Defeat.Dodges, 0, 9)
	case KindProtect:
		f.id(at+".who", s.Protect.Who)
		f.count(at+".waves", len(s.Protect.Waves), 1, 6)
		for i, w := range s.Protect.Waves {
			foes(f, fmt.Sprintf("%s.waves[%d]", at, i+1), w)
		}
	case KindFollow:
		switch {
		case (s.Follow.Who == "") == (s.Follow.Prop == ""):
			f.bad(at, "it needs who or prop, one of them")
		case s.Follow.Prop != "":
			q.some(f, at, s.Follow.Prop, 1)
		default:
			f.id(at+".who", s.Follow.Who)
		}
		f.count(at+".path", len(s.Follow.Path), 1, 32)
	case KindChase:
		f.count(at+".path", len(s.Chase.Path), 2, 32)
		f.count(at+".catches", s.Chase.Catches, 1, 9)
		switch {
		case (s.Chase.Who == "") == (s.Chase.Prop == ""):
			f.bad(at, "it needs who or prop, one of them")
		case s.Chase.Prop != "":
			q.some(f, at, s.Chase.Prop, 1)
		default:
			f.id(at+".who", s.Chase.Who)
		}
	case KindWearOrHold:
		if (s.WearOrHold.Weapon == "") == (s.WearOrHold.Keepsake == "") {
			f.bad(at, "it needs weapon or keepsake, one of them")
		}
		f.add(weapon(at+".weapon", s.WearOrHold.Weapon))
		if s.WearOrHold.Keepsake != "" {
			f.id(at+".keepsake", s.WearOrHold.Keepsake)
		}
	case KindBuild:
		f.count(at+".checks", len(s.Build.Checks), 1, 8)
		for i, c := range s.Build.Checks {
			at := fmt.Sprintf("%s.checks[%d]", at, i+1)
			if !slices.Contains(BuildWhat, c.What) {
				f.bad(at+".what", "%q is not one of %v", c.What, BuildWhat)
			}
			f.count(at+".count", c.Count, 1, maxCount)
			if named := c.What == "blocks" || c.What == "fittings"; named != (len(c.Of) > 0) {
				f.bad(at+".of", "it is for blocks and fittings, which need it")
			}
			for j, id := range c.Of {
				f.id(fmt.Sprintf("%s.of[%d]", at, j+1), id)
			}
		}
	case KindChoose:
		f.id(at+".who", s.Choose.Who)
		if t := q.talk(f, at+".talk", s.Choose.Talk); f.err == nil && len(t.Choices) == 0 {
			f.bad(at+".talk", "%q has no choices", t.ID)
		}
	case KindScene:
		f.id(at+".id", s.Scene.ID)
		if len(s.Scene.Foes) > 0 {
			foes(f, at+".foes", s.Scene.Foes)
		}
		if m := s.Scene.Mends; m != nil {
			if len(s.Scene.Foes) == 0 {
				f.bad(at+".mends", "it is for a scene with foes")
			}
			q.some(f, at+".mends", m.Prop, 1)
			if !(m.Share > 0 && m.Share <= 1) {
				f.bad(at+".mends.share", "%v is not above 0 and at most 1", m.Share)
			}
			if m.Half != "" {
				q.talk(f, at+".mends.half", m.Half)
			}
		}
	}
}

func (h *Hit) check(f *faults, at string) {
	f.add(weapon(at+".weapon", h.Weapon))
	if h.Skill != nil {
		f.count(at+".skill", *h.Skill, 0, MaxHitSkill)
	}
	if !(h.Draw >= 0 && h.Draw <= 1) {
		f.bad(at+".draw", "%v is not from 0 to 1", h.Draw)
	}
}

// places calls do with every place the file has.
func (q *Quest) places(do func(at string, p *Place)) {
	for i := range q.Props {
		for j := range q.Props[i].Spots {
			do(fmt.Sprintf("props[%d].spots[%d].place", i+1, j+1), &q.Props[i].Spots[j].Place)
			if p := q.Props[i].Spots[j].Behind; p != nil {
				do(fmt.Sprintf("props[%d].spots[%d].behind", i+1, j+1), p)
			}
		}
	}
	for i := range q.Steps {
		s, at := &q.Steps[i], fmt.Sprintf("steps[%d]", i+1)
		if s.Marker != nil {
			do(at+".marker", s.Marker)
		}
		if s.Home != nil && s.Home.Marker != nil {
			do(at+".home.marker", s.Home.Marker)
		}
		path := func(at string, ps []Place) {
			for j := range ps {
				do(fmt.Sprintf("%s[%d]", at, j+1), &ps[j])
			}
		}
		path(at+".look", s.Look)
		for j, p := range s.People {
			if p.At != nil {
				do(fmt.Sprintf("%s.people[%d].at", at, j+1), p.At)
			}
		}
		switch {
		case s.Go != nil:
			do(at+".go.to", &s.Go.To)
			path(at+".go.any", s.Go.Any)
			path(at+".go.through", s.Go.Through)
		case s.Carry != nil:
			do(at+".carry.to", &s.Carry.To)
		case s.Match != nil:
			for j := range s.Match.Pairs {
				do(fmt.Sprintf("%s.match.pairs[%d].to", at, j+1), &s.Match.Pairs[j].To)
			}
		case s.Defeat != nil:
			do(at+".defeat.at", &s.Defeat.At)
			path(at+".defeat.also", s.Defeat.Also)
		case s.Protect != nil:
			do(at+".protect.at", &s.Protect.At)
		case s.Follow != nil:
			path(at+".follow.path", s.Follow.Path)
		case s.Chase != nil:
			path(at+".chase.path", s.Chase.Path)
		case s.Scene != nil && s.Scene.At != nil:
			do(at+".scene.at", s.Scene.At)
		}
	}
}

// check checks a place: In somewhere with what that needs, or Near one of
// the cast.
func (p *Place) check(f *faults, at string) {
	if !(p.Within >= 0 && p.Within <= 64) {
		f.bad(at+".within", "%v is not from 0 to 64", p.Within)
	}
	if p.Near != "" {
		f.id(at+".near", p.Near)
		if p.In != "" || p.ID != "" || p.At != nil {
			f.bad(at, "it is near someone, so it has no in, id or at")
		}
		return
	}
	if p.ID != "" {
		f.id(at+".id", p.ID)
	}
	if p.At != nil {
		for _, v := range p.At {
			if !(math.Abs(v) <= 4096) {
				f.bad(at+".at", "%v is too far", v)
			}
		}
	}
	id, point := p.ID != "", p.At != nil
	ok := false
	switch p.In {
	case InKeep:
		ok = id != point
	case InHearth:
		ok = !id
	case InScene, InGrounds:
		ok = !id && point
	case InOwnLand:
		ok = !id && !point
	case InDungeon:
		ok = id && !point
	case InBuild:
		if ok = slices.Contains(buildParts, p.ID); !ok {
			f.bad(at+".id", "%q is not one of %v", p.ID, buildParts)
		}
	default:
		f.bad(at+".in", "%q is not keep, hearth, land, scene, grounds, dungeon or build, and it is near nobody", p.In)
		return
	}
	if !ok {
		f.bad(at, "a place in %q has the wrong one of id and at (docs/quests.md)", p.In)
	}
}
