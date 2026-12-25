// Package questbot is the robot player (#465): it plays a quest from its
// first step to its last on a real server, alone or as a party, as a game
// would. It speaks only the messages of internal/proto, and knows only what
// a keeper sees: the quest's file (a game has it too), the gold marks, the
// props and the cast the server tells it of. So a quest that it finishes can
// be finished, and one whose mark is wrong or whose prop never shows cannot.
//
// It walks through walls: that a place can be walked to is what
// internal/questcheck holds. In the middle of each step one keeper leaves
// the game and comes back, and nothing may be lost by it.
//
// The tests use it, for every quest of the game.
package questbot

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// Server is the server as the robot needs it: a *server.Server is one.
type Server interface {
	Join(proto.Hello) (int, error)
	Leave(who int)
	Handle(who int, r proto.Request) int
	Events(who int) []proto.Event
	Tick(dt float64)
}

// Config says how to play.
type Config struct {
	Book *quest.Book
	// Quest is the quest's id. The first keeper takes it unless they are on
	// it already, and the others go along (proto.QuestJoin), or with Each take
	// it themselves: that is all a real party can do so far.
	Quest   string
	Each    bool
	Keepers int // 1 to 4: more than one is a party
	// Hellos are how the keepers join. Left out, they are Robot 1, 2...
	Hellos []proto.Hello
	// Answer picks the talks' answers: the Answer-th, counting round.
	Answer int
	// Stay is for a robot that never leaves in the middle of a step.
	Stay bool
	// Again closes the game in the middle of each step, where one would leave
	// else, and gives it opened again: from its save. Everybody joins anew.
	Again func() (Server, error)
	// Gone is the step on which the last keeper of a party leaves for good.
	Gone string
	// StepSeconds is the most a step may take, in the server's seconds: 0
	// for DefaultStepSeconds.
	StepSeconds float64
	// Watch is shown the quest's things each time one of them is another way
	// on the land for the first keeper, with the step they are on, from 0. nil
	// is for nobody.
	Watch func(land worldgen.Land, step int, things []proto.QuestProp)
	// Log is told what happens, nil for nobody.
	Log func(format string, a ...any)
}

// DefaultStepSeconds is the most a step may take the robot. It is more than
// the 3 minutes after which the answer is shown.
const DefaultStepSeconds = 240

// Report is how it went.
type Report struct {
	Steps   []StepTime
	Seconds float64 // the whole quest, in the server's seconds
	Left    int     // how many times a keeper left and came back
	Reached []Reach // what the robots put their hands on, in order
}

// StepTime is how long the first keeper took for a step.
type StepTime struct {
	ID      string
	Seconds float64
}

// String gives a line for each step.
func (r Report) String() string {
	var b strings.Builder
	for _, s := range r.Steps {
		fmt.Fprintf(&b, "%6.1f s  %s\n", s.Seconds, s.ID)
	}
	fmt.Fprintf(&b, "%6.1f s  in all, and %d times out and back", r.Seconds, r.Left)
	return b.String()
}

// tick is how long a turn of the robot is, in seconds.
const tick = 0.05

// ErrStuck is wrapped by the error of a quest that did not go on.
var ErrStuck = errors.New("the quest does not go on")

// Hellos gives the ways to join of n robots.
func Hellos(n int) []proto.Hello {
	var out []proto.Hello
	for i := range n {
		out = append(out, proto.Hello{Version: proto.Version, Name: fmt.Sprintf("Robot %d", i+1), Key: [32]byte{'q', 'b', byte(i + 1)}})
	}
	return out
}

type play struct {
	Config
	s       Server
	q       *quest.Quest
	keepers []*keeper
	now     float64
	report  Report
}

// Play plays a quest to its end for every keeper. The error says on which
// step it stopped and what the keepers saw.
func Play(s Server, c Config) (Report, error) {
	p := &play{Config: c, s: s, q: c.Book.Quest(c.Quest)}
	if p.q == nil {
		return p.report, fmt.Errorf("questbot: there is no quest %q", c.Quest)
	}
	if p.Keepers < 1 {
		p.Keepers = 1
	}
	if p.Hellos == nil {
		p.Hellos = Hellos(p.Keepers)
	}
	if p.StepSeconds == 0 {
		p.StepSeconds = DefaultStepSeconds
	}
	if p.Log == nil {
		p.Log = func(string, ...any) {}
	}
	for i := range p.Keepers {
		k := &keeper{p: p, n: i, hello: p.Hellos[i]}
		if err := k.join(); err != nil {
			return p.report, err
		}
		p.keepers = append(p.keepers, k)
	}
	defer func() {
		for _, k := range p.keepers {
			s.Leave(k.who)
		}
	}()
	p.turn()
	p.party()
	if err := p.take(); err != nil {
		return p.report, err
	}
	return p.report, p.steps()
}

// turn lets a tick pass and hears what came of it.
func (p *play) turn() {
	p.s.Tick(tick)
	p.now += tick
	for _, k := range p.keepers {
		k.hear()
	}
	if k := p.keepers[0]; p.Watch != nil && k.moved && k.realm == proto.Land {
		k.moved = false
		if e, on := k.entry(); on && !e.Done {
			p.Watch(k.land, p.q.Step(e.Step), slices.Collect(maps.Values(k.props)))
		}
	}
}

// party makes one party of the keepers.
func (p *play) party() {
	first := p.keepers[0]
	for _, k := range p.keepers[1:] {
		p.s.Handle(first.who, proto.PartyAct{Act: proto.PartyInvite, Who: k.who})
		p.s.Handle(k.who, proto.PartyAct{Act: proto.PartyJoin, Who: first.who})
	}
	p.turn()
}

// take has every keeper on the quest.
func (p *play) take() error {
	for i, k := range p.keepers {
		if _, on := k.entry(); on {
			continue
		}
		act := proto.QuestAct{Act: proto.QuestTake, Quest: p.q.ID}
		if i > 0 && !p.Each {
			act = proto.QuestAct{Act: proto.QuestJoin, Quest: p.q.ID, Who: p.keepers[0].who}
		}
		took := false
		// A quest is taken from who offers it, so go to them as well.
		for wait := 0.0; wait < 20 && !took; wait += tick {
			if at, ok := k.cast[p.q.OfferedBy(k.journal)]; ok && at.Shown {
				k.walk(at.Pos, 2)
			}
			if every(wait, 1) {
				p.s.Handle(k.who, act)
			}
			p.turn()
			k.talkOn()
			_, took = k.entry()
		}
		if !took {
			return fmt.Errorf("questbot: %w: %s cannot take %s: %s", ErrStuck, k.hello.Name, p.q.ID, k.saw())
		}
		p.s.Handle(k.who, proto.QuestAct{Act: proto.QuestFollow, Quest: p.q.ID})
	}
	p.turn()
	return nil
}

// every says whether a time in ticks is one of every so many seconds.
func every(at, seconds float64) bool {
	n := int(seconds/tick + 0.5)
	return int(at/tick+0.5)%max(1, n) == 0
}

// steps plays until every keeper has done the quest.
func (p *play) steps() error {
	began, step, since := p.now, "", p.now
	first := p.keepers[0]
	for {
		done := true
		for _, k := range p.keepers {
			if k.fault != nil {
				return k.fault
			}
			e, _ := k.entry()
			done = done && e.Done
		}
		if e, _ := first.entry(); e.Step != step {
			if step != "" {
				p.report.Steps = append(p.report.Steps, StepTime{step, p.now - since})
				p.Log("%.1f s: %s is done", p.now-began, step)
			}
			step, since = e.Step, p.now
		}
		if done {
			break
		}
		for _, k := range p.keepers {
			if e, _ := k.entry(); p.now-k.stepAt > p.StepSeconds && !e.Done {
				return fmt.Errorf("questbot: %w: %s, %s, after %.0f s on step %s: %s", ErrStuck, p.q.ID, k.hello.Name, p.now-k.stepAt, e.Step, k.saw())
			}
			if err := k.play(); err != nil {
				return err
			}
		}
		p.turn()
	}
	// The rewards came before the end, or with it.
	for range int(2 / tick) {
		p.turn()
	}
	p.report.Seconds = p.now - began
	return p.check()
}

// check holds that each keeper has what the quest gives, once.
func (p *play) check() error {
	var wrong []error
	for _, k := range p.keepers {
		bad := func(f string, a ...any) {
			wrong = append(wrong, fmt.Errorf("questbot: %s, %s: %s", p.q.ID, k.hello.Name, fmt.Sprintf(f, a...)))
		}
		if k.fault != nil {
			wrong = append(wrong, k.fault)
		}
		if k.rewards != 1 {
			bad("%d rewards came, want 1", k.rewards)
		}
		for _, m := range p.q.Memories {
			if !slices.Contains(k.journal.Memories, m.ID) {
				bad("the Memory %q is not in the journal", m.ID)
			}
		}
		for _, id := range p.q.Rewards.Opens {
			if !slices.Contains(k.journal.Opens, id) {
				bad("what it opens, %q, is not in the journal", id)
			}
		}
		for _, s := range p.q.Steps {
			if s.Build != nil && s.Build.Whole() {
				continue // the robot's house comes all at once
			}
			for _, y := range s.Says {
				if y.On == quest.OnCount && !slices.Contains(k.said, y.Talk) {
					bad("step %s never said %q, at %d done", s.ID, y.Talk, y.N)
				}
			}
		}
		if w := p.q.Rewards.Weapon; w != "" && !k.has(w) {
			bad("the %s is not unlocked", w)
		}
		if id := p.q.Rewards.Keepsake; id != "" {
			if _, ok := k.kit.Keepsake(id); !ok {
				bad("the keepsake %q is not in the pack", id)
			}
		}
	}
	return errors.Join(wrong...)
}
