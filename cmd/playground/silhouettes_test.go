package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// The sheet shows each weapon as the game holds it: the Sword & Shield
// with both, or its shield skills are bare fists.
func TestTheSilhouettesHoldTheWholeWeapon(t *testing.T) {
	models := figure.Shapes()
	for f := progress.Family(0); f < progress.Families; f++ {
		main, off, err := silhouetteItems(models, f)
		if err != nil {
			t.Fatal(err)
		}
		if f == progress.SwordShield && (main == nil || off == nil) || main == nil && off == nil {
			t.Errorf("%s: in the hands %v and %v", f.ID(), main, off)
		}
	}
}
