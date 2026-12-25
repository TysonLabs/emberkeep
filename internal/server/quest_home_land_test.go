package server

import (
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/homehex"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// planPlace is a place of the Keep that a quest's file names, and where in the
// file.
type planPlace struct {
	quest, step, path string
	p                 quest.Place
}

// planPlaces finds every place of the Keep in the book: whatever field it is
// in, now or later. scene says whether its step is in a set piece.
func planPlaces(b *quest.Book) (out []planPlace) {
	place := reflect.TypeFor[quest.Place]()
	var find func(q, step, path string, v reflect.Value)
	find = func(q, step, path string, v reflect.Value) {
		switch v.Kind() {
		case reflect.Pointer:
			if !v.IsNil() {
				find(q, step, path, v.Elem())
			}
		case reflect.Slice, reflect.Array:
			for i := range v.Len() {
				find(q, step, fmt.Sprintf("%s[%d]", path, i+1), v.Index(i))
			}
		case reflect.Struct:
			if v.Type() == place {
				if p := v.Interface().(quest.Place); p.In == quest.InKeep {
					out = append(out, planPlace{q, step, path, p})
				}
				return
			}
			for i := range v.NumField() {
				if f := v.Type().Field(i); f.IsExported() {
					find(q, step, path+"."+f.Name, v.Field(i))
				}
			}
		}
	}
	find("cast", "", "", reflect.ValueOf(b.Cast.Members))
	for _, q := range b.Quests {
		find(q.ID, "", "props", reflect.ValueOf(q.Props))
		for i := range q.Steps {
			find(q.ID, q.Steps[i].ID, "", reflect.ValueOf(q.Steps[i]))
		}
	}
	return out
}

// homeTaken says what part of the Home Keep is at a place so many blocks east
// and south of the Home Hex's middle, at any stage, "" for none: the parts
// that have open ground in them, which the blocks do not tell. They are those
// of internal/homehex with room to stand by them: change the two together.
func homeTaken(x, z float64) string {
	in := func(x0, x1, z0, z1 float64) bool { return x >= x0 && x <= x1 && z >= z0 && z <= z1 }
	switch {
	case in(-45, 45, -37, 33):
		return "the yard, its arches, board, landing and halls"
	case in(-17, 16, 33, 48):
		return "the plaza and its stalls"
	case homehex.OnWay(int(math.Floor(x)), int(math.Floor(z))):
		return "a way out"
	}
	return ""
}

// besides is how many of the eight blocks round a quest's place may have
// something on them: the end of a tree's root, a hedge's corner.
const besides = 2

// roomAt reports whether nothing stands at a place, and enough is free round
// it for a keeper, three blocks high.
func roomAt(s *Server, at [3]float64) bool {
	taken, feet := 0, int(math.Floor(at[1]))
	for i := range 9 {
		x, z := int(math.Floor(at[0]))+i%3-1, int(math.Floor(at[2]))+i/3-1
		// The ground beside may be a step or two higher.
		for y := max(feet, s.land.Ground(x, z)+1); y < feet+3; y++ {
			if s.world.At(x, y, z).Solid() {
				if i == 4 {
					return false
				}
				taken++
				break
			}
		}
	}
	return taken <= besides
}

// walkedFrom gives every cell feet reach on foot from a place on the land,
// within so many blocks: up a step or two, and down as far.
func walkedFrom(s *Server, at [3]float64, far int) map[[3]int]bool {
	start := [3]int{int(math.Floor(at[0])), int(math.Floor(at[1])), int(math.Floor(at[2]))}
	seen, todo := map[[3]int]bool{start: true}, [][3]int{start}
	for len(todo) > 0 {
		c := todo[0]
		todo = todo[1:]
		for _, d := range [...][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			for _, up := range [...]int{0, 1, -1, 2, -2} {
				n := [3]int{c[0] + d[0], c[1] + up, c[2] + d[1]}
				if seen[n] || max(n[0]-start[0], start[0]-n[0], n[2]-start[2], start[2]-n[2]) > far || !s.standsIn(proto.Land, n[0], n[1], n[2]) {
					continue
				}
				seen[n] = true
				todo = append(todo, n)
			}
		}
	}
	return seen
}

// Every place of the Keep that a quest or the cast names is in the Home Hex of
// a Home land: on dry open ground a keeper walks to from the hearth, clear of
// all that the Home Keep has at any stage (#549).
func TestEveryPlaceOfTheQuestsIsInTheHomeHex(t *testing.T) {
	t.Parallel()
	places := planPlaces(quest.Built())
	if len(places) < 200 {
		t.Fatalf("only %d places were found", len(places))
	}
	for _, seed := range [...]uint32{3, 99999} {
		s, err := New(Config{Seed: seed, Capacity: 1})
		if err != nil {
			t.Fatal(err)
		}
		ann := join(t, s, "Ann")
		p := s.players[ann.who-1]
		x, _, z := s.land.KeepOrigin()
		start := [3]float64{float64(x) + 0.5, 0, float64(z) + 12.5}
		start[1] = float64(s.land.Ground(x, z+12) + 1)
		start = s.onFloor(proto.Land, start, 8)
		for stage := uint8(0); stage <= worldgen.MaxKeepStage; stage++ {
			s.land.KeepStage = stage
			s.land.Restamp(s.world)
			walked := walkedFrom(s, start, 90)
			for _, pl := range places {
				name := fmt.Sprintf("seed %d, stage %d: %s %s %s %v%s", seed, stage, pl.quest, pl.step, pl.path, pl.p.At, pl.p.ID)
				at, ok := s.questPlace(p, nil, "", pl.p)
				if !ok {
					t.Errorf("%s is nowhere", name)
					continue
				}
				dx, dz := at.at[0]-float64(x), at.at[2]-float64(z)
				if s.land.HexAt(int(math.Floor(at.at[0])), int(math.Floor(at.at[2]))) != (hexgrid.Hex{}) {
					t.Errorf("%s is out of the Home Hex, at %.1f, %.1f", name, dx, dz)
				}
				if strings.Contains(pl.path, ".Look[") {
					continue // to see, not to walk to
				}
				if what := homeTaken(dx, dz); what != "" {
					t.Errorf("%s is in %s, at %.1f, %.1f", name, what, dx, dz)
				}
				if !roomAt(s, at.at) {
					t.Errorf("%s has no room round it, at %.1f, %.1f", name, dx, dz)
				}
				if c := [3]int{int(math.Floor(at.at[0])), int(math.Floor(at.at[1])), int(math.Floor(at.at[2]))}; !walked[c] {
					t.Errorf("%s: nobody walks to it, at %.1f, %.1f, %.1f high", name, dx, dz, at.at[1]-start[1])
				}
			}
			if t.Failed() {
				return
			}
		}
	}
}

// Two places that a step tells apart stay apart in the Home Hex: neither is
// within the other's reach there, if it was not in the Keep, and things a
// keeper picks between have room between them. The way of a thread is no such
// place: its turns lie beside each other, and it is walked in order.
func TestThePlacesOfAStepStayApartInTheHomeHex(t *testing.T) {
	t.Parallel()
	l := worldgen.FreshHome(3, 1)
	b := quest.Built()
	all := map[string][]planPlace{}
	for _, pl := range planPlaces(b) {
		if pl.p.At != nil && !strings.Contains(pl.path, ".Look[") && !strings.HasPrefix(pl.path, ".Follow.Path[") {
			all[pl.quest+" "+pl.step] = append(all[pl.quest+" "+pl.step], pl)
		}
	}
	for step, places := range all {
		for i, a := range places {
			for _, b := range places[i+1:] {
				old := flat(*a.p.At, *b.p.At)
				if old < 0.1 && math.Abs(a.p.At[1]-b.p.At[1]) < questTall {
					continue // one place
				}
				pa, _ := l.KeepPlace(*a.p.At)
				pb, _ := l.KeepPlace(*b.p.At)
				now := flat(pa, pb)
				if now < 0.9 {
					t.Errorf("%s: %s %v and %s %v are %.1f apart", step, a.path, *a.p.At, b.path, *b.p.At, now)
				}
				if r := min(a.p.Reach(), b.p.Reach()); !strings.HasPrefix(a.path, "props") && !isNear(*a.p.At, *b.p.At, r) && now <= r {
					t.Errorf("%s: %s %v and %s %v are %.1f apart, within the reach of %.1f", step, a.path, *a.p.At, b.path, *b.p.At, now, r)
				}
			}
		}
	}
}

// Nothing of the Home Keep stands at a quest's place at any stage, and there is
// room round it, however the ground of a land slopes there: a tree on lower
// ground has its boughs at a keeper's height.
func TestTheHomeKeepStandsClearOfTheQuestsPlaces(t *testing.T) {
	t.Parallel()
	const floor = 100
	l := worldgen.FreshHome(3, 1)
	x, _, z := l.KeepOrigin()
	stands := map[[2]int]bool{}
	flat := func(x, z int) float64 { return floor }
	g := homehex.NewGround(l.Grid(), flat, flat)
	for stage := range worldgen.MaxKeepStage + 1 {
		g.Stamp(stage, func(cx, cz, y0, y1 int, b world.BlockID) {
			if b.Solid() && y1 > floor && y0 <= floor+10 {
				stands[[2]int{cx, cz}] = true
			}
		})
	}
	if len(stands) < 1000 {
		t.Fatalf("only %d columns have something on them", len(stands))
	}
	for _, pl := range planPlaces(quest.Built()) {
		at, ok := l.KeepRoomPlace(pl.p.ID)
		if pl.p.At != nil {
			at, ok = l.KeepPlace(*pl.p.At)
		}
		if !ok || strings.Contains(pl.path, ".Look[") {
			continue // TestEveryPlaceOfTheQuestsIsInTheHomeHex says so
		}
		dx, dz := int(math.Floor(at[0]))-x, int(math.Floor(at[2]))-z
		taken := 0
		for i := range 9 {
			if _, is := stands[[2]int{dx + i%3 - 1, dz + i/3 - 1}]; is && i == 4 {
				taken += 9
			} else if is {
				taken++
			}
		}
		if taken > besides {
			t.Errorf("%s %s %s %v%s has no room round it, at %d, %d", pl.quest, pl.step, pl.path, pl.p.At, pl.p.ID, dx, dz)
		}
	}
}

// The Home Hex is dry where the quests' places are, in many lands.
func TestTheQuestsPlacesInTheHomeHexAreDry(t *testing.T) {
	t.Parallel()
	places := planPlaces(quest.Built())
	for seed := range uint32(60) {
		l := worldgen.FreshHome(seed, 1)
		for _, pl := range places {
			if pl.p.At == nil {
				continue
			}
			at, _ := l.KeepPlace(*pl.p.At)
			if h := l.Ground(int(math.Floor(at[0])), int(math.Floor(at[2]))); h < worldgen.WaterLevel {
				t.Errorf("seed %d: %s %s %v is under water, at height %d", seed, pl.quest, pl.step, *pl.p.At, h)
				break
			}
		}
	}
}

// A set piece that is a copy of a part of the Keep is the same, block for
// block, in a Home land as in an Old one of the same seed.
func TestTheSetPiecesOfAHomeLandAreTheKeeps(t *testing.T) {
	t.Parallel()
	var both [2]*Server
	for i, l := range [...]hexgrid.Layout{hexgrid.Old, hexgrid.Home} {
		s, err := New(Config{Seed: 3, Capacity: 1, OldLayout: l == hexgrid.Old})
		if err != nil {
			t.Fatal(err)
		}
		both[i] = s
	}
	copies := 0
	for _, st := range quest.Built().Stages {
		a, b := both[0].stageWorld(st), both[1].stageWorld(st)
		if st.Copy != nil && st.Copy.Of == quest.InKeep {
			copies++
		}
		for x := range st.Size[0] {
			for y := range st.Size[1] {
				for z := range st.Size[2] {
					if p, q := a.At(x, y, z), b.At(x, y, z); p != q {
						t.Fatalf("%s: %d, %d, %d is %s in an Old land and %s in a Home land", st.ID, x, y, z, p, q)
					}
				}
			}
		}
	}
	if copies < 5 {
		t.Errorf("only %d set pieces are copies of the Keep", copies)
	}
}

// A Keep's key is a thing of the quest in a Home land, and the server lists
// it; in an Old land it is the Keep's own.
func TestAKeepsKeyIsAThingInAHomeLand(t *testing.T) {
	t.Parallel()
	for _, l := range [...]hexgrid.Layout{hexgrid.Old, hexgrid.Home} {
		s, err := New(Config{Seed: 3, Capacity: 1, OldLayout: l == hexgrid.Old})
		if err != nil {
			t.Fatal(err)
		}
		if got := s.ofTheKeep(&quest.Prop{Keep: "key"}); got != (l == hexgrid.Old) {
			t.Errorf("layout %v: a key is the Keep's own: %v", l, got)
		}
		if s.ofTheKeep(&quest.Prop{}) {
			t.Errorf("layout %v: a plain thing is the Keep's own", l)
		}
	}
}

// Who asks for supper while the Keep's copy is still being made gets it later,
// and the server goes on.
func TestHomeSupperWaitsWithoutBlockingTheServer(t *testing.T) {
	t.Parallel()
	s := homeServer(t, 1)
	release := make(chan struct{})
	s.generate = func(l worldgen.Land) *world.World {
		<-release
		return new(world.World)
	}
	ann := join(t, s, "Ann")
	p := s.at(ann.who)
	p.journal, _ = p.journal.Open("supper_any_time")
	at, hall := s.supperWay(p)
	if hall == nil {
		close(release)
		t.Fatal("no supper")
	}
	p.pos = at.at
	timer := time.AfterFunc(2*time.Second, func() { close(release) })
	s.useLasting(p, "supper_any_time")
	if !timer.Stop() {
		t.Fatal("the server waited for the Keep")
	}
	close(release)
	if p.q.scene != nil {
		t.Fatal("entered before the hall was ready")
	}
	<-s.planReady
	s.questKeeper(p, questEvery)
	if p.q.scene == nil || p.q.scene.id != hall.ID {
		t.Fatal("the supper request was lost")
	}
}
