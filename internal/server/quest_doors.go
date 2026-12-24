package server

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The doors and the odd stairs of a set piece (quest.StageDoor, StageLink,
// #471). The blocks of a set piece are one world for everybody; a door is a
// box of them that is air for a keeper whose journal says so: a lever is
// pulled, or the creatures of a landing are calm. Their game is
// told those blocks and nobody else's, so a door is open again after a
// closed game, and a lever pulled by one friend opens it for all who share
// the step.

// doorsOpen says for each door of a set piece whether it is open for a keeper.
func (s *Server) doorsOpen(p *player, c *questScene) []bool {
	if len(c.stage.Doors) == 0 {
		return nil
	}
	out := make([]bool, len(c.stage.Doors))
	q := s.questBook().Quest(c.quest)
	v, on := s.view(p, c.quest)
	for i, d := range c.stage.Doors {
		switch {
		case q == nil:
		case !on:
			out[i] = p.journal.Done(c.quest)
		case d.Turn > 0:
			for k := range q.Steps {
				if sc := q.Steps[k].Scene; sc != nil && sc.ID == c.id && len(sc.Foes) > 0 {
					out[i] = out[i] || q.Past(v.e, k) || v.i == k && v.e.Count >= sc.TurnDone(d.Turn)
				}
			}
		default:
			pr, _ := q.Prop(d.Prop)
			for k := range q.Steps {
				if u, _ := uses(&q.Steps[k], d.Prop); u == propIdle {
					continue
				}
				out[i] = out[i] || q.Past(v.e, k) || opened(q, v.e, k) && slices.Contains(v.e.Marks, pr.Mark(d.Spot))
			}
		}
	}
	return out
}

// withDoors does something while the doors that are open for a keeper are air
// in the set piece's blocks, and puts them back.
func withDoors(c *questScene, open []bool, do func()) {
	air := new(world.World)
	type cell struct{ at [3]int }
	var was []cell
	kept := new(world.World)
	for i, d := range c.stage.Doors {
		if i < len(open) && open[i] {
			cells(d, func(at [3]int) {
				kept.CopyCell(at, c.w, at, 0, world.NoMirror)
				was = append(was, cell{at})
			})
		}
	}
	for _, k := range was {
		c.w.CopyCell(k.at, air, k.at, 0, world.NoMirror)
	}
	do()
	for _, k := range was {
		c.w.CopyCell(k.at, kept, k.at, 0, world.NoMirror)
	}
}

func cells(d quest.StageDoor, do func([3]int)) {
	for x := d.From[0]; x <= d.To[0]; x++ {
		for y := d.From[1]; y <= d.To[1]; y++ {
			for z := d.From[2]; z <= d.To[2]; z++ {
				do([3]int{x, y, z})
			}
		}
	}
}

// enterDoors puts the doors that are open in the blocks a keeper who comes in
// is about to be told, which are in p.out from at.
func (s *Server) enterDoors(p *player, c *questScene, at int) {
	p.q.doors = s.doorsOpen(p, c)
	if !slices.Contains(p.q.doors, true) {
		return
	}
	withDoors(c, p.q.doors, func() {
		for i := at; i < len(p.out); i++ {
			if e, ok := p.out[i].(proto.Chunk); ok {
				e.Data = c.w.AppendChunk(nil, e.At[0], e.At[1], e.At[2])
				p.out[i] = e
			}
		}
	})
}

// moveDoors opens and shuts the doors as the keeper's journal is now. One
// that would shut on somebody waits until they are out of it.
func (s *Server) moveDoors(p *player, c *questScene) {
	now := s.doorsOpen(p, c)
	if slices.Equal(now, p.q.doors) {
		return
	}
	var changed []int
	for i, d := range c.stage.Doors {
		was := i < len(p.q.doors) && p.q.doors[i]
		if was && !now[i] && inBox(p.pos, d.From, d.To) {
			now[i] = true
		}
		if was != now[i] {
			changed = append(changed, i)
		}
	}
	p.q.doors = now
	withDoors(c, now, func() {
		for _, i := range changed {
			cells(c.stage.Doors[i], func(at [3]int) { p.out = sendCell(p.out, c.w, at) })
		}
	})
}

// inBox says whether a body with its feet at pos is in a box of blocks.
func inBox(pos [3]float64, from, to [3]int) bool {
	return pos[0]+physics.HalfWidth > float64(from[0]) && pos[0]-physics.HalfWidth < float64(to[0]+1) &&
		pos[2]+physics.HalfWidth > float64(from[2]) && pos[2]-physics.HalfWidth < float64(to[2]+1) &&
		pos[1]+physics.Height > float64(from[1]) && pos[1] < float64(to[1]+1)
}

// takeLink puts a keeper who walks into the box of a link where it leads.
func (s *Server) takeLink(p *player, c *questScene) {
	if p.settling || p.down {
		return
	}
	for _, l := range c.stage.Links {
		in := true
		for k, v := range p.pos {
			in = in && int(math.Floor(v+1e-6)) >= l.In[0][k] && int(math.Floor(v+1e-6)) <= l.In[1][k]
		}
		if in {
			s.putIn(p, c, l.To, l.Yaw*math.Pi/180)
			return
		}
	}
}

// putIn puts a keeper somewhere else in the set piece they are in.
func (s *Server) putIn(p *player, c *questScene, at [3]float64, yaw float64) {
	s.putAt(p, at, yaw)
}

// putAt puts a keeper somewhere else in the world they are in.
func (s *Server) putAt(p *player, at [3]float64, yaw float64) {
	p.pos = s.onFloor(p.in, at, 4)
	p.prev, p.yaw = p.pos, yaw
	p.settling, p.safeUntil = true, s.now+s.revive().Safe
	s.tellIn(p.in, nil, proto.Up{Who: p.number, Pos: p.pos, Yaw: p.yaw, Health: p.health, SafeUntil: p.safeUntil})
}
