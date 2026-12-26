package heroic

import (
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/encounter"
)

// Each boss is a creature of the zone's sites of that role.
func TestEachBossIsInItsZone(t *testing.T) {
	for _, b := range Built().Bosses {
		i := slices.IndexFunc(encounter.Built(), func(z *encounter.Tuning) bool { return z.Zone == b.Zone })
		if i < 0 || !slices.ContainsFunc(encounter.Built()[i].Of(b.Site), func(c encounter.Creature) bool { return c.ID == b.Creature }) {
			t.Errorf("%s is not in a %s of %s", b.Creature, b.Site, b.Zone)
		}
	}
}

// A Heroic warning is shorter than the boss's own and never shorter than the
// least length.
func TestHeroicWarningsHaveALeastLength(t *testing.T) {
	h := Built()
	if h.Least < LeastWarning {
		t.Fatalf("the least warning is %v s", h.Least)
	}
	for _, a := range []*creature.Attack{
		creature.ClawSwipe, creature.BogSlam, creature.MaulChop, creature.CrystalSlam, creature.BranchHaymaker,
		creature.RootQuake, creature.ClawCombo, creature.WingGust, creature.DreadCleave, creature.DreadSlam,
	} {
		if got := h.WindUp(a.WindUp); got >= a.WindUp || got < h.Least {
			t.Errorf("%s warns %v s for %v", a.Name, got, a.WindUp)
		}
	}
	for own, want := range map[float64]float64{0.72: h.Least, 0.5: 0.5} {
		if got := h.WindUp(own); got != want {
			t.Errorf("a warning of %v s is %v, not %v", own, got, want)
		}
	}
}

func TestReadRefusesBadNumbers(t *testing.T) {
	good, err := data.World.ReadFile(File)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range [][3]string{
		{`"least_warning_s": 0.7`, `"least_warning_s": 0.4`, "least_warning_s"},
		{`"health": 1.5`, `"health": 0.5`, "health"},
		{`"creature": "swamp_bear"`, `"creature": "elder_owlbear"`, "twice"},
		{`"harm"`, `"hurt"`, "hurt"},
	} {
		if _, err := Read(File, []byte(strings.Replace(string(good), c[0], c[1], 1))); err == nil || !strings.Contains(err.Error(), c[2]) {
			t.Errorf("%s: %v", c[1], err)
		}
	}
}
