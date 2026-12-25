package server

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The Mossy Meadowlands' creatures (#570), by their folders' names, with
// the numbers of their attack and their special.
var meadowFoes = []struct {
	id                    string
	kind, attack, special int
}{
	{"sproutling", proto.MeadowSproutling, proto.HopLunge, proto.PollenPop},
	{"acorn_slinger", proto.AcornSlinger, proto.AcornLob, proto.AcornScatter},
	{"brambleback", proto.MeadowBrambleback, proto.HornCharge, proto.ThornShake},
	{"mossy_ruin_golem", proto.MossyRuinGolem, proto.StoneSweep, proto.RuinStomp},
	{"meadow_snake", proto.MeadowSnake, proto.CoilStrike, 0},
	{"glasswing_moth", proto.GlasswingMoth, proto.PrismSwoop, proto.DazzlingDust},
	{"vine_lash", proto.VineLash, proto.VineWhip, proto.SpinLash},
}

// Each is found by its folder's name for the open land, and fights with
// both its attack and its special against a keeper who stands at swinging
// distance; the snake has no special.
func TestEveryMeadowCreatureUsesItsAttacks(t *testing.T) {
	t.Parallel()
	for _, c := range meadowFoes {
		if kind, ok := openLandKind(c.id); !ok || kind != c.kind || foes[kind].health <= 0 || manners[kind].attack == nil {
			t.Fatalf("%s on the open land is kind %d (%v)", c.id, kind, ok)
		}
		s, who, foe := bogFoe(t, c.kind, 2.5)
		foe.since = s.now - sparCue
		if echoCreature(foe) != c.id {
			t.Errorf("the Echoes call %s %q", c.id, echoCreature(foe))
		}
		ws := starts(s, who, foe, 40)
		got := numbers(ws)
		if len(got) == 0 || got[0] != c.attack || c.special > 0 && !slices.Contains(got, c.special) {
			t.Errorf("%s made the attacks %v; want both %d and %d", c.id, got, c.attack, c.special)
		}
		for i, w := range ws {
			if w.Attack != c.attack && w.Attack != c.special {
				t.Errorf("%s made attack %d", c.id, w.Attack)
			}
			if i > 0 && w.Attack == c.special && got[i-1] == c.special {
				t.Errorf("%s made its special twice in a row: %v", c.id, got)
			}
			if a := creature.AttackNumbered(w.Attack); w.WindUp < 0.6 || w.WindUp != a.WindUp {
				t.Errorf("%s was told to hit after %v s", a.Name, w.WindUp)
			}
		}
	}
}

// Every special of the meadow bursts round its creature, as its effect does
// (#577): its circle is there, it hits a keeper behind it, and none past its
// edge.
func TestTheMeadowsSpecialsAreRoundTheirCreature(t *testing.T) {
	t.Parallel()
	for _, c := range meadowFoes {
		if c.special == 0 {
			continue
		}
		a := creature.AttackNumbered(c.special)
		for _, at := range []struct {
			stands float64
			hit    bool
		}{{a.Range, true}, {-a.Range, true}, {a.Radius + 1, false}} {
			s, who, foe, w := bogStart(t, c.kind, a, a.Range-0.01)
			if w.At != foe.pos {
				t.Errorf("%s: the circle is at %v, the creature at %v", a.Name, w.At, foe.pos)
			}
			s.players[who-1].pos[0] = foe.pos[0] + at.stands
			if got := bogHit(s, who, w); got != at.hit {
				t.Errorf("%s: a keeper %v from it: hit %v, want %v", a.Name, at.stands, got, at.hit)
			}
		}
	}
}

// The Acorn Slinger shoots from afar, and walks up for its scatter.
func TestTheAcornSlingerWalksUpToScatter(t *testing.T) {
	t.Parallel()
	s, who, foe := bogFoe(t, proto.AcornSlinger, 5)
	foe.since = s.now - sparCue
	if got := numbers(starts(s, who, foe, 25)); !slices.Contains(got, proto.AcornScatter) || got[0] != proto.AcornLob {
		t.Errorf("on a keeper who stands still 5 blocks off it made %v", got)
	}
}

// Every attack hits a keeper who stands still where it was started from,
// for its harm.
func TestEveryMeadowAttackHitsWhoStandsStill(t *testing.T) {
	t.Parallel()
	for _, c := range meadowFoes {
		for _, n := range []int{c.attack, c.special} {
			if n == 0 {
				continue
			}
			a := creature.AttackNumbered(n)
			s, who, foe := bogFoe(t, c.kind, a.Range-0.01)
			p := s.players[who-1]
			foe.since = s.now - sparCue
			s.windUp(foe, a, p)
			hurt := 0
			for range 40 {
				s.Tick(0.05)
				for _, e := range fightHeard(s, who) {
					if h, ok := e.(proto.PlayerHurt); ok && hurt == 0 {
						hurt = h.Harm
					}
				}
			}
			if hurt != a.Harm {
				t.Errorf("%s from %v blocks did %d harm, want %d", a.Name, a.Range, hurt, a.Harm)
			}
		}
	}
}

// The Sproutling and the Brambleback of the fights there were keep their
// numbers (#570): sparring, the dungeons, the Keep and the quests ask for
// kinds 2 and 4. TestCreaturesWithoutASpecialAttackAsBefore holds the
// ticks they attack at.
func TestTheOldSproutlingAndBramblebackAreAsTheyWere(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		id     string
		kind   int
		attack *creature.Attack
		speed  float64
		health int
		girth  float64
	}{
		{"sproutling", 2, creature.SeedlingHop, 4, 20, 0.5},
		{"brambleback", 4, creature.BrambleRoll, 3, 40, 0.8},
	} {
		m := manners[c.kind]
		if kindNumbers[c.id] != c.kind || m.attack != c.attack || m != (manner{attack: c.attack, speed: c.speed}) {
			t.Errorf("the %s of a run is kind %d, %+v", c.id, kindNumbers[c.id], m)
		}
		if f := foes[c.kind]; f.health != c.health || f.girth != c.girth {
			t.Errorf("the %s has health %d, girth %v", c.id, f.health, f.girth)
		}
	}
}

// The Vine Lash grows where it stands: it turns, but neither walks nor is
// pushed.
func TestTheVineLashIsRooted(t *testing.T) {
	t.Parallel()
	s, who, foe := bogFoe(t, proto.VineLash, 7)
	at := foe.pos
	foe.since = s.now - sparCue
	if got := starts(s, who, foe, 5); len(got) != 0 {
		t.Errorf("it attacked %v out of its reach", numbers(got))
	}
	s.knock(s.players[who-1], foe, 3)
	s.Handle(who, proto.Moved{Pos: [3]float64{at[0], at[1], at[2] + 3}})
	if got := starts(s, who, foe, 5); len(got) == 0 {
		t.Error("it did not attack within its reach")
	}
	if foe.pos != at || !foe.steady() {
		t.Errorf("it went from %v to %v", at, foe.pos)
	}
	if math.Abs(foe.yaw-math.Pi/2) > 0.01 {
		t.Errorf("it faces %v", foe.yaw)
	}
}

// strikes plays a hit-and-run creature for some seconds and gives how far
// from its target it was at each strike, and the farthest it was between.
func strikes(s *Server, who int, foe *thing, seconds float64) (at, between []float64) {
	p, far := s.players[who-1], 0.0
	for end := s.now + seconds; s.now < end; {
		p.health, foe.health = 1e6, 1e6
		was := foe.brain.attack
		d := flat(foe.pos, p.pos)
		s.Tick(0.05)
		if foe.brain.attack != nil && was == nil {
			at, between, far = append(at, d), append(between, far), 0
		}
		if foe.brain.attack == nil {
			far = max(far, flat(foe.pos, p.pos))
		}
	}
	return at, between
}

// The Meadow Snake strikes, slithers off to a safe distance and strikes
// again, over and over.
func TestTheMeadowSnakeHitsAndRuns(t *testing.T) {
	t.Parallel()
	s, who, foe := bogFoe(t, proto.MeadowSnake, 5)
	foe.since = s.now - sparCue
	flee := manners[proto.MeadowSnake].flee
	at, between := strikes(s, who, foe, 40)
	if len(at) < 6 {
		t.Fatalf("it struck %d times in 40 s", len(at))
	}
	for i := range at {
		if at[i] > creature.CoilStrike.Range {
			t.Errorf("strike %d started from %v blocks", i, at[i])
		}
		if i > 0 && (between[i] < flee-0.05 || between[i] > flee+0.3) {
			t.Errorf("before strike %d it got %v away, want %v", i, between[i], flee)
		}
	}
}

// With its back to the end of its ground it goes along it, and in a corner
// it still strikes again.
func TestTheMeadowSnakeDoesNotStickAtTheEdge(t *testing.T) {
	t.Parallel()
	s, who, foe := bogFoe(t, proto.MeadowSnake, 9)
	foe.since = s.now - sparCue
	foe.pos = [3]float64{proto.SparX + sparKeep, groundsFloor, proto.SparZ}
	s.Handle(who, proto.Moved{Pos: [3]float64{proto.SparX + sparKeep - 2, groundsFloor, proto.SparZ}})
	at, between := strikes(s, who, foe, 40)
	if len(at) < 6 {
		t.Fatalf("it struck %d times in 40 s", len(at))
	}
	for i, far := range between[1:] {
		if far < 5 {
			t.Errorf("before strike %d it got only %v away", i+1, far)
		}
	}
}

// meadowSnake puts a snake in the place of a site's creatures, at a place,
// with a keeper beside it.
func meadowSnake(t *testing.T, x, z float64) (*Server, *client, *pocket, *thing) {
	t.Helper()
	s := bogServer(t, 1, encounter.Pocket)
	ann, pk := join(t, s, "Ann"), s.packs.pockets[0]
	approach(t, s, ann, pk)
	foe := first(pk)
	for _, o := range slices.Clone(s.packs.ward.run.foes) {
		if o != foe {
			s.defeat(o, s.now)
		}
	}
	ground := func(x, z float64) [3]float64 {
		at, ok := s.pocketGround(pk, x, z)
		if !ok {
			t.Fatalf("no ground at %v %v", x, z)
		}
		return at
	}
	foe.kind, foe.girth, foe.pos = proto.MeadowSnake, foes[proto.MeadowSnake].girth, ground(pk.X+x, pk.Z+z)
	stepTo(s, ann, ground(pk.X+x-2, pk.Z+z))
	return s, ann, pk, foe
}

// On the open land it never leaves its leash, and is not stuck at its end.
func TestTheMeadowSnakeKeepsToItsLeash(t *testing.T) {
	t.Parallel()
	leash := bogTune().Leash
	s, ann, pk, foe := meadowSnake(t, 12+leash-0.5, 0)
	p := s.at(ann.who)
	n := 0
	for range 800 {
		p.health, foe.health = 1e6, 1e6
		was := foe.brain.attack
		s.Tick(0.05)
		if foe.brain.attack != nil && was == nil {
			n++
		}
		if away := pk.away(foe.pos); away > leash+1e-9 {
			t.Fatalf("it is %v from its site, past its leash of %v", away, leash)
		}
	}
	if n < 6 {
		t.Errorf("it struck %d times in 40 s at the end of its leash", n)
	}
}

// Boxed in by walls with the keeper at the way out, it does not stick: it
// strikes again and again, and never goes through a wall.
func TestTheMeadowSnakeStrikesFromACorner(t *testing.T) {
	t.Parallel()
	s, ann, _, foe := meadowSnake(t, 0, 0)
	x0, y, z0 := int(math.Floor(foe.pos[0])), int(math.Round(foe.pos[1])), int(math.Floor(foe.pos[2]))
	for d := -3; d <= 3; d++ {
		for up := -3; up <= 4; up++ {
			s.world.Set(x0+2, y+up, z0+d, world.Stone)
			s.world.Set(x0+d, y+up, z0+2, world.Stone)
			s.world.Set(x0+d, y+up, z0-2, world.Stone)
		}
	}
	p := s.at(ann.who)
	n := 0
	for range 800 {
		p.health, foe.health = 1e6, 1e6
		was := foe.brain.attack
		s.Tick(0.05)
		if foe.brain.attack != nil && was == nil {
			n++
		}
		if x, z := int(math.Floor(foe.pos[0])), int(math.Floor(foe.pos[2])); s.world.At(x, int(math.Round(foe.pos[1])), z).Solid() {
			t.Fatalf("it is in a wall at %v", foe.pos)
		}
	}
	if n < 6 {
		t.Errorf("it struck %d times in 40 s from a corner", n)
	}
}

func TestTheMeadowSnakeCanReturnFromFlight(t *testing.T) {
	t.Parallel()
	for _, obstacle := range []string{"drop", "pillar"} {
		t.Run(obstacle, func(t *testing.T) {
			t.Parallel()
			s, ann, _, foe := meadowSnake(t, 0, 0)
			x, y, z := int(math.Floor(foe.pos[0])), int(foe.pos[1]), int(math.Floor(foe.pos[2]))
			if obstacle == "pillar" {
				for up := 0; up < 4; up++ {
					s.world.Set(x+2, y+up, z, world.Stone)
				}
			} else {
				for dx := 2; dx <= 6; dx++ {
					for dz := -6; dz <= 6; dz++ {
						s.world.Set(x+dx, y-1, z+dz, world.Air)
						s.world.Set(x+dx, y-2, z+dz, world.Air)
						s.world.Set(x+dx, y-3, z+dz, world.Stone)
					}
				}
			}
			at, _ := strikes(s, ann.who, foe, 25)
			if len(at) < 4 {
				t.Fatalf("strikes %v, stuck at %v relative to start", at, [3]float64{foe.pos[0] - float64(x), foe.pos[1] - float64(y), foe.pos[2] - float64(z)})
			}
		})
	}
}
