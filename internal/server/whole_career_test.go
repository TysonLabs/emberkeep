package server

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/questbot"
)

// What quests give beside the dungeons and the Keep (#475).

// toTheTop is the XP a keeper needs from level 1 to 10.
func toTheTop(t *progress.Tuning) (sum int) {
	for _, n := range t.KeeperXP {
		sum += n
	}
	return sum
}

// lateXP is what quests 18 to 25 may give in all, so that the 25 together
// stay at a third of the way to level 10.
const lateXP = 345

// The quests give at most about a third of the XP to level 10. Dungeons and
// the Keep are the main road. Quests 1 to 17 leave room for the last eight,
// and once those are offered they are counted with the others.
func TestQuestsAreNotTheMainRoad(t *testing.T) {
	t.Parallel()
	third := toTheTop(progress.Built()) / 3
	all, first := 0, 0
	for _, q := range quest.Built().Quests {
		all += q.Rewards.XP
		if !slices.Contains(lastEight, q.ID) {
			first += q.Rewards.XP
		}
	}
	if all > third {
		t.Errorf("the quests offered give %d XP: over %d, a third of the XP to level 10", all, third)
	}
	if first+lateXP > third {
		t.Errorf("quests 1 to 17 give %d XP: that leaves less than %d of %d for the last eight", first, lateXP, third)
	}
}

// lastEight are quests 18 to 25.
var lastEight = []string{"playhouse_please", "window_box_wars", "large_chair", "who_took_blankets", "careful_scratches", "the_lullaby", "the_warm_thing", "seat_at_the_table"}

// A keeper who did nothing but quests cannot calm the Nature Elemental: it
// stays the end of the road (#422).
func TestQuestsAloneDoNotBeatTheElemental(t *testing.T) {
	t.Parallel()
	pt := progress.Built()
	c := progress.New()
	c.Unlock(progress.SwordShield)
	c.Hand = progress.SwordShield
	c.Gain(pt, toTheTop(pt)/3)
	if c.Level > 5 {
		t.Errorf("a third of the way in XP makes a keeper of level %d, want 5 at most", c.Level)
	}
	l := loadout{keeper: c.Level, weapon: c.Weapons[c.Hand].Level}
	if got := wholePlay(t, garden, true, wholeKit{fs: []progress.Type{progress.SwordShield}, l: l, limit: 600}); got.won {
		t.Errorf("a keeper with only the quests' levels (%d) calmed the Elemental in %v", l.keeper, got)
	}
}

// aRun is how long a child takes for a solo dungeon, in seconds: the guess
// that the XP of data/progress/progress.json was tuned by.
const aRun = 12 * 60.0

// reading guesses how long a new reader takes for a quest a robot plays in so
// many seconds, as internal/questbot does: three times as long for the doing,
// and the words that come by themselves at 90 a minute.
func reading(q *quest.Quest, robot float64) float64 {
	words := 0
	for _, st := range q.Steps {
		words += len(strings.Fields(st.Objective))
	}
	answers := map[string]bool{}
	for _, k := range q.Talks {
		most := 0
		for _, c := range k.Choices {
			words += len(strings.Fields(c.Text))
			answers[c.Then] = true
			if a, ok := q.Talk(c.Then); ok {
				most = max(most, said(a))
			}
		}
		words += most
	}
	for _, k := range q.Talks {
		if !answers[k.ID] {
			words += said(k)
		}
	}
	return 3*robot + float64(words)/1.5
}

func said(k quest.Talk) (words int) {
	for _, l := range k.Lines {
		if !l.More {
			words += len(strings.Fields(l.Text))
		}
	}
	return words
}

// TestWholeCareer plays the whole game from a new keeper to the feast, one
// alone and four together, and prints how they grow: they
// do every quest in order, and go to a dungeon only when the next one needs a
// level. They play the first weapon of a family each, wear the best they find
// and pick the first of each Twist.
//
//	go test ./internal/server -run TestWholeCareer -v
func TestWholeCareer(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("-short")
	}
	for _, n := range []int{1, 4} {
		t.Run(fmt.Sprint(n), func(t *testing.T) { wholeCareer(t, n) })
	}
}

func wholeCareer(t *testing.T, n int) {
	s, err := New(Config{Seed: 3, Capacity: 4, OpenEnd: true})
	if err != nil {
		t.Fatal(err)
	}
	book, hellos := quest.Built(), questbot.Hellos(n)
	pt, gt := s.tuning(), s.gearTuning()
	total := func(c progress.Character) int {
		sum := c.XP
		for _, x := range pt.KeeperXP[:c.Level-1] {
			sum += x
		}
		return sum
	}
	fromQuests, runs, quests, guess := 0, 0, 0.0, 0.0
	fit := func(i int, p *player) {
		if f := kin[i][0]; p.char.Has(f) {
			s.Handle(p.number, proto.SetWeapon{Family: f})
		}
		for _, o := range p.kit.Pieces {
			if o.Slot == loot.MainHand {
				continue
			}
			k, err := p.kit.Equip(o.ID)
			if err == nil && gt.Might(k, p.char, p.char.Hand, pt).Power() > gt.Might(p.kit, p.char, p.char.Hand, pt).Power() {
				p.kit = k
			}
		}
		for at := range progress.TwistMastery + 1 {
			_ = p.char.PickTwist(pt, p.char.Hand, at, 1)
		}
		s.levelHealth(p)
	}
	dungeon := func() {
		kit := wholeKit{fs: make([]progress.Type, n), limit: 900, miss: 4}
		var bots []*wholeBot
		for i, h := range hellos {
			who, err := s.Join(h)
			if err != nil {
				t.Fatal(err)
			}
			fit(i, s.at(who))
			bots = append(bots, s.wholeMake(s.at(who), i, kit))
		}
		id := "root_cellar"
		switch level := bots[0].p.char.Level; {
		case level >= 6:
			id = "old_tree_hollow"
		case level >= 3:
			id = "glasshouse"
		}
		if got := s.wholeGo(t, id, bots, kit); !got.won {
			t.Fatalf("level %d: %s was %v", bots[0].p.char.Level, id, got)
		}
		runs, guess = runs+1, guess+aRun
		for _, b := range bots {
			s.Handle(b.p.number, proto.DungeonAct{Act: proto.DungeonLeave})
		}
		pass(s, 0.1)
		for _, b := range bots {
			s.Leave(b.p.number)
		}
	}
	var homes [][3]float64 // where each woke up first, by their hearth
	first := func() *player { return s.players[0] }
	low := func() int { // the level of the lowest of them
		return slices.MinFunc(s.players, func(a, b *player) int { return a.char.Level - b.char.Level }).char.Level
	}
	for _, h := range hellos {
		who, err := s.Join(h)
		if err != nil {
			t.Fatal(err)
		}
		homes = append(homes, s.at(who).pos)
		s.Leave(who)
	}
	for _, q := range book.Quests {
		for low() < q.Needs.Level {
			dungeon()
		}
		before := total(first().char)
		for i := range homes { // home first: nobody joins a party in a ward's fight
			s.players[i].pos = homes[i]
		}
		r, err := questbot.Play(s, questbot.Config{Book: book, Quest: q.ID, Keepers: n, Hellos: hellos, Stay: true})
		if err != nil {
			t.Fatalf("%s: %v", q.ID, err)
		}
		p := first()
		quests, guess = quests+r.Seconds, guess+reading(q, r.Seconds)
		fromQuests += q.Rewards.XP
		if got := total(p.char) - before; got < q.Rewards.XP {
			t.Errorf("%s gave %d XP, and its file says %d", q.ID, got, q.Rewards.XP)
		}
		own := 0
		for f := range progress.Types {
			if p.char.Has(f) {
				own++
			}
		}
		if !p.journal.Done(q.ID) {
			t.Fatalf("%s is over, and is not done", q.ID)
		}
		t.Logf("| %s | %d | %d | %d | %d | %d | %d | %d | %d | %d | %s | %s |", q.Name, q.Rewards.XP, fromQuests, total(p.char), p.char.Level, p.char.Weapons[progress.SwordShield].Level, own,
			gt.Might(p.kit, p.char, progress.SwordShield, pt).Power(), len(p.journal.Memories), runs, clock(quests), clock(guess))
	}
	for low() < 10 {
		dungeon()
	}
	p := first()
	t.Logf("level 10 after %d dungeon runs: power %d, about %s, and the quests gave %d of %d XP", runs, gt.Might(p.kit, p.char, progress.SwordShield, pt).Power(), clock(guess), fromQuests, total(p.char))
}
