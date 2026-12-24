package server

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The party's lantern (#485, docs/skills.md): one for a party in a dungeon
// run, and one for a party in the Keep's wards. Playing well together fills
// it, it never drains, and when it is full anybody's key calls the Old
// Keeper (giant.go). It keeps what each keeper added only to hold the most
// one may add; that is never told to anybody.

const (
	// What fills the lantern, as shares of it.
	lanternHelp  = 0.12 // a friend helped up
	lanternMix   = 0.06 // two skills mixed: half from each keeper
	lanternDodge = 0.04 // a dodge just in time
	lanternHit   = 0.01 // a hit that lands or a friend mended, no more often than the flow lets it

	// lanternFlow is the most hits and mending fill in a second, for a
	// whole party; lanternFlowAlone for a keeper alone.
	lanternFlow      = 0.01
	lanternFlowAlone = 0.007
	// lanternMost is the most one keeper fills in lanternWindow seconds, but
	// for helping up; lanternMostAlone for a keeper alone.
	lanternMost      = 0.05
	lanternMostAlone = 0.09
	lanternWindow    = 10.0
	// lanternAgain is how long helping the same friend up does not count
	// again.
	lanternAgain = 60.0
	// lanternStep is the least change a game is told of, but for the full.
	lanternStep = 0.005
	// lanternKept is how long the lantern of a party in the Keep is kept
	// with nobody of it in a ward.
	lanternKept = 60.0

	keyHold = 1.0 // how long the first holds the key
	keyWait = 8.0 // how long their friends have
)

// lantern is a party's.
type lantern struct {
	r     *run        // the dungeon run it is of, or nil in the Keep
	pt    *party      // the party in the Keep
	solo  *player     // the keeper there with no party
	scene *questScene // the set piece it is in, of a quest (quest_lantern.go)
	free  bool        // a lesson's (#467): it works with no fight round it
	seen  float64     // when one of its keepers was last there
	full  float64
	flow  float64 // what hits and mending may still fill now
	at    float64 // when flow was worked out
	added map[*player]*added
	helps map[*player]float64 // when each was last helped up, and it counted
	told  map[*player]float64
	press map[*player]float64 // who holds the key before anybody has started, since when
	call  *call
	giant *giant // the Old Keeper, while he is here for them
}

// added is what a keeper filled in the window that started at from.
type added struct{ from, much float64 }

// call is the key being held.
type call struct {
	from, until float64
	keepers     []*player // who was there as it started, and who came
	family      map[*player]int
	yes         map[*player]bool
}

// keepers gives who the lantern is of, now.
func (l *lantern) keepers(s *Server) []*player {
	if l.r != nil {
		return l.r.players
	}
	if l.scene != nil {
		return l.scene.players
	}
	of := []*player{l.solo}
	if l.pt != nil {
		of = l.pt.members
	}
	return slices.DeleteFunc(slices.Clone(of), func(p *player) bool {
		return p == nil || !p.here || p.in != proto.Land || !l.free && p.inWard == nil
	})
}

// lanternOf gives the lantern of a keeper's party, made if it has none yet:
// nil where there is none, in Sparring and out on the land.
func (s *Server) lanternOf(p *player) *lantern {
	r := s.runOf(p)
	if r != nil && r.delve == nil && r.kw == nil {
		return nil
	}
	return s.lanternIn(p, r)
}

func (s *Server) lanternIn(p *player, r *run) *lantern {
	if r != nil && r.delve == nil {
		r = nil
	}
	if r == nil && p.q.scene != nil {
		return s.sceneLantern(p.q.scene)
	}
	if r == nil && p.in != proto.Land {
		return nil
	}
	// A party of two becomes no party when one keeper drops out. Its party
	// object still has the keeper who remains, and its lantern must remain
	// theirs: a new solo lantern would lose the light and the call they made
	// together.
	if r == nil && p.party == nil {
		for _, l := range s.lanterns {
			if l.r == nil && l.scene == nil && l.pt != nil && len(l.pt.members) == 1 && l.pt.members[0] == p {
				return l
			}
		}
	}
	for _, l := range s.lanterns {
		if r != nil && l.r == r || r == nil && l.r == nil && l.scene == nil && (l.pt != nil && l.pt == p.party || l.pt == nil && p.party == nil && l.solo == p) {
			return l
		}
	}
	l := newLantern(s.now)
	l.r = r
	if r == nil {
		if l.pt = p.party; l.pt == nil {
			l.solo = p
		}
	}
	s.lanterns = append(s.lanterns, l)
	return l
}

func newLantern(now float64) *lantern {
	return &lantern{seen: now, at: now, added: map[*player]*added{}, helps: map[*player]float64{}, told: map[*player]float64{}, press: map[*player]float64{}}
}

// lanternAdds fills the lantern of a keeper's party by what they did, up to
// the most one keeper may.
func (s *Server) lanternAdds(p *player, share float64) {
	if s.runOf(p) == nil || !(share > 0) {
		return
	}
	l := s.lanternOf(p)
	if l == nil || !l.fills() {
		return
	}
	most := lanternMost
	if len(l.keepers(s)) == 1 {
		most = lanternMostAlone
	}
	a := l.added[p]
	if a == nil || s.now >= a.from+lanternWindow {
		a = &added{from: s.now}
		l.added[p] = a
	}
	share = min(share, most-a.much)
	if share <= 0 {
		return
	}
	a.much += share
	l.fill(share)
}

// fills says whether anything fills the lantern now: not while they call
// him or he is here.
func (l *lantern) fills() bool { return l.full < 1 && l.call == nil && l.giant == nil }

func (l *lantern) fill(share float64) {
	if l.full += share; l.full > 1-1e-9 {
		l.full = 1
	}
}

// lanternWorks is a hit that landed on a creature, or a friend mended.
func (s *Server) lanternWorks(p *player) {
	if r := s.runOf(p); r == nil || r.delve == nil && r.kw == nil {
		return
	}
	l := s.lanternOf(p)
	if l == nil || !l.fills() {
		return
	}
	flow := lanternFlow
	if len(l.keepers(s)) == 1 {
		flow = lanternFlowAlone
	}
	l.flow = min(lanternHit, l.flow+(s.now-l.at)*flow)
	l.at = s.now
	if l.flow <= 0 {
		return
	}
	was := l.full
	s.lanternAdds(p, l.flow)
	l.flow = max(0, l.flow-(l.full-was))
}

// lanternHelped is a friend a keeper helped up, or stood up with a skill.
// The same friend counts once a minute, and no other bound holds it.
func (s *Server) lanternHelped(friend *player) {
	l := s.lanternOf(friend)
	if l == nil || s.runOf(friend) == nil || !l.fills() {
		return
	}
	if at, ok := l.helps[friend]; ok && s.now < at+lanternAgain {
		return
	}
	l.helps[friend] = s.now
	l.fill(lanternHelp)
}

// lanternMixed is a mix of two keepers' skills (#484): half of it from each.
func (s *Server) lanternMixed(a, b *player) {
	if a == b {
		return
	}
	s.lanternAdds(a, lanternMix/2)
	s.lanternAdds(b, lanternMix/2)
}

// lessonLantern fills the lantern of a keeper's party in a lesson on the
// land (#467), with no fight round it. Once it is full the key calls the
// Old Keeper's short visit (arrival).
func (s *Server) lessonLantern(p *player, share float64) {
	if l := s.lanternIn(p, s.runOf(p)); l != nil && l.fills() && share > 0 {
		l.free, l.seen = true, s.now
		l.fill(share)
	}
}

// holdKey is a keeper who holds the lantern's key, or lets it go. The first
// holds it for keyHold seconds. Everybody after them is in as soon as they
// hold it, and stays in: nobody is asked to hold still.
func (s *Server) holdKey(p *player, on bool) {
	l := s.lanternIn(p, s.runOf(p))
	if l == nil {
		return
	}
	switch {
	case !on:
		delete(l.press, p)
	case l.call != nil:
		s.joinCall(l, p)
	case l.giant != nil:
		s.joinGiant(l, p)
	case l.full >= 1:
		if _, held := l.press[p]; !held {
			l.press[p] = s.now
		}
	}
}

// joinCall is a keeper who holds the key with the others.
func (s *Server) joinCall(l *lantern, p *player) {
	c := l.call
	if c.yes[p] || !slices.Contains(l.keepers(s), p) {
		return
	}
	if !slices.Contains(c.keepers, p) {
		c.keepers = append(c.keepers, p)
	}
	c.yes[p] = true
	c.family[p] = familyOf(p)
	l.tell(s, proto.KeyHeld{Who: p.number, On: true, From: c.from, Until: c.until, At: s.now})
}

// familyOf gives the family of the weapon a keeper has in hand.
func familyOf(p *player) int {
	f, _ := p.weapon().Kind.Family()
	return int(f)
}

// tell tells the lantern's keepers something.
func (l *lantern) tell(s *Server, e proto.Event) {
	for _, p := range l.keepers(s) {
		p.out = append(p.out, e)
	}
}

// startCall is the key held long enough: the friends have keyWait seconds.
func (s *Server) startCall(l *lantern, p *player) {
	l.call = &call{from: s.now, until: s.now + keyWait, keepers: slices.Clone(l.keepers(s)), family: map[*player]int{}, yes: map[*player]bool{}}
	for _, o := range l.call.keepers {
		l.call.family[o] = familyOf(o)
	}
	held := l.press
	l.press = map[*player]float64{}
	s.joinCall(l, p)
	for _, o := range l.call.keepers {
		if _, ok := held[o]; ok {
			s.joinCall(l, o)
		}
	}
}

// answered gives who is in: who holds the key, who is down, whose place
// lights by itself, and who is not there any more, by choice or by a lost
// connection.
func (l *lantern) answered(s *Server) []*player {
	there := l.keepers(s)
	var in []*player
	for _, p := range l.call.keepers {
		if l.call.yes[p] || p.down || !slices.Contains(there, p) {
			in = append(in, p)
		}
	}
	return in
}

// fightOn says whether there is a fight for him to come to.
func (l *lantern) fightOn(s *Server) bool {
	for _, p := range l.keepers(s) {
		if r := s.runOf(p); r != nil && len(r.foes) > 0 && (r.delve == nil || r.phase == proto.DungeonFight) {
			return true
		}
	}
	return false
}

// tickLanterns moves every lantern, its call and the Old Keeper on to now.
func (s *Server) tickLanterns() {
	s.tickLessons()
	for _, l := range slices.Clone(s.lanterns) {
		there := l.keepers(s)
		if len(there) > 0 {
			l.seen = s.now
		}
		if l.call != nil {
			s.tickCall(l, there)
		} else if l.giant == nil && l.full >= 1 && !s.giantIn(l, there) {
			s.tickPress(l, there)
		}
		if l.giant != nil {
			s.tickGiant(l)
		}
		if l.call != nil || l.giant != nil && !l.giant.stood {
			for _, p := range there {
				if p.down { // the ward does not send them home: he stands them up
					p.homeAt = max(p.homeAt, s.now+1)
				}
			}
		}
		for _, p := range there {
			if l.told[p] != l.full && (l.full == 0 || l.full == 1 || math.Abs(l.full-l.told[p]) >= lanternStep) {
				l.told[p] = l.full
				p.out = append(p.out, proto.Lantern{Full: l.full, At: s.now})
			}
		}
	}
	s.lanterns = keepIf(s.lanterns, func(l *lantern) bool {
		if l.giant != nil {
			return true
		}
		if l.r != nil {
			return slices.Contains(s.dungeons, l.r)
		}
		if l.scene != nil {
			return slices.Contains(s.questScenesOn, l.scene)
		}
		return s.now < l.seen+lanternKept && (l.pt == nil || len(l.pt.members) > 0)
	})
}

// tickPress starts the call once the key was held long enough where he may
// come.
func (s *Server) tickPress(l *lantern, there []*player) {
	for _, p := range there {
		since, held := l.press[p]
		if !held || s.now < since+keyHold-1e-9 {
			continue
		}
		if l.fightOn(s) || l.free {
			s.startCall(l, p)
			return
		}
	}
}

// tickCall lights the places of those who are down, and has him come when
// everybody is in or the time is over: he always comes.
func (s *Server) tickCall(l *lantern, there []*player) {
	c := l.call
	if len(there) == 0 {
		l.call = nil // everybody went home
		return
	}
	for _, p := range c.keepers {
		if p.down && slices.Contains(there, p) {
			s.joinCall(l, p)
		}
	}
	in := l.answered(s)
	if len(in) < len(c.keepers) && s.now < c.until {
		return
	}
	// Nobody waits any more: the games end their countdown.
	for _, p := range in {
		l.tell(s, proto.KeyHeld{Who: p.number, On: true, At: s.now})
	}
	var parts [progress.Families]int
	for _, p := range in {
		parts[c.family[p]]++
	}
	if l.scene != nil {
		s.lessonCalled(l, c.keepers, in)
		return
	}
	if l.fightOn(s) {
		s.giantComes(l, giantFights, parts, c.keepers, in)
		return
	}
	// The last enemy went first. He comes all the same, and nods.
	s.giantComes(l, giantNods, [progress.Families]int{1, 1, 1, 1}, c.keepers, in)
	s.giantKeeps(l)
}

// spared says whether the Old Keeper is on his way to a run whose keepers
// are all down: he stands them up, so the party has not fallen.
func (s *Server) spared(r *run) bool {
	for _, l := range s.lanterns {
		if l.r == r && r != nil && (l.call != nil || l.giant != nil && l.giant.kind == giantFights && !l.giant.stood) {
			return true
		}
	}
	return false
}
