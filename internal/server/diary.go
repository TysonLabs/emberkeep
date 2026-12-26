package server

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/journal"
	"github.com/TysonLabs/emberkeep/internal/playtest"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/version"
)

// The server's part of the playtest journal (#622,
// docs/playtest-journal.md). It only listens: nothing here changes the game,
// and with no journal kept every call returns at once. The writer has a
// goroutine of its own, so a Tick never waits for the disk.

const (
	// meleeQuiet is how long nobody in a fight hits or is attacked before it
	// is over, in seconds, and meleeDone how long once every creature in it
	// is beaten: the next pack is then a fight of its own.
	meleeQuiet = 8.0
	meleeDone  = 3.0
	// blowOpens is how long before the first hit of a fight a blow may have
	// started to count in it: that of the hit itself.
	blowOpens = 3.0
)

// diary is what the server keeps to write its journal.
type diary struct {
	out    *journal.Writer
	fights []*melee
	last   map[*player]lastBlow // the last blow started out of a fight
}

type lastBlow struct {
	skill string
	at    float64
}

// melee is a fight that goes on: who hit whom, one with another.
type melee struct {
	in          int
	start, last float64
	where       journal.Where
	keepers     map[*player]*meleeKeeper
	foes        map[*thing]*meleeFoe
}

type meleeKeeper struct {
	journal.Fighter
	away, above float64 // the sums
	down        bool    // they fell, and did not hit again
}

type meleeFoe struct {
	name            string
	level, most     int
	left            int // its health after the last hit, or mending
	beaten          bool
	slipped         bool // it got away
	attacks, landed int
}

// KeepJournal has the server write the playtest journal with out, from now
// until EndJournal. Call both where the server is used.
func (s *Server) KeepJournal(out *journal.Writer) {
	s.diary = &diary{out: out, last: map[*player]lastBlow{}}
	out.Line(journal.Session{Head: s.diaryHead(journal.EventStart), Seed: s.land.Seed, Version: version.Version, Capacity: s.capacity})
	for _, p := range s.players {
		if p.here {
			s.diaryHere(p, journal.EventJoin)
		}
	}
}

// EndJournal writes the fights that still go on and that the server stops.
// The writer is the caller's to close.
func (s *Server) EndJournal() {
	d := s.diary
	if d == nil {
		return
	}
	for _, m := range slices.Clone(d.fights) {
		s.diaryOver(m)
	}
	for _, p := range s.players {
		if p.here {
			s.diaryHere(p, journal.EventLeave)
		}
	}
	d.out.Line(journal.Session{Head: s.diaryHead(journal.EventStop)})
	s.diary = nil
}

func (s *Server) diaryHead(event string) journal.Head {
	return journal.Head{Event: event, At: time.Now(), T: tenth(s.now)}
}

func tenth(v float64) float64 { return math.Round(v*10) / 10 }

func (s *Server) diaryWho(p *player) journal.Who {
	w := journal.Who{Keeper: p.name, Level: p.char.Level, Weapon: "bare hands"}
	if f := p.char.Hand; f.Built() {
		w.Weapon, w.WeaponLevel = f.ID(), p.char.Weapons[f].Level
	}
	return w
}

// diaryWhere names where a keeper is.
func (s *Server) diaryWhere(p *player) journal.Where {
	w := journal.Where{Pos: [3]float64{tenth(p.pos[0]), tenth(p.pos[1]), tenth(p.pos[2])}}
	r := s.runOf(p)
	switch {
	case r != nil && r.delve != nil:
		w.Place = r.delve.d.Name + ", room " + strconv.Itoa(r.delve.room+1)
	case p.in == proto.Grounds:
		w.Place = "the training grounds"
	case inScene(p.in):
		w.Place = "a quest's place"
	case p.in != proto.Land:
		w.Place = "a workshop"
	case p.inWard != nil && p.inWard.name != "":
		w.Place = p.inWard.name
	default:
		w.Place = s.land.PlaceName(p.pos[0], p.pos[2])
	}
	return w
}

// foeNames are what a creature of each kind of thing is called.
var foeNames = func() map[int]string {
	out := map[int]string{
		proto.MeadowSproutling: "Sproutling", proto.MeadowBrambleback: "Brambleback", proto.Seedling: "Seedling",
	}
	for id, kind := range kindNumbers {
		if k := creature.Named(id); k != nil {
			out[kind] = k.Name
		} else {
			out[kind] = id
		}
	}
	return out
}()

func foeName(kind int) string {
	if n := foeNames[kind]; n != "" {
		return n
	}
	return fmt.Sprintf("creature %d", kind)
}

func (s *Server) diaryHere(p *player, event string) {
	if s.diary == nil {
		return
	}
	s.diary.out.Line(journal.Presence{Head: s.diaryHead(event), Who: s.diaryWho(p)})
	if event == journal.EventLeave {
		delete(s.diary.last, p)
	}
	if event == journal.EventJoin {
		s.diaryScene(p)
	}
}

// diaryRestart ends a keeper's fights, for a playtest scene that starts, and
// gives what to call when the keeper is set up: it writes the scene. The
// journal says nothing in between, for no XP or quest step of the setting up
// is one that was played.
func (s *Server) diaryRestart(p *player) func() {
	d := s.diary
	if d == nil {
		return func() {}
	}
	for _, m := range slices.Clone(d.fights) {
		if m.keepers[p] != nil {
			s.diaryOver(m)
		}
	}
	delete(d.last, p)
	s.diary = nil
	return func() {
		s.diary = d
		s.diaryScene(p)
	}
}

// diaryScene writes the playtest scene a keeper is in, if there is one, and
// the quest step they are on.
func (s *Server) diaryScene(p *player) {
	if s.scene.ID != "" {
		s.diary.out.Line(journal.SceneLine{Head: s.diaryHead(journal.EventScene), Who: s.diaryWho(p), Scene: SceneOf(s.scene)})
	}
	if v, ok := s.current(p); ok {
		s.diaryQuest(p, v.q.ID, v.s.ID, journal.QuestOn)
	}
}

// SceneOf gives a playtest scene as a journal has it.
func SceneOf(c playtest.Scene) journal.Scene {
	out := journal.Scene{ID: c.ID, Name: c.Name, Level: c.Level, Weapon: "bare hands", Ask: c.Ask}
	if len(c.Weapons) > 0 {
		out.Weapon = c.Weapons[0].ID
	}
	return out
}

// melee gives the fight of a keeper and a creature, which begins if they are
// in none. Two fights that meet become one.
func (d *diary) melee(s *Server, p *player, t *thing) (*meleeKeeper, *meleeFoe) {
	var m *melee
	for _, o := range slices.Clone(d.fights) {
		_, mine := o.keepers[p]
		_, its := o.foes[t]
		switch {
		case !mine && !its:
		case o.in != p.in:
			// They have gone to another world, and that fight is over.
			s.diaryOver(o)
		case m == nil:
			m = o
		default:
			m.takes(o)
			d.fights = slices.DeleteFunc(d.fights, func(x *melee) bool { return x == o })
		}
	}
	if m == nil {
		m = &melee{in: p.in, start: s.now, where: s.diaryWhere(p), keepers: map[*player]*meleeKeeper{}, foes: map[*thing]*meleeFoe{}}
		d.fights = append(d.fights, m)
	}
	m.last = s.now
	f := m.keepers[p]
	if f == nil {
		f = &meleeKeeper{Fighter: journal.Fighter{Who: s.diaryWho(p), Lowest: p.health, Most: p.most(), Skills: map[string]int{}}}
		if b := d.last[p]; b.skill != "" && s.now-b.at <= blowOpens {
			f.Skills[b.skill]++
		}
		delete(d.last, p)
		m.keepers[p] = f
	}
	c := m.foes[t]
	if c == nil {
		c = &meleeFoe{name: foeName(t.kind), level: t.level, left: t.health}
		m.foes[t] = c
	}
	c.most = max(c.most, t.most)
	return f, c
}

// takes joins another fight, which began with none of the same in it, to m.
func (m *melee) takes(o *melee) {
	if o.start < m.start {
		m.start, m.where = o.start, o.where
	}
	maps.Copy(m.keepers, o.keepers)
	maps.Copy(m.foes, o.foes)
}

// diaryBlow counts a blow that a keeper starts.
func (s *Server) diaryBlow(p *player, skill *combat.Skill) {
	d := s.diary
	if d == nil {
		return
	}
	name := skill.Name
	if name == "" {
		name = "basic attack"
	}
	for _, m := range d.fights {
		if f := m.keepers[p]; f != nil && m.in == p.in {
			f.Skills[name]++
			return
		}
	}
	d.last[p] = lastBlow{name, s.now}
}

// diaryHit is a keeper's hit that took health from a creature.
func (s *Server) diaryHit(p *player, t *thing, harm int) {
	if s.diary == nil {
		return
	}
	f, c := s.diary.melee(s, p, t)
	c.left = t.health
	f.Gave += harm
	f.Hits++
	f.away += flat(p.pos, t.pos)
	f.above += p.pos[1] - t.pos[1]
	f.down = false
}

// diaryStruck is a creature's hit on a keeper, for the health it took.
func (s *Server) diaryStruck(p *player, by *thing, harm int, blocked bool) {
	if s.diary == nil {
		return
	}
	f, _ := s.diary.melee(s, p, by)
	f.Took += harm
	f.Lowest = min(f.Lowest, p.health)
	f.Struck++
	if blocked {
		f.Blocks++
	}
	if p.health > 0 {
		return
	}
	f.Falls++
	f.down = true
	s.diary.out.Line(journal.Fall{Head: s.diaryHead(journal.EventFall), Who: s.diaryWho(p), Where: s.diaryWhere(p),
		By: foeName(by.kind), ByLevel: by.level, Harm: harm})
}

func (s *Server) diaryDodge(p *player, t *thing) {
	if s.diary == nil {
		return
	}
	f, _ := s.diary.melee(s, p, t)
	f.Dodges++
}

// diaryMended notes that a boss mended itself. A creature that is whole again
// because nobody is there to fight it is not told: what counts is how far the
// keepers came.
func (s *Server) diaryMended(t *thing) {
	if s.diary == nil {
		return
	}
	for _, m := range s.diary.fights {
		if c := m.foes[t]; c != nil {
			c.left = t.health
		}
	}
}

// diaryAttack counts a creature's attack as it lands, on somebody or on
// nobody, in a fight it is in.
func (s *Server) diaryAttack(t *thing, hit bool) {
	if s.diary == nil {
		return
	}
	for _, m := range s.diary.fights {
		if c := m.foes[t]; c != nil {
			c.attacks++
			if hit {
				c.landed++
			}
			m.last = s.now
			return
		}
	}
}

func (s *Server) diaryBeaten(t *thing) {
	if s.diary == nil {
		return
	}
	for _, m := range s.diary.fights {
		if c := m.foes[t]; c != nil {
			c.beaten = true
			m.last = s.now
			return
		}
	}
}

// diarySlipped notes a creature that got away: the fight is over without it.
func (s *Server) diarySlipped(t *thing) {
	if s.diary == nil {
		return
	}
	for _, m := range s.diary.fights {
		if c := m.foes[t]; c != nil {
			c.slipped, c.left, m.last = true, t.health, s.now
			return
		}
	}
}

// diaryTick writes the fights that are over.
func (s *Server) diaryTick() {
	if s.diary == nil {
		return
	}
	for _, m := range slices.Clone(s.diary.fights) {
		quiet := meleeQuiet
		if m.won() {
			quiet = meleeDone
		}
		if s.now-m.last >= quiet {
			s.diaryOver(m)
		}
	}
}

func (m *melee) won() bool {
	for _, c := range m.foes {
		if !c.beaten && !c.slipped {
			return false
		}
	}
	return true
}

func (m *melee) away() bool {
	for _, c := range m.foes {
		if c.slipped {
			return true
		}
	}
	return false
}

func (m *melee) fell() bool {
	for _, f := range m.keepers {
		if !f.down {
			return false
		}
	}
	return true
}

// diaryOver writes a fight and forgets it.
func (s *Server) diaryOver(m *melee) {
	d := s.diary
	d.fights = slices.DeleteFunc(d.fights, func(x *melee) bool { return x == m })
	e := journal.Fight{Head: s.diaryHead(journal.EventFight), Where: m.where, Secs: tenth(m.last - m.start), End: journal.EndLeft}
	quiet := s.now - m.last
	e.At, e.T = e.At.Add(-time.Duration(quiet*float64(time.Second))), tenth(m.last)
	switch {
	case m.won() && m.away():
		e.End = journal.EndAway
	case m.won():
		e.End = journal.EndWon
	case m.fell():
		e.End = journal.EndFell
	}
	for _, f := range m.keepers {
		if f.Hits > 0 {
			f.Away, f.Above = tenth(f.away/float64(f.Hits)), tenth(f.above/float64(f.Hits))
		}
		e.Keepers = append(e.Keepers, f.Fighter)
	}
	slices.SortFunc(e.Keepers, func(a, b journal.Fighter) int { return strings.Compare(a.Keeper, b.Keeper) })
	kinds := map[string]*journal.Foe{}
	for _, c := range m.foes {
		key := fmt.Sprintf("%s %d", c.name, c.level)
		k := kinds[key]
		if k == nil {
			k = &journal.Foe{Name: c.name, Level: c.level}
			kinds[key] = k
		}
		k.Count++
		k.Health += c.most
		k.Attacks += c.attacks
		k.Landed += c.landed
		if c.beaten {
			k.Beaten++
		} else {
			k.Left += c.left
		}
	}
	for _, key := range slices.Sorted(maps.Keys(kinds)) {
		e.Foes = append(e.Foes, *kinds[key])
	}
	d.out.Line(e)
}

// xpWords are what gave XP.
var xpWords = [proto.XPFors]string{"", "enemy", "chest", "clear", "daily", "secret", "bounty", "quest"}

func (s *Server) diaryXP(p *player, g progress.Gains, what proto.XPFor) {
	if s.diary == nil || g.XP == 0 {
		return
	}
	s.diary.out.Line(journal.XP{Head: s.diaryHead(journal.EventXP), Who: s.diaryWho(p), Place: s.diaryWhere(p).Place,
		XP: g.XP, For: xpWords[what], Up: p.char.Level != g.KeeperFrom})
}

func (s *Server) diaryLoot(p *player, f gear.Found) {
	if s.diary == nil {
		return
	}
	var items []string
	add := func(n int, what string) {
		if n > 0 {
			items = append(items, strconv.Itoa(n)+" "+what)
		}
	}
	for _, x := range f.Pieces {
		items = append(items, s.gearTuning().Name(x))
	}
	add(f.Essence, "essence")
	for _, id := range slices.Sorted(maps.Keys(f.Materials)) {
		add(f.Materials[id], id)
	}
	add(f.Fragments, "fragments")
	add(f.Embers, "embers")
	s.diary.out.Line(journal.Loot{Head: s.diaryHead(journal.EventLoot), Who: s.diaryWho(p), Place: s.diaryWhere(p).Place, Items: items})
}

func (s *Server) diaryQuest(p *player, quest, step, act string) {
	if s.diary == nil {
		return
	}
	s.diary.out.Line(journal.Quest{Head: s.diaryHead(journal.EventQuest), Who: s.diaryWho(p), Quest: quest, Step: step, Act: act})
}
