package server

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// What the games are told of the shared skill parts (#480, protocol 29).

// of gives the events of one kind among some.
func of[E proto.Event](all []proto.Event) (out []E) {
	for _, e := range all {
		if e, ok := e.(E); ok {
			out = append(out, e)
		}
	}
	return out
}

// statesOf gives what some events said of one state, of keepers and things.
func statesOf(all []proto.Event, what int) (out []proto.Status) {
	for _, e := range of[proto.Status](all) {
		if e.What == what {
			out = append(out, e)
		}
	}
	return out
}

// arrives gives what a player who comes into Bob's world now is told: Bob
// himself, as if he had just come.
func (r *partRun) arrives() []proto.Event {
	r.Events(r.bob.number)
	r.meet(r.bob)
	return r.Events(r.bob.number)
}

// Each game is told how fast its keeper runs and until when, as the server
// has it, whenever that changes; one who goes down has no haste.
func TestAHasteIsTold(t *testing.T) {
	t.Parallel()
	r := playPart(t, selfSpot+`,"follow":{"who":"user"},"haste":{"share":1.3,"seconds":1}}`)
	r.stand(r.bob, 1, 0)
	r.use(1, [3]float64{})
	pass(r.Server, 2)
	var own []proto.Status
	for _, e := range statesOf(r.Events(r.bob.number), proto.StatusHaste) {
		if e.Who == r.bob.number {
			own = append(own, e)
		}
	}
	if len(own) == 0 {
		t.Fatal("Bob was told of no haste")
	}
	if e := own[len(own)-1]; e.Amount != 1.3 || e.Until != r.bob.parts.hasteUntil || e.By != r.ann.number || e.Amount != r.bob.hasteOf(r.now) || e.At > r.now {
		t.Errorf("Bob was told %+v, and the server has him run %v until %v", e, r.bob.hasteOf(r.now), r.bob.parts.hasteUntil)
	}
	for _, e := range statesOf(r.arrives(), proto.StatusHaste) {
		if e.Amount != 1.3 || !(e.Until > r.now) || e.At != r.now {
			t.Errorf("one who arrives is told %+v", e)
		}
	}
	r.bob.down = true
	r.dropBlows(r.bob)
	if got := statesOf(r.Events(r.bob.number), proto.StatusHaste); len(got) != 1 || got[0].Until != 0 {
		t.Errorf("down, Bob was told %+v", got)
	}
}

// Spots say how they go: with their user, along their way until a wall, or
// from place to place after an enemy. One who arrives sees them where they
// are.
func TestASpotThatMovesIsTold(t *testing.T) {
	t.Parallel()
	r := playPart(t, `"harm":1,`+selfSpot+`,"follow":{"who":"user"}}`, `"harm":1,`+castSpot+`,"follow":{"who":"way","blocks_s":2}}`, `"harm":1,`+castSpot+`,"follow":{"who":"enemy","blocks_s":2}}`)
	r.use(1, [3]float64{})
	r.use(2, r.by(1, 0))
	r.use(3, r.by(-3, 0))
	pass(r.Server, 1)
	got := r.Events(r.bob.number)
	spots, moves := of[proto.Spot](got), of[proto.SpotMoved](got)
	if len(spots) != 3 || spots[0].Follow != r.ann.number || spots[1].Vel != [3]float64{2, 0, 0} || spots[2].Follow != 0 || spots[2].Vel != [3]float64{} {
		t.Fatalf("they were told as %+v", spots)
	}
	if len(moves) < 8 || len(moves) > 12 {
		t.Errorf("%d places in a second, want about 10", len(moves))
	}
	for _, m := range moves {
		if m.ID != spots[2].ID {
			t.Errorf("a place of spot %d: %+v", m.ID, m)
		}
	}
	if g, m := r.spots[2], moves[len(moves)-1]; flat(g.at, m.Pos) > 0.25 {
		t.Errorf("it is at %v, and was last told at %v", g.at, m.Pos)
	}
	late := r.arrives()
	if a, b := of[proto.Spot](late), of[proto.SpotMoved](late); len(a) != 3 || len(b) != 1 || a[1] != spots[1] {
		t.Errorf("one who arrives is told %+v and %+v", a, b)
	}
	// The first stays where its user goes down.
	at := r.ann.pos
	r.ann.down = true
	pass(r.Server, 0.6)
	if got := of[proto.SpotMoved](r.Events(r.bob.number)); len(got) == 0 || !func() bool {
		for _, m := range got {
			if m.ID == spots[0].ID && m.Pos == at {
				return true
			}
		}
		return false
	}() {
		t.Errorf("Ann down, the places were %+v", got)
	}
}

// A wave is told as the ground it passes with its thickness, so that a game
// knows its front at every moment; a parry as a fan that goes with its
// user; both to one who arrives as well, and gone with their keeper.
func TestAWaveAndAParryAreTold(t *testing.T) {
	t.Parallel()
	r := playPart(t, `"harm":5,"wave":{"length_blocks":10,"width_blocks":4,"blocks_s":2,"thick_blocks":2}`,
		`"clip":"cast","self":true,"harm":5,"wave":{"from_blocks":1,"to_blocks":5,"blocks_s":2,"thick_blocks":1}`,
		`"clip":"cast","parry":{"does":"stop","arc_deg":120,"radius_blocks":5,"seconds":5}`)
	r.use(1, [3]float64{})
	r.use(2, [3]float64{})
	r.use(3, [3]float64{})
	got := of[proto.Spot](r.Events(r.bob.number))
	if len(got) != 3 {
		t.Fatalf("%d spots: %+v", len(got), got)
	}
	strip, ring, fan := got[0], got[1], got[2]
	if strip.Form != proto.Strip || strip.Length != 10 || strip.Width != 4 || strip.Thick != 2 || math.Abs(strip.Until-strip.From-5) > 1e-9 {
		t.Errorf("the strip: %+v", strip)
	}
	if ring.Form != proto.Ring || ring.Inner != 1 || ring.Radius != 5 || ring.Thick != 1 || math.Abs(ring.Until-ring.From-2) > 1e-9 {
		t.Errorf("the ring: %+v", ring)
	}
	if fan.Form != proto.Sector || fan.Radius != 5 || math.Abs(fan.Arc-2*math.Pi/3) > 1e-9 || fan.Follow != r.ann.number || !fan.Patch {
		t.Errorf("the parry: %+v", fan)
	}
	if late := of[proto.Spot](r.arrives()); len(late) != 3 || late[0] != strip || late[2] != fan {
		t.Errorf("one who arrives is told %+v", late)
	}
	r.Leave(r.ann.number)
	if ends := of[proto.SpotEnded](r.Events(r.bob.number)); len(ends) != 3 {
		t.Errorf("Ann gone, %+v ended", ends)
	}
	if late := of[proto.Spot](r.arrives()); len(late) != 0 {
		t.Errorf("one who arrives after is told %+v", late)
	}
}

// The three stars show, then the triangle between them until it strikes,
// and again as it does.
func TestATriangleIsTold(t *testing.T) {
	t.Parallel()
	r := playPart(t, `"clip":"cast","harm":50,"stars":{"range_blocks":16,"apart_blocks":8,"seconds":8,"delay_s":0.3}`)
	at := [][3]float64{r.by(1, -3), r.by(8, 0), r.by(1, 3)}
	for _, p := range at {
		r.use(1, p)
	}
	pass(r.Server, 0.3)
	got := r.Events(r.bob.number)
	spots := of[proto.Spot](got)
	if len(spots) != 5 || len(of[proto.SpotEnded](got)) != 2 {
		t.Fatalf("told %+v and %+v", spots, of[proto.SpotEnded](got))
	}
	tri, hit := spots[3], spots[4]
	if tri.Form != proto.Triangle || tri.At != at[0] || flat(tri.Points[0], at[1]) > 1e-9 || flat(tri.Points[1], at[2]) > 1e-9 || math.Abs(tri.Until-tri.From-0.3) > 1e-9 {
		t.Errorf("the triangle: %+v", tri)
	}
	if hit.Form != proto.Triangle || hit.From != tri.Until || hit.Points != tri.Points {
		t.Errorf("as it strikes: %+v", hit)
	}
}

// A shot that sticks says where, and that it is gone; one called home says
// so, and that its user has it again.
func TestAMarkIsTold(t *testing.T) {
	t.Parallel()
	r := playPart(t, oneShot+`,"sticks":{"seconds":2,"most":2}}`, `"harm":9,"self":true,"recall":{"speed_blocks_s":30,"width_blocks":1.5,"most_hits":2}`)
	r.use(1, [3]float64{})
	pass(r.Server, 0.3)
	got := r.Events(r.bob.number)
	shots, turns := of[proto.Shot](got), of[proto.ShotTurned](got)
	if len(shots) != 1 || len(turns) != 1 || len(of[proto.ShotEnded](got)) != 0 || turns[0].How != proto.ShotSticks || turns[0].Thing != r.foe.id || turns[0].ID != shots[0].ID {
		t.Fatalf("told %+v and %+v", shots, turns)
	}
	late := r.arrives()
	if a, b := of[proto.Shot](late), of[proto.ShotTurned](late); len(a) != 1 || a[0] != shots[0] || len(b) != 1 || b[0].Thing != r.foe.id {
		t.Errorf("one who arrives is told %+v and %+v", a, b)
	}
	pass(r.Server, 2)
	if got := of[proto.ShotEnded](r.Events(r.bob.number)); len(got) != 1 || got[0].ID != shots[0].ID {
		t.Errorf("its time up, Bob was told %+v", got)
	}
	r.use(1, [3]float64{})
	pass(r.Server, 0.3)
	r.Events(r.bob.number)
	r.use(2, [3]float64{})
	pass(r.Server, 1)
	turns = of[proto.ShotTurned](r.Events(r.bob.number))
	if len(turns) != 2 || turns[0].How != proto.ShotReturns || !(turns[0].Speed == 30) || turns[1].How != proto.ShotCaught {
		t.Errorf("called home: %+v", turns)
	}
}

// A creature that wanders, is drowsy, sleeps and is woken, and a keeper
// who is hidden: each is told, and to one who arrives.
func TestWanderSleepAndHidingAreTold(t *testing.T) {
	t.Parallel()
	r := playPart(t, castSpot+`,"wander_s":3}`, castSpot+`,"sleep":{"drowsy_s":0.5,"slow":0.5,"seconds":4}}`, selfSpot+`,"hide_s":1}`)
	r.use(1, r.by(2, 0))
	pass(r.Server, 0.5)
	if got := statesOf(r.Events(r.bob.number), proto.StatusWander); len(got) != 1 || got[0].Thing != r.foe.id || got[0].Until != r.foe.parts.wanderUntil {
		t.Errorf("wandering: %+v", got)
	}
	r.use(3, [3]float64{})
	pass(r.Server, 0.5)
	if got := statesOf(r.Events(r.bob.number), proto.StatusHidden); len(got) == 0 || got[len(got)-1].Who != r.ann.number || got[len(got)-1].Until != r.ann.parts.hiddenUntil {
		t.Errorf("hidden: %+v", got)
	}
	r.use(2, r.by(2, 0))
	pass(r.Server, 0.55)
	got := r.Events(r.bob.number)
	if d, a := statesOf(got, proto.StatusDrowsy), statesOf(got, proto.StatusAsleep); len(d) != 1 || d[0].Amount != 0.5 || d[0].Until != r.foe.parts.sleepFrom || len(a) != 0 {
		t.Fatalf("drowsy: %+v, asleep: %+v", d, a)
	}
	pass(r.Server, 0.5)
	if got := statesOf(r.Events(r.bob.number), proto.StatusAsleep); len(got) != 1 || got[0].Until != r.foe.parts.sleepUntil {
		t.Fatalf("asleep: %+v", got)
	}
	late := r.arrives()
	if len(statesOf(late, proto.StatusAsleep)) != 1 || len(statesOf(late, proto.StatusWander)) != 1 || len(statesOf(late, proto.StatusHidden)) != 1 {
		t.Errorf("one who arrives is told %+v", of[proto.Status](late))
	}
	r.hurt(r.ann, r.foe, 1, r.now)
	pass(r.Server, 0.05)
	if got := statesOf(r.Events(r.bob.number), proto.StatusAsleep); len(got) != 1 || got[0].Until != 0 {
		t.Errorf("woken: %+v", got)
	}
}

// Each thrown shot that is stopped is told by itself, with the ground it
// was thrown at; the kept ones are counted.
func TestAStoppedShotIsTold(t *testing.T) {
	t.Parallel()
	r := playPart(t, `"clip":"cast","raise":{"ahead_blocks":2,"width_blocks":2,"depth_blocks":1,"height_blocks":2,"seconds":10,"shots":"enemy"}`)
	r.foe.pos = r.by(8, 0)
	r.use(1, [3]float64{})
	r.windUp(r.foe, creature.Splash, r.ann)
	winds := of[proto.WindUp](r.Events(r.bob.number))
	pass(r.Server, 2.5)
	got := r.Events(r.bob.number)
	stops := of[proto.LobStopped](got)
	if len(winds) != 3 || len(stops) != 1 || len(of[proto.Cancelled](got)) != 0 {
		t.Fatalf("%d thrown, %+v stopped, %d cancelled", len(winds), stops, len(of[proto.Cancelled](got)))
	}
	if e := stops[0]; e.Thing != r.foe.id || e.By != r.ann.number || e.Back || e.Ground != winds[0].At {
		t.Errorf("told %+v, thrown at %v", e, winds[0].At)
	}
	r = playPart(t, `"clip":"cast","parry":{"does":"catch","harm":12,"most":3,"arc_deg":120,"radius_blocks":5,"seconds":3}`)
	r.foe.pos = r.by(7, 0)
	r.use(1, [3]float64{})
	r.lob(r.foe, r.ann)
	pass(r.Server, 2)
	if got := statesOf(r.Events(r.bob.number), proto.StatusKeeps); len(got) != 1 || got[0].Amount != 1 || got[0].Who != r.ann.number {
		t.Errorf("kept: %+v", got)
	}
}

// A raised thing is told with its size, to one who arrives too, and goes
// with its keeper.
func TestARaisedThingIsTold(t *testing.T) {
	t.Parallel()
	r := playPart(t, `"clip":"cast","raise":{"range_blocks":14,"radius_blocks":1.5,"height_blocks":2.5,"seconds":4}`)
	r.use(1, r.by(5, 0))
	got := of[proto.Laid](r.Events(r.bob.number))
	if len(got) != 1 || got[0].What != proto.LaidPillar || got[0].Size != [3]float64{3, 2.5, 3} || got[0].Pos != r.by(5, 0) || got[0].Who != r.ann.number {
		t.Fatalf("told %+v", got)
	}
	late := slices.DeleteFunc(of[proto.Laid](r.arrives()), func(l proto.Laid) bool { return l.Who == 0 }) // the straw keepers (#484)
	if len(late) != 1 || late[0] != got[0] {
		t.Errorf("one who arrives is told %+v", late)
	}
	r.Leave(r.ann.number)
	if gone := of[proto.LaidGone](r.Events(r.bob.number)); len(gone) != 1 || gone[0].ID != got[0].ID {
		t.Errorf("Ann gone: %+v", gone)
	}
}

// Every part tells the look of the Twist its skill has (#477), so that a
// game can draw it: the spots, the shots and the raised things.
func TestThePartsTellTheirTwist(t *testing.T) {
	t.Parallel()
	want := proto.TwistLook(1, 2)
	for name, part := range map[string]string{
		"spot":   castSpot + `,"end":{"harm":5}}`,
		"ring":   `"harm":5,` + castSpot + `,"end":{"harm":5,"wave":{"from_blocks":1,"to_blocks":5,"blocks_s":10,"thick_blocks":1}}}`,
		"wave":   `"harm":5,"wave":{"length_blocks":10,"width_blocks":4,"blocks_s":2,"thick_blocks":2}`,
		"parry":  `"clip":"cast","parry":{"does":"stop","arc_deg":120,"radius_blocks":5,"seconds":5}`,
		"stars":  `"clip":"cast","harm":50,"stars":{"range_blocks":16,"apart_blocks":8,"seconds":8,"delay_s":0.3}`,
		"raised": `"clip":"cast","raise":{"range_blocks":14,"radius_blocks":1.5,"height_blocks":2.5,"seconds":4}`,
		"shot":   oneShot + `}`,
	} {
		r := playPart(t, part)
		r.skills[0].Twist = combat.Pick{At: 1, Choice: 2}
		uses := 1
		if name == "stars" {
			uses = combat.StarCount
		}
		for i := range uses {
			r.use(1, r.by(5, 3*float64(i)))
		}
		pass(r.Server, 5)
		told := 0
		for _, e := range r.Events(r.bob.number) {
			look := want
			switch e := e.(type) {
			case proto.Spot:
				look = e.Twist
			case proto.Shot:
				look = e.Twist
			case proto.Laid:
				look = e.Twist
			default:
				continue
			}
			if told++; look != want {
				t.Errorf("%s: told look %d, want %d: %+v", name, look, want, e)
			}
		}
		if least := map[string]int{"spot": 2, "ring": 2, "stars": 5}[name]; told < max(1, least) {
			t.Errorf("%s: only %d messages", name, told)
		}
	}
}
