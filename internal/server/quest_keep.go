package server

import (
	"math"

	keepplan "github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// The Keep's own keys, locks and levers as the things of a quest
// (quest.Prop.Keep; #444). The quest has no second one: a keeper uses the
// Keep's as ever (secrets.go), and one that is found, open or pulled already
// is done, whoever did it and however long ago. A door is open for everybody,
// so that counts for the friends near too; a key is in one keeper's pocket, so
// each takes their own.

// secretBy is how far from a quest's place the secret it means may be.
const secretBy = 14.0

// secretDone says whether the secret nearest to a place is found or open, for
// a keeper. key is for a key's rest, else a lever or a locked door. ok is
// false where there is none.
func (s *Server) secretDone(p *player, at [3]float64, key bool) (done, ok bool) {
	sec, best := s.secretsLaid(), secretBy
	near := func(c [3]int) bool {
		d := math.Hypot(float64(c[0])+0.5-at[0], float64(c[2])+0.5-at[2])
		if d >= best || math.Abs(float64(c[1])-at[1]) > questTall {
			return false
		}
		best = d
		return true
	}
	if key {
		for _, r := range sec.Rests {
			if near(r.At) {
				done, ok = p.finds.Has(r.Key), true
			}
		}
		return done, ok
	}
	for _, l := range sec.Levers {
		if near(l.At) {
			done, ok = s.open[l.Room], true
		}
	}
	for _, r := range sec.Rooms {
		if r.Opens == keepplan.OpenKey && near(r.Front) {
			done, ok = s.open[r.ID], true
		}
	}
	return done, ok
}

// keepsOwn looks whether a thing of the Keep that a keeper's step wants is
// done.
func (s *Server) keepsOwn(p *player, v questView) {
	pr, ok := s.keepOf(v)
	if !ok {
		return
	}
	for n, sp := range pr.Spots {
		at, there := s.questPlace(p, v.q, "", sp.Place)
		if !there {
			continue
		}
		done, is := s.secretDone(p, at.at, pr.Keep == "key")
		if !is || !done {
			continue // a Keep without it is a mistake of the file: questtool check
		}
		d := quest.Did{What: quest.DidUse, Prop: pr.ID, Spot: n + 1}
		if v.s.Find != nil {
			d.What = quest.DidTake
		}
		if pr.Keep == "key" {
			if v.of == p && s.apply(p, p, v, d) != quest.Nothing {
				return
			}
			continue
		}
		if s.credit(p, v, d) != quest.Nothing {
			return // v is of before it
		}
	}
}

// keepOf gives the prop of a step that finds or uses something of the Keep's
// own.
func (s *Server) keepOf(v questView) (quest.Prop, bool) {
	id := ""
	switch {
	case v.s.Find != nil:
		id = v.s.Find.Prop
	case v.s.Use != nil:
		id = v.s.Use.Prop
	}
	pr, ok := v.q.Prop(id)
	return pr, ok && s.ofTheKeep(&pr)
}

// ofTheKeep says whether a thing is one of the Keep's own keys, locks or
// levers. Where no Keep stands (#549) it is a thing of the quest like any
// other: a key to take and a lock to open, with no room behind it.
func (s *Server) ofTheKeep(pr *quest.Prop) bool { return pr.Keep != "" && s.land.HasKeep() }

// keyWanted gives where the key of the locked door by a place lies, for a
// keeper who has not got it while the door is shut.
func (s *Server) keyWanted(p *player, at [3]float64) (rest [3]float64, ok bool) {
	sec, best, key := s.secretsLaid(), secretBy, ""
	for _, r := range sec.Rooms {
		if d := flat([3]float64{float64(r.Front[0]) + 0.5, 0, float64(r.Front[2]) + 0.5}, at); r.Opens == keepplan.OpenKey && d < best && math.Abs(float64(r.Front[1])-at[1]) <= questTall {
			best, key = d, r.Key
			if s.open[r.ID] || p.finds.Has(r.Key) {
				key = ""
			}
		}
	}
	for _, r := range sec.Rests {
		if key != "" && r.Key == key {
			return [3]float64{float64(r.At[0]) + 0.5, float64(r.At[1]), float64(r.At[2]) + 0.5}, true
		}
	}
	return rest, false
}

// marksKeep puts the marks of a thing of the Keep's own, and of things with a
// way in that is still shut: there it is the lever or the lock, and for one who
// has not got its key, where that lies.
func (s *Server) marksKeep(p *player, v questView, on func(proto.QuestProp), place func(quest.Place)) bool {
	shut := func(pl quest.Place) {
		if at, ok := s.questPlace(p, v.q, "", pl); ok {
			if rest, ok := s.keyWanted(p, at.at); ok {
				on(proto.QuestProp{Pos: rest})
				return
			}
		}
		place(pl)
	}
	if pr, ok := s.keepOf(v); ok {
		for _, sp := range pr.Spots {
			if pr.Keep == "key" {
				place(sp.Place)
			} else {
				shut(sp.Place)
			}
		}
		return true
	}
	var pr quest.Prop
	switch {
	case v.s.Find != nil:
		pr, _ = v.q.Prop(v.s.Find.Prop)
	case v.s.Use != nil:
		pr, _ = v.q.Prop(v.s.Use.Prop)
	case v.s.Carry != nil && p.q.hand == nil:
		pr, _ = v.q.Prop(v.s.Carry.Prop)
	}
	any := false
	for _, sp := range pr.Spots {
		any = any || sp.Behind != nil
	}
	if !any {
		return false
	}
	for _, e := range s.questProps(p, v) {
		if e.Prop != pr.ID || e.State != proto.PropHere {
			continue
		}
		if way := pr.Spots[e.Spot-1].Behind; way != nil {
			if at, ok := s.questPlace(p, v.q, "", *way); ok {
				if done, is := s.secretDone(p, at.at, false); is && !done {
					shut(*way)
					continue
				}
			}
		}
		on(e)
	}
	return true
}
