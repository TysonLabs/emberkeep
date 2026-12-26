package main

import (
	"fmt"
	"math"
	"slices"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/glow"
	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/feats"
	"github.com/TysonLabs/emberkeep/internal/heroic"
	"github.com/TysonLabs/emberkeep/internal/homehex"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// The Heroic Challenge banners and the best times (#635). Where the banners
// stand is worldgen.Land.Banners; which are on, and the times, the server says.
// See "Heroic challenges" in docs/ui.md.

const (
	heroicUse  = 4.0  // so near to a banner F turns it, in blocks: under the server's 5
	heroicTell = 48.0 // so near to one that is on a keeper is told of it
	heroicWait = 2.0  // seconds an answer to F may take

	plaqueStage = 3   // the hall is built, and has its pedestals, from here on
	plaqueUse   = 1.8 // so near to a pedestal of the Trophy Hall its times show

	heroicTall = 4.6 // to the top of the pole
	heroicLamp = heroicTall + 0.25
)

// The banner is gold and slate: orange is only for a boss's warnings.
var (
	heroicGold  = waystoneGold
	heroicSlate = rl.NewColor(0x14, 0x16, 0x1C, 0xFF)
	heroicPole  = rl.NewColor(0x3A, 0x40, 0x4E, 0xFF)
	heroicDull  = rl.NewColor(0x9A, 0x7E, 0x3E, 0xFF) // the gold of one that is off
)

// heroicTold is what the server said of the challenges.
type heroicTold struct {
	on    []string // the bosses whose banner is on
	told  []string // those of them this keeper has been told of
	bests feats.Bests
	heard bool // the times have come once: those are no news
	// asked is when this keeper pressed F at a banner that the server has not
	// answered, and at which boss's.
	asked float64
	boss  string
}

func (g *game) heroicOn(boss string) bool { return slices.Contains(g.heroic.on, boss) }

// heroicName is a boss's name, or "".
func heroicName(boss string) string {
	if b := heroic.Built().Boss(boss); b != nil {
		return b.Name
	}
	return ""
}

// learnHeroic takes how a boss's banner is now, and tells of it.
func (g *game) learnHeroic(e proto.Heroic) {
	h, name := &g.heroic, heroicName(e.Boss)
	if name == "" {
		return
	}
	was, mine := g.heroicOn(e.Boss), h.boss == e.Boss && h.asked > 0 && g.now()-h.asked < heroicWait
	if mine {
		h.asked = 0
	}
	if was == e.On {
		if mine && e.Who == 0 {
			g.say("Not now! Someone is fighting the " + name)
		}
		return
	}
	drop := func(l []string) []string {
		return slices.DeleteFunc(l, func(b string) bool { return b == e.Boss })
	}
	h.on, h.told = drop(h.on), drop(h.told)
	if e.On {
		h.on = append(h.on, e.Boss)
	}
	if e.Who == 0 || !(e.Who == me || g.heroicNear(e.Boss) || g.heroicFriend(e.Who)) {
		return // one that is on is told of as the keeper comes near
	}
	h.told = append(h.told, e.Boss)
	by := ""
	if o := g.others[e.Who]; e.Who != me && o != nil {
		by = o.name
	}
	g.heroicToast(name, by, e.On)
}

// heroicToast tells that a challenge is on, or off again.
func (g *game) heroicToast(name, by string, on bool) {
	words, hint := "Heroic Challenge: "+name+"!", "Stronger and faster, with better loot"
	if !on {
		words, hint = "The "+name+" is back to normal", ""
	}
	if by != "" {
		hint = strings.TrimSuffix("Turned on by "+by+". "+hint, " ")
		if !on {
			hint = "Turned off by " + by
		}
	}
	g.gear.toasts = append(g.gear.toasts, toast{kind: toastSecret, words: words, hint: hint})
}

// heroicFriend says whether a keeper is in this one's party.
func (g *game) heroicFriend(who int) bool {
	return slices.ContainsFunc(g.party.Members, func(k proto.PartyKeeper) bool { return k.Who == who })
}

// heroicNear says whether the keeper is where a boss's banner tells of itself.
func (g *game) heroicNear(boss string) bool {
	if g.at.realm != proto.Land {
		return false
	}
	p := g.player.Pos
	return slices.ContainsFunc(g.land.Banners(), func(b worldgen.Banner) bool {
		return b.Boss == boss && math.Hypot(b.Pos[0]-p[0], b.Pos[2]-p[2]) <= heroicTell
	})
}

// passHeroic tells a keeper who comes near a banner that is on, once each time
// that it is turned on.
func (g *game) passHeroic() {
	for _, boss := range g.heroic.on {
		if !slices.Contains(g.heroic.told, boss) && !g.busy() && g.heroicNear(boss) {
			g.heroic.told = append(g.heroic.told, boss)
			g.heroicToast(heroicName(boss), "", true)
		}
	}
}

// learnBests takes the best times, and shows a new one.
func (g *game) learnBests(e proto.BestTimes) {
	old, heard := g.heroic.bests, g.heroic.heard
	g.heroic.bests, g.heroic.heard = e.Bests, true
	if !heard {
		return
	}
	for _, b := range e.Bests {
		i, had := slices.BinarySearchFunc(old, b, feats.Compare)
		if name := heroicName(b.Boss); name != "" && !(had && old[i].MS == b.MS) {
			g.gear.toasts = append(g.gear.toasts, toast{kind: toastSecret,
				words: "New best time! " + bestTime(b.MS),
				hint:  name + ", " + bestWay(b.Heroic, b.Party) + ": " + strings.Join(b.Names, ", ")})
		}
	}
}

// bestTime writes milliseconds as minutes, seconds and tenths.
func bestTime(ms int) string {
	tenths := ms / 100
	return fmt.Sprintf("%d:%02d.%d", tenths/600, tenths/10%60, tenths%10)
}

func bestWay(hard, party bool) string {
	way := "Normal"
	if hard {
		way = "Heroic"
	}
	if party {
		return way + ", party"
	}
	return way + ", alone"
}

// bannerHere gives the banner the keeper stands at.
func (g *game) bannerHere() (worldgen.Banner, bool) {
	if g.at.realm != proto.Land || g.busy() || g.flying || g.inMenu() || g.downed() {
		return worldgen.Banner{}, false
	}
	p := g.player.Pos
	for _, b := range g.land.Banners() {
		if math.Hypot(p[0]-b.Pos[0], p[2]-b.Pos[2]) <= heroicUse && math.Abs(p[1]-b.Pos[1]) <= heroicUse-1 {
			return b, true
		}
	}
	return worldgen.Banner{}, false
}

// bannerWord is the prompt at a banner.
func (g *game) bannerWord(b worldgen.Banner) string {
	if g.heroicOn(b.Boss) {
		return "Turn Heroic off"
	}
	return "Turn Heroic on"
}

// useBanner asks the server to turn the banner the keeper stands at, and says
// whether there is one.
func (g *game) useBanner() bool {
	b, ok := g.bannerHere()
	if !ok {
		return false
	}
	g.heroic.asked, g.heroic.boss = g.now(), b.Boss
	g.tell(proto.HeroicAct{Boss: b.Boss, On: !g.heroicOn(b.Boss)})
	return true
}

// --- The Trophy Hall ---

// heroicPlaque is the plaque of a boss's times on a pedestal of the Trophy Hall.
type heroicPlaque struct {
	boss string
	at   [3]float64 // the middle of the pedestal, at its foot
	side float64    // the way its front looks along x: to the aisle
}

// heroicPlaques gives the plaques: the first pedestals of the hall, in the
// order of world/heroic.json. The hall has them from stage 3 on.
func (g *game) heroicPlaques() (out []heroicPlaque) {
	x, y, z, ok := g.land.KeepHearth()
	if !ok || g.land.HasKeep() || g.land.KeepStage < plaqueStage {
		return nil
	}
	spots := homehex.HallPedestals()
	for i, b := range heroic.Built().Bosses {
		if i >= len(spots) {
			break
		}
		side := 1.0
		if i%2 == 1 {
			side = -1
		}
		out = append(out, heroicPlaque{b.Creature, [3]float64{float64(x+spots[i].X) + 0.5, float64(y), float64(z+spots[i].Z) + 0.5}, side})
	}
	return out
}

// timesOf gives the boss whose times the keeper can read here.
func (g *game) timesOf() (boss string, ok bool) {
	if b, ok := g.bannerHere(); ok {
		return b.Boss, true
	}
	if g.at.realm != proto.Land || g.busy() || g.flying || g.inMenu() {
		return "", false
	}
	p, near := g.player.Pos, plaqueUse
	for _, q := range g.heroicPlaques() {
		if away := math.Hypot(p[0]-q.at[0], p[2]-q.at[2]); away <= near && math.Abs(p[1]-q.at[1]) <= 3 {
			boss, near, ok = q.boss, away, true
		}
	}
	return boss, ok
}

// timesRow is a line of a boss's times.
type timesRow struct {
	way, time, names string
	heroic           bool
}

// timesRows gives a boss's four lines.
func (g *game) timesRows(boss string) (out [4]timesRow) {
	for i := range out {
		b := feats.Best{Boss: boss, Heroic: i > 1, Party: i%2 == 1}
		out[i] = timesRow{way: bestWay(b.Heroic, b.Party), time: "No time yet", heroic: b.Heroic}
		if at, ok := slices.BinarySearchFunc(g.heroic.bests, b, feats.Compare); ok {
			out[i].time, out[i].names = bestTime(g.heroic.bests[at].MS), strings.Join(g.heroic.bests[at].Names, ", ")
		}
	}
	return out
}

// drawBestTimes draws the plate of a boss's times over the prompt.
func (s *scene) drawBestTimes(g *game) {
	boss, ok := g.timesOf()
	if !ok {
		return
	}
	k := s.hud
	const wide, row, pad = 480, 26, 4 * ui.Grid
	high := float32(2*pad + 34 + 4*row)
	r := ui.PromptAbove(g.promptTop(k.H()), wide, k.W())
	r = ui.Rect{X: r.X, Y: r.Y - ui.Grid - high, W: wide, H: high}
	k.PlainPanel(r)
	x, y := r.X+pad, r.Y+pad
	k.Label(x, y, heroicName(boss), ui.Body, ui.Strong, ui.Gold)
	const best = "Best times"
	k.Label(r.X+r.W-pad-k.Measure(best, ui.Small, ui.Plain), y+3, best, ui.Small, ui.Plain, ui.Text)
	y += 34
	for _, t := range g.timesRows(boss) {
		ink := ui.Text
		if t.heroic {
			ink = ui.Gold
		}
		k.Label(x, y, t.way, ui.Small, ui.Strong, ink)
		k.Label(x+130, y, t.time, ui.Small, ui.Strong, ui.Text)
		if t.names != "" {
			k.Label(x+225, y, fitIn(k, t.names, ui.Small, ui.Plain, wide-2*pad-225), ui.Small, ui.Plain, ui.Text)
		}
		y += row
	}
}

// --- In the world ---

// heroicBanner is a banner as it is drawn.
type heroicBanner struct {
	at     [3]float64
	facing float64
	on     bool
}

// heroicShown is what the scene draws of them.
type heroicShown struct {
	banners []heroicBanner
	plaques []heroicPlaque
	now     float64
	still   bool
}

func (g *game) heroicNow() (out heroicShown) {
	if g.at.realm != proto.Land || g.busy() {
		return out
	}
	out.now, out.still = g.now(), g.settings.ReducedMotion
	seen := func(at [3]float64) bool {
		return math.Hypot(at[0]-float64(g.cam.X), at[2]-float64(g.cam.Z)) <= waystoneFar
	}
	for _, b := range g.land.Banners() {
		if seen(b.Pos) {
			out.banners = append(out.banners, heroicBanner{b.Pos, b.Facing, g.heroicOn(b.Boss)})
		}
	}
	for _, q := range g.heroicPlaques() {
		if seen(q.at) {
			out.plaques = append(out.plaques, q)
		}
	}
	return out
}

// lamps adds the light of the banners that are on, while there is room.
func (v heroicShown) lamps(lights []glow.Light, dim [3]float32) []glow.Light {
	dark := 1 - (dim[0]+dim[1]+dim[2])/3
	for _, b := range v.banners {
		if b.on && dark > 0.02 && len(lights) < glow.Most {
			c := [3]float32{0xF5 / 255.0, 0xC4 / 255.0, 0x51 / 255.0}
			lights = append(lights, glow.Light{
				At:    [3]float32{float32(b.at[0]), float32(b.at[1] + heroicLamp), float32(b.at[2])},
				Reach: 14, Core: c, Edge: c, Strength: lampBright * dark, Lamp: true,
			})
		}
	}
	return lights
}

// drawHeroic draws the banners and the plaques: placeholders until Design's
// models. A banner that is off is slate with a gold edge; one that is on is
// gold with a slate sign, and a light on its pole.
func (s *scene) drawHeroic(v heroicShown) {
	for _, b := range v.banners {
		cloth, sign, trim := heroicSlate, heroicDull, heroicDull
		if b.on {
			cloth, sign, trim = heroicGold, heroicSlate, heroicGold
		}
		ink := func(c rl.Color) rl.Color {
			if b.on && c == heroicGold {
				return c // it shines by itself, also at night
			}
			return s.litInk(c, b.at)
		}
		rl.PushMatrix()
		rl.Translatef(float32(b.at[0]), float32(b.at[1]), float32(b.at[2]))
		rl.Rotatef(float32(-b.facing*180/math.Pi), 0, 1, 0)
		// x is to its front, z to its side.
		box := func(x, y, z, wx, wy, wz float32, c rl.Color) {
			rl.DrawCube(rl.NewVector3(x, y, z), wx, wy, wz, ink(c))
		}
		box(0, 0.15, 0, 1.2, 0.3, 1.2, heroicPole)
		box(0, 0.4, 0, 0.8, 0.2, 0.8, heroicSlate)
		box(0, heroicTall/2, 0, 0.24, heroicTall, 0.24, heroicPole)
		box(0, 4.1, 0, 0.2, 0.2, 2.2, heroicPole)
		for _, side := range [...]float32{-1, 1} {
			box(0, 4.1, side*1.15, 0.3, 0.3, 0.2, trim)
			box(0.2, 1.62, side*0.6, 0.1, 0.36, 0.5, cloth) // two tails
		}
		sway := float32(0)
		if !v.still {
			sway = 0.03 * float32(math.Sin(v.now*1.6))
		}
		box(0.2+sway, 2.9, 0, 0.1, 2.2, 1.7, cloth)
		box(0.21+sway, 3.9, 0, 0.12, 0.16, 1.7, trim)
		// The sign: a crown over a bar, on both sides of the cloth.
		box(0.2+sway, 2.7, 0, 0.18, 0.28, 1.0, sign)
		for _, z := range [...]float32{-0.4, 0, 0.4} {
			box(0.2+sway, 3.05, z, 0.18, 0.45, 0.2, sign)
		}
		if b.on {
			box(0, heroicLamp, 0, 0.4, 0.5, 0.4, heroicGold)
			rl.DrawCube(rl.NewVector3(0, heroicLamp, 0), 0.24, 0.6, 0.24, waystoneHeart)
		} else {
			box(0, heroicTall, 0, 0.4, 0.2, 0.4, heroicDull)
		}
		rl.PopMatrix()
	}
	for _, q := range v.plaques {
		x, y, z := float32(q.at[0]+q.side*0.53), float32(q.at[1]+1.2), float32(q.at[2])
		rl.DrawCube(rl.NewVector3(x, y, z), 0.06, 0.6, 0.86, s.litInk(heroicGold, q.at))
		rl.DrawCube(rl.NewVector3(x+float32(q.side)*0.02, y, z), 0.06, 0.48, 0.74, s.litInk(heroicSlate, q.at))
		for i := range 3 {
			rl.DrawCube(rl.NewVector3(x+float32(q.side)*0.04, y+0.14-0.14*float32(i), z), 0.06, 0.05, 0.5, s.litInk(heroicGold, q.at))
		}
	}
}

// drawHeroicLights draws the glow over the banners that are on.
func (s *scene) drawHeroicLights(v heroicShown) {
	if !slices.ContainsFunc(v.banners, func(b heroicBanner) bool { return b.on }) {
		return
	}
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	for _, b := range v.banners {
		if !b.on {
			continue
		}
		breath := 0.5
		if !v.still {
			breath += 0.5 * math.Sin(v.now*1.8)
		}
		at := rl.NewVector3(float32(b.at[0]), float32(b.at[1]+heroicLamp), float32(b.at[2]))
		for i := range 10 {
			c := heroicGold
			c.A = uint8((14 - float64(i)) * (0.75 + 0.25*breath))
			rl.DrawSphere(at, 0.4+0.1*float32(i), c)
		}
	}
	rl.DrawRenderBatchActive()
	rl.EnableDepthMask()
}

// demoHeroic turns on the banners and makes up times, for a picture: "-menu
// heroic".
func demoHeroic(g *game) {
	for i, b := range heroic.Built().Bosses {
		if g.heroic.on = append(g.heroic.on, b.Creature); i == 1 {
			g.heroicToast(b.Name, "", true)
		}
		g.heroic.told = append(g.heroic.told, b.Creature)
		g.heroic.bests = append(g.heroic.bests,
			feats.Best{Boss: b.Creature, MS: 92_400, Names: []string{"Ann"}},
			feats.Best{Boss: b.Creature, Heroic: true, Party: true, MS: 141_900, Names: []string{"Ann", "Bob", "Cat"}})
	}
	slices.SortFunc(g.heroic.bests, feats.Compare)
}
