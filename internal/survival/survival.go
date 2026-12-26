// Package survival reads world/survival.json (#670): the numbers of the Health
// Potions, the Health Orbs and the rest out of a fight. See
// "world/survival.json" in docs/tooling.md.
//
// It does not use the graphics library.
package survival

import (
	"fmt"
	"sync"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// File is where the file is, in the data folder.
const File = "world/survival.json"

// version is the version of survival.json this code reads.
const version = 1

// MaxCharges is the most charges a file may give: what the fighting bar has
// room for.
const MaxCharges = 8

// Notches are the shares of a boss's health at which orbs come out, the first
// to come first. They are drawn on its bar, so they are not in the file.
var Notches = [...]float64{0.75, 0.5, 0.25}

// Tuning is a survival.json as it is read.
type Tuning struct {
	Version int    `json:"$schema_version"`
	Note    string `json:"note"`
	Potion  Potion `json:"potion"`
	Orb     Orb    `json:"orb"`
	Rest    Rest   `json:"rest"`
}

// Potion is the Health Potion. Shares are of a keeper's most health.
type Potion struct {
	Charges   int     `json:"charges"`
	More      []More  `json:"more"`
	Heal      float64 `json:"heal"`      // at once
	SlowHeal  float64 `json:"slow_heal"` // more, over Slow
	Slow      float64 `json:"slow_s"`
	SlowEvery float64 `json:"slow_every_s"` // between two parts of the slow heal
	Wait      float64 `json:"wait_s"`       // between two drinks
}

// More is what gives a keeper one more charge: exactly one of the two.
type More struct {
	Dungeons int `json:"dungeons,omitempty"` // how many dungeons they have cleared
	Hearth   int `json:"hearth,omitempty"`   // the tier of their hearth
}

// Orb is the Health Orbs.
type Orb struct {
	Chance    float64 `json:"chance"`
	Elite     float64 `json:"elite_chance"`
	HurtBelow float64 `json:"hurt_below"`
	HurtTimes float64 `json:"hurt_times"`
	Reach     float64 `json:"reach"` // blocks from which an orb comes to its keeper
	Heal      float64 `json:"heal"`  // with full charges, a share of their most health
	Lasts     float64 `json:"lasts_s"`
	MostLive  int     `json:"most_live"` // of one keeper at a time
	Notch     [2]int  `json:"notch_orbs"`
}

// Rest is the healing out of a fight.
type Rest struct {
	After float64 `json:"after_s"` // since the last harm they took or did
	Share float64 `json:"share_per_s"`
}

// Most gives how many charges a keeper of these deeds has.
func (p *Potion) Most(d dungeon.Deeds) int {
	n := p.Charges
	for _, m := range p.More {
		if len(d.Cleared) < m.Dungeons || d.Hearth < m.Hearth {
			break // they come in order
		}
		n++
	}
	return n
}

// ChanceOf gives the chance of an orb. hurt says that a keeper who took part
// has less than HurtBelow of their health.
func (o *Orb) ChanceOf(elite, hurt bool) float64 {
	c := o.Chance
	if elite {
		c = o.Elite
	}
	if hurt {
		c *= o.HurtTimes
	}
	return min(c, 1)
}

// Passed gives how many notches a boss's health is at or below.
func Passed(health, most int) int {
	n := 0
	for _, at := range Notches {
		if float64(health) <= at*float64(most) {
			n++
		}
	}
	return n
}

// Read reads a survival.json. name is the file's name, for messages.
func Read(name string, b []byte) (*Tuning, error) {
	if _, err := strictjson.Version(b, version); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	t := new(Tuning)
	if err := strictjson.Decode(b, t); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if err := t.check(); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return t, nil
}

func (t *Tuning) check() error {
	p, o, r := &t.Potion, &t.Orb, &t.Rest
	for _, v := range []struct {
		field     string
		v, lo, hi float64
	}{
		{"potion.charges", float64(p.Charges), 1, MaxCharges},
		{"potion.heal", p.Heal, 0.05, 1},
		{"potion.slow_heal", p.SlowHeal, 0, 1},
		{"potion.slow_s", p.Slow, 0.5, 10},
		{"potion.slow_every_s", p.SlowEvery, 0.25, p.Slow},
		{"potion.wait_s", p.Wait, 0.5, 10},
		{"orb.chance", o.Chance, 0, 1},
		{"orb.elite_chance", o.Elite, o.Chance, 1},
		{"orb.hurt_below", o.HurtBelow, 0, 1},
		{"orb.hurt_times", o.HurtTimes, 1, 5},
		{"orb.reach", o.Reach, 1, 6},
		{"orb.heal", o.Heal, 0.01, 1},
		{"orb.lasts_s", o.Lasts, 10, 120},
		{"orb.notch_orbs[0]", float64(o.Notch[0]), 1, 4},
		{"orb.notch_orbs[1]", float64(o.Notch[1]), float64(o.Notch[0]), 4},
		// One blow may pass every notch.
		{"orb.most_live", float64(o.MostLive), float64(len(Notches) * o.Notch[1]), 40},
		{"rest.after_s", r.After, 2, 60},
		{"rest.share_per_s", r.Share, 0.01, 1},
	} {
		if !(v.v >= v.lo && v.v <= v.hi) {
			return fmt.Errorf("%s %g: want %g to %g", v.field, v.v, v.lo, v.hi)
		}
	}
	if p.Charges+len(p.More) > MaxCharges {
		return fmt.Errorf("potion.more: %d charges in all, at most %d", p.Charges+len(p.More), MaxCharges)
	}
	for i, m := range p.More {
		if (m.Dungeons > 0) == (m.Hearth > 0) || m.Dungeons < 0 || m.Dungeons > dungeon.MaxDeeds || m.Hearth < 0 || m.Hearth > dungeon.MaxHearth {
			return fmt.Errorf("potion.more[%d]: want dungeons (1 to %d) or hearth (1 to %d)", i, dungeon.MaxDeeds, dungeon.MaxHearth)
		}
	}
	return nil
}

var built = sync.OnceValue(func() *Tuning {
	b, err := data.World.ReadFile(File)
	if err != nil {
		panic(err)
	}
	t, err := Read(File, b)
	if err != nil {
		panic(err)
	}
	return t
})

// Built gives the tuning the game is built with. It is shared: do not change it.
func Built() *Tuning { return built() }
