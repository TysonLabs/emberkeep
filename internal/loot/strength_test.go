package loot_test

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/gear"
	. "github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// might gives what a set makes of a keeper, by the game's own rules: attack
// is a weapon's damage percent, defense is armour and health is health.
func might(n Numbers, keeper int) gear.Might {
	pt := progress.Built()
	c := progress.Character{Level: keeper, Hand: progress.SwordShield}
	c.Weapons[progress.SwordShield].Level = keeper
	return gear.Might{
		Harm:   gear.DamageTimes(float64(n.Attack)) * pt.Harm(c, progress.SwordShield),
		Health: progress.BaseHealth + pt.Health(keeper) + n.Health,
		Armour: float64(n.Defense),
	}
}

func fullSet(t *testing.T, tier Tier, r Rarity, weapon progress.Type) (w Worn) {
	t.Helper()
	for s := range Slots {
		it, ok := Built().Piece(s, tier, r, weapon)
		if !ok {
			t.Fatal("no such piece")
		}
		if s == OffHand && w[MainHand].TwoHanded {
			continue
		}
		w, _ = w.Wear(it)
	}
	return w
}

// bestToday gives the best kit of gear.json: every piece Epic with
// its best roll, gilded so often.
func bestToday(gild int) gear.Kit {
	k := gear.Kit{}
	tu := gear.Built()
	most := func(r *gear.ByQuality) int {
		if r == nil {
			return 0
		}
		return r[gear.Qualities-1][1]
	}
	for s := range Slots {
		st, ok := tu.Ranges[s.ID()]
		if !ok {
			continue
		}
		p := gear.Piece{ID: uint32(s) + 1, Slot: s, Rarity: Epic, Line: gear.Melee, Type: map[bool]progress.Type{true: progress.SwordShield}[s == MainHand], Gild: gild,
			Numbers: Numbers{Attack: most(st.Damage), Defense: most(st.Armour), Health: most(st.Health)}}
		k.Pieces = append(k.Pieces, p)
		k.Worn[s] = p.ID
	}
	return k
}

// Where a full set of each tier stands beside the best gear of gear.json
// (docs/balance.md has the table; -v prints it).
func TestAFullSetsStrength(t *testing.T) {
	power := func(k gear.Kit, level int) int {
		c := progress.Character{Level: level, Hand: progress.SwordShield}
		c.Weapons[progress.SwordShield].Level = level
		return gear.Built().Might(k, c, progress.SwordShield, progress.Built()).Power()
	}
	plain, gilded := power(bestToday(0), 1), power(bestToday(gear.MaxGild), 1)
	t.Logf("today: no gear %d, all Epic %d, fully gilded %d; at level 10: %d, %d, %d",
		power(gear.Kit{}, 1), plain, gilded, power(gear.Kit{}, 10), power(bestToday(0), 10), power(bestToday(gear.MaxGild), 10))
	crafted := map[Tier]int{}
	for tier := MeadowCopper; tier < Tiers; tier++ {
		for r := range Rarities {
			one, two := fullSet(t, tier, r, progress.SwordShield).Numbers(), fullSet(t, tier, r, progress.GreatAxe).Numbers()
			p1, p2 := might(one, 1).Power(), might(two, 1).Power()
			t.Logf("%-22s %-9s sword and shield %+v %d (level 10: %d); two-handed %+v %d", tier.ID(), r.ID(), one, p1, might(one, 10).Power(), two, p2)
			if d := math.Abs(float64(p2)/float64(p1) - 1); d > 0.06 {
				t.Errorf("%s %s: a two-handed set has %d Power and one with a shield %d: %.0f%% apart", tier.ID(), r.ID(), p2, p1, d*100)
			}
			if r == Uncommon {
				crafted[tier] = p1
			}
		}
	}
	switch {
	case crafted[MeadowCopper] <= 100 || crafted[MeadowCopper] >= plain:
		t.Errorf("crafted copper has %d, not between no gear, 100, and today's best, %d", crafted[MeadowCopper], plain)
	case crafted[AmberGilt] < plain*85/100 || crafted[AmberGilt] > gilded:
		t.Errorf("crafted amber has %d, not near today's best, %d to %d", crafted[AmberGilt], plain, gilded)
	case crafted[HeartfireDragonscale] <= gilded || crafted[HeartfireDragonscale] > gilded*3/2:
		t.Errorf("crafted dragonscale has %d, not a step over today's fully gilded best, %d", crafted[HeartfireDragonscale], gilded)
	}
}

// What a raid boss gives one keeper (docs/balance.md). What an hour in a zone
// gives is counted by TestTheZonesKeepTheirPace of internal/server.
func TestARaidBossesLoot(t *testing.T) {
	c := Built()
	r := rand.New(rand.NewPCG(60, 90))
	const rolls = 200000
	stuff, pieces := 0.0, 0.0
	for range rolls {
		haul := c.Roll(FromRaidBoss, HeartfireDragonscale, progress.AllBuilt(), r)
		stuff += float64(haul.Stuff.Count) / rolls
		pieces += float64(len(haul.Items)) / rolls
	}
	if math.Abs(stuff-17.5) > 0.1 || math.Abs(pieces-4) > 0.01 {
		t.Errorf("a raid boss gives %.1f materials and %.2f pieces, want 17.5 and 4", stuff, pieces)
	}
}
