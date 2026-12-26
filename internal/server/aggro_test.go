package server

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// nearest gives how near a keeper stands to the nearest of a site's creatures.
func nearest(pk *pocket, at [3]float64) float64 {
	best := 1e9
	for _, sl := range pk.slots {
		if sl.thing != nil {
			best = min(best, flat(sl.thing.pos, at))
		}
	}
	return best
}

func after(pk *pocket) (n int) {
	for _, sl := range pk.slots {
		if sl.thing != nil && sl.thing.brain.target != nil {
			n++
		}
	}
	return n
}

// ups gives how many of a site's creatures go for the keepers.
func ups(pk *pocket) (n int) {
	for _, t := range pk.things() {
		if t.brain.wits.up {
			n++
		}
	}
	return n
}

// forget has a site's creatures forget every keeper, as if none had come.
func forget(s *Server, pk *pocket) {
	for _, t := range pk.things() {
		s.calmsDown(t)
		t.brain.wits.next = s.now
	}
	pk.roused = false
}

// bogPack gives a site of the bog with its creatures out, and a keeper that
// nothing harms, too far off to be noticed.
func bogPack(t *testing.T) (*Server, *client, *player, *pocket) {
	t.Helper()
	s := bogServer(t, 3, "pocket")
	ann := join(t, s, "Ann")
	pk := s.packs.pockets[0]
	approach(t, s, ann, pk)
	p := s.at(ann.who)
	p.safeUntil = 1e9
	stepTo(s, ann, offEdge(s, pk, pk.leash()-1))
	pass(s, 1.5)
	return s, ann, p, pk
}

// inView gives a place on open ground so far from a creature, in its view and
// farther from all the others of its site.
func inView(t *testing.T, s *Server, pk *pocket, foe *thing, far float64) [3]float64 {
	t.Helper()
	at, ok := s.viewOf(pk, foe, far)
	if !ok {
		t.Fatalf("no place %v from it", far)
	}
	return at
}

func (s *Server) viewOf(pk *pocket, foe *thing, far float64) ([3]float64, bool) {
	for i := range 720 {
		sin, cos := math.Sincos(float64(i) * math.Pi / 360)
		x, z := foe.pos[0]+cos*far, foe.pos[2]+sin*far
		at := [3]float64{x, float64(s.land.Ground(int(math.Floor(x)), int(math.Floor(z)))), z}
		if nearest(pk, at) > far-0.01 && math.Abs(at[1]-foe.pos[1]) <= 3 && s.standable(int(math.Floor(x)), int(at[1]), int(math.Floor(z))) &&
			clearWay(s.world, chest(foe.pos), chest(at)) && pk.fights(at) {
			return at, true
		}
	}
	return [3]float64{}, false
}

// onlyOne puts one of a site's creatures where it stands alone, at its home.
func onlyOne(s *Server, pk *pocket) *thing {
	foe := first(pk)
	for _, t := range pk.things() {
		if t != foe {
			s.removeThing(t)
			t.slot.thing = nil
		}
	}
	foe.brain.wits.home, foe.pos = foe.slot.at, foe.slot.at
	return foe
}

// A creature notices a keeper it can see within its notice, and not past it.
func TestACreatureNoticesNearAndInView(t *testing.T) {
	t.Parallel()
	s, ann, _, pk := bogPack(t)
	if ups(pk) != 0 {
		t.Fatalf("%d go for a keeper none of them is near", ups(pk))
	}
	foe := onlyOne(s, pk)
	near, far := inView(t, s, pk, foe, pk.zone.tune.Notice-0.5), inView(t, s, pk, foe, pk.zone.tune.Notice+0.5)
	stepTo(s, ann, far)
	pass(s, 1)
	if ups(pk) != 0 {
		t.Error("it noticed them from past its notice")
	}
	stepTo(s, ann, near)
	pass(s, lookEach+0.1)
	if ups(pk) != 1 {
		t.Error("it did not notice them within its notice")
	}
}

// Solid blocks hide a keeper, and one that opens the view again shows them.
func TestAWallHidesAKeeper(t *testing.T) {
	t.Parallel()
	s, ann, p, pk := bogPack(t)
	foe := onlyOne(s, pk)
	stepTo(s, ann, inView(t, s, pk, foe, 8))
	forget(s, pk)
	var wall [][3]int
	for y := -4; y < 9; y++ { // round the keeper, two blocks off
		for x := -3; x <= 3; x++ {
			for z := -3; z <= 3; z++ {
				if max(x, -x, z, -z) == 3 {
					c := [3]int{int(math.Floor(p.pos[0])) + x, int(p.pos[1]) + y, int(math.Floor(p.pos[2])) + z}
					if !s.world.At(c[0], c[1], c[2]).Solid() {
						wall = append(wall, c)
						s.world.Set(c[0], c[1], c[2], world.Stone)
					}
				}
			}
		}
	}
	pass(s, 1)
	if ups(pk) != 0 {
		t.Fatal("it noticed them through a wall")
	}
	for _, c := range wall {
		s.world.Set(c[0], c[1], c[2], world.Air)
	}
	pass(s, lookEach+0.1)
	if ups(pk) != 1 {
		t.Error("it did not notice them with the wall gone")
	}
}

// The walk over the cells finds just what a look at every block of the box
// round a line finds, corners too.
func TestClearWayMissesNoCorner(t *testing.T) {
	t.Parallel()
	w := &world.World{}
	rng := rand.New(rand.NewPCG(1, 670))
	for range 900 {
		w.Set(40+rng.IntN(20), 40+rng.IntN(10), 40+rng.IntN(20), world.Stone)
	}
	at := func() [3]float64 {
		return [3]float64{40 + 20*rng.Float64(), 40 + 10*rng.Float64(), 40 + 20*rng.Float64()}
	}
	blocked := 0
	for range 3000 {
		a, b := at(), at()
		_, _, want := solidBetween(w, a, b)
		if want {
			blocked++
		}
		if got := !clearWay(w, a, b); got != want {
			t.Fatalf("%v to %v: blocked %v, want %v", a, b, got, want)
		}
	}
	if blocked < 100 || blocked > 2900 {
		t.Errorf("%d of 3000 lines are blocked", blocked)
	}
}

// One who runs past is noticed only from nearer; a report that comes late, and
// with it a long way at once, is no running.
func TestAKeeperWhoRunsPastIsNoticedLater(t *testing.T) {
	t.Parallel()
	s, _, p, pk := bogPack(t)
	foe := onlyOne(s, pk)
	from := inView(t, s, pk, foe, 12)
	run := func(speed float64, every int) bool {
		s.calmsDown(foe)
		foe.brain.wits.next = math.Inf(1)
		p.pos, p.gait = from, gait{}
		for i := range 45 { // to and fro, near the same place
			if i%every == 0 {
				p.pos[0] = from[0] + speed*0.05*float64(i)
			}
			s.Tick(0.05)
		}
		p.pos = from
		return s.notices(foe, p)
	}
	if !run(9, 1) {
		t.Error("one who walks is not noticed 12 blocks off")
	}
	if run(14, 1) {
		t.Error("one who sprints is noticed 12 blocks off")
	}
	if !run(9, 15) {
		t.Error("one who walks, with reports 0.75 s apart, counts as running")
	}
}

// A call reaches the same pack within its reach of the one that noticed, and
// goes no farther: not from one to the next, and not to another pack.
func TestACallDoesNotChain(t *testing.T) {
	t.Parallel()
	s, _, p, pk := bogPack(t)
	if len(pk.things()) < 3 {
		t.Fatal("want three creatures")
	}
	call := pk.zone.tune.Aggro.Call
	all := pk.things()
	for i, c := range all { // in a row, each within reach of the next only
		c.pos = [3]float64{all[0].pos[0] + float64(min(i, 3))*(call-1), all[0].pos[1], all[0].pos[2]}
	}
	other := &pocket{Site: pk.Site, zone: pk.zone} // on the same ground
	stranger := &thing{kind: all[0].kind, pos: all[0].pos, health: 9, most: 9, in: proto.Land, run: all[0].run,
		slot:  &wardSlot{den: &den{pocket: other, kind: all[0].den().kind}},
		brain: &brain{wits: &wits{tune: other.zone.tune.Aggro, notice: 14}}}
	stranger.slot.thing = stranger
	other.slots = append(other.slots, stranger.slot)
	s.rouse(all[0], p, true)
	if !all[0].brain.wits.up || !all[1].brain.wits.up {
		t.Error("the one that was hit, or its neighbour, does not come")
	}
	if ups(pk) != 2 {
		t.Errorf("%d come, want the two within reach", ups(pk))
	}
	if stranger.brain.wits.up {
		t.Error("the call reached another pack")
	}
}

// alerted gives the StatusAlerts a keeper was told, and how many bark.
func alerted(events []proto.Event) (n, barks int) {
	for _, e := range events {
		if st, ok := e.(proto.Status); ok && st.What == proto.StatusAlert && st.Until > st.At {
			n++
			if st.Amount == 1 {
				barks++
			}
		}
	}
	return n, barks
}

// A pack that notices a keeper turns to them, with one bark for all, and
// attacks only after that. Those who leave in time are let go.
func TestThePackStaresBeforeItComes(t *testing.T) {
	t.Parallel()
	s, ann, _, pk := bogPack(t)
	var near [3]float64
	ok := false
	for _, c := range pk.things() { // one at the rim
		if near, ok = s.viewOf(pk, c, pk.zone.tune.Notice-1); ok {
			break
		}
	}
	if !ok {
		t.Fatal("no place near one of them only")
	}
	stepTo(s, ann, near)
	s.Events(ann.who)
	for range 40 {
		if ups(pk) > 0 {
			break
		}
		pass(s, 0.05)
	}
	if ups(pk) == 0 {
		t.Fatal("nobody noticed")
	}
	up, was := ups(pk), map[*thing][3]float64{}
	for _, c := range pk.things() {
		was[c] = c.pos
	}
	pass(s, 0.05)
	if n, barks := alerted(s.Events(ann.who)); n != up || barks != 1 {
		t.Errorf("%d alerts with %d barks for %d creatures", n, barks, up)
	}
	pass(s, 0.4)
	for c, at := range was {
		if c.brain.wits.up && (c.pos != at || c.brain.attack != nil) {
			t.Error("one came within 0.4 s")
		}
	}
	late := false
	for _, c := range pk.things() {
		for _, e := range s.thingStates(c) {
			st, ok := e.(proto.Status)
			late = late || ok && st.What == proto.StatusAlert && st.Amount == 0
		}
	}
	if !late {
		t.Error("one who comes late is not told of the alert")
	}
	stepTo(s, ann, offEdge(s, pk, pk.leash()-1))
	pass(s, 0.1)
	if ups(pk) != 0 || after(pk) != 0 || pk.roused {
		t.Errorf("%d still come after one who left in time", ups(pk))
	}
}

// A blow wakes who it hits and those near it, whoever is away, and still
// counts: the fight does not begin with the creature whole.
func TestABlowRousesThePack(t *testing.T) {
	t.Parallel()
	s, ann, p, pk := bogPack(t)
	foe := first(pk)
	want := 0
	for _, c := range pk.things() {
		if flat(c.pos, foe.pos) <= pk.zone.tune.Aggro.Call {
			want++
		}
	}
	s.hurtBy(p, foe, 5, s.now, proto.CauseBlow)
	left := foe.health
	if ups(pk) != want {
		t.Errorf("%d go for who hit one of them, want %d", ups(pk), want)
	}
	pass(s, 0.1)
	stepTo(s, ann, offEdge(s, pk, pk.leash()-0.5)) // farther off: a blow is no notice
	pass(s, 1)
	if foe.brain.target != p || !foe.brain.wits.up {
		t.Error("it does not come")
	}
	if left >= foe.most || foe.health != left {
		t.Errorf("its health is %d of %d, and was %d after the blow", foe.health, foe.most, left)
	}
	// More blows from afar do not send it home: only its own way does.
	for range 5 {
		s.hurtBy(p, foe, 1, s.now, proto.CauseBlow)
		s.Tick(0.05)
		if foe.evading() {
			t.Fatal("a shot from afar sent it home")
		}
	}
}

// Past its leash a creature runs home, through everybody, and nothing harms,
// moves or holds it on the way. At home it is whole again, and idle.
func TestALeashedCreatureRunsHomeAndIsWhole(t *testing.T) {
	t.Parallel()
	s, ann, p, pk := bogPack(t)
	foe, a := onlyOne(s, pk), pk.zone.tune.Aggro
	stepTo(s, ann, inView(t, s, pk, foe, 6))
	s.hurtBy(p, foe, foe.health/2, s.now, proto.CauseBlow)
	pass(s, 1)
	start := foe.brain.wits.home
	foe.parts.sleepFrom, foe.parts.sleepUntil = s.now, s.now+9
	foe.poise.from, foe.poise.until = s.now, s.now+9
	for i := range 720 { // some way off, where it can walk
		sin, cos := math.Sincos(float64(i) * math.Pi / 360)
		at := [3]float64{start[0] + cos*(a.Leash+0.5), start[1], start[2] + sin*(a.Leash+0.5)}
		at[1] = float64(s.land.Ground(int(math.Floor(at[0])), int(math.Floor(at[2]))))
		if math.Abs(at[1]-start[1]) < 6 && s.standable(int(math.Floor(at[0])), int(at[1]), int(math.Floor(at[2]))) {
			foe.pos = at
			break
		}
	}
	hurt := foe.health
	s.Events(ann.who)
	s.Tick(0.05)
	if !foe.evading() || foe.brain.target != nil || foe.brain.attack != nil || foe.asleep(s.now) || foe.staggered(s.now) {
		t.Fatalf("evading %v, after %v, attack %v, asleep %v, staggered %v", foe.evading(), foe.brain.target != nil,
			foe.brain.attack != nil, foe.asleep(s.now), foe.staggered(s.now))
	}
	if !slices.ContainsFunc(events[proto.Status](s, ann.who), func(e proto.Status) bool {
		return e.Thing == foe.id && e.What == proto.StatusStaggered && e.Until <= s.now
	}) {
		t.Error("nobody was told that its stagger ended")
	}
	if s.mayHurt(p, foe, s.now) || s.drainPoise(foe, 1e6, s.now) {
		t.Error("it can be harmed or staggered")
	}
	stepTo(s, ann, offEdge(s, pk, pk.leash()-1))
	if told := s.thingStates(foe); !slices.ContainsFunc(told, func(e proto.Event) bool {
		st, ok := e.(proto.Status)
		return ok && st.What == proto.StatusEvading
	}) {
		t.Errorf("one who comes late is told only %+v", told)
	}
	at := foe.pos
	s.push(foe, 1, 0, 4, true)
	s.toss(foe, 3, s.now)
	s.shift(foe, start)
	if foe.pos != at || s.lift(foe) != 0 || foe.parts.airUntil != 0 {
		t.Error("something moved it")
	}
	if foe.health != hurt {
		t.Errorf("its health is %d on the way, and was %d", foe.health, hurt)
	}
	pass(s, 2*a.Leash/(foe.walks()*a.HomeSpeed)+homeSlack+a.Heal+0.2)
	if foe.evading() || foe.health != foe.most || flat(foe.pos, start) > strollNear+1e-6 || foe.brain.wits.up {
		t.Errorf("evading %v, health %d of %d, %v from home, up %v", foe.evading(), foe.health, foe.most, flat(foe.pos, start), foe.brain.wits.up)
	}
	ends := false
	for _, e := range s.Events(ann.who) {
		st, ok := e.(proto.Status)
		ends = ends || ok && st.What == proto.StatusEvading && st.Until <= st.At
	}
	if !ends {
		t.Error("nobody was told that it is over")
	}
	if !s.mayHurt(p, foe, s.now) && pk.fights(p.pos) {
		t.Error("it cannot be harmed at home")
	}
}

// One with no way home does not stay out of reach for ever.
func TestAnEvadingCreatureNeverStaysStuck(t *testing.T) {
	t.Parallel()
	s, _, _, pk := bogPack(t)
	foe := onlyOne(s, pk)
	w := foe.brain.wits
	foe.pos = inView(t, s, pk, foe, 9)
	home := w.home
	x, y, z := int(math.Floor(foe.pos[0])), int(foe.pos[1]), int(math.Floor(foe.pos[2]))
	for dx := -2; dx <= 2; dx++ {
		for dz := -2; dz <= 2; dz++ {
			for dy := range 6 {
				if max(dx, -dx, dz, -dz) == 2 {
					s.world.Set(x+dx, y+dy, z+dz, world.Stone)
				}
			}
		}
	}
	w.up = true
	s.evade(foe)
	pass(s, 6+w.tune.Heal)
	if foe.evading() || flat(foe.pos, home) > strollNear+1e-6 {
		t.Errorf("evading %v, %v from its home", foe.evading(), flat(foe.pos, home))
	}
}

// A pack that sees no keeper for a while goes home together, and the fight
// of one keeper goes on as another's ends.
func TestOutOfSightThePackGoesHomeTogether(t *testing.T) {
	t.Parallel()
	s, ann, p, pk := bogPack(t)
	for _, c := range pk.things() {
		s.rouse(c, p, true)
	}
	n := ups(pk)
	stepTo(s, ann, offEdge(s, pk, pk.leash()+3))
	pass(s, pk.zone.tune.Aggro.Sight-0.5)
	if ups(pk) != n {
		t.Fatalf("%d of %d still look for them", ups(pk), n)
	}
	pass(s, 0.9)
	away := 0
	for _, c := range pk.things() {
		if c.evading() {
			away++
		}
	}
	if away != n {
		t.Errorf("%d of %d go home", away, n)
	}
	forget(s, pk)
	bob := &player{}
	all := pk.things()
	for i, c := range all {
		c.brain.wits.back, c.brain.wits.up, c.brain.target = staysHere, true, p
		if i > 0 {
			c.brain.target = bob
		}
	}
	s.packHome(all[0], all)
	if !all[0].evading() || all[1].evading() {
		t.Error("the leash of one keeper's creature ended another's fight")
	}
}

// Bosses have no leash of their own, and nothing of a pack.
func TestBossesHaveNoPackLeash(t *testing.T) {
	t.Parallel()
	for _, tune := range encounter.Built() {
		for _, role := range []string{encounter.Arena, encounter.Court} {
			if pk := (&pocket{Site: encounter.Site{Role: role}, zone: &packZone{tune: tune}}); pk.packs() || pk.leash() != tune.Leash {
				t.Errorf("%s: an %s is a pack", tune.Zone, role)
			}
		}
	}
}

// A dungeon's foes notice who comes near, and give up one who is gone; its
// mini-boss comes at once and never gives up.
func TestADungeonsFoesAreAPackAndItsMiniBossIsNot(t *testing.T) {
	t.Parallel()
	s := newServer(t, 2)
	ann := join(t, s, "Ann")
	d := dungeon.Built().Dungeons[0]
	r := goDungeon(t, s, ann.who, d.ID)
	pass(s, dungeonBanner+sparCue+0.1)
	p := s.at(ann.who)
	p.safeUntil = math.Inf(1)
	foe := r.foes[0]
	r.foes = r.foes[:1]
	w := foe.brain.wits
	if w == nil || w.tune.Leash != 40 {
		t.Fatalf("its wits: %+v", w)
	}
	at := func(far float64) {
		p.pos = [3]float64{foe.pos[0], foe.pos[1], foe.pos[2] - far}
		p.prev = p.pos
	}
	at(w.notice + 0.5)
	pass(s, 1)
	if w.up {
		t.Error("it noticed her from past its notice")
	}
	at(5)
	pass(s, lookEach+0.1)
	if !w.up {
		t.Fatal("it did not notice her")
	}
	foe.health--
	pass(s, w.tune.Alert+0.5)
	p.pos[2] = w.home[2] - w.tune.Leash - 1
	if s.mayHurt(p, foe, s.now) {
		t.Error("she can hurt it from past its leash")
	}
	pass(s, w.tune.Sight+0.5)
	if !foe.evading() {
		t.Error("it did not give her up")
	}
	pass(s, 8)
	if foe.evading() || foe.health != foe.most {
		t.Errorf("evading %v, health %d of %d", foe.evading(), foe.health, foe.most)
	}
	s.spawnFoe(r, dungeon.Foe{Kind: dungeon.DrownedGardener, Count: 1}, w.home, 0, s.now, 1)
	if boss := r.foes[len(r.foes)-1]; boss.brain.wits != nil {
		t.Error("a mini-boss has a leash")
	}
}

func TestABlowRousesSlingerOnlyAfterAlert(t *testing.T) {
	t.Parallel()
	s, ann, pk, foe, _ := meadowPack(t)
	forget(s, pk)
	foe.brain.attack, foe.brain.ready = nil, s.now
	p := s.at(ann.who)
	p.pos = foe.pos
	p.pos[0] += 6
	s.hurtBy(p, foe, 1, s.now, proto.CauseShot)
	s.roam(foe)
	if foe.brain.attack != nil {
		t.Fatal("the slinger attacked on the opening shot")
	}
}

func TestAKeeperWhoRunsOutOfFastNoticeDuringAlert(t *testing.T) {
	t.Parallel()
	s, _, p, pk := bogPack(t)
	foe := onlyOne(s, pk)
	p.pos = inView(t, s, pk, foe, 9)
	p.gait.speeds = [2]float64{14, 14}
	s.rouse(foe, p, false)
	p.pos = inView(t, s, pk, foe, 11)
	s.packTick(pk.things())
	if foe.brain.wits.up {
		t.Fatal("still after a sprinting keeper outside fast notice")
	}
}

func TestAnEvadingCreatureClosesItsOpenWindow(t *testing.T) {
	t.Parallel()
	s, ann, p, pk := bogPack(t)
	foe := onlyOne(s, pk)
	s.windUp(foe, manners[foe.kind].attack, p)
	s.now = foe.brain.hitAt()
	s.landAttack(foe, s.now)
	s.Events(ann.who)
	s.evade(foe)
	for _, e := range events[proto.Closed](s, ann.who) {
		if e.ID == foe.id && e.At == s.now {
			return
		}
	}
	t.Fatal("the keeper still sees an opening during evade")
}

func TestOutOfSightCreatureStopsAtLastKnownPlace(t *testing.T) {
	t.Parallel()
	s, _, p, pk := bogPack(t)
	foe := onlyOne(s, pk)
	p.pos = foe.pos
	s.rouse(foe, p, true)
	p.pos[0] += 6
	s.now += 1
	foe.brain.at = s.now - 0.05
	x, y, z := int(math.Floor(foe.pos[0])), int(foe.pos[1]), int(math.Floor(foe.pos[2]))
	for dy := range 4 {
		s.world.Set(x+3, y+dy, z, world.Stone)
	}
	at := foe.pos
	s.packTick(pk.things())
	s.roam(foe)
	if foe.pos != at || foe.brain.attack != nil {
		t.Fatal("it followed the keeper behind a wall past the last known place")
	}
}

func TestThePackStaresAndLastSlingerRemembersCompany(t *testing.T) {
	t.Parallel()
	s, ann, pk, foe, sprout := meadowPack(t)
	p := s.at(ann.who)
	p.safeUntil = 1e9
	s.pocketWhole(pk, 1, true)
	s.evade(foe)
	s.defeat(sprout, s.now)
	pass(s, pk.zone.tune.Aggro.Heal+spotFor+2)
	if !foe.lastOne() {
		t.Fatal("the slinger forgot his pack after returning home")
	}
}
