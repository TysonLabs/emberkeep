package server

import (
	"math"
	"slices"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// The set pieces of the quests: worlds of their own, as a dungeon run is,
// made from a file (quest.Stage). A keeper on a step that has one walks up to
// its way in and is there; a friend of the party on the same step comes in to
// the same one, and nobody else. When no step of theirs is in it any more
// they are home again, where they went in. Nothing of a scene is saved: after
// a restart they walk in again, with the step as far on as it was.

// sceneBase is above every world number a dungeon run can have.
const sceneBase = 1 << 28

// sceneAgain is how long a keeper who walked out of a scene may stand at its
// way in before they are in it again, in seconds. Going off and coming back
// is quicker; but one who only waits by the gold mark must not wait for ever.
const sceneAgain = 10.0

func inScene(in int) bool { return in >= sceneBase }

// questScene is one set piece keepers are in.
type questScene struct {
	in        int
	quest, id string
	stage     *quest.Stage
	w         *world.World
	players   []*player
	started   float64 // when this shared scene began; delayed cast use one clock
	phase     int     // 0 as it is, 1 a fight, 2 over
	comes     float64 // when whoever takes a seat comes in, 0 for nobody (quest_seats.go)
	supper    bool    // it is of no quest: they came up for supper (quest_feast.go)
}

func (s *Server) sceneOf(in int) *questScene {
	for _, c := range s.questScenesOn {
		if c.in == in {
			return c
		}
	}
	return nil
}

// stageWorld gives the blocks of a set piece. They are made once: nobody can
// change a block in a scene, so every party may stand in the same ones.
func (s *Server) stageWorld(st *quest.Stage) *world.World {
	if w := s.questStages[st.ID]; w != nil {
		return w
	}
	w := new(world.World)
	switch c := st.Copy; {
	case c == nil:
	case c.Of == quest.InGrounds:
		copyStage(w, st, buildGrounds(), c.From) // as they are new, with no crater in them
	case s.land.HasKeep():
		copyStage(w, st, s.world, keepCorner(s.land, st))
	default:
		w = s.stageOfPlan(st) // quest_scene_plan.go
	}
	for _, b := range st.Boxes {
		id, ok := blockNamed(b.Block)
		if !ok {
			continue // a test of the shipped files says so
		}
		for x := b.From[0]; x <= b.To[0]; x++ {
			for y := b.From[1]; y <= b.To[1]; y++ {
				for z := b.From[2]; z <= b.To[2]; z++ {
					if b.Has(x, y, z) {
						w.Set(x, y, z, id)
					}
				}
			}
		}
	}
	if s.questStages == nil {
		s.questStages = map[string]*world.World{}
	}
	s.questStages[st.ID] = w
	return w
}

// copyStage puts the blocks a set piece is a copy of in its world: those of
// from, whose lowest corner is off.
func copyStage(w *world.World, st *quest.Stage, from *world.World, off [3]int) {
	for x := range st.Size[0] {
		for y := range st.Size[1] {
			for z := range st.Size[2] {
				at := [3]int{off[0] + x, off[1] + y, off[2] + z}
				if world.InWorld(at[0], at[1], at[2]) {
					w.CopyCell([3]int{x, y, z}, from, at, 0, world.NoMirror)
				}
			}
		}
	}
}

// keepCorner gives the lowest corner of the part of the Keep a set piece is a
// copy of, in the blocks of land l.
func keepCorner(l worldgen.Land, st *quest.Stage) [3]int {
	x, y, z := l.KeepOrigin()
	return [3]int{x + st.Copy.From[0], y + st.Copy.From[1], z + st.Copy.From[2]}
}

// slug gives a name as the files write it: "ember ore" is ember_ore.
func slug(name string) string { return strings.ReplaceAll(strings.ToLower(name), " ", "_") }

// blockNamed gives a block by its name in a quest's file.
func blockNamed(name string) (world.BlockID, bool) {
	for b := world.Air; b.Known(); b++ {
		if _, _, own := b.CustomOf(); own {
			break
		}
		if slug(b.String()) == name {
			return b, true
		}
	}
	return world.Air, false
}

// stageOf gives a step's set piece, a plain one when its file is not there.
func (s *Server) stageOf(id string) *quest.Stage {
	if st := s.questBook().Stage(id); st != nil {
		return st
	}
	return quest.Plain(id)
}

// questScenes takes a keeper into the scene of the step they look at, and out
// of one that is over. It says whether they went somewhere.
func (s *Server) questScenes(p *player, v questView, on bool) bool {
	want := ""
	if on {
		want = v.q.SceneOf(v.i)
	}
	// A talk that is open is read first; one that was forgotten holds up
	// nobody.
	talking := len(p.q.talks) > 0 && s.now < p.q.talkAt+questWait
	if c := p.q.scene; c != nil {
		if want == c.id && on && v.q.ID == c.quest {
			p.q.homeAt = 0
			s.inTheScene(p, v, c, talking)
			return false
		}
		if p.q.homeAt == 0 {
			p.q.homeAt = s.now + questWait
			if c.phase != 2 {
				c.phase = 2
				s.tellScene(c, s.now, 0)
			}
		}
		if (len(p.q.talks) > 0 || s.giantHere(c) != nil || s.covering(c) || s.now < p.q.homeAt-questWait+c.stage.Stays) && s.now < p.q.homeAt {
			return false // the Old Keeper's goodbye is seen to its end
		}
		s.travel(p, proto.Land)
		p.q.left = ""
		return true
	}
	if want == "" {
		return false
	}
	at, by := s.wayNear(p, v), 0.0
	if p.q.left == v.key() {
		by = 3
	}
	close := at.in == p.in && isNear(p.pos, at.at, at.reach+by)
	if p.q.left == v.key() {
		if v.s.Scene != nil && len(v.s.Scene.Foes) == 0 {
			// They walked out of a scene that is only to be seen: seen.
			s.credit(p, v, quest.Did{What: quest.DidScene})
			return false
		}
		if at.in == p.in && !close || s.now >= p.q.leftAt+sceneAgain {
			p.q.left = ""
		}
		return false
	}
	if !close || talking || p.down || s.questFightOf(p) != nil || s.sparring(p) {
		return false
	}
	if !s.stageReady(s.stageOf(want)) {
		return false
	}
	s.enterScene(p, v, want)
	return true
}

// wayNear gives the way into a step's scene that is nearest to a keeper:
// their own, or that of a friend on the same step, who may have gone in by it.
func (s *Server) wayNear(p *player, v questView) questSpot {
	best := s.wayIn(p, v)
	for _, o := range partyOf(p) {
		e, ok := o.journal.Quest(v.q.ID)
		if o == p || !ok || e.Done || e.Step != v.s.ID {
			continue
		}
		if at := s.wayIn(o, v); at.in == p.in && (best.in != p.in || flat(p.pos, at.at) < flat(p.pos, best.at)) {
			best = at
		}
	}
	return best
}

// enterScene puts a keeper in the scene of their step: a friend's who is in
// it, or a new one.
func (s *Server) enterScene(p *player, v questView, id string) {
	var c *questScene
	guest := s.stageOf(id).Seats && v.s.Scene != nil
	for _, o := range partyOf(p) {
		if x := o.q.scene; o != p && x != nil && x.quest == v.q.ID && x.id == id && (x.comes > 0) == guest && len(x.players) < dungeon.MaxParty {
			c = x
			break
		}
	}
	if c == nil {
		s.runs++
		st := s.stageOf(id)
		c = &questScene{in: sceneBase + s.runs, quest: v.q.ID, id: id, stage: st, w: s.stageWorld(st), started: s.now}
		if guest {
			c.comes = s.now + guestAfter
		}
		s.questScenesOn = append(s.questScenesOn, c)
	}
	s.enterStage(p, c, startOf(c, v), filmEnd(v, c, s.now))
}

// enterStage puts a keeper in a set piece.
func (s *Server) enterStage(p *player, c *questScene, start quest.StageSpot, until float64) {
	s.dropBlows(p)
	s.unward(p)
	s.untaunt(p)
	s.move(p, proto.Scene, c.in, c.w, s.onFloor(c.in, start.At, 4), start.Yaw*math.Pi/180)
	p.q.scene = c
	c.players = append(c.players, p)
	p.resetVitals()
	s.tellIn(c.in, nil, p.vitals())
	p.q.stepAt, p.q.homeAt = s.now, 0
	// It says which set piece it is before its blocks come, so the game draws
	// them at once as what they are a copy of.
	at := len(p.out)
	for i, e := range p.out {
		if e, ok := e.(proto.Entered); ok && e.World == proto.Scene {
			at = i + 1
		}
	}
	s.enterDoors(p, c, at) // as they are for this keeper (quest_doors.go)
	p.out = slices.Insert(p.out, at, proto.Event(s.sceneState(c, s.now, until)))
}

// filmEnd gives when a scene that is only to be seen is over, or 0.
func filmEnd(v questView, c *questScene, from float64) float64 {
	if v.s.Scene == nil || len(v.s.Scene.Foes) > 0 || filmTime(v, c) == 0 {
		return 0
	}
	return from + filmTime(v, c)
}

// filmTime gives how long a scene that is only to be seen plays, in seconds:
// as the step says, or as its set piece does. One set piece may have several.
func filmTime(v questView, c *questScene) float64 {
	if v.s.Scene != nil && v.s.Scene.Seconds > 0 {
		return v.s.Scene.Seconds
	}
	return c.stage.Seconds
}

func (s *Server) sceneState(c *questScene, from, until float64) proto.SceneState {
	return proto.SceneState{Quest: c.quest, Scene: c.id, Phase: c.phase, From: from, Until: until}
}

func (s *Server) tellScene(c *questScene, from, until float64) {
	for _, p := range c.players {
		p.out = append(p.out, s.sceneState(c, from, until))
	}
}

// inTheScene moves a keeper's step on in their scene: one that is only to be
// seen is over after its time, and a keeper who fell out of it is back at its
// start.
func (s *Server) inTheScene(p *player, v questView, c *questScene, talking bool) {
	s.moveDoors(p, c)
	s.takeLink(p, c)
	if c.stage.Seats && c.comes == 0 && v.s.Scene != nil {
		c.comes, p.q.stepAt = s.now+guestAfter, s.now // the step before was in the same hall
	}
	if v.s.Scene != nil && len(v.s.Scene.Foes) == 0 && !talking && s.now >= p.q.stepAt+filmTime(v, c) {
		s.credit(p, v, quest.Did{What: quest.DidScene})
		return
	}
	if s.slips(p, v) {
		return // they are back at the last lamp (quest_trail.go)
	}
	if fellOut(p, c) {
		at := startOf(c, v)
		s.putIn(p, c, at.At, at.Yaw*math.Pi/180)
	}
}

// fellOut says whether a keeper is no longer in the set piece they are in.
func fellOut(p *player, c *questScene) bool {
	out := p.pos[1] < -2
	for _, k := range [2]int{0, 2} {
		out = out || p.pos[k] < -2 || p.pos[k] > float64(c.stage.Size[k])+2
	}
	return out && !p.settling
}

// questMoves lets go of all a keeper has in the world they leave: what they
// carry is at its place again, the fight goes on without them, and the scene
// is over when it is empty.
func (s *Server) questMoves(p *player) {
	s.leaveFight(p)
	p.q.hand, p.q.dropped, p.q.hops, p.q.walk, p.q.more = nil, nil, nil, nil, questMore{}
	p.q.toldIn = -1 // the game forgets it all, also when they are back at once
	c := p.q.scene
	if c == nil {
		return
	}
	p.q.scene, p.q.doors, p.q.slip = nil, nil, questSlip{}
	if v, ok := s.current(p); ok && v.q.ID == c.quest && v.q.SceneOf(v.i) == c.id {
		p.q.left, p.q.leftAt = v.key(), s.now
	}
	c.players = slices.DeleteFunc(c.players, func(o *player) bool { return o == p })
	if len(c.players) == 0 {
		s.questScenesOn = slices.DeleteFunc(s.questScenesOn, func(o *questScene) bool { return o == c })
	}
}
