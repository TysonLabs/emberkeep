package main

import (
	"errors"
	"flag"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/survival"
)

// The -potion-demo flag (#670): the potion slot, the health bar and health orbs
// as they are at a moment, to look at with -screenshot. It changes only what
// this game shows.
var potionDemoFlag = flag.String("potion-demo", "", "show health potions and orbs at a moment, in this game's own copy only (#670): "+
	strings.Join(potionDemos, ", "))

const (
	demoOrbs    = "orbs"
	demoDrink   = "drink"
	demoEmpty   = "empty"
	demoRefused = "refused"
	demoRest    = "rest"
)

var potionDemos = []string{demoOrbs, demoDrink, demoEmpty, demoRefused, demoRest}

func checkPotionDemo(s, join string) error {
	if s != "" && !slices.Contains(potionDemos, s) {
		return fmt.Errorf("-potion-demo %q: it is one of %s", s, strings.Join(potionDemos, ", "))
	}
	if s != "" && join != "" {
		return errors.New("-potion-demo is for a game of your own: not with -join")
	}
	return nil
}

// potionDemo shows the flag's moment. It is put back each frame, so that time
// stands still.
func (g *game) potionDemo(now float64, ready bool) {
	what := *potionDemoFlag
	if what == "" || !ready || g.busy() {
		return
	}
	g.mode = fighting // the picture needs the fighting HUD even without -fight
	n := &survival.Built().Potion
	p := potionSeen{known: true, told: proto.Potions{Charges: 2, Most: 5}}
	g.vitals.health = g.vitals.most * 55 / 100
	switch what {
	case demoOrbs:
		p.told.Charges = 5
		fx, _, fz := g.cam.Forward()
		long := math.Max(1e-6, math.Hypot(float64(fx), float64(fz)))
		ax, az := float64(fx)/long, float64(fz)/long
		p.orbs = map[int]orbSeen{}
		for i := range 5 {
			ahead, right := 4+1.5*float64(i%3), 1.6*float64(i-2)+0.8
			x, z := g.player.Pos[0]+ax*ahead-az*right, g.player.Pos[2]+az*ahead+ax*right
			at := [3]float64{x, floorUnder(g.valley, x, g.player.Pos[1]+3, z), z}
			p.orbs[-1-i] = orbSeen{at: at, from: now - 2, until: now + 20}
		}
		dim := p.orbs[-5] // one at the dimmest of its blink
		dim.until = now + 0.5
		p.orbs[-5] = dim
	case demoDrink:
		const age = 0.3
		p.from, p.end, p.readyAt = now-age, now-age+n.Slow, now-age+n.Wait
		s := statesOf(&g.parts.keepers, me)
		s.until[proto.StatusDrinks] = g.sclock.server(now) + n.Slow - age
	case demoEmpty:
		p.told.Charges = 0
	case demoRefused:
		p.told.Charges, p.refused = 0, now-0.03
		g.say(noPotions)
	case demoRest:
		p.rested = now - 0.1
	}
	g.potions = p
}
