package zonefile

import (
	"errors"
	"reflect"
	"testing"
)

func TestPlacingsGoToBytesAndBack(t *testing.T) {
	for _, all := range [][]Placing{nil, {{ID: "bubbling_bog", Hexes: [][2]int{{3, 1}, {2, 2}}}, {ID: "a", Hexes: [][2]int{{-maxAway, maxAway}}}}} {
		b := AppendPlacings([]byte{9}, all)
		got, rest, err := ReadPlacings(append(b[1:], 7))
		if err != nil || !reflect.DeepEqual(got, all) || len(rest) != 1 || rest[0] != 7 {
			t.Errorf("%v came back as %v, %v left, %v", all, got, rest, err)
		}
		for n := range len(b) - 1 {
			if _, _, err := ReadPlacings(b[1 : 1+n]); !errors.Is(err, ErrPlacing) {
				t.Errorf("%d bytes of %v read: %v", n, all, err)
			}
		}
	}
	for what, b := range map[string][]byte{
		"a newer form":      {2, 0},
		"too many zones":    {1, 65},
		"four hexagons":     {1, 1, 1, 'a', 4, 0, 0, 0, 0, 0, 0, 0, 0},
		"an id that is not": {1, 1, 1, 'A', 0},
		"a place too far":   {1, 1, 1, 'a', 1, 0xff, 0x7f, 0},
	} {
		if _, _, err := ReadPlacings(b); !errors.Is(err, ErrPlacing) {
			t.Errorf("%s was read: %v", what, err)
		}
	}
}
