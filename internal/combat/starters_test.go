package combat

import (
	"crypto/sha256"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// The four starters were one file, weapons.json, before each weapon had a
// file of its own (#469). These are the sums of what that file gave: every
// number, clip, Twist and mastery of each. A weapon being built must not
// change them. Whoever tunes a starter on purpose puts the new sum here.
var starterSums = map[progress.Type]string{
	progress.SwordShield: "00379fa7375ea46b",
	progress.Bow:         "96cb4a910c40e87c",
	progress.FireStaff:   "88ca738312cf0c16",
	progress.EmberCenser: "b634254b4325e8af",
}

func TestTheStartersAreAsBefore(t *testing.T) {
	for f := progress.Type(0); f < progress.Basics; f++ {
		if got := sumOf(Of(f)); got != starterSums[f] {
			t.Errorf("%s is not as it was: sum %s, want %s", f.ID(), got, starterSums[f])
		}
	}
}

// The mixes of the starters, likewise, in their order.
func TestTheStartersMixesAreAsBefore(t *testing.T) {
	var ms Mixes
	for _, m := range BuiltMixes() {
		one, _ := progress.TypeByID(m.First.Weapon)
		two, _ := progress.TypeByID(m.Second.Weapon)
		if one < progress.Basics && two < progress.Basics {
			ms = append(ms, m)
		}
	}
	const want = "c27ed74713511ff0"
	if got := sumOf(ms); got != want {
		t.Errorf("the mixes are not as they were: sum %s, want %s", got, want)
	}
}

// sumOf gives a short sum of a value and all it points to. A field with
// nothing in it does not count, so a new kind of skill changes no sum.
func sumOf(v any) string {
	var b strings.Builder
	dump(&b, reflect.ValueOf(v), 0)
	return fmt.Sprintf("%x", sha256.Sum256([]byte(b.String())))[:16]
}

func dump(b *strings.Builder, v reflect.Value, deep int) {
	if deep > 12 {
		panic("a value that holds itself")
	}
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if v.IsNil() {
			b.WriteString("nil")
			return
		}
		dump(b, v.Elem(), deep+1)
	case reflect.Struct:
		if v.Type() == reflect.TypeFor[pose.Action]() {
			b.WriteString("clip " + v.FieldByName("Name").String()) // how it moves is the animation's
			return
		}
		b.WriteString("{")
		for i := range v.NumField() {
			if f := v.Field(i); !f.IsZero() {
				b.WriteString(v.Type().Field(i).Name + ":")
				dump(b, f, deep+1)
				b.WriteString(";")
			}
		}
		b.WriteString("}")
	case reflect.Slice, reflect.Array:
		b.WriteString("[")
		for i := range v.Len() {
			dump(b, v.Index(i), deep+1)
			b.WriteString(",")
		}
		b.WriteString("]")
	case reflect.Map:
		var all []string
		for _, k := range v.MapKeys() {
			var one strings.Builder
			dump(&one, k, deep+1)
			one.WriteString("=")
			dump(&one, v.MapIndex(k), deep+1)
			all = append(all, one.String())
		}
		sort.Strings(all)
		b.WriteString(strings.Join(all, ","))
	case reflect.Func:
		b.WriteString("func")
	case reflect.String:
		fmt.Fprintf(b, "%q", v.String())
	default:
		fmt.Fprint(b, v)
	}
}
