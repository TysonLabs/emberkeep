package questbot

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/quest"
)

func sample(t *testing.T) *quest.Book {
	t.Helper()
	b, errs := quest.Load(os.DirFS("testdata"), quest.Dir)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	return b
}

// The robot plays nearly every kind of step from what it is told, alone and
// as four, and leaves and comes back in each.
func TestTheRobotPlays(t *testing.T) {
	t.Parallel()
	book := sample(t)
	q := book.Quests[0]
	for _, n := range []int{1, 4} {
		s := newStandIn(t, book, q.ID, n)
		r, err := Play(s, Config{Book: book, Quest: q.ID, Keepers: n, Answer: n, Log: t.Logf})
		if err != nil {
			t.Errorf("%d robots: %v", n, err)
			continue
		}
		t.Logf("%d robots:\n%s", n, r)
		if len(r.Steps) != len(q.Steps) {
			t.Errorf("%d robots: %d steps timed, want %d", n, len(r.Steps), len(q.Steps))
		}
		if r.Left < len(q.Steps) {
			t.Errorf("%d robots: they left %d times, and there are %d steps", n, r.Left, len(q.Steps))
		}
		for _, p := range s.on {
			if e, _ := p.j.Quest(q.ID); !e.Done || len(p.past) != len(q.Steps) || len(e.Choices) != 1 || e.Choices[0] != []string{"soup", "oil"}[n/4] {
				t.Errorf("%d robots: keeper %d ended with %+v after %v", n, p.who, e, p.past)
			}
		}
	}
}

// What a server or a quest does wrong is said, with the step it was on.
func TestTheRobotSeesAFault(t *testing.T) {
	t.Parallel()
	for fail, want := range map[string]string{
		"refuses":    "cannot take",
		"forgets":    "came back to",
		"goes back":  "went back from step",
		"pays twice": "2 rewards came, want 1",
		"no marks":   "on step go: in world 0",
	} {
		t.Run(fail, func(t *testing.T) {
			t.Parallel()
			book := sample(t)
			s := newStandIn(t, book, "robot_day", 1)
			s.fail = fail
			_, err := Play(s, Config{Book: book, Quest: "robot_day", StepSeconds: 30})
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("the robot said %v, want %q", err, want)
			}
			if stuck := fail == "refuses" || fail == "no marks"; stuck != errors.Is(err, ErrStuck) {
				t.Errorf("stuck is %v: %v", !stuck, err)
			}
		})
	}
	if _, err := Play(nil, Config{Book: sample(t), Quest: "nothing"}); err == nil {
		t.Error("a quest that is not there was played")
	}
}
