package server

import (
	"math"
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

// goesHome takes a keeper out of the set piece they are in, to their hearth.
func (r *robot) goesHome() {
	r.t.Helper()
	r.talk, r.p().q.talks = nil, nil
	if r.p().q.scene != nil {
		r.ask(proto.Travel{To: proto.Land})
	}
	r.walk(r.s.hearthOf(r.p()))
	settle(r.s, 1, r)
	if r.p().q.scene != nil || flat(r.p().pos, r.s.hearthOf(r.p())) > 3 {
		r.t.Fatalf("not at home: %v", r.p().pos)
	}
}

// Whoever leaves the odd house in the middle and walks home finds nobody of it
// at their hearth: the ghost is in there, only the way in is marked, and no
// step of the house is done from outside.
func TestNobodyOfTheHouseIsAtTheHearth(t *testing.T) {
	t.Parallel()
	q := quest.Built().Quest("house_went_boo")
	for _, step := range []string{"boo", "other_one", "kitchen", "tea_for_three", "two_presents"} {
		t.Run(step, func(t *testing.T) {
			t.Parallel()
			s, ann := atStep(t, "house_went_boo", step)
			ann.goesHome()
			home := s.hearthOf(ann.p())
			if c, ok := ann.cast["ghost"]; ok {
				t.Errorf("the ghost is at %v, and the keeper at home at %v", c.Pos, home)
			}
			if len(ann.marker.Marks) != 1 || dist(ann.marker.Marks[0], home) < 40 {
				t.Errorf("the marks are %v", ann.marker.Marks)
			}
			ann.ask(proto.TalkAct{Act: proto.TalkStart, Who: "ghost"})
			if k := ann.talk; k != nil {
				ann.ask(proto.TalkAct{Act: proto.TalkEnd, Quest: k.Quest, Talk: k.Talk})
			}
			settle(s, 0.5, ann)
			if e, _ := ann.journal.Quest(q.ID); e.Step != step {
				t.Errorf("from the hearth it went on to %+v", e)
			}
		})
	}
}

// The talk of a step in a set piece is had in there, also with one of the cast
// who has a place of their own outside.
func TestASceneStepsTalkIsNotHadOutside(t *testing.T) {
	t.Parallel()
	for id, step := range map[string]string{"nobody_said_stop": "sign", "moved_the_moon": "holding"} {
		s, ann := atStep(t, id, step)
		ann.goesHome()
		st := s.questBook().Quest(id).Steps[s.questBook().Quest(id).Step(step)]
		c, ok := s.castAt(ann.p(), st.Choose.Who)
		if !ok || ann.p().q.scene != nil {
			t.Fatalf("%s: %s is there: %v, scene %v", id, st.Choose.Who, ok, ann.p().q.scene)
		}
		ann.p().pos, ann.p().prev = c.pos, c.pos
		if s.startTalk(ann.p(), st.Choose.Who) {
			t.Errorf("%s: the talk of %s opens outside its scene", id, step)
		}
	}
}

// The weapon of a scene step is lent in its scene only.
func TestAWeaponIsLentInItsSceneOnly(t *testing.T) {
	t.Parallel()
	for id, step := range map[string]string{"nobody_said_stop": "drum", "hide_and_seek": "splat", "statue_blinked": "barking"} {
		s, ann := atStep(t, id, step)
		p := ann.p()
		own := p.ownHand()
		ann.goesHome()
		if p.lent || p.char.Hand != own || !own.Built() {
			t.Errorf("%s: outside the scene of %s the hand is %v, lent %v, and their own %v", id, step, p.char.Hand, p.lent, own)
		}
		goesIn(t, s, false, ann)
		pass(s, 0.5)
		if !p.lent {
			t.Errorf("%s: in the scene of %s nothing is lent", id, step)
		}
		ann.goesHome()
		if p.lent || p.char.Hand != own {
			t.Errorf("%s: home again the hand is %v, lent %v", id, p.char.Hand, p.lent)
		}
	}
}

// The hounds before the statue come two and then three, in a line, and give a
// keeper time to read: one who reads for five seconds, never dodges and does
// one thing a second goes down once at most.
func TestTheHoundsLetAKeeperRead(t *testing.T) {
	t.Parallel()
	s, ann := atStep(t, "statue_blinked", "barking")
	p := ann.p()
	p.char.Level = s.questBook().Quest("statue_blinked").Needs.Level
	downs, was, most, combo := 0, false, 0, 0
	read, next, lunge, lunges, first := s.now+5, s.now, s.now, 0, 0
	nearest := func() *thing {
		var out *thing
		if r := s.questFightOf(p); r != nil {
			most = max(most, len(r.foes))
			for _, t := range r.foes {
				if out == nil || flat(t.pos, p.pos) < flat(out.pos, p.pos) {
					out = t
				}
			}
		}
		return out
	}
	count := func() int { e, _ := ann.journal.Quest("statue_blinked"); return e.Count }
	for range 1200 {
		if ann.stepIn("statue_blinked") != "barking" {
			break
		}
		if ann.talk != nil && s.now >= read {
			ann.ask(proto.TalkAct{Act: proto.TalkEnd, Quest: ann.talk.Quest, Talk: ann.talk.Talk})
			ann.talk = nil
		}
		if p.down && !was {
			downs++
		}
		was = p.down
		if h := nearest(); h != nil && ann.talk == nil && !p.down && s.now >= max(next, read) {
			yaw := math.Atan2(h.pos[2]-p.pos[2], h.pos[0]-p.pos[0])
			next = s.now + 1
			ann.ask(proto.Stance{Fighting: true})
			ann.ask(proto.Moved{Pos: p.pos, Yaw: yaw, Aim: yaw})
			if s.now >= lunge {
				lunges, lunge, combo = lunges+1, s.now+6.5, 0
				before := count()
				ann.ask(proto.Strike{Skill: 1, Yaw: yaw, Point: p.pos})
				to := p.pos
				to[2] = min(42.5, to[2]+8*math.Sin(yaw))
				to[0] += 8 * math.Cos(yaw)
				settle(s, 0.3, ann)
				ann.ask(proto.Moved{Pos: to, Yaw: yaw, Aim: yaw})
				settle(s, 0.4, ann)
				if lunges == 1 {
					first = count() - before
				}
			} else if flat(h.pos, p.pos) < 6 {
				ann.ask(proto.Strike{Combo: combo, Yaw: yaw})
				combo = (combo + 1) % 3
			}
		}
		s.Tick(0.05)
		ann.hear()
	}
	t.Logf("%d down, %d lunges, the first calms %d, at most %d hounds at once, at %.0f s", downs, lunges, first, most, s.now)
	if ann.stepIn("statue_blinked") == "barking" || downs > 1 || most > 3 {
		t.Errorf("down %d times, with %d hounds at once, and now on %q", downs, most, ann.stepIn("statue_blinked"))
	}
	if first != 2 {
		t.Errorf("the first lunge through the line calms %d", first)
	}
}
