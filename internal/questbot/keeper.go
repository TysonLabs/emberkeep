package questbot

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// keeper is one robot: what its game has been told, and what it is at.
type keeper struct {
	p     *play
	n     int // from 0
	hello proto.Hello
	who   int
	land  worldgen.Land

	realm int // the world it is in: proto.Land and the others
	pos   [3]float64
	yaw   float64
	down  bool

	journal quest.Journal
	char    progress.Character
	kit     gear.Kit
	mark    proto.QuestMarker
	props   map[thingOf]proto.QuestProp
	doing   string // the step it does: of steps in any order, not always the first
	moved   bool   // one of them is another way since Config.Watch saw them
	cast    map[string]proto.CastAt
	foes    map[int]proto.Thing
	talks   []proto.TalkOpened // opened and not yet read
	rewards int
	notes   []string // the last few, for the message of a robot that is stuck
	fault   error
	said    []string // every talk of the quest they were told

	step    string          // the step it is on
	stepAt  float64         // since when
	outs    int             // how often it has left the game on this step
	counted bool            // the step had some of it done when it last left
	acted   float64         // when it last asked for something
	fights  bool            // its weapon is out
	built   bool            // its house stands
	pours   float64         // when it may put its healing circle down again (mend.go)
	covers  map[int]float64 // when it last threw at each creature (scene.go)

	fell float64    // when it fell off a way, 0 for not (trail.go)
	lamp [3]float64 // and where it must be again
	slid bool       // it did so once

	clock float64 // the server's time less the robot's, from the last note

	danger   proto.WindUp // the last danger shape, and until when it matters (dodge.go)
	dangerTo float64
}

// thingOf names one of a prop's things.
type thingOf struct {
	prop string
	spot int
}

func (k *keeper) handle(r proto.Request) { k.p.s.Handle(k.who, r) }

// join joins the game, for the first time or again.
func (k *keeper) join() error {
	who, err := k.p.s.Join(k.hello)
	if err != nil {
		return fmt.Errorf("questbot: %s cannot join: %w", k.hello.Name, err)
	}
	if s, ok := k.p.s.(interface{ WaitForStages() }); ok {
		s.WaitForStages()
	}
	k.who, k.realm, k.down, k.fights, k.talks = who, proto.Land, false, false, nil
	k.forget()
	k.hear()
	return nil
}

// forget forgets what was in the world the keeper left.
func (k *keeper) forget() {
	k.mark = proto.QuestMarker{}
	k.props, k.cast, k.foes = map[thingOf]proto.QuestProp{}, map[string]proto.CastAt{}, map[int]proto.Thing{}
	k.dangerTo = 0
}

func (k *keeper) entry() (quest.Entry, bool) { return k.journal.Quest(k.p.q.ID) }

func (k *keeper) has(weapon string) bool {
	t, ok := progress.TypeByID(weapon)
	return ok && k.char.Has(t)
}

func (k *keeper) wrong(format string, a ...any) {
	if k.fault == nil {
		e, _ := k.entry()
		k.fault = fmt.Errorf("questbot: %s, %s, on step %s: %s", k.p.q.ID, k.hello.Name, e.Step, fmt.Sprintf(format, a...))
	}
}

// hear takes what the server said.
func (k *keeper) hear() {
	for _, e := range k.p.s.Events(k.who) {
		switch e := e.(type) {
		case proto.Welcome:
			land, err := worldgen.Make(e.Seed, e.Players, hexgrid.Layout(e.Layout), e.KeepStage, e.Zones)
			if err != nil {
				panic(err) // the bot's own server, of the same build
			}
			k.land, k.pos = land, e.At
		case proto.KeepStage:
			k.land.KeepStage = e.Stage
		case proto.Entered:
			k.forget()
			k.realm, k.pos, k.yaw, k.fights = e.World, e.At, e.Yaw, false
		case proto.Journal:
			k.newJournal(e.Journal)
		case proto.Progress:
			k.char = e.Character
		case proto.Gear:
			k.kit = e.Kit
		case proto.QuestMarker:
			if e.Quest == k.p.q.ID || len(e.Marks) == 0 {
				k.mark = e
			}
		case proto.QuestProp:
			if e.Quest == k.p.q.ID {
				k.props[thingOf{e.Prop, e.Spot}] = e
				k.moved = true
			}
		case proto.CastAt:
			k.clock = e.At - k.p.now
			k.cast[e.Who] = e
		case proto.TalkOpened:
			if e.Quest == k.p.q.ID {
				k.said = append(k.said, e.Talk)
			}
			if !e.Small {
				k.talks = append(k.talks, e)
			}
		case proto.QuestReward:
			if e.Quest == k.p.q.ID {
				k.rewards++
			}
		case proto.QuestNote:
			k.clock = e.At - k.p.now
			k.note(e)
		case proto.Thing:
			if e.Kind != proto.Dummy {
				k.foes[e.ID] = e
			}
		case proto.ThingMoved:
			if f, ok := k.foes[e.ID]; ok {
				f.Pos = e.Pos
				k.foes[e.ID] = f
			}
		case proto.Hurt:
			if f, ok := k.foes[e.ID]; ok {
				if f.Health = e.Health; f.Health <= 0 {
					delete(k.foes, e.ID)
				} else {
					k.foes[e.ID] = f
				}
			}
		case proto.WindUp:
			k.danger, k.dangerTo = e, k.p.now+e.WindUp
		case proto.Vanished:
			delete(k.foes, e.ID)
		case proto.Downed:
			k.down = k.down || e.Who == k.who
		case proto.Up:
			if e.Who == k.who {
				k.down, k.pos, k.fights = false, e.Pos, false
				// The server heeds no step until it hears they are there.
				k.handle(proto.Moved{Pos: k.pos, Yaw: k.yaw, Aim: k.yaw})
			}
		}
	}
}

func (k *keeper) note(n proto.QuestNote) {
	names := []string{"taken", "step", "counted", "done", "refused", "nudge", "show", "again", "joined"}
	name := fmt.Sprint(n.Note)
	if n.Note >= 0 && n.Note < len(names) {
		name = names[n.Note]
	}
	k.notes = append(k.notes, fmt.Sprintf("%s %s %d/%d", name, n.Step, n.Count, n.Of))
	if len(k.notes) > 5 {
		k.notes = k.notes[1:]
	}
}

// newJournal takes a journal, and holds that a quest never goes back.
func (k *keeper) newJournal(j quest.Journal) {
	was, had := k.entry()
	k.journal = j
	now, has := k.entry()
	switch {
	case !had:
	case !has:
		k.wrong("the quest is gone from the journal")
	case was.Done && !now.Done:
		k.wrong("the quest was done and is on step %s", now.Step)
	case !now.Done && k.p.q.Step(now.Step) < 0:
		k.wrong("the quest has no step %q", now.Step)
	case !now.Done && k.p.q.Step(now.Step) < k.p.q.Step(was.Step):
		k.wrong("the quest went back from step %s to %s", was.Step, now.Step)
	}
}

// saw tells what the keeper knows, for a message.
func (k *keeper) saw() string {
	e, _ := k.entry()
	var props, cast []string
	for t, p := range k.props {
		props = append(props, fmt.Sprintf("%s_%d in state %d of %d at %.0f", t.prop, t.spot, p.State, p.Who, p.Pos))
	}
	for who, c := range k.cast {
		if c.Shown {
			cast = append(cast, fmt.Sprintf("%s at %.0f", who, c.Pos))
		}
	}
	slices.Sort(props)
	slices.Sort(cast)
	list := func(l []string) string {
		if len(l) == 0 {
			return "none"
		}
		return strings.Join(l, ", ")
	}
	return fmt.Sprintf("in world %d at %.0f, count %d, marks done %v, gold marks %.0f, things: %s; cast: %s; %d foes; last notes: %s",
		k.realm, k.pos, e.Count, e.Marks, k.mark.Marks, list(props), list(cast), len(k.foes), list(k.notes))
}

// How the robot moves: at a keeper's sprint, but a long way is a hop.
const (
	speed   = 14.0 // blocks a second
	longWay = 24.0
	hopTo   = 10.0 // how far from the place a hop ends
)

func apart(a, b [3]float64) float64 {
	return math.Hypot(math.Hypot(a[0]-b[0], a[2]-b[2]), a[1]-b[1])
}

// walk goes towards a point for a tick, and says whether the keeper is
// within so many blocks of it.
func (k *keeper) walk(to [3]float64, within float64) bool {
	d := apart(k.pos, to)
	if d <= within {
		return true
	}
	step := min(speed*tick, d-within*0.9)
	if d > longWay {
		step = d - hopTo
	}
	for a := range k.pos {
		k.pos[a] += (to[a] - k.pos[a]) / d * step
	}
	k.yaw = math.Atan2(to[2]-k.pos[2], to[0]-k.pos[0])
	k.handle(proto.Moved{Pos: k.pos, Yaw: k.yaw, Aim: k.yaw})
	return apart(k.pos, to) <= within
}

// ask sends a request at most once every half second.
func (k *keeper) ask(r proto.Request) {
	if k.p.now-k.acted >= 0.5 {
		k.acted = k.p.now
		k.handle(r)
	}
}

// talkOn reads every talk that is open to its end.
func (k *keeper) talkOn() {
	for _, o := range k.talks {
		q := k.p.Book.Quest(o.Quest)
		if q == nil {
			k.wrong("a talk of a quest %q was opened", o.Quest)
			continue
		}
		t, ok := q.Talk(o.Talk)
		if !ok {
			k.wrong("a talk %q was opened, and %s has none", o.Talk, o.Quest)
			continue
		}
		act := proto.TalkAct{Act: proto.TalkEnd, Who: o.Who, Quest: o.Quest, Talk: o.Talk}
		if c := t.Offered(k.journal); len(c) > 0 {
			act.Act, act.Choice = proto.TalkAnswer, c[(k.p.Answer%len(c)+len(c))%len(c)].ID
		}
		k.handle(act)
	}
	k.talks = nil
}

// outAndBack leaves the game and comes back, and holds that nothing of the
// quest was lost by it.
func (k *keeper) outAndBack() error {
	p := k.p
	was := k.journal
	e, _ := k.entry()
	p.Log("%s leaves on step %s, with %d done, and comes back", k.hello.Name, e.Step, e.Count)
	p.s.Leave(k.who)
	for range 10 {
		p.s.Tick(tick)
		p.now += tick
		for _, o := range p.keepers {
			if o != k {
				o.hear()
			}
		}
	}
	if err := k.join(); err != nil {
		return err
	}
	p.report.Left++
	if p.Keepers > 1 {
		p.party()
		return k.fault
	}
	if now, _ := k.entry(); now.Step != e.Step || now.Count != e.Count || !slices.Equal(now.Marks, e.Marks) || !slices.Equal(now.Did, e.Did) || !slices.Equal(now.Choices, e.Choices) {
		k.wrong("they left with %+v and came back to %+v", e, now)
	} else if !slices.Equal(was.Memories, k.journal.Memories) || !slices.Equal(was.Opens, k.journal.Opens) {
		k.wrong("Memories or what was opened are not the same after they came back")
	}
	return k.fault
}

// again closes the game and opens it again (Config.Again): every keeper is
// where they were in the quest.
func (p *play) again() error {
	for _, k := range p.keepers {
		k.hear() // what was on its way
	}
	s, err := p.Again()
	if err != nil {
		return err
	}
	p.s = s
	p.report.Left++
	for _, k := range p.keepers {
		e, _ := k.entry()
		was := k.journal
		if err := k.join(); err != nil {
			return err
		}
		if now, _ := k.entry(); now.Step != e.Step || now.Count != e.Count || !slices.Equal(now.Marks, e.Marks) || !slices.Equal(now.Did, e.Did) || !slices.Equal(now.Choices, e.Choices) {
			k.wrong("the game closed on %+v and opened on %+v", e, now)
		} else if !slices.Equal(was.Memories, k.journal.Memories) || !slices.Equal(was.Opens, k.journal.Opens) {
			k.wrong("Memories or what was opened are not the same after the game was closed")
		}
		if k.fault != nil {
			return k.fault
		}
	}
	p.party()
	return nil
}

// settling is how long after a step starts the keeper leaves, in seconds:
// the server has told them all of the step by then.
const settling = 0.5

// play does a tick's worth of the step the keeper is on.
func (k *keeper) play() error {
	e, ok := k.entry()
	if !ok || e.Done || k.fault != nil {
		return k.fault
	}
	if e.Step != k.step {
		k.step, k.stepAt, k.outs, k.counted, k.built = e.Step, k.p.now, 0, false, false
	}
	if k.p.Gone == e.Step && k.n > 0 && k.n == k.p.Keepers-1 {
		k.p.s.Leave(k.who)
		k.p.keepers, k.p.Keepers = k.p.keepers[:k.n], k.n
		k.p.Gone = "" // only one of them
		return nil
	}
	// The last keeper leaves as a step starts, and again when some of it is
	// done.
	if !k.p.Stay && k.n == k.p.Keepers-1 {
		switch {
		case k.outs == 0 && k.p.now-k.stepAt < settling:
			return nil
		case k.outs == 0, !k.counted && e.Count > 0:
			k.outs++
			k.counted = e.Count > 0
			if k.p.Again != nil {
				return k.p.again()
			}
			return k.outAndBack()
		}
	}
	if k.down {
		return nil
	}
	if len(k.talks) > 0 {
		k.talkOn()
		return k.fault
	}
	k.do(k.choose(e))
	return k.fault
}

// near is how close the robot goes to touch a thing or to talk.
const near = 2.0

// do does the step.
func (k *keeper) do(s *quest.Step, e quest.Entry) {
	k.doing = s.ID
	if s.WearOrHold == nil && k.away(s) || k.goesIn(s) {
		return
	}
	if s.Talk != nil && k.realm == proto.Land && k.p.q.SceneOf(k.p.q.Step(s.ID)) != "" {
		k.toMark(near) // whoever it is waits in the set piece, and not at their own place
		return
	}
	switch s.Kind {
	case quest.KindTalk:
		k.talkTo(s.Talk.Who)
	case quest.KindChoose:
		k.talkTo(s.Choose.Who)
	case quest.KindGo:
		if s.Go.Back {
			k.overRoofs(s.Go) // trail.go
		} else if !k.link(s.Go) { // scene.go
			k.goes(s.Go) // steps.go
		}
	case quest.KindFind:
		if k.opens(s.Find.Prop) {
			return
		}
		k.touch(s.Find.Prop, 0, proto.PropTake)
	case quest.KindUse:
		if s.Use.Hit != nil && k.p.now-k.stepAt < strikeFor {
			k.strike(s.Use.Prop, s.Use.Hit)
			return
		}
		if s.Use.Calls {
			k.call(s.Use.Prop)
			return
		}
		if s.Use.Aim != "" {
			k.turnMirrors(s.Use)
			return
		}
		if k.opens(s.Use.Prop) || k.inTime(s.Use) {
			return // steps.go
		}
		k.touch(s.Use.Prop, 0, proto.PropUse)
	case quest.KindOrder:
		if len(s.Order.Foes) > 0 && len(k.foes) > 0 {
			k.fight() // they hold on to it
			return
		}
		if n := len(e.Marks); n < len(s.Order.Spots) {
			k.touch(s.Order.Prop, s.Order.Spots[n], proto.PropUse)
		}
	case quest.KindCarry:
		if !k.holds(s.Carry.Prop) && k.opens(s.Carry.Prop) || k.leads(s.Carry) || k.turns(s.Carry) {
			return // steps.go
		}
		k.bring(s.Carry.Prop, s.Carry.To, func() ([3]float64, bool) {
			if len(k.marks()) > 0 && s.AnyOrder == "" {
				return k.marks()[0], true
			}
			return k.at(s.Carry.To)
		})
	case quest.KindMatch:
		// The robot knows the answer, which is in the file.
		for _, pair := range s.Match.Pairs {
			if p, _ := k.p.q.Prop(pair.Prop); !slices.Contains(e.Marks, p.Mark(1)) {
				k.bring(pair.Prop, pair.To, func() ([3]float64, bool) { return k.at(pair.To) })
				return
			}
		}
	case quest.KindDefeat, quest.KindProtect:
		if s.Defeat != nil && s.Defeat.Dodges > 0 && k.p.now-k.stepAt < strikeFor {
			k.dodge()
			return
		}
		k.fight()
	case quest.KindScene:
		if k.realm != proto.Scene {
			k.toMark(1) // the creatures out here are none of the step's
			return
		}
		if len(k.foes) > 0 && k.kind(s.Scene.Mends) {
			return // it is being nice (mend.go)
		}
		if len(k.foes) > 0 && s.Scene.Hit != nil {
			k.cover(s.Scene.Hit)
		} else if len(s.Scene.Foes) > 0 && len(k.foes) > 0 {
			k.fight()
		} else {
			k.toMark(1)
		}
	case quest.KindFollow:
		if s.Follow.Prop != "" {
			k.after(s.Follow.Prop) // trail.go
		} else if c, ok := k.cast[s.Follow.Who]; ok && c.Shown {
			if k.walk(c.Pos, near) {
				k.reached(s.Follow.Who, 0, false, c.Pos)
			}
		} else {
			k.toMark(near)
		}
	case quest.KindChase:
		if k.runsAfter(s.Chase) {
			return // steps.go
		}
		if s.Chase.Prop != "" {
			k.touch(s.Chase.Prop, 0, proto.PropTake)
		} else {
			k.catch(s.Chase.Who)
		}
	case quest.KindWearOrHold:
		k.hold(s.WearOrHold)
	case quest.KindBuild:
		if !k.built {
			k.built = true
			if err := k.house(s.Build.Checks); err != nil {
				k.wrong("%v", err)
			}
		}
	}
}

// away goes to the world the step is in, when the keeper is in another. It
// is true while they are on their way.
func (k *keeper) away(s *quest.Step) bool {
	place, ok := k.p.q.StartsAt(k.p.q.Step(s.ID))
	if !ok || len(k.marks()) > 0 {
		return false // a mark shows the way in this world
	}
	place, ok = k.p.Book.Cast.Settle(place)
	switch {
	case !ok:
		return false
	case place.In == quest.InGrounds && k.realm != proto.Grounds:
		// The grounds are travelled to from beside one's own hearth.
		if home, ok := k.at(quest.Place{In: quest.InHearth}); !ok || k.realm != proto.Land || k.walk(home, near) {
			k.ask(proto.Travel{To: proto.Grounds})
		}
		return true
	case place.In == quest.InDungeon && k.realm != proto.Dungeon:
		if k.n == 0 { // it takes the whole party
			k.ask(proto.DungeonAct{Act: proto.DungeonGo, ID: place.ID})
		}
		return true
	case (place.In == quest.InKeep || place.In == quest.InHearth || place.In == quest.InOwnLand) && k.realm != proto.Land:
		k.ask(proto.Travel{To: proto.Land})
		return true
	}
	return false
}

// marks is where the gold marks of the step are. A mark of the step before
// may still stand, and shows the way to nothing.
func (k *keeper) marks() [][3]float64 {
	if k.mark.Step != k.step {
		return nil
	}
	return k.mark.Marks
}

// toMark goes to the gold mark, and says whether the keeper is there.
func (k *keeper) toMark(within float64) bool {
	if len(k.marks()) == 0 {
		return false
	}
	if k.mark.Within > 0 {
		within = min(within, k.mark.Within*0.8)
	}
	return k.walk(k.marks()[0], within)
}

// at gives where a place is, as the keeper's game works it out.
func (k *keeper) at(p quest.Place) ([3]float64, bool) {
	if c, ok := k.cast[p.Near]; ok && c.Shown {
		return c.Pos, true
	}
	p, ok := k.p.Book.Cast.Settle(p)
	if !ok {
		return [3]float64{}, false
	}
	at := [3]float64{}
	if p.At != nil {
		at = *p.At
	}
	switch p.In {
	case quest.InScene:
		if st := k.p.Book.Stage(k.p.q.SceneOf(k.p.q.Step(k.step))); st != nil {
			at = st.At(at)
		}
	case quest.InKeep:
		if p.ID != "" {
			return k.land.KeepRoomPlace(p.ID)
		}
		return k.land.KeepPlace(at)
	case quest.InHearth, quest.InOwnLand:
		x, z := k.land.Grid().Centre(k.land.Layout.Place(k.who))
		return [3]float64{x + at[0], float64(k.land.Ground(int(x), int(z))) + at[1], z + at[2]}, true
	}
	return at, p.At != nil
}

// talkTo goes to one of the cast and talks to them.
func (k *keeper) talkTo(who string) {
	c, ok := k.cast[who]
	if !ok || !c.Shown {
		k.toMark(near)
		return
	}
	if k.walk(c.Pos, near) {
		k.reached(who, 0, false, c.Pos)
		k.ask(proto.TalkAct{Act: proto.TalkStart, Who: who, Quest: k.p.q.ID})
	}
}

// catch runs after one of the cast and takes hold of them. They are taken as
// a prop is, by their id (proto.PropAct).
func (k *keeper) catch(who string) {
	c, ok := k.cast[who]
	if !ok || !c.Shown {
		k.toMark(near)
		return
	}
	if k.walk(c.Pos, 1) {
		k.reached(who, 0, false, c.Pos)
		k.ask(proto.PropAct{Act: proto.PropTake, Quest: k.p.q.ID, Prop: who, At: c.Pos})
	}
}

// touch goes to one of a prop's things and does something to it: to the one
// at a spot, or with 0 to the nearest that is still to do.
func (k *keeper) touch(prop string, spot, act int) {
	best, far := proto.QuestProp{}, math.Inf(1)
	for t, p := range k.props {
		if t.prop != prop || spot > 0 && t.spot != spot || p.State != proto.PropHere {
			continue
		}
		if d := apart(k.pos, p.Pos); d < far || d == far && t.spot < best.Spot {
			best, far = p, d
		}
	}
	if math.IsInf(far, 1) {
		k.toMark(near)
		return
	}
	if k.walk(best.Pos, near) {
		k.reached(prop, best.Spot, false, best.Pos)
		k.ask(proto.PropAct{Act: act, Quest: k.p.q.ID, Prop: prop, Spot: best.Spot, At: best.Pos})
	}
}

// holds says whether the keeper carries one of a prop's things.
func (k *keeper) holds(prop string) bool {
	for t, p := range k.props {
		if t.prop == prop && p.State == proto.PropCarried && p.Who == k.who {
			return true
		}
	}
	return false
}

// bring picks up one of a prop's things and puts it down where to says, for
// the step's place.
func (k *keeper) bring(prop string, place quest.Place, to func() ([3]float64, bool)) {
	for t, p := range k.props {
		if t.prop == prop && p.State == proto.PropCarried && p.Who == k.who {
			if at, ok := to(); ok && k.walk(at, 1) {
				if goes, ok := k.at(place); ok {
					k.reached(prop, t.spot, true, goes)
				}
				k.ask(proto.PropAct{Act: proto.PropPut, Quest: k.p.q.ID, Prop: prop, Spot: t.spot, At: at})
			}
			return
		}
	}
	k.touch(prop, 0, proto.PropTake)
}

// hold takes a weapon in hand, or puts a keepsake on.
func (k *keeper) hold(w *quest.WearOrHold) {
	if w.Keepsake != "" {
		if p, ok := k.kit.Keepsake(w.Keepsake); ok {
			k.ask(proto.Equip{Piece: p.ID})
		} else {
			k.wrong("they have no keepsake %q to wear", w.Keepsake)
		}
		return
	}
	k.sheathe()
	if t, ok := progress.TypeByID(w.Weapon); ok {
		k.ask(proto.SetWeapon{Family: t})
	}
}

func (k *keeper) sheathe() {
	if k.fights {
		k.fights = false
		k.handle(proto.Stance{})
	}
}

// fight goes to the nearest foe, or to where they come, and strikes it.
func (k *keeper) fight() {
	foe, far := proto.Thing{}, math.Inf(1)
	at := k.pos
	if len(k.marks()) > 0 {
		at = k.marks()[0]
	}
	for _, f := range k.foes {
		if d := apart(at, f.Pos); d < far && d < 48 {
			foe, far = f, d
		}
	}
	if foe.ID == 0 {
		k.toMark(4)
		return
	}
	if !k.char.Hand.Built() {
		for _, t := range progress.AllBuilt() {
			if k.char.Has(t) {
				k.sheathe()
				k.ask(proto.SetWeapon{Family: t})
				return
			}
		}
	}
	if !k.fights {
		k.fights = true
		k.handle(proto.Stance{Fighting: true})
	}
	if k.walk(foe.Pos, near) {
		k.yaw = math.Atan2(foe.Pos[2]-k.pos[2], foe.Pos[0]-k.pos[0])
		k.handle(proto.Moved{Pos: k.pos, Yaw: k.yaw, Aim: k.yaw})
		// A long draw is a full one; a weapon that is not drawn leaves it.
		k.ask(proto.Strike{Yaw: k.yaw, Draw: 2000, Point: foe.Pos, Target: middle(foe.Pos), Seed: uint32(foe.ID)})
	}
}

// middle gives the middle of a body that stands at a place, to aim at.
func middle(feet [3]float64) [3]float64 {
	return [3]float64{feet[0], feet[1] + physics.Height/2, feet[2]}
}

var errNoRoom = errors.New("no room for the robot's house")
