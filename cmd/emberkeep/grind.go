package main

import (
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/flycam"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Grinding feels good (#367 part 4): the "+10 XP" that rises from what
// gave it, the HUD strip's XP bar that fills, the level-up burst of gold
// light and its sound cue, the Power number and the Ember-Forged hint on
// Character. See "Levels" in docs/ui.md.

const (
	xpFloatTime    = 1.4  // seconds a +XP rises and fades
	xpFloatRise    = 1.2  // blocks it rises in that time
	xpFloatOver    = 2.4  // blocks over what gave it that it starts
	xpFloatSeen    = 40.0 // blocks: further away, it does not show
	xpFloatStack   = 22   // design units between +XP that start together at one place
	xpOwnTop       = 0.40 // share of the screen's height a keeper's own +XP starts at
	xpOwnRise      = 48   // design units a keeper's own +XP rises
	levelBurstTime = 1.4  // seconds a level-up burst lasts (level_up in abilities.json)
	stripFillRate  = 1.5  // shares of the strip's bar a second it fills by
	stripFlashTime = 0.6  // seconds the bar shines when it fills a level
	levelUpAbility = "level_up"
	xpBig          = ui.Heading // a clear's +XP; an enemy's and a chest's are ui.Body
)

// xpFloat is XP a keeper was given, rising from what gave it: an enemy, a
// chest, or the keeper for a clear.
type xpFloat struct {
	n    int
	what proto.XPFor
	at   [3]float64
	age  float64
}

// xpFloats gives the +XP to show for a Progress: one rising from where
// the XP came from, or none when the server did not say (a tick by the
// banner shows instead).
func xpFloats(e proto.Progress) []xpFloat {
	if e.XP <= 0 || e.For <= proto.XPNone || e.For >= proto.XPFors {
		return nil
	}
	return []xpFloat{{n: e.XP, what: e.For, at: e.At}}
}

// xpWords gives a +XP's words and their size, and a line under them ("" for
// none). A clear's XP is bigger than an enemy's: one enemy among many must
// not clutter the fight.
func xpWords(f xpFloat) (string, ui.Size, string) {
	words := fmt.Sprintf("+%d XP", f.n)
	switch f.what {
	case proto.XPClear:
		return words, xpBig, ""
	case proto.XPDaily:
		return words, xpBig, "First clear today!"
	}
	return words, ui.Body, ""
}

// xpFloatLook gives how a +XP of an age shows: how opaque, and how far it
// has risen, in blocks. With reduced motion it does not rise.
func xpFloatLook(age float64, still bool) (alpha float32, rise float64) {
	share := math.Min(1, math.Max(0, age/xpFloatTime))
	alpha = float32(math.Min(1, 3*(1-share)))
	if !still {
		rise = xpFloatRise * (1 - (1-share)*(1-share)) // fast, then slowing
	}
	return alpha, rise
}

// xpTall gives the height of a +XP's words and the line under them.
func xpTall(f xpFloat) float32 {
	_, size, under := xpWords(f)
	h := float32(size)
	if under != "" {
		h += 4 + float32(ui.Body)
	}
	return h + 4
}

// stackedAt gives how many design units up a +XP moves so that it is not
// drawn over an older one from the same place that is still young: the
// clear's XP and the day's first-clear XP both rise from the keeper.
func stackedAt(fs []xpFloat, i int) float32 {
	n := 0
	for j := 0; j < i; j++ {
		d := math.Hypot(fs[j].at[0]-fs[i].at[0], fs[j].at[2]-fs[i].at[2])
		if d < 0.5 && math.Abs(fs[j].at[1]-fs[i].at[1]) < 0.5 && fs[i].age-fs[j].age > -0.05 && fs[j].age-fs[i].age < 0.6 {
			n++
		}
	}
	return float32(n) * max(xpFloatStack, xpTall(fs[i]))
}

// ownXP says whether a +XP is the keeper's own (a clear), which rises
// from the middle of the screen: over their own head it would be out of
// sight in first person.
func ownXP(f xpFloat) bool { return f.what == proto.XPClear || f.what == proto.XPDaily }

// drawXPFloats draws each +XP over the place it came from, as it rises and
// fades; a keeper's own rises from the middle of the screen. One behind
// the camera or far away is not drawn; the strip's bar still fills.
func (s *scene) drawXPFloats(lv levels, cam *flycam.Camera, still bool) {
	if len(lv.floats) == 0 {
		return
	}
	k := s.hud
	lens := sparLens(cam)
	fx, fy, fz := cam.Forward()
	for i, f := range lv.floats {
		alpha, rise := xpFloatLook(f.age, still)
		var x, y float32
		if ownXP(f) {
			x, y = k.W()/2, k.H()*xpOwnTop-float32(rise/xpFloatRise)*xpOwnRise
		} else {
			top := [3]float64{f.at[0], f.at[1] + xpFloatOver + rise, f.at[2]}
			dx, dy, dz := top[0]-float64(cam.X), top[1]-float64(cam.Y), top[2]-float64(cam.Z)
			if dx*float64(fx)+dy*float64(fy)+dz*float64(fz) <= 0 || math.Sqrt(dx*dx+dy*dy+dz*dz) > xpFloatSeen {
				continue
			}
			p := rl.GetWorldToScreen(rl.NewVector3(float32(top[0]), float32(top[1]), float32(top[2])), lens)
			x, y = p.X/k.Scale(), p.Y/k.Scale()
		}
		y -= stackedAt(lv.floats, i)
		words, size, under := xpWords(f)
		gold := fadedBy(ui.Gold, alpha)
		w := k.Measure(words, size, ui.Strong)
		drawSparkle(k.Scale(), x-w/2-float32(size)-2, y+float32(size)/4, float32(size)*0.7, gold)
		k.Outlined(x-w/2, y, words, size, ui.Strong, gold)
		if under != "" {
			k.Outlined(x-k.Measure(under, ui.Body, ui.Strong)/2, y+float32(size)+4, under, ui.Body, ui.Strong, fadedBy(ui.Cream, alpha))
		}
	}
}

// stripFill is how full the HUD strip's XP bar shows. It fills toward the
// keeper's XP rather than jumping, so a gain is seen; a level gained
// fills the bar to the end, shines and starts it again.
type stripFill struct {
	set   bool
	level int     // the keeper level the bar shows
	share float32 // how full it shows, 0 to 1
	flash float64 // seconds left of the shine of a level filled
}

// pass moves the bar on by dt seconds toward a keeper level and a share
// of it. The first time, with reduced motion, or after a fall (a new
// keeper), it is there at once.
func (f *stripFill) pass(dt float64, level int, share float32, still bool) {
	f.flash = math.Max(0, f.flash-dt)
	if !f.set || still || level < f.level || level == f.level && share < f.share {
		*f = stripFill{set: true, level: level, share: share, flash: f.flash}
		return
	}
	step := float32(stripFillRate * dt)
	for step > 0 && f.level < level {
		took := min(step, 1-f.share)
		f.share += took
		step -= took
		if f.share >= 1 {
			f.level++
			f.share = 0
			f.flash = stripFlashTime
		}
	}
	if f.level == level {
		f.share = min(share, f.share+step)
	}
}

// soundCue names a sound the game plays when it has sound (roadmap step
// I, #189: design's audio set comes first). Until then a cue is only
// kept, so the moment is wired and tests can see it.
type soundCue string

// cueLevelUp is the level-up's sound: a keeper or weapon level gained.
const cueLevelUp soundCue = "level_up"

// cue plays a sound cue: for now it keeps it as the last one.
func (g *game) cue(c soundCue) { g.lastCue = c }

// levelBurst starts the level-up moment on the keeper: the burst of gold
// light and the sound cue. The banner is learnProgress's.
func (g *game) levelBurst() {
	g.bursts = append(g.bursts, burst{id: g.burstN + 1})
	g.burstN++
	g.cue(cueLevelUp)
}

// burst is one level-up burst of gold light, following the keeper.
type burst struct {
	id      int
	age     float64
	started bool // its one-shot effect has begun where play can show it
}

// passBursts ages the bursts and drops the ones done.
func (g *game) passBursts(dt float64) {
	keep := g.bursts[:0]
	for _, b := range g.bursts {
		if b.age += dt; b.age < levelBurstTime {
			keep = append(keep, b)
		}
	}
	g.bursts = keep
}

// burstRuns gives the level-up bursts to show, at the keeper's feet.
func (g *game) burstRuns() []tracked {
	if len(g.bursts) == 0 {
		return nil
	}
	feet := [3]float64{g.eye[0], g.eye[1] - physics.EyeHeight, g.eye[2]}
	out := make([]tracked, 0, len(g.bursts))
	for i := range g.bursts {
		b := &g.bursts[i]
		// Menus pause the burst's age, but ability effects behind them keep
		// passing. Do not fire a new burst's one-shot motes under an opaque
		// menu; once it has started, keep tracking it so opening a menu does
		// not end and restart its run.
		if g.inMenu() && !b.started {
			continue
		}
		b.started = true
		out = append(out, tracked{key: impact.AbilityKey{Ability: levelUpAbility, ID: b.id},
			at: impact.Anchor{At: feet, Radius: 1, Age: b.age, Life: levelBurstTime}})
	}
	return out
}

// burstEdge is how far in the first-person glow of a level-up reaches,
// as a share of the screen's height.
const burstEdge = 0.22

// drawBurstEdge draws, in first person, where the keeper cannot see the
// burst round their feet, a soft gold glow in from the screen's edges
// that fades with the burst. It is light, not motion: reduced motion
// keeps it.
func (s *scene) drawBurstEdge(g *game) {
	if g.third || len(g.bursts) == 0 {
		return
	}
	young := g.bursts[len(g.bursts)-1].age
	share := float32(1 - young/levelBurstTime)
	if share <= 0 {
		return
	}
	w, h := int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight())
	d := int32(float32(h) * burstEdge)
	gold, clear := fadedBy(ui.Gold, 0.55*share), fadedBy(ui.Gold, 0)
	rl.DrawRectangleGradientV(0, 0, w, d, gold, clear)
	rl.DrawRectangleGradientV(0, h-d, w, d, clear, gold)
	rl.DrawRectangleGradientH(0, 0, d, h, gold, clear)
	rl.DrawRectangleGradientH(w-d, 0, d, h, clear, gold)
}

// powerOf gives a keeper's Power for Character, from the one sum the
// server uses for their health and harm (gear.Tuning.Might).
func powerOf(t *gear.Tuning, pt *progress.Tuning, kit gear.Kit, c progress.Character, hand progress.Family) int {
	return t.Might(kit, c, hand, pt).Power()
}

// pityWords gives Character's line on the end boss's Ember-Forged piece:
// how many more wins, at most, until one is sure.
func pityWords(t *gear.Tuning, kit gear.Kit) string {
	switch left := t.PityLeft(kit); left {
	case 1:
		return "Your next Nature Elemental win gives an Ember-Forged piece!"
	default:
		return fmt.Sprintf("Ember-Forged piece: sure within %d Nature Elemental wins", left)
	}
}

// pityHintH is the height of Character's Ember-Forged card.
const pityHintH = 36

// drawPityHint draws Character's Ember-Forged card: a flame and the line
// of pityWords, gold when the next win is sure.
func (s *scene) drawPityHint(t *gear.Tuning, kit gear.Kit, r ui.Rect) {
	k := s.hud
	edge, ink := ui.Border, ui.TextDim
	if t.PityLeft(kit) == 1 {
		edge, ink = ui.Gold, ui.Gold
	}
	k.Box(r, ui.PanelRaised, edge, ui.BorderWidth)
	icon := float32(20)
	k.Icon(r.X+10, r.Y+(r.H-icon)/2, icon, ui.IconFlame, ui.Gold)
	x := r.X + 10 + icon + 8
	words := fitIn(k, pityWords(t, kit), ui.Small, ui.Strong, r.X+r.W-10-x)
	k.Label(x, r.Y+(r.H-float32(ui.Small))/2-1, words, ui.Small, ui.Strong, ink)
}

// showLevelUp is -menu levelup's picture (#367 part 4): a keeper level
// gained by a dungeon's clear, with the day's first-clear XP, an enemy's
// and a chest's +XP in front, the banner and the burst of light.
func showLevelUp(g *game) {
	c := sampleKeeper()
	g.levels.seen = true // the join's Progress has come
	g.progress.Character = c
	fx, _, fz := g.cam.Forward()
	along := math.Hypot(float64(fx), float64(fz))
	if along == 0 {
		along = 1
	}
	ahead := func(d, side float64) [3]float64 {
		x, z := float64(fx)/along, float64(fz)/along
		return [3]float64{g.eye[0] + x*d - z*side, g.eye[1] - physics.EyeHeight, g.eye[2] + z*d + x*side}
	}
	feet := ahead(0, 0)
	t := progress.Built()
	g.learnProgress(proto.Progress{Character: c, XP: 10, For: proto.XPEnemy, At: ahead(7, -2.5)})
	g.learnProgress(proto.Progress{Character: c, XP: 25, For: proto.XPChest, At: ahead(9, 3)})
	g.learnProgress(proto.Progress{Character: c, XP: 100, For: proto.XPClear, At: feet})
	up := c
	up.Level, up.XP = c.Level+1, 0
	g.learnProgress(proto.Progress{Character: up, XP: t.Awards.DailyFirstClear, For: proto.XPDaily, At: feet})
	g.levels.pass(0.35) // the banner faded in, the +XP risen a little
}
