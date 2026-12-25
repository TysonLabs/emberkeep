package server

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// homeClears wins a run of a dungeon as the server does when its last room is
// beaten, and brings its keepers home.
func homeClears(t *testing.T, s *Server, who int, id string) {
	t.Helper()
	r := goDungeon(t, s, who, id)
	s.dungeonWon(r, s.now)
	s.Handle(who, proto.Travel{To: proto.Land})
}

// homeEmber puts a Spring Ember in a keeper's hearth.
func homeEmber(s *Server, who int) {
	p := s.at(who)
	p.kit.Embers = 1
	s.Handle(who, proto.UpgradeHearth{})
}

// homeStageOf checks that a server's Home Keep is at a stage, and that every
// block is that of the land a game makes from the Welcome alone.
func homeStageOf(t *testing.T, s *Server, stage int) {
	t.Helper()
	if int(s.land.KeepStage) != stage {
		t.Fatalf("the Home Keep is at stage %d, want %d", s.land.KeepStage, stage)
	}
	if !s.world.Same(s.land.Generate()) {
		t.Fatalf("at stage %d the blocks are not those of the land", stage)
	}
}

// homeStages gives the stages a player was told.
func homeStages(events []proto.Event) (out []int) {
	for _, e := range events {
		if k, ok := e.(proto.KeepStage); ok {
			out = append(out, int(k.Stage))
		}
	}
	return out
}

// Each deed brings its stage as it is done: one keeper's is enough, those who
// are here get the changed chunks and the stage, and nothing changes outside
// the Home Hex. Saved and loaded in between, the world is the same.
func TestEachDeedRaisesTheHomeKeep(t *testing.T) {
	t.Parallel()
	s := homeServer(t, 2)
	homeStageOf(t, s, 0)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	ann.hear()
	lastEntered := func(events []proto.Event) (k int) {
		k = -1
		for i, e := range events {
			if _, ok := e.(proto.Entered); ok {
				k = i
			}
		}
		return k
	}
	for i, deed := range []func(){
		func() { homeClears(t, s, ann.who, "root_cellar") },
		func() { homeClears(t, s, bob.who, "glasshouse") },
		func() { homeClears(t, s, ann.who, "old_tree_hollow") },
		func() { homeEmber(s, bob.who) },
	} {
		ann.hear()
		bob.hear()
		before := s.world.Clone()
		deed()
		homeStageOf(t, s, i+1)
		homeOnlyIn00(t, s, before)
		for _, c := range []*client{ann, bob} {
			events := s.Events(c.who)
			if got := homeStages(events); !slices.Equal(got, []int{i + 1}) {
				t.Errorf("player %d was told the stages %v, want %d", c.who, got, i+1)
			}
			// Who comes home from a dungeon gets the whole land again.
			if k := lastEntered(events); k >= 0 {
				c.world, events = new(world.World), events[k:]
			}
			c.take(events)
			if !c.world.Same(s.world) {
				t.Errorf("stage %d: player %d's blocks are not the server's", i+1, c.who)
			}
		}
		if again := savedAndGrown(t, s, 0); again.land != s.land || !again.world.Same(s.world) {
			t.Errorf("stage %d: saved and loaded, the world is another", i+1)
		}
	}
	// Done again, they bring nothing.
	homeClears(t, s, ann.who, "root_cellar")
	if got := homeStages(s.Events(ann.who)); got != nil || s.land.KeepStage != 4 {
		t.Errorf("after the last stage came %v", got)
	}
}

func homeOnlyIn00(t *testing.T, s *Server, before *world.World) {
	t.Helper()
	n := 0
	for x := range world.WorldSizeX {
		for z := range world.WorldSizeZ {
			for y := range max(s.world.Ceiling(x, z), before.Ceiling(x, z)) {
				if s.world.At(x, y, z) != before.At(x, y, z) {
					if n++; s.land.HexAt(x, z) != (hexgrid.Hex{}) {
						t.Fatalf("the block at %d, %d, %d is outside the Home Hex, and changed", x, y, z)
					}
				}
			}
		}
	}
	if n == 0 {
		t.Error("no block changed")
	}
}

// A deed done early waits for its stage, and then several stages come at once,
// from two keepers, one of them away, and also over a save.
func TestSeveralStagesOfTheHomeKeepAtOnce(t *testing.T) {
	t.Parallel()
	s := homeServer(t, 2)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	homeClears(t, s, bob.who, "glasshouse")
	homeEmber(s, bob.who)
	homeStageOf(t, s, 0)
	s.Leave(bob.who)
	s = savedAndGrown(t, s, 0)
	homeStageOf(t, s, 0)
	ann = joinAs(t, s, hello("Ann"))
	ann.hear()
	homeClears(t, s, ann.who, "root_cellar")
	homeStageOf(t, s, 2)
	if got := homeStages(s.Events(ann.who)); !slices.Equal(got, []int{2}) {
		t.Errorf("Ann was told the stages %v, want 2 alone", got)
	}
	homeClears(t, s, ann.who, "old_tree_hollow")
	homeStageOf(t, s, 4)
	// Bob comes back to it.
	bob = joinAs(t, s, hello("Bob"))
	if bob.welcome.KeepStage != 4 || homeGame(t, bob.welcome) != s.land || !bob.world.Same(s.world) {
		t.Errorf("Bob's Welcome says stage %d, or his blocks are others", bob.welcome.KeepStage)
	}
}

// A deed of a world with the Old layout raises nothing.
func TestTheOldLayoutHasNoStages(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	before := s.world.Clone()
	homeClears(t, s, ann.who, "root_cellar")
	if got := homeStages(s.Events(ann.who)); got != nil || s.land.KeepStage != 0 || !s.world.Same(before) {
		t.Errorf("the Old layout's Keep came to stage %d, told %v", s.land.KeepStage, got)
	}
}

// Whoever stands where a wall comes is put on the landing, unhurt; whoever
// has their place still stays there. So too those who left the land or the
// game from there.
func TestARisingHomeKeepMovesOnlyWhoIsInItsWay(t *testing.T) {
	t.Parallel()
	s := homeServer(t, 4)
	next := s.land
	next.KeepStage = 4
	later := next.Generate()
	in, out := homeFreePlaces(s, later)
	if len(in) < 50 || len(out) < 50 {
		t.Fatalf("%d places are built on and %d are not", len(in), len(out))
	}
	var who [4]*client
	for i, n := range []string{"Ann", "Bob", "Cy", "Dee"} {
		who[i] = join(t, s, n)
	}
	ann, bob, cy, dee := s.at(who[0].who), s.at(who[1].who), s.at(who[2].who), s.at(who[3].who)
	ann.pos, bob.pos, cy.pos, dee.pos = in[len(in)/2], out[len(out)/2], in[len(in)/3], in[len(in)/4]
	health := ann.health
	s.Leave(dee.number)
	s.Handle(cy.number, proto.Travel{To: proto.Grounds})
	for i := range who[:3] {
		s.Events(who[i].who)
	}
	was := bob.pos
	ann.deeds = dungeon.Deeds{Cleared: []string{"glasshouse", "old_tree_hollow", "root_cellar"}, Hearth: 1}
	s.raiseHome()
	homeStageOf(t, s, 4)
	x, z, _ := s.land.KeepLanding()
	landing := [3]float64{x, float64(s.land.Ground(int(x), int(z))), z}
	if ann.pos != landing || ann.health != health || cy.left != landing || dee.pos != landing {
		t.Errorf("Ann, Cy and Dee are at %v, %v and %v, want %v", ann.pos, cy.left, dee.pos, landing)
	}
	if bob.pos != was {
		t.Errorf("Bob was moved from %v to %v", was, bob.pos)
	}
	ups := 0
	for _, e := range s.Events(ann.number) {
		if u, ok := e.(proto.Up); ok && u.Who == ann.number && u.Pos == landing {
			ups++
		}
	}
	if ups != 1 {
		t.Errorf("Ann's game was told %d times where she is", ups)
	}
	// From there she walks on.
	s.Handle(ann.number, proto.Moved{Pos: landing})
	s.Handle(ann.number, proto.Moved{Pos: [3]float64{x, landing[1], z + 2}})
	if ann.pos != [3]float64{x, landing[1], z + 2} {
		t.Error("Ann cannot walk from the landing")
	}
}

func TestARisingHomeKeepLeavesAnOfflineVisitorOnThePlot(t *testing.T) {
	t.Parallel()
	s := homeServer(t, 2)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	cell := own(s, ann.who)
	at := [3]float64{float64(cell[0]) + 0.5, float64(cell[1]), float64(cell[2]) + 0.5}
	s.Handle(bob.who, proto.Moved{Pos: at})
	s.Leave(bob.who)
	if s.Handle(ann.who, proto.Place{Cell: cell, Size: 1, Block: world.Brick}) != 1 {
		t.Fatal("Ann could not build where Bob stood")
	}
	homeClears(t, s, ann.who, "root_cellar")
	s.Handle(ann.who, proto.Break{Cell: cell, Size: 1})
	bob = joinAs(t, s, hello("Bob"))
	if bob.welcome.At != at {
		t.Errorf("Bob returned to %v, want %v", bob.welcome.At, at)
	}
}

// homeFreePlaces gives the places of the Home Hex where a body stands now: in
// are those where it is in a block of the world later, out the others.
func homeFreePlaces(s *Server, later *world.World) (in, out [][3]float64) {
	fits := func(w *world.World, at [3]float64) bool {
		p := physics.Player{Pos: at}
		p.Free(w)
		return p.Pos == at
	}
	hx, y, hz, _ := s.land.KeepHearth()
	for x := hx - 50; x < hx+50; x++ {
		for z := hz - 50; z < hz+50; z++ {
			at := [3]float64{float64(x) + 0.5, float64(y), float64(z) + 0.5}
			switch {
			case !fits(s.world, at):
			case fits(later, at):
				out = append(out, at)
			default:
				in = append(in, at)
			}
		}
	}
	return in, out
}

// Every arch, the board and the Central Hearth of a Home world are where a
// keeper walks to from the way they come in, and each works there.
func TestTheHomeHexIsUsedAsTheHearthyard(t *testing.T) {
	t.Parallel()
	for _, stage := range []uint8{0, 4} {
		s := homeServer(t, 1)
		s.land.KeepStage = stage
		s.restampKeep()
		ann := join(t, s, "Ann")
		p := s.at(ann.who)
		walked := homeWalkable(s, p.pos)
		stand := func(what string, x, z float64, y int) bool {
			at := [3]int{int(math.Floor(x)), y, int(math.Floor(z))}
			if !walked[at] {
				t.Errorf("stage %d: Ann cannot walk from %v to %s at %v", stage, p.pos, what, at)
				return false
			}
			s.Handle(ann.who, proto.Moved{Pos: [3]float64{float64(at[0]) + 0.5, float64(y), float64(at[2]) + 0.5}})
			return p.pos == [3]float64{float64(at[0]) + 0.5, float64(y), float64(at[2]) + 0.5}
		}
		hx, hy, hz, ok := s.land.KeepHearth()
		if !ok || !s.world.At(hx, hy, hz).Glows() || !stand("the hearth", float64(hx), float64(hz+4), hy) {
			t.Errorf("stage %d: no Central Hearth", stage)
		}
		bx, by, bz, _, ok := s.land.KeepBoard()
		if !ok || !stand("the board", float64(bx), float64(bz-2), by) {
			t.Fatalf("stage %d: no board", stage)
		}
		s.Events(ann.who)
		id := s.keepBounties().Offers(s.keepDay())[0]
		s.Handle(ann.who, proto.BountyAct{Act: proto.BountyTake, ID: id})
		if ns := keepNotes(s, ann.who); hasKeepNote(ns, proto.NoteFar, id) || len(p.ledger.Bounties) != 1 {
			t.Errorf("stage %d: the board gives nothing: %v", stage, ns)
		}
		arches := s.land.KeepArches()
		if len(arches) != 4 {
			t.Fatalf("stage %d: %d arches", stage, len(arches))
		}
		for _, a := range arches {
			if !stand(a.Name, float64(a.X0+a.X1)/2, float64(a.Z0+a.Z1)/2, a.Y0) {
				t.Errorf("stage %d: nobody goes into %s", stage, a.Name)
				continue
			}
			if s.tier().IsEnd(s.tier().Any(a.Dungeon)) {
				p.deeds.Cleared = []string{"glasshouse", "old_tree_hollow", "root_cellar"}
			}
			at := p.pos
			goDungeon(t, s, ann.who, a.Dungeon)
			s.Handle(ann.who, proto.Travel{To: proto.Land})
			if p.pos != at {
				t.Errorf("stage %d: from %s Ann comes back to %v, not %v", stage, a.Name, p.pos, at)
			}
		}
	}
}

// homeWalkable gives every place a keeper gets to on foot, up one block at a
// time and without a jump, by the feet's cell.
func homeWalkable(s *Server, from [3]float64) map[[3]int]bool {
	w := s.world
	free := func(x, y, z int) bool {
		return !w.At(x, y, z).Solid() && !w.At(x, y+1, z).Solid() && !w.At(x, y+2, z).Solid()
	}
	hx, _, hz, _ := s.land.KeepHearth()
	start := [3]int{int(math.Floor(from[0])), int(math.Floor(from[1])), int(math.Floor(from[2]))}
	reach := math.Hypot(float64(start[0]-hx), float64(start[2]-hz)) + 40
	seen := map[[3]int]bool{start: true}
	for at := [][3]int{start}; len(at) > 0; {
		c := at[len(at)-1]
		at = at[:len(at)-1]
		for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			x, y, z := c[0]+d[0], c[1], c[2]+d[1]
			if math.Hypot(float64(x-hx), float64(z-hz)) > reach {
				continue
			}
			if w.At(x, y, z).Solid() && free(x, y+1, z) && !w.At(c[0], y+3, c[2]).Solid() {
				y++
			} else if !free(x, y, z) {
				continue
			}
			for y > 0 && !w.At(x, y-1, z).Solid() {
				y--
			}
			if n := [3]int{x, y, z}; !seen[n] {
				seen[n] = true
				at = append(at, n)
			}
		}
	}
	return seen
}
