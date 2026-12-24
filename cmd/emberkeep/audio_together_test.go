package main

import (
	"fmt"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/audio"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/echo"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Every mix and every Echo has a sound of its own, and every sound of these
// families is one that the director may play.
func TestEveryMixAndEchoHasASound(t *testing.T) {
	want := map[string]bool{"codex.found": true, "codex.page": true, "echoes.learned": true}
	for _, m := range combat.BuiltMixes() {
		want["mixes."+m.ID] = true
	}
	for i := range echo.Built().Echoes {
		want["echoes."+echo.Built().Echoes[i].ID] = true
	}
	for i := range 3 {
		want[fmt.Sprintf("echoes.leaf_%d", i+1)] = true
	}
	for i := range lanternPanes {
		want[fmt.Sprintf("old_keeper.pane_%d", i+1)] = true
	}
	for _, n := range []string{"lantern_full", "call", "friend_joins", "arrives", "part_comes", "shield", "aims", "great_arrow", "bang", "twang", "thump", "light", "light_loop", "leaves", "part_goes"} {
		want["old_keeper."+n] = true
	}
	for n := range want {
		if audio.Built().Events[n] == nil {
			t.Errorf("no event %s", n)
		}
	}
	for n := range audio.Built().Events {
		for _, f := range []string{"mixes.", "echoes.", "old_keeper.", "codex."} {
			if len(n) > len(f) && n[:len(f)] == f && !want[n] {
				t.Errorf("nothing plays %s", n)
			}
		}
	}
}

func heardOnly(t *testing.T, h *heardList, what string, want ...string) {
	t.Helper()
	if got := h.take(); !slices.Equal(got, want) {
		t.Errorf("%s: heard %v, not %v", what, got, want)
	}
}

// A mix is heard once, a little softer when it is somebody else's, and not
// when it is long gone.
func TestAMixIsHeard(t *testing.T) {
	g := fighter()
	h, _ := listening(t, g)
	now := g.sclock.server(g.now())
	g.hear([]proto.Event{proto.Mixed{Mix: "smoke_ring", Who: me, With: 2, Pos: g.player.Pos, At: now}})
	if len(h.cues) != 1 || h.cues[0].Gain != 1 {
		t.Errorf("cues %+v", h.cues)
	}
	heardOnly(t, h, "my mix", "mixes.smoke_ring")
	g.hear([]proto.Event{proto.Mixed{Mix: "puddle_jump", Who: 3, With: 2, Pos: g.player.Pos, At: now}})
	if len(h.cues) != 1 || h.cues[0].Gain != friendsMix {
		t.Errorf("cues %+v", h.cues)
	}
	h.take()
	g.hear([]proto.Event{proto.Mixed{Mix: "smoke_ring", Who: 2, With: 2, Pos: g.player.Pos, At: now - 3}, proto.Mixed{Mix: "soup", Who: 2, With: 2, At: now}})
	heardOnly(t, h, "an old one and an unknown one")
}

// The panes ring as they light, the way up, and not for who comes to a
// lantern that has them lit.
func TestThePanesRing(t *testing.T) {
	g := fighter()
	h, frame := listening(t, g)
	light := func(full float64) { g.hear([]proto.Event{proto.Lantern{Full: full, At: g.sclock.server(g.now())}}) }
	light(0.6)
	heardOnly(t, h, "coming to one that is half full")
	light(0.7)
	heardOnly(t, h, "between two panes")
	light(0.76)
	heardOnly(t, h, "the third", "old_keeper.pane_3")
	light(1)
	heardOnly(t, h, "the last", "old_keeper.pane_4", "old_keeper.lantern_full")
	light(0)
	heardOnly(t, h, "empty again")

	// A lesson's first pane comes with no word before it.
	g = fighter()
	h, frame = listening(t, g)
	for range 20 {
		frame(0.1)
	}
	h.take()
	light(0.25)
	heardOnly(t, h, "the first", "old_keeper.pane_1")
}

// The call, each friend who joins it once, and the Old Keeper from his
// coming to his goodnight. Who comes in the middle hears only what is next.
func TestTheOldKeeperIsHeard(t *testing.T) {
	g := fighter()
	g.others = map[int]*other{2: {}}
	h, frame := listening(t, g)
	now := func() float64 { return g.sclock.server(g.now()) }
	key := func(who int, until float64) proto.KeyHeld {
		return proto.KeyHeld{Who: who, On: true, From: now(), Until: until, At: now()}
	}
	g.hear([]proto.Event{key(me, now()+8)})
	heardOnly(t, h, "the call", "old_keeper.call")
	g.hear([]proto.Event{key(2, now()+8)})
	heardOnly(t, h, "a friend", "old_keeper.friend_joins")
	g.hear([]proto.Event{key(me, 0), key(2, 0)})
	heardOnly(t, h, "nobody waits any more")

	at := g.player.Pos
	giant := func(phase int, secs float64) proto.OldKeeper {
		return proto.OldKeeper{Phase: phase, Parts: [progress.Families]int{1, 1, 1, 1}, Pos: at, Aim: at, From: now(), Until: now() + secs}
	}
	comes := giant(proto.OldKeeperComes, 2.4)
	g.hear([]proto.Event{comes})
	heardOnly(t, h, "he comes", "old_keeper.arrives")
	comes.Parts[0]++
	g.hear([]proto.Event{comes}) // a late friend's part
	heardOnly(t, h, "told again")
	g.hear([]proto.Event{
		giant(proto.OldKeeperMove, 2.2),
		proto.Laid{ID: 9, What: proto.LaidWall, Skill: giantSkill, Pos: at, From: now(), Until: now() + 6},
		proto.Spot{Skill: giantSkill, At: at, Radius: 6, From: now(), Until: now() + 6, Patch: true, Heal: true},
	})
	heardOnly(t, h, "his move", "old_keeper.aims", "old_keeper.light", "old_keeper.shield")
	frame(0.1)
	if h.loops["old keeper's light"] != "old_keeper.light_loop" {
		t.Errorf("his light: %v", h.loops)
	}
	h.take()
	g.hear([]proto.Event{giant(proto.OldKeeperStays, 3.4)})
	heardOnly(t, h, "the great arrow", "old_keeper.great_arrow")
	leaves := giant(proto.OldKeeperLeaves, 4)
	g.hear([]proto.Event{leaves})
	heardOnly(t, h, "goodnight", "old_keeper.leaves")

	// One part alone does its own thing.
	for f, want := range [progress.Families]string{"old_keeper.bang", "old_keeper.twang", "old_keeper.thump", ""} {
		g.giant = giantSeen{}
		e := giant(proto.OldKeeperStays, 4)
		e.Alone, e.Parts = true, [progress.Families]int{}
		e.Parts[f] = 1
		g.hear([]proto.Event{e})
		if got := h.take(); want == "" && len(got) != 0 || want != "" && (len(got) == 0 || got[0] != want) {
			t.Errorf("part %d: %v", f, got)
		}
	}

	// Somebody who comes now is told how far he is, and hears none of it.
	g = fighter()
	h, frame = listening(t, g)
	leaves.From = now() - 1
	g.hear([]proto.Event{leaves})
	heardOnly(t, h, "coming in the middle")
	g.snd.forget()
	leaves.From = now()
	g.hear([]proto.Event{leaves})
	heardOnly(t, h, "told on the way in")
	_ = frame
}

// An Echo is heard at its funny moment, by everyone near, and not when it is
// given up before.
func TestAnEchoIsHeardOnItsBeat(t *testing.T) {
	for i := range echo.Built().Echoes {
		do := &echo.Built().Echoes[i]
		g := fighter()
		g.others = map[int]*other{2: {}}
		h, frame := listening(t, g)
		start := g.sclock.server(g.now())
		g.hear([]proto.Event{proto.Emoted{Who: 2, Echo: do.ID, At: start}})
		heard := -1.0
		for g.sclock.server(g.now()) < start+do.Seconds+0.5 {
			frame(1.0 / 60)
			if got := h.take(); slices.Contains(got, "echoes."+do.ID) {
				if heard >= 0 {
					t.Errorf("%s is heard twice", do.ID)
				}
				heard = g.sclock.server(g.now()) - start
			}
		}
		if heard < do.Pop() || heard > do.Pop()+0.05 {
			t.Errorf("%s is heard at %.2f s, not at %.2f", do.ID, heard, do.Pop())
		}
		g.hear([]proto.Event{proto.Emoted{Who: 2, Echo: do.ID, At: g.sclock.server(g.now())}})
		frame(0.1)
		g.hear([]proto.Event{proto.Emoted{Who: 2, At: g.sclock.server(g.now())}})
		h.take()
		for range 40 {
			frame(0.1)
		}
		if got := h.take(); slices.Contains(got, "echoes."+do.ID) {
			t.Errorf("%s was given up, and is heard", do.ID)
		}
	}
}

// A leaf rings a step higher than the one before; an Echo, a mix and a page
// are heard as they are new, and what the server knew before is silent.
func TestTheCodexIsHeard(t *testing.T) {
	g := fighter()
	h, frame := listening(t, g)
	note := func(what int, entry string, leaves int) {
		g.hear([]proto.Event{proto.CodexNote{What: what, Entry: entry, Leaves: leaves, At: g.sclock.server(g.now())}})
	}
	for i := range 3 {
		note(proto.CodexLeaf, "mud_pie", i+1)
		heardOnly(t, h, "a leaf", fmt.Sprintf("echoes.leaf_%d", i+1))
	}
	note(proto.CodexLeaf, "mud_pie", 0)
	heardOnly(t, h, "the leaves go out")
	note(proto.CodexFound, "mud_pie", 0)
	heardOnly(t, h, "learned", "echoes.learned")
	note(proto.CodexFound, "mud_pie", 0)
	heardOnly(t, h, "known")
	note(proto.CodexFound, "golden_arrow", 0)
	heardOnly(t, h, "a new mix", "codex.found")

	g.hear([]proto.Event{proto.Codex{}})
	g.found["block_stone"] = true
	frame(0.1)
	if got := h.take(); slices.Contains(got, "codex.page") {
		t.Errorf("what the server knew is news: %v", got)
	}
	g.found["block_sand"] = true
	frame(0.1)
	wants(t, h.take(), "codex.page")
}
