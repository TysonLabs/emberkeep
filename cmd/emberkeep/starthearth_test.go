package main

import (
	"flag"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// What is left out of -x and -z is beside the hearth of the land that is
// made, also with -old-land, which is read after their defaults.
func TestTheStartIsByTheHearthOfTheLandMade(t *testing.T) {
	t.Cleanup(func() { worldgen.PreviewOld(false) })
	for _, old := range []bool{false, true} {
		worldgen.PreviewOld(false)
		flags := flag.NewFlagSet("emberkeep", flag.ContinueOnError)
		dx, dz := home(worldgen.Fresh(0, 1))
		x, z := flags.Float64("x", dx, ""), flags.Float64("z", dz, "")
		if err := flags.Parse([]string{"-x", "896"}); err != nil {
			t.Fatal(err)
		}
		worldgen.PreviewOld(old)
		startBesideHearth(flags, x, z)
		l := worldgen.FreshHome(0, 1)
		if old {
			l = worldgen.FreshOld(0, 1)
		}
		if _, want := home(l); *x != 896 || *z != want {
			t.Errorf("old land %v: the start is %v, %v, want 896, %v", old, *x, *z, want)
		}
	}
}
