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

// What an hour gives (docs/balance.md has the table; -v prints it). An hour
// is so many packs of 7 ordinary enemies and 1.5 leaders, and four bosses.
func TestAnHourOfLoot(t *testing.T) {
	c := Built()
	r := rand.New(rand.NewPCG(60, 90))
	type hourly struct {
		stuff, back float64
		pieces      [Rarities]float64
	}
	const rolls = 200000
	per := func(from Source, tier Tier) (h hourly) {
		for range rolls {
			haul := c.Roll(from, tier, progress.AllBuilt(), r)
			h.stuff += float64(haul.Stuff.Count) / rolls
			for _, it := range haul.Items {
				h.pieces[it.Rarity] += 1.0 / rolls
				back, _ := c.Salvage(it)
				h.back += float64(back.Count) / rolls
			}
		}
		return h
	}
	set := 0
	for s := range Slots {
		_, cost, _ := c.Recipe(s, BogHide, progress.SwordShield)
		set += cost.Count
	}
	enemy, leader, boss := per(FromEnemy, BogHide), per(FromPackLeader, BogHide), per(FromBoss, BogHide)
	for _, packs := range []float64{34, 60} {
		var h hourly
		for _, x := range []struct {
			hourly
			n float64
		}{{enemy, 7 * packs}, {leader, 1.5 * packs}, {boss, 4}} {
			h.stuff += x.stuff * x.n
			h.back += x.back * x.n
			for i := range h.pieces {
				h.pieces[i] += x.pieces[i] * x.n
			}
		}
		all := 0.0
		for _, n := range h.pieces {
			all += n
		}
		minutes := 60 * float64(set) / (h.stuff + h.back)
		t.Logf("%.0f packs an hour: %.0f materials, %.1f pieces %.1f, %.0f more from salvage; a set costs %d: %.0f minutes, %.0f with no salvage",
			packs, h.stuff, all, h.pieces, h.back, set, minutes, 60*float64(set)/h.stuff)
		if minutes < 45 || minutes > 120 {
			t.Errorf("%.0f packs an hour: a crafted set takes %.0f minutes, want 45 to 120", packs, minutes)
		}
		if all < 10 || all > 40 {
			t.Errorf("%.0f packs an hour: %.0f pieces, want 10 to 40", packs, all)
		}
	}
	raid := per(FromRaidBoss, HeartfireDragonscale)
	t.Logf("a raid boss: %.1f materials, pieces %.2f", raid.stuff, raid.pieces)
}
