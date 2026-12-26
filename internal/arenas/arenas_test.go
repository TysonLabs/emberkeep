package arenas

import (
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/encounter"
)

// Every boss with an arena that shuts has a colour for its edge.
func TestEverySealedBossHasALook(t *testing.T) {
	want := []string{dungeon.NatureElemental}
	for _, tune := range encounter.Built() {
		for _, k := range tune.Of(encounter.Arena) {
			if k.Loot == encounter.LootStrong {
				want = append(want, k.ID)
			}
		}
	}
	for _, d := range dungeon.Built().Dungeons {
		for _, r := range d.Rooms {
			for _, f := range r.Foes {
				if dungeon.MiniBoss(f.Kind) {
					want = append(want, f.Kind)
				}
			}
		}
	}
	looks := Built().Looks
	for _, id := range want {
		if _, ok := looks[id]; !ok {
			t.Errorf("%s has no colour", id)
		}
	}
	if len(want) != len(looks) {
		t.Errorf("%d colours for the %d bosses %v", len(looks), len(want), want)
	}
}

func TestReadRefusesWhatIsWrong(t *testing.T) {
	good, err := data.World.ReadFile(File)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ from, to, says string }{
		{`"retry_s": 3`, `"retry_s": 0`, "retry_s"},
		{`"enter": 0.5`, `"enter": 3`, "enter"},
		{`"idle_s": 45`, `"idle_s": 1`, "idle_s"},
		{`"wall": 1.6`, `"walls": 1.6`, "walls"},
		{`"#8FB08A"`, `"#FF5A1F"`, "danger"},
		{`"#8FB08A"`, `"green"`, "#RRGGBB"},
	} {
		b := strings.Replace(string(good), c.from, c.to, 1)
		if b == string(good) {
			t.Fatalf("the file has no %s", c.from)
		}
		if _, err := Read(File, []byte(b)); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: %v", c.to, err)
		}
	}
}
