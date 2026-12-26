package server

import (
	"regexp"
	"strconv"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// The harm that the Codex tells of a weapon is what its file says, so a
// number that is tuned changes in both (#475).
func TestTheCodexTellsTheWeaponsHarm(t *testing.T) {
	t.Parallel()
	b, errs := codex.Load(data.Codex, "codex")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	says := regexp.MustCompile(`^(\d+) harm`)
	checked := 0
	for f := range progress.Types {
		id := f.ID()
		if f == progress.SwordShield {
			id = "sword_and_shield"
		}
		w, e := combat.Of(f), b.Entry(id)
		if w == nil || e == nil {
			t.Errorf("%s has no page", f.ID())
			continue
		}
		// Of a drawn shot the page gives a tap's harm first (#606).
		harms := map[string]int{w.Basic.Name: combat.Drawn(&w.Basic, 0).Harm}
		for _, k := range w.Skills {
			harms[k.Name] = k.Harm
		}
		for _, fact := range e.Facts {
			m := says.FindStringSubmatch(fact.Value)
			if m == nil {
				continue
			}
			if harm, ok := harms[fact.Label]; ok {
				checked++
				if n, _ := strconv.Atoi(m[1]); n != harm {
					t.Errorf("%s, %s: the Codex says %d harm, and its file %d", f.ID(), fact.Label, n, harm)
				}
			}
		}
	}
	if checked < 10 {
		t.Errorf("only %d numbers were compared", checked)
	}
}
