package main

import (
	"github.com/TysonLabs/emberkeep/internal/progress"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// In Build Mode the hands are empty (#270), for the player's own body and
// for another player's; in Fighting Mode both hold the sword and the
// shield. Both rest relaxed, chosen by the weapon held.
func TestBuildModeHandsAreEmpty(t *testing.T) {
	pose.RelaxedFrom(fluidity.TunedRelaxed)
	t.Cleanup(func() { pose.RelaxedFrom(nil) })
	g, _ := comboGame(t)
	sword, shield := arms(&models[g.model], progress.SwordShield)
	if sword == nil || shield == nil {
		t.Fatal("the test needs the sword and the shield")
	}
	g.hear([]proto.Event{proto.Player{Who: 7, Name: "A", Pos: g.player.Pos}})
	for _, c := range []struct {
		mode     mode
		fighting bool
	}{{building, false}, {fighting, true}, {building, false}} {
		g.mode = c.mode
		g.hear([]proto.Event{proto.Stanced{Who: 7, Fighting: c.fighting}})
		g.animate(1.0 / 60)
		own := g.ownBody()
		others := g.crowd(1.0 / 60)
		if len(others) != 1 {
			t.Fatalf("%d other players drawn, want 1", len(others))
		}
		for who, f := range map[string]*figure.Figure{"own": own, "other": others[0]} {
			if c.fighting && (f.Main != sword || f.Off != shield) {
				t.Errorf("fighting, the %s body holds %v and %v, want the sword and the shield", who, f.Main, f.Off)
			}
			if !c.fighting && (f.Main != nil || f.Off != nil) {
				t.Errorf("building, the %s body holds %v and %v, want nothing", who, f.Main, f.Off)
			}
		}
		if got := g.rest(); got != pose.RestRelaxed {
			t.Errorf("the player rests %q, want relaxed", got)
		}
	}
}

// The sword hangs clear of the ground in the relaxed fighting idle and
// through the relaxed run and sprint (#270).
func TestTheHangingSwordClearsTheGround(t *testing.T) {
	pose.RelaxedFrom(fluidity.TunedRelaxed)
	t.Cleanup(func() { pose.RelaxedFrom(nil) })
	g, _ := comboGame(t)
	sword, shield := arms(&models[g.model], progress.SwordShield)
	for _, speed := range []float64{0, 9, 14} {
		var a pose.Animator
		in := pose.Input{Forward: speed, Ground: true, Ready: true, Rest: pose.RestFor(sword.Name)}
		lowest := 10.0
		for i := 0; i < 240; i++ {
			a.Advance(in, 1.0/120)
			if i < 120 {
				continue
			}
			f := &figure.Figure{Model: &models[g.model], Pose: a.Pose(), Main: sword, Off: shield}
			low, tip, ok := f.BladeLine()
			if !ok {
				t.Fatal("no blade")
			}
			lowest = min(lowest, low[1], tip[1])
		}
		// A blade's thickness above the ground at least: a sixteenth.
		if lowest < 1.0/16 {
			t.Errorf("at %v blocks a second the blade comes down to %.3f blocks above the ground", speed, lowest)
		}
	}
}
