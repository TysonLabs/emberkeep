package combat

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/progress"
)

// The Herb Satchel does what its storyboard says (#468,
// docs/storyboards/herb-satchel.md): the numbers of its skills, its
// Twists and its mastery.
func TestTheHerbSatchel(t *testing.T) {
	t.Parallel()
	w := Of(progress.HerbSatchel)
	if w.Name != "Herb Satchel" || w.Family != "Support" || !w.Heals() || len(w.Skills) != MaxSkills {
		t.Fatalf("%q, %q, heals %v, %d skills", w.Name, w.Family, w.Heals(), len(w.Skills))
	}
	if sh := w.Basic.Shot; sh == nil || sh.Count != 3 || sh.Range != 10 || w.Basic.Harm != 3 {
		t.Errorf("Seed Toss: %+v", w.Basic)
	}
	for i, c := range []struct {
		id              string
		wait            float64
		harm, first     int
		heal            int // of the whole skill
		radius, reaches float64
	}{
		{"tea_time", 14, 0, 0, 48, 3, 10}, {"quick_sip", 14, 0, 0, 40, 0, 0}, {"stinky_cloud", 12, 36, 0, 0, 3.5, 12},
		{"vine_hug", 14, 0, 4, 0, 2.5, 12}, {"big_bloom", 30, 0, 0, 60, 5, 10},
	} {
		s := w.Skills[i]
		if s.ID != c.id || s.Wait != c.wait || s.Placed() != c.reaches {
			t.Errorf("%s: %s, wait %v, placed within %v", c.id, s.ID, s.Wait, s.Placed())
		}
		if sp := s.Spot; sp != nil {
			if sp.Radius != c.radius || s.Harm*sp.Ticks() != c.harm || sp.FirstHarm != c.first || sp.Heal*sp.Ticks() != c.heal {
				t.Errorf("%s: %+v, harm %d", c.id, sp, s.Harm)
			}
		} else if s.Sip == nil || s.Sip.Heal*s.Sip.Ticks() != c.heal {
			t.Errorf("%s: %+v", c.id, s)
		}
	}
	if len(w.Twists) != progress.Perks || len(w.Masteries) != 1 {
		t.Fatalf("%d pairs of Twists, %d masteries", len(w.Twists), len(w.Masteries))
	}
	of := func(at, choice int) Skill {
		var tw progress.Twists
		if at == progress.TwistMastery {
			tw.Mastery = uint8(choice)
		} else {
			tw.Picks[at] = uint8(choice)
		}
		if !w.Offers(Pick{at, choice}) {
			t.Fatalf("pick %d, %d is not built", at, choice)
		}
		return w.Twisted(tw).Skills[w.Choice(Pick{at, choice}).Skill-1]
	}
	if c := of(0, 1).Spot.Cups; c == nil || c.Count != 4 || c.Heal != 20 {
		t.Errorf("One for the Road: %+v", c)
	}
	if s := of(0, 2); !s.Self || s.Spot.Radius != 4.5 || s.Spot.Follow == nil || s.Spot.Follow.Who != FollowUser {
		t.Errorf("Walking Teapot: %+v", s.Spot)
	}
	if s := of(1, 1).Sip; s.Share != 8 || s.Hiccups != nil || s.Heal != 3 {
		t.Errorf("Two Straws: %+v", s)
	}
	if h := of(1, 2).Sip.Hiccups; h == nil || *h != (Hiccups{Count: 3, Every: 1, Radius: 3, Knock: 2}) {
		t.Errorf("Hiccups: %+v", h)
	}
	if c := of(2, 1).Spot.Clings; c == nil || c.Seconds != 1.5 {
		t.Errorf("It Clings: %+v", c)
	}
	if e := of(2, 2).Spot.End; e == nil || e.Harm != 12 || e.Knock != 3 {
		t.Errorf("Aaa-choo!: %+v", e)
	}
	if sp := of(3, 1).Spot; sp.Gather != 3.5 || sp.FirstHarm != 5 || sp.Pin != 2.5 {
		t.Errorf("Group Hug: %+v", sp)
	}
	if s := of(3, 2); s.Spot != nil || s.Raise == nil || !s.Raise.Friends || s.Raise.Width != 6 || s.Raise.Seconds != 5 {
		t.Errorf("After You: %+v", s.Raise)
	}
	if s := of(progress.TwistMastery, 1); s.Spot.Radius != 7 || !s.Spot.Revive || s.Act == w.Skills[4].Act {
		t.Errorf("The Whole Garden: %+v", s.Spot)
	}
}

// The levels of a keeper's weapon make a sip and a cup better, and harm
// from their gear does not.
func TestASipAndACupGrowWithTheLevel(t *testing.T) {
	t.Parallel()
	s := Skill{Sip: &Sip{Heal: 4}, Spot: &Spot{Cups: &Cups{Heal: 20}}}
	got := Levelled(Stronger(&s, 50), 2, 1.5)
	if got.Sip.Heal != 6 || got.Spot.Cups.Heal != 30 {
		t.Errorf("a sip of %d and a cup of %d, want 6 and 30", got.Sip.Heal, got.Spot.Cups.Heal)
	}
	if s.Sip.Heal != 4 || s.Spot.Cups.Heal != 20 {
		t.Error("the weapon's own skill was changed")
	}
}

// The satchel's parts are held to their limits, and to rule 9.
func TestBadSatchelPartsAreRefused(t *testing.T) {
	t.Parallel()
	spot := `"spot":{"range_blocks":10,"radius_blocks":3,"seconds":2,"every_seconds":0.5,`
	for fields, want := range map[string]string{
		`"harm":0,"sip":{"heal":4,"every_seconds":0.5,"seconds":5}`:                                                                                        `"self": true`,
		`"harm":3,"self":true,"sip":{"heal":4,"every_seconds":0.5,"seconds":5}`:                                                                            "harm 0",
		`"harm":0,"self":true,"sip":{"heal":0,"every_seconds":0.5,"seconds":5}`:                                                                            "heal 0",
		`"harm":0,"self":true,"sip":{"heal":4,"every_seconds":2,"seconds":1}`:                                                                              "less than every_seconds",
		`"harm":0,"self":true,"sip":{"heal":4,"every_seconds":0.5,"seconds":5,"share_blocks":40}`:                                                          "share_blocks 40",
		`"harm":0,"self":true,"sip":{"heal":4,"every_seconds":0.5,"seconds":5,"hiccups":{"count":9,"every_seconds":1,"radius_blocks":2,"knock_blocks":1}}`: "count 9",
		`"harm":0,"self":true,"sip":{"heal":4,"every_seconds":0.5,"seconds":5},"move":{"up_blocks":2,"seconds":0.4}`:                                       "a skill is one of",
		`"harm":0,` + spot + `"heal":4,"pin_s":2}`:                                                                                                         "rule 9",
		`"harm":0,` + spot + `"heal":0,"pin_s":9}`:                                                                                                         "pin_s 9",
		`"harm":0,` + spot + `"heal":0,"pin_s":2,"gather_blocks":2}`:                                                                                       "not over radius_blocks",
		`"harm":3,` + spot + `"heal":0,"gather_blocks":4}`:                                                                                                 "with pin_s",
		`"harm":0,` + spot + `"heal":0,"slow":0.5,"clings":{"seconds":3,"reach_blocks":1}}`:                                                                "it needs harm",
		`"harm":3,` + spot + `"heal":0,"cups":{"count":4,"heal":20,"seconds":15}}`:                                                                         "cups are for friends",
		`"harm":0,` + spot + `"heal":4,"cups":{"count":4,"heal":0,"seconds":15}}`:                                                                          "heal 0",
		`"harm":3,"raise":{"range_blocks":9,"radius_blocks":2,"height_blocks":2,"seconds":5,"friends_pass":true}`:                                          "friends_pass is for a wall",
	} {
		var sf skillFile
		if err := json.Unmarshal([]byte(`{"name":"A","note":"B","clip":"cast","wait_s":5,`+fields+`}`), &sf); err != nil {
			t.Fatalf("%s: %v", fields, err)
		}
		if _, err := sf.skill("skill"); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", fields, err, want)
		}
	}
}

// The satchel is worth holding beside the Ember Censer, and each keeps
// what is its own (#468): the satchel mends a friend who stays in its
// ground somewhat more, and holds enemies still; the censer has the wards,
// the slowing smoke, and helps the fallen up with no mastery.
func TestTheSatchelBesideTheCenser(t *testing.T) {
	t.Parallel()
	type worth struct {
		mends, harms, basic   float64 // a second, each skill as often as it may be
		ward, slow, pin, help bool
	}
	of := func(w *Weapon) (o worth) {
		shots := max(1, w.Basic.Shot.Count)
		o.basic = float64(w.Basic.Harm*shots) / w.Basic.Act.Length()
		for _, s := range w.Skills {
			if s.Sip != nil {
				o.mends += float64(s.Sip.Heal*s.Sip.Ticks()) / s.Wait
			}
			if sp := s.Spot; sp != nil {
				o.mends += float64(sp.Heal*sp.Ticks()) / s.Wait
				o.harms += float64(sp.FirstHarm+s.Harm*sp.Ticks()) / s.Wait
				o.ward, o.slow, o.pin, o.help = o.ward || sp.Ward != nil, o.slow || sp.Slow > 0, o.pin || sp.Pin > 0, o.help || sp.Revive
			}
		}
		return o
	}
	satchel, censer := of(Of(progress.HerbSatchel)), of(Of(progress.EmberCenser))
	t.Logf("satchel %+v", satchel)
	t.Logf("censer  %+v", censer)
	if r := satchel.mends / censer.mends; r < 1 || r > 1.6 {
		t.Errorf("the satchel mends %.2f times what the censer does", r)
	}
	if satchel.harms <= censer.harms || satchel.basic < censer.basic || satchel.basic > 1.3*censer.basic {
		t.Errorf("harm a second: skills %.2f and %.2f, basic %.2f and %.2f", satchel.harms, censer.harms, satchel.basic, censer.basic)
	}
	if !satchel.pin || satchel.ward || satchel.slow || satchel.help || censer.pin || !censer.ward || !censer.slow || !censer.help {
		t.Error("one has what is the other's own")
	}
}
