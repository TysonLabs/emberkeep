package quest

import (
	"slices"
	"strings"
	"testing"
)

func said(f *faults) string {
	if f.err == nil {
		return ""
	}
	return f.err.Error()
}

func TestWhenItHolds(t *testing.T) {
	j := Journal{Quests: []Entry{{ID: "last_brick", Step: "a"}, {ID: "one_boot", Done: true, Choices: []string{"shy"}}}, Met: []string{"mason"}}
	for _, c := range []struct {
		when *When
		want bool
	}{
		{nil, true},
		{&When{Done: "one_boot"}, true},
		{&When{Done: "last_brick"}, false},
		{&When{NotDone: "one_boot"}, false},
		{&When{NotDone: "last_brick"}, true},
		{&When{Awake: "mason"}, true},
		{&When{Awake: "cook"}, false},
		{&When{Answer: "shy", Of: "one_boot"}, true},
		{&When{Answer: "bold", Of: "one_boot"}, false},
		{&When{Answer: "shy", Of: "last_brick"}, false},
		{&When{Done: "one_boot", Awake: "cook"}, false},
	} {
		if got := c.when.Holds(j); got != c.want {
			t.Errorf("%+v is %t", c.when, got)
		}
	}
}

// Who did One Boot has no brazier to light, and who did not has: at the
// start of the quest, and when it was done meanwhile.
func TestAStepThatIsNotForAKeeperIsPassed(t *testing.T) {
	b := Written()
	q := b.Quest("who_took_blankets")
	did := Journal{Quests: []Entry{{ID: "one_boot", Done: true}}}
	if e := q.Pass(q.Start(), Journal{}); e.Step != "brazier" {
		t.Errorf("who did not wake him starts at %q", e.Step)
	}
	if e := q.Pass(q.Start(), did); e.Step != "forty" || e.Done {
		t.Errorf("who woke him starts at %q", e.Step)
	}
	j := b.Mend(did.With(Entry{ID: q.ID, Step: "brazier"}))
	if e, _ := j.Quest(q.ID); e.Step != "forty" {
		t.Errorf("who woke him meanwhile is at %q", e.Step)
	}
}

func TestATalkIsWithoutTheLinesOfOthers(t *testing.T) {
	talk, _ := Written().Quest("the_warm_thing").Talk("think_shy")
	shy := Journal{Quests: []Entry{{ID: "small_fire", Done: true, Choices: []string{"shy"}}}}
	if n, all := len(talk.For(Journal{}).Lines), len(talk.For(shy).Lines); n != 1 || all != 2 || len(talk.Lines) != 2 {
		t.Errorf("who was not asked hears %d lines, and who said it %d", n, all)
	}
	s := &Step{Says: []Say{{Talk: "a", On: OnWrong, When: &When{Done: "small_fire"}}, {Talk: "b", On: OnWrong}}}
	if a, b := s.For(shy).SaysAt(Did{}, 0, 0, Again), s.For(Journal{}).SaysAt(Did{}, 0, 0, Again); a != "a" || b != "b" || len(s.Says) != 2 {
		t.Errorf("they hear %q and %q", a, b)
	}
}

func TestAWhenIsChecked(t *testing.T) {
	line := func(w *When) Quest {
		return Quest{Talks: []Talk{{ID: "a", Lines: []Line{{Who: "pip", Text: "Oh."}, {Who: "pip", Text: "Ah.", When: w}}}}}
	}
	step := func(any string) Quest {
		return Quest{Steps: []Step{{ID: "a", AnyOrder: any, When: &When{Done: "b"}}, {ID: "b", AnyOrder: any}}}
	}
	last, all, group := step(""), line(&When{Done: "b"}), step("both")
	last.Steps = last.Steps[:1]
	all.Talks[0].Lines = all.Talks[0].Lines[1:]
	for name, c := range map[string]struct {
		q    Quest
		want string
	}{
		"fine":              {line(&When{Awake: "mason"}), ""},
		"a step":            {step(""), ""},
		"nothing":           {line(&When{}), "says nothing"},
		"no id":             {line(&When{Done: "B!"}), "id"},
		"an answer of none": {line(&When{Answer: "shy"}), "go together"},
		"every line":        {all, "hear nothing"},
		"the last step":     {last, "last step"},
		"one of a group":    {group, "group"},
	} {
		f := &faults{}
		c.q.checkWhens(f)
		got := said(f)
		if c.want == "" && got != "" || !strings.Contains(got, c.want) {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
	b := &Book{Quests: []*Quest{{ID: "small_fire", Talks: []Talk{{ID: "a", Choices: []Choice{{ID: "shy"}}}}}}}
	for _, c := range []struct {
		when When
		bad  int
	}{{When{Done: "small_fire"}, 0}, {When{NotDone: "big_fire"}, 1}, {When{Answer: "shy", Of: "small_fire"}, 0}, {When{Answer: "bold", Of: "small_fire"}, 1}} {
		q, n := line(&c.when), 0
		b.checkWhens(&q, func(string, ...any) { n++ })
		if n != c.bad {
			t.Errorf("%+v: %d faults, want %d", c.when, n, c.bad)
		}
	}
}

// What the quests of 2.5 need more is asked of a file, and what makes no
// sense is refused. The engine does it all.
func TestThePartsOfTwoFive(t *testing.T) {
	at := &Place{In: InHearth, At: &[3]float64{1, 0, 1}}
	part := &Place{In: InBuild, ID: "door"}
	room := Step{Build: &Build{Checks: []BuildCheck{{What: CheckWayIn, Count: 4}}}}
	lamps := Prop{ID: "lamp", Spots: []Spot{{}, {}}}
	for name, c := range map[string]struct {
		q    Quest
		want string
	}{
		"six flowers":        {Quest{Steps: []Step{{Build: &Build{Checks: []BuildCheck{{What: CheckFlowers, Count: 6}}, Counts: true}}}}, ""},
		"two that count":     {Quest{Steps: []Step{{Build: &Build{Checks: make([]BuildCheck, 2), Counts: true}}}}, "one check"},
		"nothing to count":   {Quest{Steps: []Step{{Build: &Build{Counts: true}}}}, "one check"},
		"a scene at a door":  {Quest{Steps: []Step{room, {Scene: &Scene{ID: "a", At: part, Seconds: 9}}}}, ""},
		"a door of nothing":  {Quest{Steps: []Step{{Scene: &Scene{ID: "a", At: part}}}}, "no step before"},
		"a fight in a scene": {Quest{Steps: []Step{{Scene: &Scene{ID: "a", At: at, Foes: make([]Foe, 1)}}}}, "set piece"},
		"a film of an hour":  {Quest{Steps: []Step{{Scene: &Scene{ID: "a", Seconds: 3600}}}}, "120"},
		"a huge child":       {Quest{Steps: []Step{{People: []Person{{Who: "pip", Size: 9}}}}}, "to 4"},
		"lamps":              {Quest{Props: []Prop{lamps}, Steps: []Step{{Go: &Go{Through: make([]Place, 1), Lights: "lamp", Back: true}, Says: []Say{{On: OnSlip}}}}}, ""},
		"a lamp too few":     {Quest{Props: []Prop{lamps}, Steps: []Step{{Go: &Go{Through: make([]Place, 2), Lights: "lamp"}}}}, "lights"},
		"a slip nowhere":     {Quest{Steps: []Step{{Go: &Go{}, Says: []Say{{On: OnSlip}}}}}, "slip"},
		"a loud tiptoe":      {Quest{Steps: []Step{{Go: &Go{Quiet: true, Jumps: 2}}}}, "tiptoe"},
	} {
		f := &faults{}
		for i := range c.q.Steps {
			c.q.checkBuilds(f, "steps", i)
			c.q.checkTrail(f, "steps", &c.q.Steps[i])
			c.q.checkFeast(f, "steps", &c.q.Steps[i])
		}
		got := said(f)
		if c.want == "" && got != "" || !strings.Contains(got, c.want) {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
		if l := c.q.Lacks(); c.want == "" && len(l) != 0 {
			t.Errorf("%s: the engine does this now, and it is said to lack %v", name, l)
		}
	}
}

// Where a build is stays in the journal when its quest is done, and a journal
// of form 2 has none.
func TestTheJournalKnowsWhereABuildIs(t *testing.T) {
	j := Journal{Quests: []Entry{{ID: "playhouse_please", Done: true, At: [3]int{1700, 260, 41}}}}
	back, _, err := ReadJournal(j.Append(nil))
	if err != nil || len(back.Quests) != 1 || back.Quests[0].At != j.Quests[0].At {
		t.Errorf("%+v came back, %v", back.Quests, err)
	}
	if !slices.Contains(BuildWhat, CheckBack) {
		t.Error("a giant's back is no check")
	}
}
