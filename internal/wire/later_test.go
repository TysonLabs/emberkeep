package wire

import (
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/madelook"
	"github.com/TysonLabs/emberkeep/internal/myblock"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// filled gives a T with every field set to a value of its own, so that a
// field that is not written, or read out of order, is seen.
func filled[T any]() any {
	n := 0
	var fill func(v reflect.Value)
	fill = func(v reflect.Value) {
		n++
		switch v.Kind() {
		case reflect.Struct:
			for i := range v.NumField() {
				fill(v.Field(i))
			}
		case reflect.Array:
			for i := range v.Len() {
				fill(v.Index(i))
			}
		case reflect.Slice:
			v.Set(reflect.MakeSlice(v.Type(), 2, 2))
			fill(v.Index(0))
			fill(v.Index(1))
		case reflect.Int:
			v.SetInt(int64(n))
		case reflect.Uint8, reflect.Uint16, reflect.Uint32:
			v.SetUint(uint64(n))
		case reflect.Float64:
			v.SetFloat(float64(n) + 0.25)
		case reflect.Bool:
			v.SetBool(true)
		case reflect.String:
			v.SetString(fmt.Sprintf("id_%d", n))
		default:
			panic(v.Kind())
		}
	}
	var out T
	fill(reflect.ValueOf(&out).Elem())
	return out
}

func look(id uint32) madelook.Look {
	l := madelook.Look{ID: id, Name: "Sir Splash", Maker: "Maya", Type: progress.SwordShield, Sound: 1, Wobbly: true}
	for _, b := range madelook.Boxes(l.Type) {
		p := make(madelook.Part, b.Cubes())
		for i := range p {
			p[i] = byte(1 + i%len(myblock.Palette))
		}
		l.Parts = append(l.Parts, p)
	}
	return l
}

// small is a look of one colour, for messages cut short at every byte.
func small(id uint32) madelook.Look {
	l := look(id)
	for _, p := range l.Parts {
		for i := range p {
			p[i] = 7
		}
	}
	return l
}

// laterMessages are the messages of protocol 29, and those it added to.
func laterMessages() []any {
	j := quest.Journal{Following: "late_book", KnowsAll: true, Memories: []string{"warm"}}
	j = j.With(quest.Entry{ID: "late_book", Step: "bring", Count: 1, Marks: []string{"book_1"}, Choices: []string{"which"}, Did: []string{"stamp"}, At: [3]int{1700, 260, 41}})
	s := madelook.Shelf{Next: 3, Looks: []madelook.Look{small(1), small(2)}, Marks: []string{"bloomwarden"}}
	s.Worn[progress.SwordShield] = 2
	known, _ := codex.Known{Found: []string{"sword"}, Half: []string{"golden_arrow"}}.Tried("sprout_hop", 2)
	return []any{
		filled[proto.Strike](), filled[proto.Blow](), filled[proto.Shot](), filled[proto.ShotEnded](), filled[proto.Spot](),
		filled[proto.Hurt](), filled[proto.Craft](), filled[proto.Forge](), filled[proto.DungeonNote](),
		filled[proto.QuestAct](), filled[proto.TalkAct](), filled[proto.PropAct](), proto.Journal{Journal: j}, proto.Journal{},
		filled[proto.QuestNote](), filled[proto.TalkOpened](), filled[proto.QuestReward](), filled[proto.QuestProp](),
		filled[proto.CastAt](), filled[proto.QuestMarker](), proto.QuestMarker{}, filled[proto.SceneState](),
		filled[proto.TalkAnswered](), filled[proto.QuestTold](), filled[proto.UseLasting](),
		filled[proto.StandAct](), filled[proto.Stand](), proto.Stand{Who: 1},
		filled[proto.PickTwist](), filled[proto.Outfit](), proto.Outfit{Who: 2}, filled[proto.UseCharm](), filled[proto.CharmUsed](),
		proto.SaveLook{Look: small(0)}, filled[proto.LookAct](), proto.MadeLook{Who: 3, Look: small(9)},
		proto.Looks{Shelf: s, Refused: true}, proto.Looks{},
		filled[proto.Hold](), filled[proto.Holding](), filled[proto.SpotMoved](), filled[proto.SpotEnded](), filled[proto.ShotTurned](),
		filled[proto.LobStopped](), filled[proto.Status](), filled[proto.Shoved](), filled[proto.Laid](), filled[proto.LaidGone](), filled[proto.Touch](),
		filled[proto.CodexMet](), proto.Codex{Known: known}, proto.Codex{},
		proto.Firsts{Firsts: codex.Firsts{{ID: "golden_arrow", Who: "Ann"}, {ID: "sprout_hop", Who: "Ben Ben"}}}, proto.Firsts{},
		filled[proto.CodexNote](), filled[proto.Mixed](), filled[proto.Emote](), proto.Emote{}, filled[proto.Emoted](),
		filled[proto.Lantern](), filled[proto.HoldKey](), filled[proto.KeyHeld](), filled[proto.OldKeeper](),
		filled[proto.Motion](), filled[proto.Motioned](), filled[proto.Built](),
		filled[proto.LootDropped](), proto.LootDropped{}, filled[proto.TakeLoot](), filled[proto.LootNote](), filled[proto.PerkSpark](),
	}
}

// Every message of protocol 29 is among those that go to bytes and back,
// and is a request or an event.
func TestEveryLaterMessageIsTried(t *testing.T) {
	tried := map[reflect.Type]bool{}
	for _, m := range messages() {
		tried[reflect.TypeOf(m)] = true
	}
	for of, k := range later.byType {
		if !tried[of] {
			t.Errorf("no %v goes to bytes and back", of)
		}
		_, request := reflect.Zero(of).Interface().(proto.Request)
		_, event := reflect.Zero(of).Interface().(proto.Event)
		if request == event {
			t.Errorf("%v: a request %v, an event %v", of, request, event)
		}
		if k.kind < tQuestAct {
			t.Errorf("%v has the kind %d of an earlier message", of, k.kind)
		}
	}
}

// The largest look a game can send is a request that fits.
func TestTheLargestLookFits(t *testing.T) {
	b, err := Append(nil, proto.SaveLook{Look: look(0)})
	if err != nil || len(b) > MaxRequest {
		t.Fatalf("%d bytes, %v; a request has at most %d", len(b), err, MaxRequest)
	}
	if _, err := Parse(b); err != nil {
		t.Error(err)
	}
}

// What would not be read again is not sent, and what is not right is not
// read.
func TestALaterMessageThatIsNotOne(t *testing.T) {
	for _, m := range []any{
		proto.QuestAct{Quest: "Late Book"},
		proto.QuestMarker{Marks: make([][3]float64, proto.MaxMarkers+1)},
		proto.Outfit{Keepsakes: make([]string, proto.MaxKeepsakes+1)},
	} {
		if _, err := Append(nil, m); !errors.Is(err, ErrMessage) {
			t.Errorf("%+v was sent: %v", m, err)
		}
	}
	for name, b := range map[string][]byte{
		"an id with a capital":   {tCodexMet, 2, 'A', 'b'},
		"too many marks":         append([]byte{tQuestMarker, 0, 0, proto.MaxMarkers + 1}, make([]byte, 24*(proto.MaxMarkers+1)+8)...),
		"more marks than bytes":  {tQuestMarker, 0, 0, 5, 1, 2, 3},
		"a later journal":        {tJournal, 9, 0, 0, 0, 0, 0, 0},
		"a look that is not one": {tSaveLook, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		"a kind not there yet":   {tBuilt + 1, 0},
	} {
		if m, err := Parse(b); !errors.Is(err, ErrMessage) {
			t.Errorf("%s was read as %#v, %v", name, m, err)
		}
	}
}

func TestShortLootDrop(t *testing.T) {
	it, ok := loot.Built().Piece(loot.Helm, loot.MeadowCopper, loot.Common, progress.NoWeapon)
	if !ok {
		t.Fatal("no helm")
	}
	m := proto.LootDropped{From: [3]float64{1, 41, 2}, Drops: []proto.LootDrop{
		{ID: 23, Item: it, To: [3]float64{2.5, 40, 3.5}, At: 30, Seed: 57},
	}}
	b, err := Append(nil, m)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := Parse(b); err != nil || !reflect.DeepEqual(got, m) {
		t.Fatalf("short loot drop decoded as %v, %v", got, err)
	}
}
