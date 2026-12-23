package main

import (
	"math"
	"os"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/client"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/server"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// -quest and -quest-step put the keeper on that step before the game joins,
// at the height the step is at, and wrong flags are refused.
func TestStartingOnAQuest(t *testing.T) {
	quests, step, y, welcome := startQuest, startQuestStep, startY, startAtWelcome
	defer func() { startQuest, startQuestStep, startY, startAtWelcome = quests, step, y, welcome }()
	book, errs := quest.Load(os.DirFS("../../internal/questcheck/testdata"), quest.Dir)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	s, err := server.New(server.Config{Seed: 3, Capacity: 1})
	if err != nil {
		t.Fatal(err)
	}
	startQuest, startQuestStep, startY, startAtWelcome = "big_spoon", 3, math.NaN(), true
	h := proto.Hello{Version: proto.Version, Name: "Ann", Key: [32]byte{'a'}}
	if err := skipToQuest(s, h, book); err != nil {
		t.Fatal(err)
	}
	l, err := client.Local(s, h)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range l.Events() {
		switch e := e.(type) {
		case proto.Welcome:
			if e.At[1] != startY || math.Abs(startY-372) > 3 { // the Great Hall's floor: 308 + 64
				t.Errorf("the game starts at height %v, and the keeper is at %v", startY, e.At)
			}
		case proto.Journal:
			if q, ok := e.Journal.Quest("big_spoon"); !ok || q.Step != "ring" {
				t.Errorf("the journal is %+v", e.Journal)
			}
		}
	}
	for _, c := range []struct {
		quest string
		step  int
		join  string
		ok    bool
	}{{"", 1, "", true}, {"", 1, "host", true}, {"", 2, "", false}, {"no_such_quest", 1, "", false}, {"big_spoon", 1, "host", false}} {
		startQuest, startQuestStep = c.quest, c.step
		if err := checkQuestFlags(c.join); (err == nil) != c.ok {
			t.Errorf("%+v: %v", c, err)
		}
	}
}

// F3 shows a place as a quest file says it.
func TestPlaceLine(t *testing.T) {
	l := worldgen.New(3, 1)
	for realm, want := range map[int]string{
		proto.Land:     "in the Keep's numbers: 20.0, 64.0, -40.0",
		proto.Grounds:  "in the grounds: 916.0, 372.0, 856.0",
		proto.Workshop: "",
	} {
		if got := placeLine(l, realm, [3]float64{916, 372, 856}); got != want {
			t.Errorf("world %d: %q, want %q", realm, got, want)
		}
	}
}
