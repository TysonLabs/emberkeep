package server

import (
	"fmt"
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// SkipToStep puts keeper who on step n, from 1, of a quest of book, as if
// they had played there: every quest before it is done, with its Memories,
// what it opens, its weapons and its keepsakes, their level is high enough, and they stand
// where the step starts, when that is on the land. It is for playtests,
// pictures and the robot player (#465), never for a request. The keeper must
// be away: they hear all of it as they join, as anyone does who comes back
// in the middle of a quest. It gives where they stand. Step 0 is just before
// the quest: it can be taken and is not, and they stand where they stood.
func (s *Server) SkipToStep(who int, book *quest.Book, id string, n int) (at [3]float64, err error) {
	return s.skipAway(who, book, id, n, false)
}

// SkipToStepOfAll does it for a keeper who did every other quest too, but for
// those that need this one: the feast of quest 25 has everybody then.
func (s *Server) SkipToStepOfAll(who int, book *quest.Book, id string, n int) (at [3]float64, err error) {
	return s.skipAway(who, book, id, n, true)
}

func (s *Server) skipAway(who int, book *quest.Book, id string, n int, all bool) (at [3]float64, err error) {
	if who < 1 || who > len(s.players) || s.players[who-1].here {
		return at, fmt.Errorf("server: keeper %d is not one who is away", who)
	}
	return s.skipToStep(s.players[who-1], book, id, n, all, nil)
}

// skipToStep does it, with more quests that are done, for a keeper who hears
// of nothing: a playtest scene (scene.go) tells them itself.
func (s *Server) skipToStep(p *player, book *quest.Book, id string, n int, all bool, more []*quest.Quest) (at [3]float64, err error) {
	who, q := p.number, book.Quest(id)
	if q == nil {
		return at, fmt.Errorf("server: there is no quest %q", id)
	}
	if n < 0 || n > len(q.Steps) {
		return at, fmt.Errorf("server: %s has steps 1 to %d, and no %d", id, len(q.Steps), n)
	}
	level := q.Needs.Level
	before := book.Before(q)
	if any := q.Needs.Any; len(any) > 0 && !slices.ContainsFunc(before, func(o *quest.Quest) bool { return slices.Contains(any, o.ID) }) {
		// One of them, and what it needs itself (#467).
		if o := book.Quest(any[0]); o != nil {
			for _, b := range append(book.Before(o), o) {
				if !slices.Contains(before, b) {
					before = append(before, b)
				}
			}
		}
	}
	if all {
		for _, o := range book.Quests {
			if o != q && !slices.Contains(before, o) && !slices.Contains(book.Before(o), q) {
				before = append(before, o)
			}
		}
	}
	for _, o := range more {
		if o != q && !slices.Contains(before, o) {
			before = append(before, o)
		}
	}
	j, least := s.questsDone(p, before)
	level = max(level, least)
	p.char.Level = max(p.char.Level, min(level, progress.MaxLevel))
	s.unlockUntold(p, q.Needs.Weapon)
	if n > 1 {
		j = j.Awake(q, n-1)
		for k := range n - 1 {
			j = meetAll(j, &q.Steps[k])
		}
	}
	if n == 0 {
		p.journal, s.dirty = j, true
		return p.pos, nil
	}
	j = j.With(quest.Entry{ID: q.ID, Step: q.Steps[n-1].ID, At: s.sampleHomes(who, q, n-1)})
	j.Following = q.ID
	p.journal, s.dirty = meetAll(j, &q.Steps[n-1]), true
	if q.SceneOf(n-1) != "" { // by the way into its set piece
		if v, ok := s.view(p, id); ok {
			if in := s.wayIn(p, v); in.in == proto.Land {
				body := physics.Player{Pos: in.at}
				body.Free(s.world)
				p.pos = body.Pos
				return p.pos, nil
			}
		}
	}
	if place, ok := q.StartsAt(n - 1); ok {
		if place, ok = book.Cast.Settle(place); ok {
			s.standAt(p, q, place)
		}
	}
	return p.pos, nil
}

// standAt puts a keeper who is away at a place of the Keep or of their own
// land, and for a set piece at their hearth, the way into it. Any other place
// leaves them where they are.
func (s *Server) standAt(p *player, q *quest.Quest, at quest.Place) {
	var pos [3]float64
	switch {
	case at.In == quest.InKeep && !s.land.HasKeep():
		spot, ok := s.questPlace(p, nil, "", at)
		if !ok {
			return
		}
		// Before what is there and facing it, where the quest's other things
		// are farthest off: not in one of them.
		pos = spot.at
		best := -1.0
		for k := range 8 {
			a := float64(k) * math.Pi / 4
			by := physics.Spawn(s.world, spot.at[0]+3*math.Cos(a), spot.at[2]+3*math.Sin(a)).Pos
			if math.Abs(by[1]-spot.at[1]) > 1 {
				continue
			}
			room := math.Inf(1)
			for _, pr := range q.Props {
				for _, sp := range pr.Spots {
					if o, ok := s.questPlace(p, nil, "", sp.Place); ok {
						room = min(room, math.Hypot(by[0]-o.at[0], by[2]-o.at[2]))
					}
				}
			}
			if room > best {
				best, pos, p.yaw = room, by, math.Atan2(spot.at[2]-by[2], spot.at[0]-by[0])
			}
		}
	case at.In == quest.InKeep && at.At != nil:
		pos, _ = s.land.KeepPlace(*at.At)
	case at.In == quest.InKeep:
		r, ok := s.secretsLaid().Room(at.ID)
		if !ok {
			return
		}
		pos = [3]float64{float64(r.Front[0]) + 0.5, float64(r.Front[1]), float64(r.Front[2]) + 0.5}
	case at.In == quest.InHearth || at.In == quest.InScene || at.In == quest.InOwnLand:
		x, z := s.home(p.number)
		pos = physics.Spawn(s.world, x, z).Pos
	case at.In == quest.InBuild:
		e, _ := p.journal.Quest(p.journal.Following)
		if e.At == ([3]int{}) {
			return
		}
		// Before the sample's door or seat, and on the grass: not up a tree.
		for k := range 13 {
			at := cellMid(e.At)
			at[0] += float64((k + 1) / 2 * (1 - 2*(k%2)))
			at[2] += 18
			pos = physics.Spawn(s.world, at[0], at[2]).Pos
			if pos[1] <= float64(s.land.Ground(int(at[0]), int(at[2])))+2 {
				break
			}
		}
	default:
		return
	}
	body := physics.Player{Pos: pos}
	body.Free(s.world)
	p.pos = body.Pos
}

// PlayBook has the server play the quests of a book and not the game's own:
// for the robots, and for quests that are not offered yet. Call it before
// anybody joins.
func (s *Server) PlayBook(b *quest.Book) { s.quests = b }

// questsDone gives the journal of a keeper who did some quests and no other,
// and the least level they need for them. The weapons and the keepsakes are
// given, and nothing is told.
func (s *Server) questsDone(p *player, done []*quest.Quest) (j quest.Journal, level int) {
	for _, o := range done {
		j = j.With(quest.Entry{ID: o.ID, Done: true, At: s.sampleHomes(p.number, o, len(o.Steps))})
		for _, m := range o.Memories {
			j, _ = j.Remember(m.ID)
		}
		for _, id := range o.Rewards.Opens {
			j, _ = j.Open(id)
		}
		j = j.Awake(o, len(o.Steps))
		for k := range o.Steps {
			j = meetAll(j, &o.Steps[k])
		}
		for _, id := range o.Rewards.Seats {
			j, _ = j.Meet(id)
		}
		level = max(level, o.Needs.Level)
		s.unlockUntold(p, o.Needs.Weapon)
		s.unlockUntold(p, o.Rewards.Weapon)
		p.kit, _, _ = p.kit.GiveKeepsake(s.gearTuning(), o.Rewards.Keepsake)
	}
	return j, level
}

// unlockUntold unlocks a weapon type by its id, with its first weapon, and in
// bare hands takes it up, as giveWeapon does (#466).
func (s *Server) unlockUntold(p *player, id string) {
	t, ok := progress.TypeByID(id)
	if !ok || !p.char.Unlock(t) {
		return
	}
	p.kit, _ = p.kit.FirstWeapon(s.gearTuning(), t)
	if !p.char.Hand.Built() {
		p.char.Hand, p.kit = t, p.kit.HoldType(s.gearTuning(), t)
	}
}

// WaitForStages waits until the set pieces of a land without a Keep are made
// (quest_scene_plan.go). Only the robots need it: their minutes pass in less
// time than that takes, and a keeper's do not.
func (s *Server) WaitForStages() {
	if s.planReady != nil {
		<-s.planReady
	}
}
