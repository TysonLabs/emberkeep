package server

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/echo"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// dodgeOne has a keeper stand in a creature's next attack and step out of it
// before it lands.
func dodgeOne(t *testing.T, s *Server, who int, foe *thing) {
	t.Helper()
	p := s.at(who)
	foe.brain.ready = s.now
	untilWindUp(t, s, who, foe.id)
	was, dodges := p.pos, p.dodges
	s.Handle(who, proto.Moved{Pos: [3]float64{foe.pos[0] - 9, was[1], foe.pos[2]}})
	s.Handle(who, proto.Moved{Pos: [3]float64{foe.pos[0] - 9, was[1], foe.pos[2]}})
	for i := 0; i < 80 && p.dodges == dodges; i++ {
		pass(s, 0.05)
	}
	if p.dodges != dodges+1 {
		t.Fatalf("no clean dodge: %d after %d", p.dodges, dodges)
	}
	s.Handle(who, proto.Moved{Pos: was})
	s.Handle(who, proto.Moved{Pos: was})
}

// codexNotes gives the notes of a kind a keeper was told since the last call.
func codexNotes(events []proto.Event, what int) (out []proto.CodexNote) {
	for _, e := range events {
		if n, ok := e.(proto.CodexNote); ok && n.What == what {
			out = append(out, n)
		}
	}
	return out
}

// echoRoom is a dungeon room with one creature and nothing else in it.
func echoRoom(t *testing.T, kind int) (*Server, *client, *thing, *run) {
	t.Helper()
	s, ann, foe := foeOf(t, kind)
	p := s.at(ann.who)
	s.Handle(ann.who, proto.Moved{Pos: [3]float64{foe.pos[0], p.pos[1], foe.pos[2] - 2}})
	s.Handle(ann.who, proto.Moved{Pos: [3]float64{foe.pos[0], p.pos[1], foe.pos[2] - 2}})
	return s, ann, foe, s.runOf(p)
}

// Three clean dodges and a win teach the Echo, for good; the leaves light
// one by one, and the world hears who was first.
func TestThreeDodgesAndAWinTeachAnEcho(t *testing.T) {
	t.Parallel()
	s, ann, foe, r := echoRoom(t, proto.Sproutling)
	p := s.at(ann.who)
	var heard []proto.Event
	for range 3 {
		dodgeOne(t, s, ann.who, foe)
		heard = append(heard, s.Events(ann.who)...)
	}
	leaves, tries := codexNotes(heard, proto.CodexLeaf), codexNotes(heard, proto.CodexTry)
	if len(tries) == 0 || p.known.Has("sprout_hop") {
		t.Fatalf("before the win: tries %+v, known %+v", tries, p.known)
	}
	if n := len(leaves); n == 0 || leaves[n-1].Leaves != 3 || leaves[n-1].Entry != "sprout_hop" {
		t.Fatalf("the leaves: %+v", leaves)
	}
	beatRoom(s, r, p)
	heard = s.Events(ann.who)
	if got := codexNotes(heard, proto.CodexFound); len(got) != 1 || got[0].Entry != "sprout_hop" || !got[0].First {
		t.Fatalf("the win told %+v", got)
	}
	if !slices.ContainsFunc(heard, func(e proto.Event) bool { f, ok := e.(proto.Firsts); return ok && len(f.Firsts) == 1 }) {
		t.Error("nobody heard who was first")
	}
	again := saveAndLoad(t, s)
	if k := again.players[ann.who-1].known; !k.Has("sprout_hop") || len(k.Tries) != 0 || len(again.firsts) != 1 {
		t.Errorf("after a restart: %+v, firsts %v", k, again.firsts)
	}
}

// Two leaves teach nothing, but the best try is kept. A leaf goes out when
// the keeper loses, not when they are hit.
func TestTwoLeavesAreABestTry(t *testing.T) {
	t.Parallel()
	s, ann, foe, r := echoRoom(t, proto.Sproutling)
	p := s.at(ann.who)
	dodgeOne(t, s, ann.who, foe)
	dodgeOne(t, s, ann.who, foe)
	s.harm(p, foe, 1, s.now)
	if p.echo.leaves["sprout_hop"] != 2 {
		t.Fatalf("a hit took a leaf: %v", p.echo.leaves)
	}
	s.Events(ann.who)
	s.fell(r, s.now)
	s.tryAgain(r)
	pass(s, 0.05)
	if out := codexNotes(s.Events(ann.who), proto.CodexLeaf); len(out) != 1 || out[0].Leaves != 0 {
		t.Errorf("losing told %+v", out)
	}
	beatRoom(s, r, p)
	if len(p.known.Found) != 0 || len(p.known.Tries) != 1 || p.known.Tries[0].Leaves != 2 {
		t.Errorf("known: %+v", p.known)
	}
}

// The Drowned Gardener's three splashes land together: one leaf.
func TestThreeSplashesAreOneLeaf(t *testing.T) {
	t.Parallel()
	s, ann, foe, _ := echoRoom(t, proto.DrownedGardener)
	dodgeOne(t, s, ann.who, foe)
	if n := s.at(ann.who).echo.leaves["watering_time"]; n != 1 {
		t.Errorf("%d leaves", n)
	}
}

// The seedling never attacks: a dodge of the Nature Elemental beside one
// lights a leaf for both, and away from every one only its own.
func TestTheSeedlingsEchoIsLearnedBesideOne(t *testing.T) {
	t.Parallel()
	s, ann, r := arenaServer(t)
	p, boss := s.at(ann.who), r.delve.boss
	p.pos = boss.seedlings[0].pos
	s.echoDodged(p, r.foes[0], s.now)
	if p.echo.leaves["grow_up"] != 1 || p.echo.leaves["grumpy_stomp"] != 1 {
		t.Errorf("beside a seedling: %v", p.echo.leaves)
	}
	for _, sd := range boss.seedlings {
		sd.pos[0] += 100
	}
	s.echoDodged(p, r.foes[0], s.now)
	if p.echo.leaves["grow_up"] != 1 || p.echo.leaves["grumpy_stomp"] != 2 {
		t.Errorf("away from them: %v", p.echo.leaves)
	}
}

// friends gives keepers side by side on the land. The first knows Sprout Hop.
func friends(t *testing.T, n int) (*Server, []*player) {
	t.Helper()
	s := newServer(t, 4)
	var out []*player
	for i := range n {
		p := s.at(join(t, s, sparNames[i]).who)
		if i > 0 {
			p.pos = [3]float64{out[0].pos[0] + 2*float64(i), out[0].pos[1], out[0].pos[2]}
		}
		out = append(out, p)
	}
	out[0].known, _ = out[0].known.Find("sprout_hop")
	pass(s, 1)
	for _, p := range out {
		s.Events(p.number)
	}
	return s, out
}

func TestAnEchoIsPlayedAndStoppedByMoving(t *testing.T) {
	t.Parallel()
	s, ps := friends(t, 2)
	ann, bob := ps[0], ps[1]
	s.Handle(bob.number, proto.Emote{Echo: "sprout_hop"})
	s.Handle(ann.number, proto.Emote{Echo: "mud_pie"})
	if got := events[proto.Emoted](s, bob.number); len(got) != 0 {
		t.Fatalf("one they had not learned: %+v", got)
	}
	was := *ann
	s.Handle(ann.number, proto.Emote{Echo: "sprout_hop"})
	want := proto.Emoted{Who: ann.number, Echo: "sprout_hop", At: s.now}
	for _, p := range ps {
		if got := events[proto.Emoted](s, p.number); len(got) != 1 || got[0] != want {
			t.Fatalf("%s heard %+v", p.name, got)
		}
	}
	pass(s, 0.6)
	if ann.pos != was.pos || ann.health != was.health || len(ann.blows) != 0 || len(s.spots) != 0 || !s.echoing(ann) {
		t.Error("an Echo did more than show")
	}
	step := ann.pos
	step[0]++
	s.Handle(ann.number, proto.Moved{Pos: step})
	pass(s, 0.05)
	if got := events[proto.Emoted](s, bob.number); len(got) != 1 || got[0].Echo != "" || s.echoing(ann) {
		t.Errorf("after a step: %+v", got)
	}
}

func TestALateArrivalSeesAnEcho(t *testing.T) {
	t.Parallel()
	s, ps := friends(t, 2)
	ann, bob := ps[0], ps[1]
	s.travel(bob, proto.Grounds)
	s.Events(bob.number)
	s.Handle(ann.number, proto.Emote{Echo: "sprout_hop"})
	s.travel(bob, proto.Land)
	got := events[proto.Emoted](s, bob.number)
	if len(got) != 1 || got[0] != (proto.Emoted{Who: ann.number, Echo: "sprout_hop", At: ann.echo.at}) {
		t.Errorf("the late arrival was told %+v", got)
	}
}

// A ward creature may be after one keeper while its area catches another.
// The second keeper may start an Echo, but the hit must stop it.
func TestBeingHitStopsAnEcho(t *testing.T) {
	t.Parallel()
	s := wardServer(t, 2)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	kw := wardNamed(t, s, "Garden Ward")
	at := wardSpot(t, s, kw, true, 3, 40, 15)
	stepTo(s, ann, at)
	stepTo(s, bob, at)
	pass(s, 0.1)
	a, b := s.at(ann.who), s.at(bob.who)
	a.known, _ = a.known.Find("sprout_hop")
	foe := kw.run.foes[0]
	foe.brain.target = b
	a.safeUntil = 0
	s.Events(ann.who)
	s.Handle(ann.who, proto.Emote{Echo: "sprout_hop"})
	if !s.echoing(a) || !s.harm(a, foe, 1, s.now) {
		t.Fatal("the keeper did not start the Echo or take the hit")
	}
	if s.echoing(a) {
		t.Error("the Echo continued after the hit")
	}
	stopped := events[proto.Emoted](s, bob.who)
	if len(stopped) == 0 || stopped[len(stopped)-1].Echo != "" {
		t.Errorf("the friend was told %+v", stopped)
	}
}

// A friend near may join in though they have not learned it, for three
// seconds; all start together on a beat, one after another for a wave.
func TestFriendsJoinIn(t *testing.T) {
	t.Parallel()
	s, ps := friends(t, 3)
	ann, bob, cat := ps[0], ps[1], ps[2]
	e := echo.Built().Of("sprout_hop")
	s.Handle(ann.number, proto.Emote{Echo: e.ID})
	from := s.now
	pass(s, 0.7)
	s.Events(cat.number)
	s.Handle(bob.number, proto.Emote{Echo: e.ID, With: ann.number})
	got := events[proto.Emoted](s, cat.number)
	if len(got) != 2 || got[0].With != ann.number || got[1].With != ann.number || got[1].Who != bob.number {
		t.Fatalf("Cat heard %+v", got)
	}
	if beats := (got[0].At - from) / e.Beat(); got[0].At < s.now || math.Abs(beats-math.Round(beats)) > 1e-6 || math.Abs(got[1].At-got[0].At-e.Wave()) > 1e-9 {
		t.Errorf("they start at %v and %v, from %v", got[0].At, got[1].At, from)
	}
	if bob.known.Has(e.ID) {
		t.Error("joining in taught it")
	}
	// Cat joins Bob, and so all of them; then a second time is nothing new.
	s.Handle(cat.number, proto.Emote{Echo: e.ID, With: bob.number})
	if got := events[proto.Emoted](s, cat.number); len(got) != 3 || got[2].With != ann.number {
		t.Errorf("a third friend: %+v", got)
	}
	pass(s, 0.6)
	s.Handle(cat.number, proto.Emote{Echo: e.ID, With: ann.number})
	if got := events[proto.Emoted](s, cat.number); len(got) != 0 {
		t.Errorf("joining twice: %+v", got)
	}
}

func TestJoiningInHasLimits(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]func(s *Server, ann, bob *player){
		"too far":   func(s *Server, ann, bob *player) { bob.pos[0] += 9 },
		"too late":  func(s *Server, ann, bob *player) { ann.echo.at -= 3.1 },
		"down":      func(s *Server, ann, bob *player) { bob.down = true },
		"elsewhere": func(s *Server, ann, bob *player) { bob.in = proto.Grounds },
		"over":      func(s *Server, ann, bob *player) { s.echoStop(ann) },
	} {
		s, ps := friends(t, 2)
		s.Handle(ps[0].number, proto.Emote{Echo: "sprout_hop"})
		change(s, ps[0], ps[1])
		s.Handle(ps[1].number, proto.Emote{Echo: "sprout_hop", With: ps[0].number})
		if s.echoing(ps[1]) {
			t.Errorf("%s: Bob joined in", name)
		}
	}
}

// No Echo in a fight; in a room that is cleared, one may.
func TestNoEchoInAFight(t *testing.T) {
	t.Parallel()
	s, ann, _, r := echoRoom(t, proto.Sproutling)
	p := s.at(ann.who)
	p.known, _ = p.known.Find("sprout_hop")
	s.Handle(ann.who, proto.Emote{Echo: "sprout_hop"})
	if s.echoing(p) {
		t.Error("an Echo in the middle of a fight")
	}
	beatRoom(s, r, p)
	s.Handle(ann.who, proto.Emote{Echo: "sprout_hop"})
	if !s.echoing(p) {
		t.Error("no Echo in a cleared room")
	}
	s.Handle(ann.who, proto.Roll{})
	if s.echoing(p) {
		t.Error("it goes on through a roll")
	}
}

// Everyone down at once in Sparring is a loss: the leaves go out. One keeper
// down while a friend stands is not.
func TestAllDownPutsTheLeavesOut(t *testing.T) {
	t.Parallel()
	s, who := sparGrounds(t, 2)
	s.Handle(who[0], proto.Spar{Act: proto.SparStart})
	passTo(s, sparBanner+sparCue)
	ann, bob := s.at(who[0]), s.at(who[1])
	s.echoDodged(ann, s.spar.foes[0], s.now)
	s.knockDown(ann, s.now)
	if ann.echo.leaves["sprout_hop"] != 1 {
		t.Error("the leaf went out while Bob stands")
	}
	s.knockDown(bob, s.now)
	if len(ann.echo.leaves) != 0 {
		t.Error("the leaf is lit after a loss")
	}
}
