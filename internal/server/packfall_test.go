package server

import (
	"bytes"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// A keeper who falls in a pack (pockets.go): what they have by then, who is
// told, how long they wait, and that where they get up is saved.

// fallenAt has the keepers stand at a pack in the bog, safe from it.
func fallenAt(t *testing.T, s *Server, pk *pocket, cs ...*client) {
	t.Helper()
	for i, c := range cs {
		s.at(c.who).safeUntil = 1e9
		if i == 0 {
			approach(t, s, c, pk)
		}
		stepTo(s, c, offEdge(s, pk, -float64(i)))
	}
	pass(s, 0.05)
}

// fallenEarns beats creatures of a pack until a keeper has a whole XP coming,
// with some of the pack left.
func fallenEarns(t *testing.T, s *Server, c *client, pk *pocket) {
	t.Helper()
	p := s.at(c.who)
	for p.packXP[pk] < 1 {
		if out(pk) < 2 {
			t.Fatal("the pack is too small for the test")
		}
		s.defeat(first(pk), s.now)
	}
	if p.char.XP != 0 {
		t.Fatalf("%d XP was paid with the pack still there", p.char.XP)
	}
}

// A fall pays what was earned so far, once: helped up, the keeper has the
// rest as the pack is cleared.
func TestAFallPaysThePackXP(t *testing.T) {
	t.Parallel()
	s := bogServer(t, 2, encounter.Pocket)
	pk := s.packs.pockets[0]
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	fallenAt(t, s, pk, ann, bob)
	worth := paceWorth(s, pk)
	fallenEarns(t, s, ann, pk)
	p := s.at(ann.who)
	earned := p.packXP[pk]
	p.health = 0
	s.knockDown(p, s.now)
	if p.char.XP != int(earned+1e-9) || !p.down || p.health != 0 {
		t.Fatalf("after the fall Ann has %d XP of %v, down %v with %d health", p.char.XP, earned, p.down, p.health)
	}
	pass(s, s.wardRules().Revive+0.5)
	if p.down || p.inWard != s.packs.ward {
		t.Fatal("Bob did not help Ann up")
	}
	clearOut(s, pk)
	if want := int(worth + 1e-9); p.char.XP != want || s.at(bob.who).char.XP != want {
		t.Errorf("with the pack cleared Ann has %d XP and Bob %d, want %d", p.char.XP, s.at(bob.who).char.XP, want)
	}
}

// Only a keeper at the same site is near enough to help: with the others at
// a pack far away, those who are down here get up together with the first.
func TestAKeeperAtAFarPackIsNoHelp(t *testing.T) {
	t.Parallel()
	for _, far := range []bool{true, false} {
		s := bogServer(t, 3, encounter.Pocket, encounter.Pocket)
		a, b := s.packs.pockets[0], s.packs.pockets[1]
		ann, bob, cat := join(t, s, "Ann"), join(t, s, "Bob"), join(t, s, "Cat")
		fallenAt(t, s, a, ann, cat)
		fallenAt(t, s, b, bob)
		stepTo(s, cat, offEdge(s, a, 5))
		if !far {
			stepTo(s, bob, offEdge(s, a, 10)) // at the site, too far to help from there
		}
		pass(s, 0.05)
		p, q, rules := s.at(ann.who), s.at(cat.who), s.wardRules()
		if p.inWard == nil || s.at(bob.who).inWard != p.inWard || q.inWard != p.inWard {
			t.Fatal("the three are not in the packs' run")
		}
		s.knockDown(p, s.now)
		pass(s, 4)
		s.knockDown(q, s.now)
		want := q.downAt + rules.Bubble
		if far {
			want = p.downAt + rules.Bubble
		}
		if q.bubbleUntil != want {
			t.Errorf("Bob far %v: Cat's bubble opens %v s after she fell, want %v", far, q.bubbleUntil-q.downAt, want-q.downAt)
		}
		pass(s, rules.Bubble-4+0.3)
		if p.down || q.down == far {
			t.Errorf("Bob far %v: at Ann's time Ann is down %v and Cat %v", far, p.down, q.down)
		}
	}
}

// A keeper who comes to a pack is told who is down there and how far they are
// helped up, after the zone's name: the name starts the game's list anew.
func TestAKeeperWhoComesIsToldWhoIsDown(t *testing.T) {
	t.Parallel()
	s := bogServer(t, 3, encounter.Pocket)
	pk := s.packs.pockets[0]
	ann, bob, cat := join(t, s, "Ann"), join(t, s, "Bob"), join(t, s, "Cat")
	fallenAt(t, s, pk, ann, bob)
	p := s.at(ann.who)
	s.knockDown(p, s.now)
	pass(s, s.wardRules().Revive/2)
	if !p.down || !p.helped {
		t.Fatal("Bob is not helping Ann up")
	}
	s.Events(cat.who)
	s.at(cat.who).safeUntil = 1e9
	stepTo(s, cat, offEdge(s, pk, 8))
	pass(s, 0.05)
	named, down, helped := false, false, false
	for _, e := range s.Events(cat.who) {
		switch e := e.(type) {
		case proto.WardState:
			named, down, helped = e.Name != "", false, false
		case proto.Downed:
			down = named && e == proto.Downed{Who: ann.who, At: p.downAt, UpAt: p.bubbleUntil}
		case proto.Revive:
			share := e.Share + e.Rate*(s.now-e.At)
			helped = down && e.Who == ann.who && e.Rate > 0 && share > p.revive-1e-6 && share < p.revive+1e-6
		}
	}
	if !named || !down || !helped {
		t.Errorf("Cat was told the zone %v, then that Ann is down %v, then how far she is helped up %v", named, down, helped)
	}
}

// Getting up elsewhere after a fall is a change to save.
func TestGettingUpElsewhereAfterAFallIsSaved(t *testing.T) {
	t.Parallel()
	s := homeZonesServer(t, 7, 1)
	ann := join(t, s, "Ann")
	p := s.at(ann.who)
	pk := homeZones(s)[meadowID][0]
	p.safeUntil = 1e9
	comeTo(t, s, ann, pk)
	stepTo(s, ann, offEdge(s, pk, -1))
	pass(s, 0.05)
	s.knockDown(p, s.now)
	fell := p.pos
	s.Snapshot() // an autosave while she is down
	pass(s, s.wardRules().Bubble+0.3)
	if p.down || p.pos == fell {
		t.Fatal("Ann did not get up away from the pack")
	}
	if !s.Changed() {
		t.Error("Ann got up elsewhere and the world says nothing changed")
	}
	var file bytes.Buffer
	if _, err := s.Snapshot().WriteTo(&file); err != nil {
		t.Fatal(err)
	}
	back, err := Load(&file, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got := back.players[ann.who-1].pos; got != p.pos {
		t.Errorf("Ann is saved at %v, she got up at %v", got, p.pos)
	}
}

// The Keep's keys are found in the Keep's wards and chests alone.
func TestNoPackDropsAKeyOfTheKeep(t *testing.T) {
	t.Parallel()
	old := oldServer(t, 1)
	old.encounters = []*encounter.Tuning{bogTune()}
	old.testSites = map[string][]encounter.Site{bogID: {wildSite(t, old, 0, 97, "p1", encounter.Pocket)}}
	old.makePockets()
	home := homeZonesServer(t, 7, 1)
	for name, at := range map[string]struct {
		s  *Server
		pk *pocket
	}{"old": {old, old.packs.pockets[0]}, "home": {home, homeZones(home)[meadowID][0]}} {
		s, pk := at.s, at.pk
		ann := join(t, s, "Ann")
		p := s.at(ann.who)
		p.safeUntil = 1e9
		approach(t, s, ann, pk)
		stepTo(s, ann, offEdge(s, pk, -1))
		pass(s, 0.05)
		s.rolls = sureRoll{}
		before := p.kit.Essence
		s.wardDrop(p, first(pk))
		if p.kit.Essence == before && len(events[proto.Found](s, ann.who)) == 0 {
			t.Errorf("%s: the creature dropped nothing", name)
		}
		for _, k := range s.keepLoot().Keys {
			if p.finds.Has(k.Key) {
				t.Errorf("%s: a pack's creature dropped the Keep's key %v", name, k.Key)
			}
		}
	}
}
