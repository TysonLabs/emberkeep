package audio

import (
	"io/fs"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/wildlife"
)

// Every zone the director may give has a place, so nowhere is silent by
// mistake.
func TestEveryZoneHasAPlace(t *testing.T) {
	for _, z := range Zones {
		if p, _ := Built().PlaceFor(z); p == nil {
			t.Errorf("no place has the zone %s", z)
		}
	}
}

// The director builds an animal's events from its id.
func TestEveryAnimalHasItsSounds(t *testing.T) {
	for _, k := range wildlife.Built().Kinds {
		for _, moment := range []string{"call", "flee"} {
			if n := "wildlife." + k.ID + "_" + moment; Built().Events[n] == nil {
				t.Errorf("there is no event %s", n)
			}
		}
	}
}

// A source that names a piece nobody made would be silent for good.
func TestTheSourcesPiecesExist(t *testing.T) {
	for n, p := range Built().Places {
		for _, s := range p.Sources {
			for _, piece := range s.Pieces {
				if _, err := fs.Stat(data.Pieces, "pieces/"+piece+".json"); err != nil {
					t.Errorf("%s: %s: %v", n, s.Event, err)
				}
			}
		}
	}
}

// A fight, in any place and at any hour, has its music.
func TestEveryPlaceHasMusicForAFight(t *testing.T) {
	for n, p := range Built().Places {
		if len(p.Zones) == 0 {
			continue
		}
		for _, mood := range []string{"fight", "boss"} {
			for hour := 0.0; hour < 24; hour++ {
				if s, _ := Built().StateFor(mood, n, hour); s == nil {
					t.Errorf("%s at %v: no music for a %s", n, hour, mood)
				}
			}
		}
	}
}
