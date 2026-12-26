package main

import (
	"fmt"
	"image/color"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/footing"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// mode is what the player's hands are for. One action bar shows at a
// time: see "Action bar" in docs/ui.md.
type mode uint8

const (
	building mode = iota // blocks, on the player's own land
	fighting             // the weapon and its skills
)

// The first weapon's items, by the names the built-in models give them.
const (
	swordName  = "Arming sword"
	shieldName = "Keep shield"
)

// sayTime is how long a line said to the player stays on the screen.
const sayTime = 3.0

// say shows the player a short line for a few seconds.
func (g *game) say(line string) { g.said, g.saidFor = line, sayTime }

// passLines lets the line said and the offer over the bar grow older by dt
// seconds. The main loop calls it once a frame, whether the player walks,
// flies or has a menu open, so none stays for ever.
func (g *game) passLines(dt float64) {
	g.saidFor = math.Max(0, g.saidFor-dt)
	g.offer.left = math.Max(0, g.offer.left-dt)
}

// lineShown gives what shows over the bar: the offer to put a save on the
// bar, or a line, or neither. Why the small thing in hand does not go where
// it is aimed comes first: it is about now, and what was said is older.
func (g *game) lineShown(pv *preview) (offer bool, line string) {
	playing := !g.inMenu() && !g.busy()
	switch {
	case playing && pv != nil && pv.why != "":
		return false, pv.why
	case playing && g.offer.left > 0 && g.mode == building:
		return true, ""
	case g.saidFor > 0:
		return false, g.said
	}
	return false, ""
}

// ownLand says whether the player stands on their own land.
func (g *game) ownLand() bool {
	if g.at.realm != proto.Land {
		return false
	}
	h := g.land.Grid().At(g.player.Pos[0], g.player.Pos[2])
	return g.land.Kind(h) == worldgen.Plot && g.land.Owner(h) == me
}

// changeMode goes from building to fighting, or back. Build mode is
// refused away from the player's own land, and the player is told why.
func (g *game) changeMode() {
	if g.mode == building && g.at.realm == proto.Workshop {
		g.say("The workshop is for building")
		return
	}
	if g.mode == fighting {
		if !g.ownLand() && g.at.realm != proto.Workshop {
			g.say("Build mode is for your own land")
			return
		}
		g.dropBlow() // the server gives the blow up too (#246)
		g.lowerGuard()
		g.dropBlock()
		g.mode = building
		g.fight.PutAway()
	} else {
		g.mode = fighting
		g.target = target{} // nothing is aimed at to build on
		g.endBuildSwing()   // the first blow is not refused (#280)
	}
	g.hold = [2]holdRepeat{}
	g.skillKey = skillKey{}
	g.chain.Clear() // a press kept in fighting mode is dropped when it is left
	g.stepping.Stop()
	g.changingMode = true
	g.tell(proto.Stance{Fighting: g.mode == fighting})
}

// modeButtons suppresses a mouse press that was already held when the mode
// changed. It is accepted only after both buttons have first been released.
func (g *game) modeButtons(left, right bool) (bool, bool) {
	if !g.changingMode {
		return left, right
	}
	// A quick press may already be up when the frame reads the physical
	// buttons, but it is still waiting in clicks for work later in the same
	// frame. Do not clear the mode-change guard before work can discard it.
	left, right = left || g.clicks[0], right || g.clicks[1]
	g.hold = [2]holdRepeat{}
	if !left && !right {
		g.changingMode = false
	}
	return false, false
}

// free says whether the body can start a blow: it is on its feet, or in
// the air, and in the middle of nothing else. A player who is down in
// Sparring strikes nothing.
func (g *game) free() bool {
	act, _, _, _ := g.anim.Acting()
	return !g.flying && !g.player.Swimming && g.player.Rolling() == 0 && (act == nil || g.guardRested()) && !g.downed() && !g.duelBars()
}

// attack is a click of the attack button: the skill that is aimed, or the
// basic attack. It reports whether a blow started.
//
// The server is told that the blow starts, and with which skill. It works
// out what the blow lands on.
func (g *game) attack() bool {
	_, skill := g.fight.Aimed()
	return g.strikeBlow(skill)
}

// strikeBlow starts a new blow: the skill that is aimed, or the basic
// attack's slash down, the combo's first step. The later steps of the
// combo go on from it on its clock (followTrack).
func (g *game) strikeBlow(skill int) bool {
	_, second := g.fight.Pressing(skill)
	s, n := g.fight.UseSkill(skill, g.free())
	step := combat.StepSlash
	if s != nil && n == 0 {
		step, s = g.ownStep(s) // #469
	}
	if s == nil {
		return false
	}
	if g.guardRested() {
		g.anim.Stop() // the blow comes from behind the raised shield
	}
	g.dropBlock()
	if !g.anim.Start(s.Act) {
		return false
	}
	g.blow, g.second = n, second
	g.cast = nil
	if s.Cast {
		g.cast = s // a cast bar fills to its hit (#342, chargebar.go)
	}
	if s.Draw != nil {
		g.startDraw(s) // the Bow: the button held draws (#341, draw.go)
		return true
	}
	g.beginStep(step, 0, s)
	g.turns = startTurns(s)   // Spinning Top (#481)
	g.held1 = startHold(s, n) // #469
	g.readyBow(s)             // Eagle Hop
	g.previewCast(me, g.blowSeed, g.blowPoint, s)
	g.flashAround(me, g.blowSeed, g.player.Pos, s)
	g.dashLook(me, g.blowSeed, g.player.Pos, g.blowYaw, s) // #371 S5
	g.gatherLook(me, g.blowSeed, g.player.Pos, g.blowYaw, g.blow, g.inHand(), s)
	g.sipLook(me, g.blowSeed, g.player.Pos, s)
	g.raiseGuard(s) // Raise Shield (#371 S3)
	return true
}

// aroundFlash is how long a self skill's circle round the body shows, in
// seconds, from its hit (#371).
const aroundFlash = 0.35

// flashAround shows the circle round a body that a self skill hits (#371:
// Spin Slash, Shield Bang, Fire Ring), gold on the ground for a moment
// from its hit, with the skill's own effect (S5: skillLooks).
func (g *game) flashAround(who int, seed uint32, at [3]float64, s *combat.Skill) {
	if s == nil || !(s.Around > 0) || s.Held != nil { // the server shows each turn of a held one (#469)
		return
	}
	began := g.sclock.server(g.now())
	from := began + s.Act.HitTime()
	turn := s.Turns() > 1
	_, yaw, _ := g.standsAt(who)
	if who == me {
		yaw = g.blowYaw
	}
	f := g.familyOf(who)
	for i := range s.Turns() { // more than one is a Spinning Top's, which goes where its keeper goes (#481)
		at0 := from + float64(i)*s.TurnEvery()
		look := spotLook{at: at, radius: s.Around, yaw: yaw, patch: true, id: int(seed) + i, ability: skillLooks[s.ID].around,
			look: skillTwist(s), friend: g.faint(who), level: g.weaponLevel(who, f)}
		if skillLooks[s.ID].rounds {
			look.family, look.skill = ownerOf(s.ID)
		}
		// Only the first turn gathers light and lets go (#479): the others
		// are the same blow, going on.
		g.blowSpots = append(g.blowSpots, blowSpot{look: look,
			who: who, seed: seed, from: at0, until: at0 + aroundFlash, follow: true, ride: turn, timed: i == 0, began: began, hitAt: s.Act.HitTime()})
	}
}

// previewCast keeps Meteor's target circle visible from the start of its
// cast until it lands, in this game and the other keepers' games (#371).
func (g *game) previewCast(who int, seed uint32, at [3]float64, s *combat.Skill) {
	if s == nil || !s.Cast || s.Spot == nil || !(s.Spot.FirstHarm > 0) {
		return
	}
	from := g.sclock.server(g.now())
	g.blowSpots = append(g.blowSpots, blowSpot{look: spotLook{at: at, radius: s.Spot.Radius, aimed: true, id: int(seed), ability: skillLooks[s.ID].fall,
		friend: g.faint(who), level: g.weaponLevel(who, progress.FireStaff)},
		who: who, seed: seed, from: from, until: from + s.Act.HitTime()})
}

// cancelBlowSpots removes previews for a blow that lands nothing.
func (g *game) cancelBlowSpots(who int, seed uint32) {
	keep := g.blowSpots[:0]
	for _, s := range g.blowSpots {
		if s.who != who || s.seed != seed {
			keep = append(keep, s)
		}
	}
	g.blowSpots = keep
}

// beginStep starts a blow's step as the body plays it: a skill's blow or
// slash down at the start of its clip, or a later step of the combo
// (#243) at, in seconds on the combo's clock. The blow goes toward the
// aim, and the body turns to face it (#235). It keeps that way as it
// began: it steps that way and the server judges it that way, however the
// body turns after. The server is told the step and where the combo's
// clock is (protocol 7), so it lands the hit at the step's moment.
func (g *game) beginStep(step int, at float64, s *combat.Skill) {
	f := fluidity.Tuned()
	g.strikes++
	g.blowSeed = blowSeed(g.at.realm, me, g.blow, g.strikes)
	g.blowYaw = g.aimBlow()
	s = g.slideMove(g.placeMove(s)) // #469, The Long Slide
	g.blowShape, g.stepAt = s.Shape(), at
	g.blowHit, g.blowSpent = s.Act.HitTime(), s.SpentAt()
	clip := s.Act
	combo := g.blow == 0 && g.fight.Weapon().Back.Act != nil // only the Sword & Shield has a combo (#321)
	if combo {
		g.step, g.blowHit = step, f.StepHitMS(step)/1000
		clip, _, _, _ = g.anim.Acting()
	} else {
		g.step = combat.StepSlash
	}
	g.stepping = combat.StepFor(f, clip, combo, step, at, g.blowYaw)
	if s.Move != nil {
		g.stepping = combat.MoveStep(s.Move, g.blowYaw) // a dash (#371 S4)
	}
	g.weaponSteps(s) // #469
	r := proto.Strike{Skill: g.blow, Combo: step, At: int(math.Round(at * 1000)), Yaw: g.blowYaw, Seed: g.blowSeed, Draw: g.drawnMS}
	if g.second {
		r.Press = 1 // #469
	}
	if most := s.Placed(); most > 0 {
		r.Point = g.spotAt(most) // a spot, a raised thing or a star (#480)
		g.blowPoint = r.Point
	}
	r.Target = g.aimsAt(s) // #505
	g.tell(r)
}

// going gives the blow the body is doing, as the chain sees it (#235).
// A blow a roll took over still counts until its end: no new blow starts
// before then.
func (g *game) going() combat.Going {
	act, _, _, since := g.anim.Acting()
	// A skill whose clip reaches nothing itself (#371 S5: Spin Slash's
	// spin, Shield Bang's bang) is still a blow going. A basic attack's
	// shot is not: the combo's windows are the sword's.
	if act == nil || g.guardRested() || !(act.Reach > 0 || (g.blow > 0 && g.ofBlow(act))) || g.held1.on(&g.anim) {
		return combat.Going{}
	}
	combo := g.fight.Weapon() != nil && g.fight.Weapon().Back.Act != nil // the combo's windows are the sword's
	return combat.Going{Act: act, Basic: g.blow == 0 && combo, Step: g.step, Since: since}
}

// click is a press of the attack button in fighting mode. With no blow
// going it starts one. During a blow the press is kept for the next one,
// or dropped, by the combo and buffer rules (combat.Chain), and a press
// during a dodge roll is dropped. A press that continues the combo puts
// the body on the combo's clip at once (followTrack).
func (g *game) click() {
	_, skill := g.fight.Aimed()
	if g.chain.Click(g.going(), skill, g.player.Rolling() > 0, fluidity.Tuned()) {
		g.attack()
		return
	}
	g.followTrack()
}

// followTrack keeps the basic attack on the combo's one clock (#243):
//
//   - The body plays the clip the presses call for (combat.TrackClip):
//     the combo's while a press continues it, and otherwise what a break
//     plays, the slash or the combo broken after hit 2. Up to the step's
//     split the clips are the same, so the change has no seam; after it
//     the body blends from where it is into the clip at the same moment,
//     over combo.crossfade_ms. A press cleared (a roll, a move cancel,
//     going down, leaving fighting mode) goes back to the broken clip the
//     same way.
//   - A press that continues the combo starts the next step at its moment
//     on the clock, or at once when it comes after it.
func (g *game) followTrack() {
	act, _, _, since := g.anim.Acting()
	f := fluidity.Tuned()
	if g.blow != 0 || !combat.OnTrack(act) || !f.Combo.Enabled {
		return
	}
	kept, chained := g.chain.Kept()
	chained = kept && chained
	if want := combat.TrackClip(g.step, chained); want != act {
		fade := 0.0
		if since*1000 > f.SplitAtMS(g.step)+1e-3 {
			fade = f.Combo.CrossfadeMS / 1000
		}
		g.anim.Continue(want, since, fade)
	}
	if !chained || g.step >= combat.StepFinisher || g.mode != fighting || since*1000 < f.StepStartMS(g.step+1)-1e-3 {
		return
	}
	g.chain.Release()
	if next := g.fight.Weapon().Blow(0, g.step+1, f); next != nil {
		g.beginStep(g.step+1, since, next)
	}
}

// releaseKept starts the blow of a kept press once the blow going has
// ended: a new blow. A press that continues the combo is not kept to the
// end: its step starts on the combo's clock (followTrack).
func (g *game) releaseKept() {
	if act, _, _, _ := g.anim.Acting(); act != nil && !g.guardRested() {
		return
	}
	if start, _, skill := g.chain.Release(); start && g.mode == fighting {
		g.aim() // the view has turned since the last frame was drawn (#505)
		g.strikeBlow(skill)
	}
}

// attackShare is the share of its speed the body keeps while an attack
// clip plays (#339): a blow, a shot or a cast, with any weapon. A dodge
// roll takes the attack over at full speed, and the full speed comes back
// when the clip ends or a move cancel stops it.
func (g *game) attackShare() float64 {
	if g.turns.on(&g.anim) {
		return 0 // a Spinning Top walks about (#481)
	}
	if g.guardRested() {
		return 0 // the guard has its own share (guardShare)
	}
	if share, on := g.heldShare(); on {
		return share // #469
	}
	act, _, _, _ := g.anim.Acting()
	return combat.MoveShare(act, g.anim.Tucked(), fluidity.Tuned())
}

// moveCancel is the late-recovery move cancel (#235): in a blow's cancel
// window, after its hit, a movement input that starts moving or changes
// direction ends the blow, and the upper body crossfades to what is under
// it over cancel.blend_ms. A press kept for the next blow is dropped.
// now is the movement keys' forward and right this frame.
func (g *game) moveCancel(now [2]float64) {
	was := g.moveWas
	g.moveWas = now
	f := fluidity.Tuned()
	if g.mode != fighting || g.anim.Tucked() || !combat.MoveCancels(was, now) || !combat.CancelOpen(g.going(), f) {
		return
	}
	g.chain.Clear()
	g.anim.StopOver(f.Cancel.BlendMS / 1000)
}

// rollCancels is a dodge roll starting (#202). A blow whose hit has not
// landed is cancelled: the roll takes the body over before the hit, so
// the hit lands nothing (main.go, animate), and the server is told so it
// lands nothing there either. A cancelled skill costs no wait, unless it had
// done something before its hit (refundBlow). A blow that
// has landed stays landed. A raised shield is lowered (#371 S3), and the
// server is told of the roll for it too.
func (g *game) rollCancels() {
	lowered := g.lowerGuard()
	lowered = g.dropBlock() || lowered // #635
	stopped := g.stopTurns()           // Spinning Top (#481)
	stopped = g.stopHold() || stopped  // #469
	if g.rollCancelsBlow() || lowered || stopped {
		g.tell(proto.Roll{})
	}
}

// rollCancelsBlow is rollCancels for the blow, and says whether a blow
// was cancelled before its hit.
func (g *game) rollCancelsBlow() bool {
	// Movement runs in fixed ticks, before the frame's animation. Record
	// the takeover at the tick where the roll starts: entering water can
	// end a roll on a later tick of the same frame, before animate sees it.
	g.dropDraw() // a draw not let go shoots nothing (#341)
	g.anim.Tuck()
	g.chain.Clear()   // a roll drops the press kept for the next blow (#235)
	g.stepping.Stop() // and stops the blow's step where the body is
	if g.mode == fighting && combat.CancelOpen(g.going(), fluidity.Tuned()) {
		// In the late-recovery window the roll also ends the blow at once,
		// so its timer holds nothing more. Its hit has landed: it stays.
		g.anim.EndTucked()
		return false
	}
	act, _, _, since := g.anim.Acting()
	if act == nil || !g.cancellable(act) || since >= g.blowHit || g.mode != fighting {
		return false
	}
	g.refundBlow(since)
	g.cancelBlowSpots(me, g.blowSeed)
	return true
}

// refundBlow gives the wait back of a blow given up since seconds after it
// began, before its hit, if it has done nothing yet. Burglar's Dance has
// tapped somebody by then, and First One to Blink has made a line of enemies
// stand still (combat.Skill.SpentAt): those keep their wait, and so does the
// second press of a skill whose first has landed.
func (g *game) refundBlow(since float64) {
	switch {
	case g.blow <= 0 || g.second:
	case since >= g.blowSpent:
		g.fight.Forgo(g.blow)
	default:
		g.fight.Refund(g.blow)
	}
}

// leapCancels is a dash back starting (#371 S4: Leap Back): it frees
// the body as a dodge roll does. A draw not let go shoots nothing. A blow
// whose hit has not landed is given up: it costs no wait, and the server
// is told with a Roll. In the late-recovery window the blow just ends;
// its hit stays landed.
func (g *game) leapCancels() {
	if g.flying || g.player.Swimming || g.player.Rolling() > 0 || g.downed() || g.mode != fighting {
		return // the leap could not start: the blow goes on
	}
	if g.draw.on {
		g.dropDraw()
		g.anim.Stop() // the server is told of a draw only as it is let go
		return
	}
	act, _, _, since := g.anim.Acting()
	if act == nil || g.anim.Tucked() || !g.cancellable(act) {
		return
	}
	if since >= g.blowHit {
		if combat.CancelOpen(g.going(), fluidity.Tuned()) {
			g.chain.Clear()
			g.stepping.Stop()
			g.anim.Stop()
		}
		return
	}
	g.chain.Clear()
	g.stepping.Stop()
	g.refundBlow(since)
	g.cancelBlowSpots(me, g.blowSeed)
	g.anim.Stop()
	g.tell(proto.Roll{})
}

// cancellable says whether a clip playing is a blow a roll cancels before
// its hit: a melee blow, or a skill's shot or spot not yet thrown, such as
// Burning Ground while its cast bar fills (#342). Codex tiebreak: a dodge
// cancels a cast and refunds its wait, as for a melee blow (#202).
func (g *game) cancellable(act *pose.Action) bool {
	return act.Reach > 0 || g.ofBlow(act)
}

// dropBlow ends the player's blow whose hit has not landed, when the
// server gives it up without a roll (#246): the weapon is put away, or the
// player goes down in Sparring. The body stops the blow over
// cancel.blend_ms; the hit lands nothing, and a cancelled skill costs no
// wait, as with a roll (#202). A blow that has landed plays on. The
// server tells the others with BlowCancelled.
func (g *game) dropBlow() {
	if g.draw.on {
		g.dropDraw() // a draw not let go shoots nothing (#341)
		return
	}
	if g.stopHold() {
		g.anim.StopOver(fluidity.Tuned().Cancel.BlendMS / 1000) // #469
		return
	}
	act, _, _, since := g.anim.Acting()
	if act == nil || !g.cancellable(act) || since >= g.blowHit || g.anim.Tucked() {
		return
	}
	g.refundBlow(since)
	g.cancelBlowSpots(me, g.blowSeed)
	g.anim.StopOver(fluidity.Tuned().Cancel.BlendMS / 1000)
}

// seen is a thing in the world that is not a player, as this game shows
// it.
type seen struct {
	kind         int
	pos          [3]float64
	yaw          float64
	health, most int
	level        int       // a creature's level, shown by its bar (#367); 0 for none
	struck       float64   // seconds since a blow last landed on it
	spark        float64   // seconds left of the gold spark of a blow that did double harm in the boss's glow (#340)
	sparks       int       // how many such sparks so far: each bursts once (double_spark, #355)
	sparkFirst   int       // first spark in the current unbroken burst: several server events can arrive in one frame
	marks        []mark    // the harm of the last blows, on their way up
	loss         lossTrail // the health bar's trail of what was just lost
	beast        *beast    // a creature's own, or nil for the dummy
}

// mark is the harm of one blow, shown over a thing for a moment.
type mark struct {
	harm int
	heal bool    // healing the player took, shown +n in the healing green (#321)
	mine bool    // the blow was this player's
	weak bool    // it did double harm in the end boss's glow: larger, gold, with ×2! (#340)
	crit bool    // it was a critical blow: larger, gold, with a ! (#635)
	age  float64 // seconds
	side float32 // how far to the side of the middle it shows, in design units
}

// How a blow on a thing is shown. See issue #78 and "Hit feedback" in
// docs/ui.md.
const (
	markTime  = 0.9  // seconds a blow's harm shows
	markPop   = 0.12 // seconds it takes to shrink from popScale to its size
	popScale  = 1.4  // how large it starts
	markRise  = 48   // how far it rises, in design units
	markFade  = 0.65 // seconds after which it fades out
	markSide  = 24   // how far a blow's harm stands from the last one's
	trailHold = 0.6  // seconds the health bar's trail stays
	trailEase = 0.25 // seconds it takes to ease out after that
	maxMarks  = 8    // the most that show over one thing
	maxThings = 256  // the most things a game keeps: a server has far fewer
	neverHit  = 1e9  // the time since a blow, for a thing no blow has landed on
)

// How a blow in the end boss's glow is shown (#340): its harm larger, in
// warm gold with ×2!, and a gold spark on the boss for sparkTime.
const (
	weakMarkScale = 1.35
	sparkTime     = 0.35
)

// weakMarkInk is the gold of a blow's ×2!: the UI's gold, never the
// enemy's orange.
var weakMarkInk = ui.Gold

// How a critical blow is shown (#635): its harm larger, in gold with a !.
const (
	critSize      = 44
	critSizeOther = 34 // of another player's
)

// critInk is the gold of a critical blow, brighter than the UI's.
var critInk = color.RGBA{0xF5, 0xC4, 0x51, 255}

// markStyle gives how a blow's harm over a thing is drawn: its size, its
// colour and its words. A blow that did double harm in the end boss's
// glow is larger and gold, with ×2! (#340), a critical one with ! (#635).
func markStyle(m mark) (ui.Size, color.RGBA, string) {
	nominal := ui.Harm
	if !m.mine {
		nominal = ui.Heading + 8
	}
	if m.weak {
		return ui.Size(float32(ui.Harm) * weakMarkScale), weakMarkInk, fmt.Sprintf("-%d ×2!", m.harm)
	}
	if m.crit {
		nominal = critSize
		if !m.mine {
			nominal = critSizeOther
		}
		return nominal, critInk, fmt.Sprintf("-%d!", m.harm)
	}
	return nominal, ui.White, fmt.Sprintf("-%d", m.harm)
}

// markLook gives how a blow's harm is drawn at an age, in seconds: its
// size against its own, how far it has risen, and its opacity, 0 to 1.
func markLook(age float64) (scale, rise, alpha float32) {
	age = max(0, min(age, markTime))
	scale = 1
	if age < markPop {
		scale = float32(1 + (popScale-1)*(1-easeOut(age/markPop)))
	}
	if age > markPop {
		rise = float32(markRise * easeOut((age-markPop)/(markTime-markPop)))
	}
	alpha = 1
	if age > markFade {
		alpha = float32(1 - (age-markFade)/(markTime-markFade))
	}
	return scale, rise, alpha
}

// easeOut goes from 0 to 1 as t does, fast at first and slow at the end.
func easeOut(t float64) float64 {
	t = max(0, min(t, 1))
	return 1 - (1-t)*(1-t)*(1-t)
}

// nextSide gives where a new blow's harm shows: in the middle when none
// is showing, and otherwise beside the last one, on the other side of the
// middle from it.
func nextSide(marks []mark) float32 {
	if len(marks) == 0 {
		return 0
	}
	if marks[len(marks)-1].side > 0 {
		return -markSide
	}
	return markSide
}

// trail gives the health the bar's pale trail reaches to.
func (t *seen) trail() float64 { return t.loss.reach(t.health) }

// lossTrail is the pale part of a health bar that shows what was just
// lost. The bar over a thing and the player's own bar use it alike.
type lossTrail struct {
	from float64 // the health it reaches to while it holds
	age  float64 // seconds since the last loss
}

// reach gives the health the trail reaches to, for a bar now at health:
// the health before the last losses while it holds, then easing down.
func (l *lossTrail) reach(health int) float64 {
	h := float64(health)
	switch {
	case l.from <= h || l.age >= trailHold+trailEase:
		return h
	case l.age <= trailHold:
		return l.from
	}
	return l.from + (h-l.from)*easeOut((l.age-trailHold)/trailEase)
}

// lose starts a trail for a loss from health before. It keeps what is
// drawn, so losses close together make one trail, and a loss while the
// trail eases out does not make it grow back.
func (l *lossTrail) lose(before int) {
	l.from, l.age = max(l.reach(before), float64(before)), 0
}

// mend ends the trail below health: what is healed was not lost.
func (l *lossTrail) mend(health int) {
	if l.from < float64(health) {
		l.from = float64(health)
	}
}

// pass lets time pass for the trail.
func (l *lossTrail) pass(dt float64) { l.age = math.Min(neverHit, l.age+dt) }

// sees takes what the server says of a thing: a new one, or one that has
// changed.
func (g *game) sees(e proto.Thing) {
	if (e.Kind != proto.Dummy && !isCreature(e.Kind)) || !finite(e.Pos[0], e.Pos[1], e.Pos[2], e.Yaw, e.Since) ||
		e.Most < 1 || e.Health < 0 || e.Health > e.Most {
		return
	}
	t := g.things[e.ID]
	if t == nil {
		if len(g.things) >= maxThings {
			return
		}
		if g.things == nil {
			g.things = map[int]*seen{}
		}
		t = &seen{struck: neverHit}
		g.things[e.ID] = t
	}
	if t.kind != e.Kind {
		t.beast = nil // a number used again for another kind
	}
	if t.most > 0 {
		t.loss.from *= float64(e.Most) / float64(t.most) // stronger or weaker for the party (#609): the trail is the same share
	}
	t.kind, t.pos, t.yaw, t.health, t.most = e.Kind, e.Pos, e.Yaw, e.Health, e.Most
	t.level = min(max(e.Level, 0), progress.MaxLevel)
	t.loss.mend(t.health) // healed or made whole: nothing was lost
	if isCreature(e.Kind) {
		if t.beast == nil {
			k := kindOf(e.Kind)
			t.beast = &beast{kind: k, shown: e.Pos, turned: e.Yaw, anim: creature.Animator{Kind: k, Seed: uint64(e.ID)}}
			t.beast.anim.Eases = t.beast.hasMoves()
		}
		t.beast.since = e.Since
		t.beast.fading = false // seen again: not gone after all
		t.beast.death, t.beast.puffs = nil, false
	}
}

// hurts takes a blow that landed on a thing.
func (g *game) hurts(e proto.Hurt) {
	t := g.things[e.ID]
	if t == nil || e.Harm < 0 || e.Health < 0 || e.Health > t.most {
		return
	}
	t.loss.lose(t.health)
	t.health, t.struck = e.Health, 0
	if t.beast != nil {
		local := g.now()
		t.beast.struck(e.Harm, local, g.settings.ReducedMotion || t.beast.inWindUp(g.sclock.server(local)))
		if t.kind == proto.AcornSlinger && e.Harm > 0 {
			g.spill(t.beast.shown, e.Health <= 0)
		}
	}
	if len(t.marks) == maxMarks {
		t.marks = t.marks[1:]
	}
	t.marks = append(t.marks, mark{harm: e.Harm, mine: e.By == me, weak: e.Weak, crit: e.Crit == proto.CritJump || e.Crit == proto.CritCounter, side: nextSide(t.marks)})
	if e.Weak {
		if t.spark <= 0 {
			t.sparkFirst = t.sparks + 1
		}
		t.spark = sparkTime // the gold spark on the boss (garden.go), for every keeper's blow
		t.sparks++
	}
	if e.By == me && t.kind == proto.Dummy {
		g.meet(codex.HitEnemy, "dummy")
		g.stats.hits++
	}
	if e.By == me && !ofPerk(e.Cause) {
		k := impact.Light
		if g.blow > 0 {
			k = impact.Heavy
		}
		if f, ok := g.ownHitFeel(e.ID, t); ok {
			g.feelAs(f) // a starter weapon's own (#356, feel.json)
		} else {
			g.feel(k)
		}
		at := t.pos
		if t.beast != nil {
			at = t.beast.shown // where its body is drawn
		}
		g.glow(k, at)
		m := impact.MoveSwingTarget
		if k == impact.Heavy {
			m = impact.MoveSlamTarget
		}
		g.thrown.Emit(impact.Hit{Move: m, Seed: blowSeed(g.at.realm, me, g.blow, g.strikes), At: t.pos, From: g.player.Pos,
			Facing: g.blowYaw, Danger: g.danger()})
	}
}

// ageThings lets time pass for what is shown of blows on things.
func (g *game) ageThings(dt float64) {
	for _, t := range g.things {
		t.struck = math.Min(neverHit, t.struck+dt)
		t.spark = math.Max(0, t.spark-dt)
		t.loss.pass(dt)
		keep := t.marks[:0]
		for _, m := range t.marks {
			if m.age += dt; m.age < markTime {
				keep = append(keep, m)
			}
		}
		t.marks = keep
	}
}

// fightWork is one frame of fighting: the keys that aim a skill, then the
// mouse. Left attacks. Right puts an aimed skill away, or raises the shield
// for as long as it is held (block.go).
//
// The mouse is captured in fighting mode in every view, until Tab frees it
// (#284). A press acts at once, also one let go again before the frame
// (takeClicks). With the mouse free, a click on a skill's
// slot of the fighting bar aims that skill, and a click on the world does
// nothing.
func (g *game) fightWork(sc *scene, captured bool, dt float32) {
	var fire, skillDown bool
	if w := g.fight.Weapon(); w != nil {
		// Keys 1 to 4 are the bar's slots (#371); skillKeys takes them by
		// the place of the skill in each.
		pressed, down := make([]bool, len(w.Skills)), make([]bool, len(w.Skills))
		for i, n := range g.skillBar() {
			if n >= 1 && n <= len(w.Skills) {
				pressed[n-1], down[n-1] = rl.IsKeyPressed(int32(rl.KeyOne+i)), rl.IsKeyDown(int32(rl.KeyOne+i))
			}
		}
		fire = g.skillKeys(pressed, down, float64(dt))
		skillDown = g.held1.n > 0 && g.held1.n <= len(down) && down[g.held1.n-1]
	}
	down := [2]bool{rl.IsMouseButtonDown(rl.MouseButtonLeft), rl.IsMouseButtonDown(rl.MouseButtonRight)}
	g.dropClick()
	g.drawWork(down[0] || fxHold, float64(dt)) // the Bow's draw, held or let go (#341)
	g.holdWork(down[0] || skillDown || fxHold) // a held skill (#469)
	hit, away := g.fightButtons(captured, g.clicks, down, func() int {
		return sc.slotUnder(rl.GetMousePosition(), fighting, g.fightSlots())
	})
	g.target = target{}
	if away {
		if _, aimed := g.fight.Aimed(); aimed == 0 {
			g.blockPress() // #635
		}
		g.fight.PutAway()
		g.skillKey = skillKey{}
	}
	if hit || (fire && !away) {
		g.click()
	}
}

// fightButtons turns a frame of the mouse buttons into a swing and a put
// away: press says which buttons went down since the last frame, down
// which are down now. With the mouse captured a press acts at once (#284:
// there is no telling a click from a drag any more, because no drag turns
// the view). A press held across a mode change or a menu never acts
// (modeButtons). With the mouse free a press acts on the fighting bar
// only: slot gives the bar's slot under the pointer, or -1 (#81).
func (g *game) fightButtons(captured bool, press, down [2]bool, slot func() int) (hit, away bool) {
	changing := g.changingMode
	g.modeButtons(down[0], down[1])
	if changing {
		g.onSlot = 0
		return false, false
	}
	if captured {
		g.onSlot = 0
		return press[0], press[1]
	}
	if g.pointerFree(captured) && (press[0] || press[1]) {
		g.onSlot = 1 + slot()
		g.fightBarClick(press[0], press[1]) // a click off the bar swings at nothing
	}
	return false, false
}

// skillHoldFire is how long a skill's key must be held for letting it go
// to fire the skill, in seconds (#284, skill-shot rules "Aiming"). A
// shorter tap only aims, as the key always has: then the attack button
// fires, and the key again puts the skill away.
const skillHoldFire = 0.25

// skillKey is the skill key held since it aimed its skill.
type skillKey struct {
	skill int     // the skill, from 1; 0 for none
	held  float64 // seconds it has been held
}

// skillKeys takes a frame of the skill keys: pressed says which went down
// since the last frame, down which are down now, by skill from 0. A press
// aims its skill, or puts it away if it was aimed (tryAim). A key that
// aimed its skill, held at least skillHoldFire and let go, reports that
// the skill fires, if it is still the skill aimed: a right click or Esc
// while it is held cancels it, and nothing fires.
func (g *game) skillKeys(pressed, down []bool, dt float64) (fire bool) {
	if k := g.skillKey.skill; k > 0 {
		if k > len(down) || !down[k-1] {
			// The key was down at the previous sample, so the interval that
			// ended with this release is part of the hold. The press frame's
			// interval is not: the key may only have gone down at its end.
			if dt > 0 {
				g.skillKey.held += dt
			}
			_, aimed := g.fight.Aimed()
			fire = aimed == k && g.skillKey.held >= skillHoldFire
			g.skillKey = skillKey{}
		} else if dt > 0 {
			g.skillKey.held += dt
		}
	}
	for i, p := range pressed {
		if !p {
			continue
		}
		g.tryAim(i + 1)
		g.skillKey = skillKey{}
		if _, aimed := g.fight.Aimed(); aimed == i+1 && i < len(down) && down[i] {
			g.skillKey.skill = i + 1
		}
	}
	return fire
}

// arms gives what a fighting character holds with a weapon family: the
// sword and the shield, or the starter weapon of another family alone
// (#321, figure.StarterItems). A folder of models without them leaves the
// character its own items.
func arms(own *figure.Model, f progress.Type) (main, off *figure.Item) {
	if !f.Built() {
		return nil, nil // bare hands (#466)
	}
	if m, ok := madeFor(f, 1); ok {
		return m.main, m.off // #469
	}
	if f != progress.SwordShield {
		name := map[progress.Type]string{progress.Bow: figure.BowName, progress.FireStaff: figure.StaffName, progress.EmberCenser: figure.CenserName}[f]
		for _, it := range starters {
			if it.Name == name && it.Slot == figure.OffHand {
				return nil, it // the bow, in the off hand (#341)
			}
			if it.Name == name {
				return it, nil
			}
		}
	}
	main, off = own.Weapon, own.Shield
	for _, it := range figure.Items(models) {
		switch it.Name {
		case swordName:
			main = it
		case shieldName:
			off = it
		}
	}
	return main, off
}

// held gives what a character's hands hold (#270): in Build Mode nothing,
// for the player's own body and for other players alike; in Fighting
// Mode the sword and the shield (arms).
func held(own *figure.Model, fighting bool, f progress.Type) (main, off *figure.Item) {
	if !fighting {
		return nil, nil
	}
	return arms(own, f)
}

// restOf gives what a character rests in, with no blow going (#270): the
// idle and run of the weapon family in hand (pose.RestFor), each its own
// (#341–#343); the relaxed rest with nothing in hand.
func restOf(own *figure.Model, fighting bool, f progress.Type) pose.Rest {
	weapon := ""
	if main, off := held(own, fighting, f); main != nil || off != nil {
		weapon = f.ID()
	}
	return pose.RestFor(weapon)
}

// rest gives what the player's own body rests in (restOf), or the
// relaxed rest with no characters loaded.
func (g *game) rest() pose.Rest {
	if g.model < 0 || g.model >= len(models) {
		return pose.RestFor("")
	}
	return restOf(&models[g.model], g.weaponOut(), g.inHand())
}

// inHand gives the type of the weapon the player holds, or NoWeapon with
// bare hands (#466).
func (g *game) inHand() progress.Type {
	if w := g.fight.Weapon(); w != nil {
		return w.Kind
	}
	return progress.NoWeapon
}

// wield holds the starter weapon of a family, as the server keeps it
// (Progress, #321), with the keeper's Twists (#477). A change puts away the
// skill that was aimed; the waits run on when only the Twists change.
func (g *game) wield(f progress.Type) {
	w, held := combat.Of(f).Twisted(g.progress.Character.TwistsOn(progress.Built(), f)), g.fight.Weapon()
	if !f.Built() {
		w = nil // bare hands (#466)
	}
	g.meetWeapon(f)
	switch {
	case held == w:
	case held != nil && w != nil && held.Kind == w.Kind:
		g.fight.Change(w)
	default:
		g.fight.Hold(w)
		if name := weaponCodex[combat.Of(f)]; w != nil && name != "" {
			g.meet(codex.HoldWeapon, name) // its Codex entries, and its Twists' (#481)
		}
	}
}

// The shape of a blow on the ground: how far above and below the feet
// ground still counts. How it is drawn is in cmd/internal/impact.
const (
	coverUp   = 1.5 // how far above the feet ground still counts
	coverDown = 3.0 // and how far below
)

// floorNear gives the height of the top of the ground in a column, near
// the height of the feet: what a blow at that height would sweep over. A
// roof overhead and a pit far below do not count.
func floorNear(w *world.World, x, z int, feet float64) (float32, bool) {
	for y := int(math.Floor(feet + coverUp)); float64(y) >= feet-coverDown-1 && y >= 0; y-- {
		switch w.At(x, y, z) {
		case world.Air, world.Leaves:
		default:
			return float32(y + 1), true
		}
	}
	return 0, false
}

// cover gives the shape to show on the ground: what the skill that is
// aimed would reach, or what the blow under way reaches. Nil is none.
func (g *game) cover() *impact.Shape {
	if g.mode != fighting || g.flying {
		return nil
	}
	// The reach is the rules', as the server judges it.
	long := 0.0
	if w := g.fight.Weapon(); w != nil {
		long = w.Length
	}
	var shape *pose.Action
	var colour rl.Color
	pale := float32(impact.EdgeWidth) // the normal line while a skill is aimed
	yaw := g.aimYaw()                 // an aimed skill faces the aim (#235), else the body's way
	if act, _, _, since := g.anim.Acting(); act != nil && (act.Reach > 0 || g.ofBlow(act) && g.blowShape.Reach > 0) && !g.anim.Tucked() {
		// A blow a dodge roll cancelled shows no shape (#202).
		// The blow starts when the skill is released: its pale line
		// flashes then (issue #167).
		// A step of the combo fills from its own start (#243).
		shape = g.blowShape
		if shape == nil {
			shape = act
		}
		colour = impact.WithShare(impact.Friendly, impact.FillShare(since-g.stepAt, g.blowHit-g.stepAt))
		pale = impact.PaleWidth(since - g.stepAt)
		yaw = g.blowYaw // the blow under way reaches the way it faced as it began
	} else if s, _ := g.fight.Aimed(); s != nil {
		shape, colour = s.Shape(), impact.WithShare(impact.Friendly, impact.AimFill)
	} else {
		return nil
	}
	out := g.coverAt([3]float64{g.eye[0], g.eye[1] - physics.EyeHeight, g.eye[2]}, yaw, shape, long)
	out.Colour, out.Pale = colour, pale
	return out
}

// coverAt gives the ground a blow reaches from feet facing yaw, with a
// weapon long blocks long: the squares of the ground round the feet
// (internal/footing).
func (g *game) coverAt(feet [3]float64, yaw float64, act *pose.Action, long float64) *impact.Shape {
	var middles []footing.Point
	for _, c := range combat.Cover(feet[0], feet[2], yaw, act, act.ReachWith(long), impact.Step) {
		middles = append(middles, footing.Point{c[0] + impact.Step/2, c[1] + impact.Step/2})
	}
	return g.squaresOn(feet, middles)
}

// spotAt gives where a placed skill lands (placedAt), on the top of the
// ground there near the feet's height, or at the feet's height.
func (g *game) spotAt(most float64) [3]float64 {
	x, z := g.placedAt(most)
	at, _ := footing.Put(g.valley, g.player.Pos, x, z)
	return at
}
