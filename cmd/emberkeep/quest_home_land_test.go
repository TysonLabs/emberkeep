package main

import (
	"math"
	"reflect"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/castmodel"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/questprop"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// homeLandPlaces gives every place of the Keep in a value, in whatever field.
func homeLandPlaces(v reflect.Value) (out []quest.Place) {
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if !v.IsNil() {
			return homeLandPlaces(v.Elem())
		}
	case reflect.Map:
		for i := v.MapRange(); i.Next(); {
			out = append(out, homeLandPlaces(i.Value())...)
		}
	case reflect.Slice, reflect.Array:
		for i := range v.Len() {
			out = append(out, homeLandPlaces(v.Index(i))...)
		}
	case reflect.Struct:
		if p, ok := reflect.TypeAssert[quest.Place](v); ok {
			if p.In == quest.InKeep && p.At != nil {
				out = append(out, p)
			}
			return out
		}
		for i := range v.NumField() {
			if v.Type().Field(i).IsExported() {
				out = append(out, homeLandPlaces(v.Field(i))...)
			}
		}
	}
	return out
}

// What the game itself shows of the quests, beside what the server sends, is
// in the Home Hex too where no Keep is, and where it was in an Old land.
func TestTheGamesOwnQuestPlacesInAHomeLand(t *testing.T) {
	old, home := &game{land: worldgen.New(3, 1)}, &game{land: worldgen.FreshHome(3, 1)}
	x, y, z := old.land.KeepOrigin()
	places := homeLandPlaces(reflect.ValueOf(questprop.BuiltCues()))
	if len(places) < 5 {
		t.Fatalf("only %d places were found", len(places))
	}
	places = append(places, homeLandPlaces(reflect.ValueOf(quest.Built()))...)
	for _, at := range [...][3]float64{teapotAt, psstAt} {
		places = append(places, quest.Place{In: quest.InKeep, At: &at})
	}
	for _, m := range questprop.Built() {
		for i := range m.Thread {
			places = append(places, quest.Place{In: quest.InKeep, At: &m.Thread[i]})
		}
	}
	for _, s := range quest.Built().Stages {
		if s.Told != nil && s.Told.At != nil {
			places = append(places, quest.Place{In: quest.InKeep, At: s.Told.At})
		}
	}
	for _, p := range places {
		want := [3]float64{float64(x) + p.At[0], float64(y) + p.At[1], float64(z) + p.At[2]}
		if got, ok := old.placeOf(p); !ok || got != want {
			t.Errorf("%v is at %v, %v in an Old land, not %v", *p.At, got, ok, want)
		}
		if got, ok := old.keepSpot(p.At); !ok || got != want {
			t.Errorf("%v is at %v, %v in an Old land, not %v", *p.At, got, ok, want)
		}
		got, ok := home.placeOf(p)
		if at, is := home.keepSpot(p.At); !ok || !is || at != got {
			t.Errorf("%v is nowhere in a Home land", *p.At)
		} else if h := home.land.HexAt(int(math.Floor(got[0])), int(math.Floor(got[2]))); h != (hexgrid.Hex{}) {
			t.Errorf("%v is in hexagon %v of a Home land", *p.At, h)
		}
	}
}

// In a set piece that is a copy of the Keep, a place of the Keep is at the
// same blocks whether the land has one or not.
func TestAPlaceInACopyOfTheKeepIsTheSameInAHomeLand(t *testing.T) {
	at := [3]float64{-160, 0, 0}
	var got [2][3]float64
	for i, l := range [...]worldgen.Land{worldgen.New(3, 1), worldgen.FreshHome(3, 1)} {
		g := &game{land: l}
		g.at.realm, g.at.scene = proto.Scene, "weed_garden"
		g.at.copy = g.sceneCopy()
		var ok bool
		if got[i], ok = g.placeOf(quest.Place{In: quest.InKeep, At: &at}); !ok {
			t.Fatalf("land %d: it is nowhere", i)
		}
	}
	if got[0] != got[1] || got[0] != [3]float64{40, 8, 30} {
		t.Errorf("it is at %v and at %v", got[0], got[1])
	}
}

// The gate guardians are the Keep's own stone, and have bodies of their own
// where it is not. The lamplighter's window and the high lanterns need its
// walls: they are not in a Home land.
func TestWhatIsOfTheKeepsStoneInAHomeLand(t *testing.T) {
	for _, l := range [...]worldgen.Land{worldgen.New(3, 1), worldgen.FreshHome(3, 1)} {
		g := &game{land: l}
		g.castAt(proto.CastAt{Who: "gate_guardian", Shown: true, Awake: true, Clip: castmodel.Stand})
		if len(g.folk) != 1 || g.folk[0].Carved != l.HasKeep() {
			t.Errorf("with a Keep %v, the guardians are %+v", l.HasKeep(), g.folk)
		}
		g.valley = new(world.World)
		g.quests.journal.Opens = []string{quest.HighLantern}
		if _, ok := g.lanternAt(0); ok != l.HasKeep() {
			t.Errorf("with a Keep %v, a high lantern: %v", l.HasKeep(), ok)
		}
	}
}

// A part that stands on the ground is on it in a Home land, and not at the
// height of its thing. In a set piece, in a hand and in an older land it is
// where it always was.
func TestAPartStandsOnTheGroundOfAHomeLand(t *testing.T) {
	part := questprop.Part{Stands: questprop.OnGround}
	at := [3]float64{4.5, 13, 4.5}
	for _, c := range []struct {
		what  string
		l     worldgen.Land
		realm int
		state int
		want  float64
	}{
		{"a Home land", worldgen.FreshHome(3, 1), proto.Land, proto.PropHere, 10},
		{"an old land", worldgen.New(3, 1), proto.Land, proto.PropHere, 13},
		{"a set piece", worldgen.FreshHome(3, 1), proto.Scene, proto.PropHere, 13},
		{"a hand", worldgen.FreshHome(3, 1), proto.Land, proto.PropCarried, 13},
	} {
		g := &game{land: c.l, valley: new(world.World)}
		g.at.realm = c.realm
		g.valley.Set(4, 9, 4, world.Dirt)
		if got := g.partFloor(proto.QuestProp{State: c.state}, part, at[1], at); got != c.want {
			t.Errorf("in %s it counts from %v, not %v", c.what, got, c.want)
		}
	}
	g := &game{land: worldgen.FreshHome(3, 1), valley: new(world.World)}
	g.quests.props = map[questThing]proto.QuestProp{{"q", "anvil", 1}: {Pos: [3]float64{0, 21, 0}}}
	if got := g.partFloor(proto.QuestProp{Quest: "q"}, questprop.Part{Stands: "anvil"}, 13, at); got != 21 {
		t.Errorf("on the anvil it counts from %v", got)
	}
}
