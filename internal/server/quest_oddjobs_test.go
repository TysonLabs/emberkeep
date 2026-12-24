package server

import (
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// A sneeze blows the creatures close by back, and hurts none (13). One
// farther off stays, and so does one in another world.
func TestASneezeBlowsCreaturesBack(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	b := quest.Written()
	s.quests = b
	ann := newRobot(t, s, "Ann")
	p := ann.p()
	p.in, p.pos = proto.Grounds, GroundsStart
	mid := [3]float64{proto.SparX, GroundsStart[1], proto.SparZ}
	foe := func(in int, dx float64) *thing {
		at := [3]float64{mid[0] + dx, mid[1], mid[2]}
		return &thing{in: in, kind: proto.Cinderhound, pos: at, health: 9, most: 9, girth: foes[proto.Cinderhound].girth, brain: &brain{}, run: &run{}}
	}
	by, off, away := foe(p.in, 2), foe(p.in, 6), foe(p.in+1, 2)
	was, still := by.pos, off.pos
	s.things = append(s.things, by, off, away)
	s.now = 5
	s.sneezes(p, &runaway{at: mid, ahBy: 1})
	if d := by.pos[0] - was[0]; d < 1 || by.health != 9 {
		t.Errorf("the one close by went %.1f blocks and has %d health", d, by.health)
	}
	if off.pos != still || away.pos != was {
		t.Errorf("one far off or in another world was blown to %v, %v", off.pos, away.pos)
	}
}

// The mark of the portraits' step is on the portraits, and after the Show
// hint on the next right door: never on a wrong one (12).
func TestTheMarkOfThePicturesIsNeverOnAWrongDoor(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	b := quest.Written()
	s.quests = b
	ann := newRobot(t, s, "Ann")
	ann.onStep("house_went_boo", "pictures")
	p := ann.p()
	st := b.Stage("house_went_boo")
	p.q.scene = &questScene{in: p.in, quest: "house_went_boo", id: st.ID, stage: st, w: s.stageWorld(st)}
	v, ok := s.ownView(p, "house_went_boo")
	if !ok {
		t.Fatal("no view")
	}
	wall, _ := s.spotAt(p, v, "portrait", 3)
	if m := s.markerOf(p, v); len(m.Marks) != 1 || dist(m.Marks[0], wall) > 1.5 {
		t.Errorf("the mark is at %v, not on the portraits", m.Marks)
	}
	p.q.key, p.q.helped = v.key(), true
	door, _ := s.spotAt(p, v, "picture_door", 2)
	if m := s.markerOf(p, v); !slices.Equal(m.Marks, [][3]float64{door}) {
		t.Errorf("after the hint the mark is at %v, not on the door at %v", m.Marks, door)
	}
}

// The boot stands where the foot marks lead, until it is hopped home in (14).
func TestTheBootIsThereToKnockOn(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	s.quests = quest.Written()
	ann := newRobot(t, s, "Ann")
	for _, step := range []string{"trail", "somebody_home", "right_house", "moving_day"} {
		ann.onStep("one_boot", step)
		v, _ := s.ownView(ann.p(), "one_boot")
		if !slices.ContainsFunc(s.questProps(ann.p(), v), func(e proto.QuestProp) bool { return e.Prop == "boot_home" }) {
			t.Errorf("there is no boot at %s", step)
		}
	}
}
