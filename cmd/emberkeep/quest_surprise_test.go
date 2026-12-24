package main

import (
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// The egg is the end of the story: no picture, no name and no line of a quest
// that is not done tells of it, in the book or where the next quest waits.
func TestNothingTellsOfTheEgg(t *testing.T) {
	told := func(s string) bool {
		s = strings.ToLower(s)
		return strings.HasPrefix(s, "egg") || strings.Contains(s, " egg") || strings.Contains(s, "_egg") || strings.Contains(s, "dragon")
	}
	const last = "the_warm_thing"
	book := quest.Written()
	for _, q := range book.Quests {
		for what, words := range map[string]string{"picture": q.Picture(false), "name": q.Name, "reward": rewardLine(q.Rewards)} {
			if told(words) {
				t.Errorf("%s: its %s is %q before it is done", q.ID, what, words)
			}
		}
		if q.IconDone != "" && questPainted()[q.IconDone] == nil {
			t.Errorf("%s has no picture %q", q.ID, q.IconDone)
		}
	}
	q := book.Quest(last)
	if !told(q.Picture(true)) {
		t.Errorf("done, its picture is %q", q.Picture(true))
	}
	if !strings.Contains(rewardLine(q.Rewards), "surprise") {
		t.Errorf("it gives %q", rewardLine(q.Rewards))
	}
	// Also while the arms are still shut: the egg shows itself first.
	for i := range q.Steps[:q.Step("tap")] {
		if s := &q.Steps[i]; told(s.Icon) {
			t.Errorf("step %s has the picture %q", s.ID, s.Icon)
		}
	}

	// As it waits to be taken, Pip's line has its picture too.
	var j quest.Journal
	for _, o := range book.Quests {
		if o.ID != last {
			j = j.With(quest.Entry{ID: o.ID, Done: true})
		}
	}
	g, _ := newcomer()
	g.quests.book = book
	g.progress.Character.Level = 30
	g.questHears(proto.Journal{Journal: j})
	g.quests.doneLeft = 0
	if o, ok := g.lineNow(); !ok || o.quest.ID != last || told(o.step.Icon) {
		t.Errorf("the line is %v, %+v", ok, o.step)
	}
}
