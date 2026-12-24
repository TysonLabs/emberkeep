package main

import (
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/audio"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

func TestQuestsAreHeard(t *testing.T) {
	for _, e := range noteSounds {
		if audio.Built().Events[e] == nil {
			t.Errorf("no event %s", e)
		}
	}
	g := keeperOnTheLand(t)
	setNow(g, 100)
	h, frame := listening(t, g)
	now := func() float64 { return g.sclock.server(g.now()) }
	at := g.player.Pos
	prop := func(p string, state int) proto.QuestProp {
		return proto.QuestProp{Quest: "polite_weeds", Prop: p, Spot: 1, State: state, Pos: at}
	}
	g.hear([]proto.Event{proto.Journal{}, prop("cold_brazier", proto.PropHere), prop("hiding_moon", proto.PropHere),
		proto.CastAt{Who: "gardener", Shown: true, Pos: at, At: now()}})
	frame(1.0 / 60)
	if got := h.take(); len(got) != 0 {
		t.Errorf("things that are only there are heard: %v", got)
	}
	for _, c := range []struct {
		say  proto.Event
		want string
	}{
		{proto.QuestNote{Note: proto.NoteQuestTaken, Quest: "small_fire"}, "quests.taken"},
		{proto.QuestNote{Note: proto.NoteQuestCounted, Quest: "small_fire"}, "quests.step_count"},
		{proto.QuestNote{Note: proto.NoteQuestStep, Quest: "small_fire"}, "quests.step_done"},
		{proto.QuestNote{Note: proto.NoteQuestAgain, Quest: "small_fire"}, "quests.note_wrong"},
		{proto.QuestNote{Note: proto.NoteQuestDone, Quest: "small_fire"}, "quests.done"},
		{proto.Journal{Journal: quest.Journal{Memories: []string{"first"}}}, "quests.memory_found"},
		{prop("hiding_moon", proto.PropCarried), "quests.prop_take"},
		{prop("cold_brazier", proto.PropDone), "quests.brazier_lit"},
		{proto.CastAt{Who: "gardener", Shown: true, Awake: true, Pos: at, At: now()}, "quests.giant_wakes"},
	} {
		if n, ok := c.say.(proto.QuestNote); ok {
			n.At = now()
			c.say = n
		}
		h.take()
		g.hear([]proto.Event{c.say})
		frame(1.0 / 60)
		wants(t, h.take(), c.want)
	}
}

// Every sound a quest's thing makes exists, and what the quests light is
// heard to catch.
func TestTheThingsOfQuestsHaveSounds(t *testing.T) {
	for _, p := range propSounds {
		if audio.Built().Events[p.event] == nil {
			t.Errorf("no event %s", p.event)
		}
		used := false
		for _, q := range quest.Built().Quests {
			for _, o := range q.Props {
				used = used || propSound(o.Model) == p.event
			}
		}
		if !used {
			t.Errorf("no quest has a thing named %s", p.model)
		}
	}
}

// A talk opens, goes on for an answer without closing between, and closes;
// then the end of the quest shows what it gave.
func TestATalkIsHeard(t *testing.T) {
	g := keeperOnTheLand(t)
	setNow(g, 100)
	h, frame := listening(t, g)
	step := func() []string {
		frame(1.0 / 60)
		return h.take()
	}
	b := quest.Built()
	var q *quest.Quest
	var talk quest.Talk
	for _, o := range b.Quests {
		for _, k := range o.Talks {
			if len(k.Choices) > 0 && len(k.Lines) == 1 {
				q, talk = o, k
			}
		}
	}
	if q == nil {
		t.Fatal("no quest has a talk with one line and answers")
	}
	g.openTalk(proto.TalkOpened{Quest: q.ID, Talk: talk.ID, Who: "pip"})
	if !g.talkOpen() {
		t.Fatal("the talk does not open")
	}
	wants(t, step(), "menus.open")
	g.quests.talk.age = 1
	g.pressTalk(questKey{answer: 1})
	got := step()
	wants(t, got, "menus.confirm")
	if slices.Contains(got, "menus.close") {
		t.Errorf("an answer closes the talk: %v", got)
	}
	for range 80 {
		frame(1.0 / 60)
	}
	h.take()
	g.openTalk(proto.TalkOpened{Quest: q.ID, Talk: talk.ID, Who: "pip"})
	wants(t, step(), "menus.open")
	g.quests.talk.age = 1
	g.skipTalk()
	wants(t, step(), "menus.close")
	g.quests.rewards = []proto.QuestReward{{Quest: q.ID, Type: progress.Bow, Piece: 4}}
	wants(t, step(), "quests.keepsake")

	// Pip's own talk goes from picture to picture.
	g.quests.rewards = nil
	step()
	g.openWake(wakeHello)
	step()
	g.quests.talk.age = 1
	g.pressTalk(questKey{answer: 1})
	wants(t, step(), "menus.confirm")
}

// Every charm that says it makes a sound does, where its keeper is.
func TestCharmsAreHeard(t *testing.T) {
	g := keeperOnTheLand(t)
	setNow(g, 100)
	h, frame := listening(t, g)
	heard := 0
	for _, id := range []string{"borrowed_boo", "lullaby", "captains_whistle"} {
		k, ok := gear.KeepsakeOf(id)
		if !ok {
			t.Fatal(id)
		}
		for _, f := range k.Effects {
			if f.Cue == "" {
				continue
			}
			heard++
			now := g.sclock.server(g.now())
			g.hear([]proto.Event{proto.CharmUsed{Who: me, Keepsake: id, At: g.player.Pos, From: now, Until: now + 5}})
			frame(1.0 / 60)
			if charmSounds[f.Cue].event == "" {
				t.Errorf("%s has no sound", f.Cue)
				continue
			}
			wants(t, h.take(), charmSounds[f.Cue].event)
		}
	}
	if heard != len(charmSounds) {
		t.Errorf("%d charms make a sound, and %d sounds are for one", heard, len(charmSounds))
	}
}
