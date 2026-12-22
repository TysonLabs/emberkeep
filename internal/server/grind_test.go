package server

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// gainsOf gives the Progress events with XP among events.
func gainsOf(events []proto.Event) (out []proto.Progress) {
	for _, ev := range events {
		if e, ok := ev.(proto.Progress); ok && e.XP > 0 {
			out = append(out, e)
		}
	}
	return out
}

// Each gain of XP in a dungeon says what gave it and where (#367 part 4):
// each foe at its feet, the chest at the chest, the clear and the day's
// first clear at the keeper.
func TestXPSaysWhatGaveItAndWhere(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	r := goDungeon(t, s, ann.who, "root_cellar")
	p := s.at(ann.who)
	pass(s, dungeonBanner+sparCue+0.1)
	s.Events(ann.who)
	foe := r.foes[0]
	at := foe.pos
	s.hurt(p, foe, foe.health, s.now)
	s.defeat(foe, s.now)
	gains := gainsOf(s.Events(ann.who))
	if len(gains) != 1 || gains[0].For != proto.XPEnemy || gains[0].At != at {
		t.Fatalf("a foe beaten at %v gave %+v", at, gains)
	}
	var chest [3]float64
	for _, pr := range r.delve.props {
		if pr.Kind == dungeon.Chest {
			chest = pr.Pos
		}
	}
	clearRun(t, s, r, ann.who)
	a := s.tuning().Awards
	seen := map[proto.XPFor]int{}
	for _, g := range gainsOf(s.Events(ann.who)) {
		seen[g.For]++
		switch g.For {
		case proto.XPChest:
			if g.At != chest || g.XP != a.Chest {
				t.Errorf("the chest gave %+v, at %v", g, chest)
			}
		case proto.XPClear, proto.XPDaily:
			if g.At != p.pos {
				t.Errorf("%+v is not at Ann's feet %v", g, p.pos)
			}
		}
	}
	if seen[proto.XPChest] != 1 || seen[proto.XPClear] != 1 || seen[proto.XPDaily] != 1 || seen[proto.XPEnemy] == 0 {
		t.Errorf("gains by what gave them: %v", seen)
	}
}

// The first clear of each dungeon on a day gives more XP, once a day per
// keeper; the next day it does again (#367 part 4).
func TestTheFirstClearOfTheDayGivesMore(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	day := int64(20000)
	s.clock = func() int64 { return day }
	ann := join(t, s, "Ann")
	p := s.at(ann.who)
	a := s.tuning().Awards
	daily := func() int {
		n := 0
		for _, g := range gainsOf(s.Events(ann.who)) {
			if g.For == proto.XPDaily {
				if g.XP != a.DailyFirstClear {
					t.Errorf("the day's first clear gave %d, want %d", g.XP, a.DailyFirstClear)
				}
				n++
			}
		}
		return n
	}
	r := goDungeon(t, s, ann.who, "root_cellar")
	s.Events(ann.who)
	clearRun(t, s, r, ann.who)
	if n := daily(); n != 1 || p.deeds.Day != day || !p.deeds.HasCleared("root_cellar") {
		t.Fatalf("the first clear: %d bonuses, deeds %+v", n, p.deeds)
	}
	s.Handle(ann.who, proto.DungeonAct{Act: proto.DungeonAgain})
	r = s.runOf(p)
	s.Events(ann.who)
	clearRun(t, s, r, ann.who)
	if n := daily(); n != 0 {
		t.Fatalf("a second clear the same day gave %d bonuses", n)
	}
	foes := 0
	for _, room := range r.delve.d.Rooms {
		foes += room.Count()
	}
	if h := r.delve.hauls[p]; h == nil || h.xp != foes*a.Enemy+a.Chest+a.DungeonClear {
		t.Errorf("the second haul %+v, want %d XP", h, foes*a.Enemy+a.Chest+a.DungeonClear)
	}
	day++
	s.Handle(ann.who, proto.DungeonAct{Act: proto.DungeonAgain})
	r = s.runOf(p)
	s.Events(ann.who)
	s.dirty = false
	clearRun(t, s, r, ann.who)
	if n := daily(); n != 1 || p.deeds.Day != day || !s.dirty {
		t.Errorf("the next day: %d bonuses, deeds %+v, dirty %v", n, p.deeds, s.dirty)
	}
}

// The day's clears and the end boss's Ember-Forged count are saved with
// the world (#367 part 4): a reloaded keeper gets no second first clear
// that day, and keeps their count.
func TestTheDaysClearsAndThePityAreSaved(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	s.clock = func() int64 { return 20000 }
	ann := join(t, s, "Ann")
	r := goDungeon(t, s, ann.who, "root_cellar")
	clearRun(t, s, r, ann.who)
	s.at(ann.who).kit.EndBossDry = 5
	s.Leave(ann.who)
	loaded := saveAndLoad(t, s)
	got := loaded.players[0]
	if got.deeds.Day != 20000 || len(got.deeds.Today) != 1 || got.deeds.Today[0] != "root_cellar" {
		t.Errorf("deeds loaded as %+v", got.deeds)
	}
	if got.kit.EndBossDry != 5 {
		t.Errorf("the count loaded as %d", got.kit.EndBossDry)
	}
	if _, first := got.deeds.FirstToday("root_cellar", 20000); first {
		t.Error("a reloaded keeper's clear today was a first again")
	}
}
