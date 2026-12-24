package main

import (
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/pose"
)

// posedRow gives the place of a row of the panel by its name.
func posedRow(t *testing.T, v *viewer, name string) int {
	t.Helper()
	for i, r := range v.posed.rows() {
		if r.name() == name {
			return i
		}
	}
	t.Fatalf("no row %q", name)
	return -1
}

func TestFirstPersonKeysArePosedAndKeyedApart(t *testing.T) {
	v := posingSlash(t, 0.18) // between first-person keys
	own := append([]pose.Key(nil), pose.Slash.Keys...)
	fpKeys := len(pose.Slash.FP)
	v.toggleTrack()
	if !v.posed.fp || v.view != bothView {
		t.Fatalf("Tab: first-person keys %v, view %d", v.posed.fp, v.view)
	}
	rows := v.posed.rows()
	for _, r := range rows {
		if r.j >= 0 && joints[r.j].of.Leg {
			t.Errorf("%s, a leg, is a row in first person", r.name())
		}
	}
	if got := len(rows) - len(placeRows); got != 36 || len(placeRows) != 14 {
		t.Errorf("%d joint rows and %d placement rows, want 36 and 14", got, len(placeRows))
	}
	fwd := rows[posedRow(t, v, "R forward")]
	elbow := rows[posedRow(t, v, "ElbowR")]
	fwd.set(&v.posed.pose, &v.posed.off, 0.4)
	elbow.set(&v.posed.pose, &v.posed.off, 33)
	v.keyPose()
	if v.ed.noteBad {
		t.Fatalf("refused: %s", v.ed.note)
	}
	if len(pose.Slash.FP) != fpKeys+1 {
		t.Fatalf("%d first-person keys, want %d", len(pose.Slash.FP), fpKeys+1)
	}
	if !reflect.DeepEqual(pose.Slash.Keys, own) {
		t.Error("keying first person changed the clip's own keys")
	}
	p, off := v.anim.FirstPerson()
	if got := off[0][pose.PlaceChannel("forward")]; math.Abs(got-0.4) > 1e-9 {
		t.Errorf("first person plays the right forward at %v, want 0.4", got)
	}
	if got := joints[elbow.j].value(&p); math.Abs(got-33) > 1e-9 {
		t.Errorf("first person plays ElbowR at %v, want 33", got)
	}
	if third := v.anim.Pose(); math.Abs(joints[elbow.j].value(&third)-33) < 1e-6 {
		t.Error("third person plays the first-person elbow")
	}
	if v.posed.setByHand() {
		t.Error("the keyed pose still shows as set by hand")
	}
	v.undoOrRedo(false)
	if len(pose.Slash.FP) != fpKeys {
		t.Errorf("%d first-person keys after undo, want %d", len(pose.Slash.FP), fpKeys)
	}
	v.posed.putBack(true)
	v.toggleTrack()
	if v.posed.fp {
		t.Error("Tab again did not go back to the clip's own keys")
	}
}

func TestKeyingFirstPersonMakesTheBlock(t *testing.T) {
	v := posingIn(t, "cast", 0.1)
	if len(pose.Cast.FP) != 0 {
		t.Fatal("the cast has a first-person block already")
	}
	v.toggleTrack()
	if words := strings.Join(v.clipWords(), " "); !strings.Contains(words, "no first-person keys yet") {
		t.Errorf("the readout says %q", words)
	}
	r := v.posed.rows()[posedRow(t, v, "L scale")]
	r.set(&v.posed.pose, &v.posed.off, 1.2)
	v.keyPose()
	if v.ed.noteBad {
		t.Fatalf("refused: %s", v.ed.note)
	}
	if n := len(pose.Cast.FP); n != 3 {
		t.Fatalf("%d first-person keys, want the start, this one and the end", n)
	}
	if b, err := pose.ReadClip("cast.json", pose.WriteClip(pose.Cast)); err != nil || len(b.FP) != 3 {
		t.Errorf("written and read again: %v", err)
	}
	v.undoOrRedo(false)
	if len(pose.Cast.FP) != 0 {
		t.Error("undo did not take the block away")
	}
}

func TestALegCannotBeChosenInFirstPerson(t *testing.T) {
	v := posingSlash(t, 0.15)
	v.posed.joint = len(v.posed.rows()) - 1 // the last joint row: a leg
	v.toggleTrack()
	if v.posed.joint >= len(v.posed.rows()) {
		t.Fatalf("the row chosen is %d of %d", v.posed.joint, len(v.posed.rows()))
	}
}

func TestAPlacementCannotStayChosenOutsideTheOwnRows(t *testing.T) {
	v := posingSlash(t, 0.15)
	v.toggleTrack()
	v.posed.joint = len(v.posed.rows()) - 1 // the last placement row
	v.toggleTrack()
	if v.posed.joint >= len(v.posed.rows()) {
		t.Fatalf("the row chosen is %d of %d after leaving first person", v.posed.joint, len(v.posed.rows()))
	}
	_ = v.posed.row() // arrow keys and U may ask for it immediately
}

func TestUndoRestoresTheTrackItsPoseBelongsTo(t *testing.T) {
	v := posingSlash(t, 0.15)
	v.toggleTrack()
	r := v.posed.rows()[posedRow(t, v, "R forward")]
	r.set(&v.posed.pose, &v.posed.off, 0.4)
	v.keyPose()
	if v.ed.noteBad {
		t.Fatalf("refused: %s", v.ed.note)
	}
	v.toggleTrack()
	if v.posed.fp {
		t.Fatal("did not switch to the clip's own keys")
	}

	v.undoOrRedo(false)
	if !v.posed.fp {
		t.Fatal("undo restored a first-person pose while editing the clip's own keys")
	}
	if got := v.posed.off[0][pose.PlaceChannel("forward")]; math.Abs(got-0.4) > 1e-9 {
		t.Errorf("undo restored the right forward at %v, want 0.4", got)
	}

	v.posed.putBack(true)
	v.undoOrRedo(true)
	if v.posed.fp {
		t.Fatal("redo did not restore the own-key track from which undo was requested")
	}
}
