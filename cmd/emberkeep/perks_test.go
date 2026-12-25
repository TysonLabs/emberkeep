package main

import (
	"image/color"
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/glow"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The perk Lantern Light lights the keeper who wears it and a friend who does,
// at night and in a dark place by day, once each, and goes with its piece.
func TestLanternLight(t *testing.T) {
	g, bo, _ := charmGame(t, "")
	night, day := [3]float32{0.1, 0.1, 0.2}, [3]float32{1, 1, 1}
	reach := float32(loot.Built().PerkNumbers.LanternLight.Blocks)
	lamps := func(dim [3]float32) int { return len(g.charmLamps(nil, dim)) }
	if lamps(night) != 0 {
		t.Fatal("a lamp without the perk")
	}

	it := lootItem(t, loot.Amulet, loot.LanternLight)
	kit, f, err := gear.Kit{}.Take(gear.Built(), it, false)
	if err != nil {
		t.Fatal(err)
	}
	pack := kit
	if kit, err = kit.Equip(f.Pieces[0].ID); err != nil {
		t.Fatal(err)
	}
	g.hear([]proto.Event{proto.Gear{Kit: kit}})
	l := g.charmLamps(nil, night)
	if len(l) != 1 || !l[0].Lamp || l[0].Reach != reach || l[0].Strength <= 0 {
		t.Fatalf("worn at night: %+v", l)
	}
	if n := len(g.charmLamps(make([]glow.Light, glow.Most), night)); n != glow.Most {
		t.Error("a lamp took a hit's light away")
	}
	if lamps(day) != 0 {
		t.Error("a lamp in the sun")
	}
	// Deep under rock it is dark by day.
	at := g.player.Pos
	x, y, z := int(math.Floor(at[0])), int(math.Floor(at[1])), int(math.Floor(at[2]))
	for dx := -12; dx <= 12; dx++ {
		for dz := -12; dz <= 12; dz++ {
			for up := 4; up < 24; up++ {
				g.valley.Set(x+dx, y+up, z+dz, world.Stone)
			}
		}
	}
	if lamps(day) != 1 {
		t.Error("no lamp in a cave by day")
	}

	g.hear([]proto.Event{proto.Outfit{Who: bo, Lantern: true, Keepsakes: []string{"night_light"}}})
	if lamps(night) != 2 {
		t.Errorf("%d lamps with a friend's, who has a keepsake's too, want 2", lamps(night))
	}
	g.hear([]proto.Event{proto.Outfit{Who: bo}, proto.Gear{Kit: pack}})
	if lamps(night) != 0 {
		t.Error("a lamp stays after both took it off")
	}
}

// A Warm Spark flies from the one creature to the other in cream and gold, and
// is gone when it lands.
func TestAWarmSparkFlies(t *testing.T) {
	g := fighter()
	setNow(g, 100)
	from, to := [3]float64{10, 5, 10}, [3]float64{14, 5, 10}
	g.hear([]proto.Event{
		proto.Thing{ID: 7, Kind: proto.BarfBlob, Pos: from, Health: 30, Most: 30},
		proto.Thing{ID: 8, Kind: proto.BarfBlob, Pos: to, Health: 30, Most: 30},
	})
	now := g.sclock.server(g.now())
	g.hear([]proto.Event{proto.PerkSpark{Who: me, From: 7, To: 8, At: now, Lands: now + 1}, proto.PerkSpark{Who: me, From: 7, To: 99, At: now, Lands: now + 1}})
	if s := g.passSparks(); len(s) != sparkCubes || flatGap(s[0], from) > 0.1 {
		t.Fatalf("at the start: %v", s)
	}
	setNow(g, 100.5)
	if s := g.passSparks(); len(s) != sparkCubes || math.Abs(s[0][0]-12) > 0.2 || s[1][0] >= s[0][0] || s[0][1] <= s[1][1]-1 {
		t.Errorf("half way: %v", s)
	}
	setNow(g, 101.1)
	if s := g.passSparks(); len(s) != 0 || len(g.charms.sparks) != 0 {
		t.Errorf("after it landed: %v", s)
	}
	for i, c := range sparkInks {
		if c != (color.RGBA{0xFF, 0xF4, 0xDC, 0xFF}) && c != (color.RGBA{0xF5, 0xC4, 0x51, 0xFF}) {
			t.Errorf("cube %d is %v, neither cream nor gold", i, c)
		}
	}
}

func flatGap(a, b [3]float64) float64 { return math.Hypot(a[0]-b[0], a[2]-b[2]) }

// A perk's harm shows its number, and does not feel like the keeper's blow.
func TestAPerksHarmIsNoBlow(t *testing.T) {
	for cause, blow := range map[int]bool{proto.CauseBlow: true, proto.CauseSpark: false, proto.CauseThorns: false} {
		g := fighter()
		setNow(g, 100)
		g.hear([]proto.Event{proto.Thing{ID: 7, Kind: proto.BarfBlob, Health: 30, Most: 30}})
		g.hear([]proto.Event{proto.Hurt{ID: 7, By: me, Harm: 3, Health: 27, Cause: cause}})
		if n := len(g.things[7].marks); n != 1 {
			t.Errorf("cause %d shows %d numbers", cause, n)
		}
		if got := g.impact.Holding() > 0; got != blow {
			t.Errorf("cause %d holds as a blow does: %v, want %v", cause, got, blow)
		}
	}
}

// Crafting Materials gives a zone's material its own picture, and a Spring one
// the old kind.
func TestCraftingMaterialsHaveTheirPictures(t *testing.T) {
	tune := gear.Built()
	spring := tune.Materials[0].ID
	zones := map[string]bool{}
	for _, m := range materialTiles(tune, gear.Kit{Materials: map[string]int{"meadow_copper_ore": 3, spring: 2}}) {
		if m.zone != "" {
			zones[m.zone] = true
			if m.name != "Copper Ore" || m.count != "×3" {
				t.Errorf("%+v", m)
			}
		}
	}
	if len(zones) != 1 || !zones["meadow_copper_ore"] {
		t.Errorf("with a picture of their own: %v", zones)
	}
}

// Stats and a piece's card use one word for one number.
func TestStatsSaysDefense(t *testing.T) {
	var words []string
	for _, r := range keeperStats(gear.Built(), progress.Built(), gear.Kit{}, progress.Character{}, progress.NoWeapon) {
		words = append(words, r[0])
	}
	if len(words) < 3 || words[2] != "Defense" {
		t.Errorf("the stats are %v", words)
	}
}
