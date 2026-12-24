package server

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The lesson about rolling is about rolling: a sproutling beaten does not
// count, it comes again, and getting out of the orange shape twice is all of
// it. After the answer was shown, beating them does as well.
func TestTheRollLessonCountsDodges(t *testing.T) {
	t.Parallel()
	s, err := New(Config{Seed: 7, Capacity: 1})
	if err != nil {
		t.Fatal(err)
	}
	b := s.questBook()
	r := newRobot(t, s, "Ann")
	s.Leave(r.who)
	if _, err := s.SkipToStep(r.who, b, "small_fire", b.Quest("small_fire").Step("roll")+1); err != nil {
		t.Fatal(err)
	}
	r.enter(s)
	p := r.p()
	for i := 0; i < 200 && len(r.things) == 0; i++ {
		r.play()
		s.Tick(0.1)
		r.hear()
	}
	if len(r.things) == 0 {
		t.Fatal("no sproutling came")
	}
	count := func() int { e, _ := p.journal.Quest("small_fire"); return e.Count }
	r.beat()
	if r.stepIn("small_fire") != "roll" || count() != 0 {
		t.Fatalf("beating them counts: %d on %s", count(), r.stepIn("small_fire"))
	}
	for i := 0; i < 100 && len(r.things) == 0; i++ {
		s.Tick(0.1)
		r.hear()
	}
	if len(r.things) == 0 {
		t.Fatal("they do not come again")
	}
	// In the shape as it starts, out of it as it lands.
	for i := 0; i < 600 && r.stepIn("small_fire") == "roll"; i++ {
		s.Tick(0.1)
		for _, e := range s.Events(r.who) {
			switch e := e.(type) {
			case proto.WindUp:
				at := e.At
				at[0] += e.Radius + e.Length + 2
				r.walk(at)
			case proto.Journal:
				r.journal = e.Journal
			}
		}
	}
	if r.stepIn("small_fire") != "last" {
		t.Fatalf("two dodges did not do it: %d on %s, %d dodged", count(), r.stepIn("small_fire"), p.dodges)
	}
}

// Nobody is stuck on it: once the answer was shown, beaten ones count.
func TestTheRollLessonIsNeverStuck(t *testing.T) {
	t.Parallel()
	s, err := New(Config{Seed: 7, Capacity: 1})
	if err != nil {
		t.Fatal(err)
	}
	b := s.questBook()
	r := newRobot(t, s, "Ann")
	s.Leave(r.who)
	if _, err := s.SkipToStep(r.who, b, "small_fire", b.Quest("small_fire").Step("roll")+1); err != nil {
		t.Fatal(err)
	}
	r.enter(s)
	for i := 0; i < 400 && r.stepIn("small_fire") == "roll"; i++ {
		r.p().q.helped = r.p().q.key != ""
		r.play()
		s.Tick(0.1)
		r.hear()
	}
	if r.stepIn("small_fire") == "roll" {
		t.Error("beaten sproutlings never count")
	}
}

// stepIn gives the step of a quest a robot is on, by its journal.
func (r *robot) stepIn(id string) string {
	e, _ := r.journal.Quest(id)
	return e.Step
}
