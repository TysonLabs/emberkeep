package preset

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

func power(k Keeper) int {
	return gear.Built().Might(k.Kit, k.Character, k.Character.Hand, progress.Built()).Power()
}

// Every preset holds what it says for every weapon at every level, and the
// server's own readers take it.
func TestEveryPresetIsAKeeper(t *testing.T) {
	gt, pt := gear.Built(), progress.Built()
	for _, name := range Names() {
		for _, w := range progress.AllBuilt() {
			for level := 1; level <= progress.MaxLevel; level++ {
				k, err := Named(name, level, level, w, "")
				if err != nil {
					t.Fatal(err)
				}
				at := name + " " + w.ID()
				c := k.Character
				if c.Level != level || c.Weapons[w].Level != level || c.Hand != w || !c.Has(w) {
					t.Fatalf("%s: level %d gave level %d, weapon level %d, %s in hand", at, level, c.Level, c.Weapons[w].Level, c.Hand.ID())
				}
				if held, ok := k.Kit.WornIn(loot.MainHand); !ok {
					t.Fatalf("%s at %d holds nothing", at, level)
				} else if f, _ := held.WeaponType(); f != w {
					t.Fatalf("%s at %d holds a %s", at, level, f.ID())
				}
				if due := combat.Of(w).Due(pt, c); len(due) > 0 {
					t.Errorf("%s at %d has picks left to make: %v", at, level, due)
				}
				if _, err := progress.ReadRecord(c.Append(nil)); err != nil {
					t.Errorf("%s at %d: %v", at, level, err)
				}
				if got, err := gear.ReadRecord(k.Kit.Append(nil), gt); err != nil || !got.Equal(k.Kit) {
					t.Errorf("%s at %d: its gear does not read back: %v", at, level, err)
				}
			}
		}
	}
}

// The usual keeper's way is the one measured in docs/balance.md: 2 dungeon
// runs to level 4, 3 to level 5 and 7 to level 8.
func TestTheUsualKeeperIsTheMeasuredOne(t *testing.T) {
	for level, runs := range map[int]int{1: 0, 4: 2, 5: 3, 8: 7} {
		k, _ := Named(NameUsual, level, level, progress.SwordShield, "")
		if d := k.Runs - runs; d < -1 || d > 1 {
			t.Errorf("level %d took %d runs, and the robot %d", level, k.Runs, runs)
		}
	}
}

// Bare is weaker than usual, and usual than best, and a level never makes the
// usual keeper weaker.
func TestThePresetsGoUp(t *testing.T) {
	for _, w := range progress.AllBuilt() {
		last := 0
		for level := 1; level <= progress.MaxLevel; level++ {
			var p [3]int
			for i, name := range []string{NameBare, NameUsual, NameBest} {
				k, _ := Named(name, level, level, w, "")
				p[i] = power(k)
			}
			if w == progress.SwordShield {
				t.Logf("level %d: bare %d, usual %d, best %d", level, p[0], p[1], p[2])
			}
			if p[0] > p[1] || p[1] >= p[2] || level >= 4 && p[0] >= p[1] {
				t.Errorf("%s at %d: bare %d, usual %d, best %d", w.ID(), level, p[0], p[1], p[2])
			}
			if p[1] < last {
				t.Errorf("%s: usual is %d at level %d, and %d before", w.ID(), p[1], level, last)
			}
			last = p[1]
		}
	}
}

func TestAWrongPresetIsRefused(t *testing.T) {
	for _, c := range []struct {
		name          string
		level, weapon int
		w             progress.Type
	}{{"gold", 1, 1, 0}, {NameBest, 0, 1, 0}, {NameBest, 1, 11, 0}, {NameBest, 1, 1, progress.NoWeapon}} {
		if _, err := Named(c.name, c.level, c.weapon, c.w, ""); err == nil {
			t.Errorf("%+v was taken", c)
		}
	}
}
