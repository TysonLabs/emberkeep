package quest

import (
	"os"
	"testing"
)

func TestBeforeAndSettle(t *testing.T) {
	needs := func(id string, ids ...string) *Quest { return &Quest{ID: id, Needs: Needs{Quests: ids}} }
	b := &Book{Quests: []*Quest{needs("d", "c", "b"), needs("c", "a"), needs("b", "a"), needs("a")}}
	var ids string
	for _, q := range b.Before(b.Quest("d")) {
		ids += q.ID
	}
	if ids != "acb" {
		t.Errorf("before d come %q, want acb: each once, after what it needs", ids)
	}
	home := &Place{In: InHearth, Within: 3}
	c := &Cast{Members: []Member{{ID: "pip", Place: home}, {ID: "cook", Place: &Place{Near: "pip"}}, {ID: "lost"},
		{ID: "x", Place: &Place{Near: "y"}}, {ID: "y", Place: &Place{Near: "x"}}}}
	if p, ok := c.Settle(Place{Near: "cook"}); !ok || p.In != InHearth || p.Within != 3 {
		t.Errorf("near the Cook is %+v %v", p, ok)
	}
	if p, _ := c.Settle(Place{Near: "cook", Within: 9}); p.Within != 9 {
		t.Errorf("within 9 of the Cook is within %v", p.Within)
	}
	for _, who := range []string{"lost", "nobody", "x"} {
		if p, ok := c.Settle(Place{Near: who}); ok {
			t.Errorf("near %s is %+v", who, p)
		}
	}
}

// Every kind of step says where it starts, but the two that have no place.
func TestWhereAStepStarts(t *testing.T) {
	b, errs := Load(os.DirFS("testdata"), Dir)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	q := b.Quest("every_kind")
	for i, s := range q.Steps {
		p, ok := q.StartsAt(i)
		if want := s.Kind != KindWearOrHold && s.Kind != KindScene; ok != want {
			t.Errorf("a %s step starts at %+v, %v", s.Kind, p, ok)
		}
	}
	if p, _ := q.StartsAt(q.Step("s_carry")); p.ID != "herb_nook" {
		t.Errorf("the carry step starts at %+v, want the first lantern", p)
	}
}
