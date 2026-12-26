package main

import (
	_ "embed"
	"fmt"
	"image/color"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/flycam"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/server"
)

// The screens of Sparring (EMB-18, design/sparring/sparring_screens_v1.md
// on the design branch): the ring on the sand, "[T] Spar", "Ready to
// spar?", the teaching card, the wave banners, "Up you get!", the mark
// over a friend who is down, and the end screen. The server runs the run
// and says where it is (protocol 4); the game only shows it. See
// "Sparring" in docs/ui.md.

// The ring on the sand that marks where Sparring starts: 2.5 blocks round
// the middle of the grounds, a line 0.15 wide, gold at 70%.
const (
	sparRing      = 2.5
	sparRingWidth = 0.15
	sparRingSides = 96
	sparRingLift  = 0.03 // above the sand, so that it shows
)

// sparRingInk is the ring's colour: gold at 70%.
var sparRingInk = color.RGBA{ui.Gold.R, ui.Gold.G, ui.Gold.B, 0xB3}

// inRing says whether the player's feet are inside the ring, so that T
// opens "Ready to spar?". The ring is half a block inside what the server
// allows (proto.SparReach), so a step taken while the request is on its
// way does not matter.
func (g *game) inRing() bool {
	if g.at.realm != proto.Grounds || g.busy() || g.flying {
		return false
	}
	return math.Hypot(g.player.Pos[0]-proto.SparX, g.player.Pos[2]-proto.SparZ) <= sparRing
}

// ringTris gives the ring as triangles on the ground, (x, z) corners: a
// band from radius-width/2 to radius+width/2 round (cx, cz), in sides
// pieces.
func ringTris(cx, cz, radius, width float64, sides int) [][3][2]float64 {
	if sides < 3 || !(width > 0) || !(radius > width/2) {
		return nil
	}
	in, out := radius-width/2, radius+width/2
	at := func(r float64, i int) [2]float64 {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / float64(sides))
		return [2]float64{cx + r*cos, cz + r*sin}
	}
	tris := make([][3][2]float64, 0, 2*sides)
	for i := 0; i < sides; i++ {
		a, b, c, d := at(in, i), at(in, i+1), at(out, i+1), at(out, i)
		tris = append(tris, [3][2]float64{a, b, c}, [3][2]float64{a, c, d})
	}
	return tris
}

// drawRing draws the ring on the sand of the grounds. It must be called
// inside the 3D view, before the telegraphs: they lie over it. It writes
// no depth, so nothing drawn later is hidden by it.
func drawRing() {
	y := float32(server.GroundsStart[1] + sparRingLift)
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	for _, t := range ringTris(proto.SparX, proto.SparZ, sparRing, sparRingWidth, sparRingSides) {
		a := rl.NewVector3(float32(t[0][0]), y, float32(t[0][1]))
		b := rl.NewVector3(float32(t[1][0]), y, float32(t[1][1]))
		c := rl.NewVector3(float32(t[2][0]), y, float32(t[2][1]))
		rl.DrawTriangle3D(a, b, c, sparRingInk)
		rl.DrawTriangle3D(a, c, b, sparRingInk)
	}
	rl.DrawRenderBatchActive()
	rl.EnableDepthMask()
}

// sparModal is the Sparring screen that is open over the world, if any.
type sparModal int

const (
	modalNone  sparModal = iota
	modalReady           // "Ready to spar?"
	modalTeach           // the teaching card
	modalEnd             // "Sparring done!"
)

// sparUI is what the game keeps of Sparring between runs.
type sparUI struct {
	modal    sparModal
	openedAt float64 // when the screen opened, in this game's seconds
	// left is the run this player left. The server may still tell of it,
	// while others play on; the game shows it no more.
	left int
}

// open says whether a Sparring screen is open.
func (u *sparUI) open() bool { return u.modal != modalNone }

// The banners at the top of the screen, and when they show.
type bannerKind int

const (
	bannerNone  bannerKind = iota
	bannerWave             // "Wave N", with the wave's creatures
	bannerClear            // "Wave clear!"
	bannerWon              // "You did it!"
)

// banner is the banner showing, and when it began, in this game's
// seconds.
type banner struct {
	kind bannerKind
	wave int
	at   float64
}

// sparResult is what the server said the player earned in the run.
type sparResult struct {
	dodges, embers int
	got            bool
}

// Motion, from the screens spec, section 7 (in seconds). Reduced motion
// keeps the fades and drops the slides and the scaling.
const (
	sparFade    = 0.12 // a Sparring screen fades in
	bannerIn    = 0.24 // a banner slides in from 40 above while it fades in
	bannerHold  = 2.0
	bannerOut   = 0.2
	bannerRise  = 40
	clearDelay  = 0.4 // "Wave clear!" waits for the defeated creatures to fade
	plusTime    = 0.9 // "+1" rises 32 as it fades in over 80 ms; it fades out over the last 200 ms
	plusIn      = 0.08
	plusOut     = 0.2
	plusRise    = 32
	niceIn      = 0.12 // "Nice moves!"
	niceHold    = 1.2
	niceOut     = 0.2
	niceEvery   = 3    // clean dodges in a row
	upIn        = 0.12 // "Up you get!"
	upHold      = 1.5
	upOut       = 0.2
	emberStep   = 0.18 // the end screen's lit embers pop one after another
	emberPop    = 0.32
	emberSmall  = 0.6
	emberBig    = 1.15
	friendSeen  = 40.0 // blocks: past this a friend who is down has no mark
	maxSparWave = 8
)

// fadeShare gives how far a part that takes in seconds to come has come,
// age seconds after it began: 0 to 1.
func fadeShare(age, in float64) float32 {
	if !(in > 0) {
		return 1
	}
	return float32(max(0, min(age/in, 1)))
}

// bannerLook gives how a banner looks age seconds after it began: its
// opacity, and how far above its place it is. It slides in from 40 above
// with an ease-out, holds 2 seconds, and fades out where it is with an
// ease-in. With reduced motion (still) it only fades.
func bannerLook(age float64, still bool) (alpha, above float32) {
	switch {
	case age < 0 || age >= bannerIn+bannerHold+bannerOut:
		return 0, 0
	case age < bannerIn:
		t := age / bannerIn
		if !still {
			above = float32(bannerRise * (1 - easeOut(t)))
		}
		return float32(t), above
	case age < bannerIn+bannerHold:
		return 1, 0
	}
	t := (age - bannerIn - bannerHold) / bannerOut
	return float32(1 - t*t), 0
}

// holdLook gives the opacity of a part that fades in over in, holds, and
// fades out over out, all linear, age seconds after it began.
func holdLook(age, in, hold, out float64) float32 {
	switch {
	case age < 0 || age >= in+hold+out:
		return 0
	case age < in:
		return float32(age / in)
	case age < in+hold:
		return 1
	}
	return float32(1 - (age-in-hold)/out)
}

// plusLook gives the "+1" over the counter, age seconds after a clean
// dodge: its opacity and how far it has risen. With reduced motion it
// stands where it ends, and only fades.
func plusLook(age float64, still bool) (alpha, rise float32) {
	if age < 0 || age >= plusTime {
		return 0, 0
	}
	alpha = 1
	if age < plusIn {
		alpha = float32(age / plusIn)
	} else if age > plusTime-plusOut {
		alpha = float32((plusTime - age) / plusOut)
	}
	rise = plusRise
	if !still {
		rise = float32(plusRise * easeOut(age/plusTime))
	}
	return alpha, rise
}

// upLook gives the opacity of "Up you get!": it fades in over 120 ms when
// the player is downed, stays while they are down, and fades out over
// 200 ms once they are up, but not before it has held 1.5 seconds. down
// and up are when, in this game's seconds; up is 0 before they are up.
func upLook(now, down, up float64) float32 {
	age := now - down
	if age < 0 {
		return 0
	}
	alpha := fadeShare(age, upIn)
	if up > 0 {
		out := max(up, down+upIn+upHold)
		if now >= out {
			alpha = min(alpha, float32(max(0, 1-(now-out)/upOut)))
		}
	}
	return alpha
}

// emberLook gives how the i-th lit ember of the end screen looks, age
// seconds after they began to pop: its opacity and its scale. Each grows
// from 0.6 to 1.15 and settles at 1 over 320 ms, 180 ms after the one
// before. With reduced motion it only fades in.
func emberLook(age float64, i int, still bool) (alpha, scale float32) {
	t := (age - float64(i)*emberStep) / emberPop
	switch {
	case t <= 0:
		return 0, emberSmall
	case t >= 1:
		return 1, 1
	}
	alpha = float32(min(1, t*2))
	if still {
		return alpha, 1
	}
	if t < 0.6 {
		return alpha, float32(emberSmall + (emberBig-emberSmall)*easeOut(t/0.6))
	}
	u := (t - 0.6) / 0.4
	return alpha, float32(emberBig - (emberBig-1)*u*u*(3-2*u))
}

// restLook gives the opacity of the end screen's goal row and line: they
// fade in over 120 ms once the last of lit embers has landed.
func restLook(age float64, lit int) float32 {
	landed := 0.0
	if lit > 0 {
		landed = float64(lit-1)*emberStep + emberPop
	}
	return fadeShare(age-landed, sparFade)
}

// emberGoals gives the clean dodges for the second and the third ember:
// HearthKeeper's thresholds, 4 and 8 for three waves, 5 and 10 with the
// bonus wave (screens spec, section 6).
func emberGoals(waves int) [2]int {
	if waves >= 4 {
		return [2]int{5, 10}
	}
	return [2]int{4, 8}
}

// embersFor gives the embers for a run's clean dodges: 1 for finishing,
// and one more at each goal. The server's word (Embers) wins; this is for
// the moment before it comes.
func embersFor(dodges, waves int) int {
	g := emberGoals(waves)
	n := 1
	for _, need := range g {
		if dodges >= need {
			n++
		}
	}
	return n
}

// goalRow gives the end screen's goal row: the clean dodges the player has
// toward the next ember, and the number it needs. It shows only while the
// next ember is not earned.
func goalRow(dodges, embers, waves int) (have, need int, show bool) {
	if embers < 1 || embers >= 3 {
		return 0, 0, false
	}
	need = emberGoals(waves)[embers-1]
	return min(max(0, dodges), need), need, true
}

// endLine gives the end screen's line for the embers earned.
func endLine(embers int) string {
	switch {
	case embers >= 3:
		return "Amazing! All three embers!"
	case embers == 2:
		return "Great dodging!"
	}
	return "Well done, keeper!"
}

// waveFolk gives the creatures a wave's banner shows: design's pictures
// for one player (the run adds Sproutlings for more players).
func waveFolk(wave int) []int {
	switch wave {
	case 1:
		return []int{proto.Sproutling, proto.Sproutling}
	case 2:
		return []int{proto.Cinderhound}
	case 3:
		return []int{proto.Cinderhound, proto.Sproutling, proto.Sproutling}
	case 4:
		return []int{proto.Brambleback}
	}
	return nil
}

// --- What the server says ---

// sparHears takes one Sparring event. It reports whether it was one.
func (g *game) sparHears(e proto.Event) bool {
	switch e := e.(type) {
	case proto.SparState:
		g.sparState(e)
	case proto.PlayerHurt:
		g.sparHurt(e)
	case proto.Downed:
		g.sparDowned(e)
	case proto.Up:
		g.sparUp(e)
	case proto.Vitals:
		g.sparVitals(e)
	case proto.Dodged:
		g.sparDodged(e)
	case proto.Embers:
		if e.Who == me && g.spar != nil && e.Dodges >= 0 {
			g.spar.result = sparResult{dodges: e.Dodges, embers: max(1, min(e.Embers, 3)), got: true}
		}
	default:
		return false
	}
	return true
}

// sparReset forgets every run: the player is in another world. The
// server clock's offset is learnt again too (enters), as the protocol
// says.
func (g *game) sparReset() {
	g.spar = nil
	g.sparUI = sparUI{}
	g.duel = duelSeen{equal: g.duel.equal} // #635
}

// sparState takes where the run is.
func (g *game) sparState(e proto.SparState) {
	if e.Phase < proto.SparOff || e.Phase > proto.SparDone || e.Waves < 0 || e.Waves > maxSparWave ||
		e.Wave < 0 || e.Wave > e.Waves || !finite(e.From, e.Until) {
		return
	}
	u := &g.sparUI
	if e.Phase == proto.SparOff || e.Run <= 0 {
		g.sparEnds()
		return
	}
	if e.Run == u.left {
		return // the player left this run
	}
	// Another player can start a run while this player is reading the
	// Guide or one of the keeper menus. The run takes over the grounds, so
	// do not leave either over its telegraphs and controls.
	if g.at.menu {
		g.closeMenu()
	}
	newRun := g.spar == nil || g.spar.run != e.Run
	if newRun && g.rpg.open != rpgNone {
		g.closeRPG()
	}
	s := g.spar
	if newRun {
		s = &sparring{run: e.Run}
		g.spar = s
	}
	if u.modal == modalReady || u.modal == modalTeach || (u.modal == modalEnd && e.Phase != proto.SparDone) {
		g.sparClose() // a run began, or a new one did
	}
	s.phase, s.wave = e.Phase, e.Wave
	s.waves.total = e.Waves
	from := g.sclock.local(e.From)
	if e.Phase != proto.SparDone {
		s.waves.cleared, s.filling = max(0, e.Wave-1), false
	}
	switch e.Phase {
	case proto.SparBanner:
		s.show(bannerWave, e.Wave, from)
	case proto.SparClear:
		s.fillAt, s.fillTo, s.filling = from+clearDelay, e.Wave, true
		s.show(bannerClear, e.Wave, from+clearDelay)
	case proto.SparWon:
		s.fillAt, s.fillTo, s.filling = from, e.Waves, true
		s.show(bannerWon, e.Wave, from)
	case proto.SparDone:
		s.waves.cleared, s.filling = e.Waves, false
		if u.modal != modalEnd {
			g.sparShow(modalEnd)
			g.fight.PutAway()
		}
	}
}

// show starts a banner, unless the same one has already begun.
func (s *sparring) show(kind bannerKind, wave int, at float64) {
	if s.banner.kind == kind && s.banner.wave == wave {
		return
	}
	s.banner = banner{kind: kind, wave: wave, at: at}
}

// sparEnds takes the player out of a run that is over.
func (g *game) sparEnds() {
	g.spar = nil
	if g.sparUI.modal == modalEnd {
		g.sparClose()
	}
}

// sparHurt takes a creature's hit on a player.
func (g *game) sparHurt(e proto.PlayerHurt) {
	if !finite(e.At) {
		return
	}
	at := g.sclock.local(e.At)
	if e.Who != me {
		return
	}
	before := g.vitals.health
	g.vitals.health = max(0, min(e.Health, g.vitals.most))
	if g.vitals.health < before {
		g.vitals.loss.lose(before)
		g.vitals.loss.pass(max(0, g.now()-at))
	}
	if e.Harm > 0 {
		g.feel(impact.Creature) // the view shakes; the body does not hold
		g.vitals.takeHarm(e.Harm, g.now()-at)
	}
	if s := g.fightRun(); s != nil {
		s.streak = 0
	}
}

// sparDowned takes a player who is down.
func (g *game) sparDowned(e proto.Downed) {
	if !finite(e.At, e.UpAt) {
		return
	}
	at := g.sclock.local(e.At)
	s := g.fightRun()
	if s == nil {
		return
	}
	opens := 0.0
	if e.UpAt > 0 && g.inBubble() {
		opens = g.sclock.local(e.UpAt) // #609
	}
	if e.Who != me {
		if s.fallen == nil {
			s.fallen = map[int]*fall{}
		}
		s.fallen[e.Who] = &fall{down: at, opens: opens}
		return
	}
	s.downed, s.wasDowned, s.downAt, s.upAt, s.opens, s.streak = true, true, at, 0, opens, 0
	g.vitals.health = 0
	g.dropBlow() // the server gave the blow up as the player went down (#246)
	g.fight.PutAway()
	g.stepping.Stop()
}

// sparUp takes a player who is up again, where the server has put them.
func (g *game) sparUp(e proto.Up) {
	if !finite(e.Pos[0], e.Pos[1], e.Pos[2], e.Yaw, e.SafeUntil) {
		return
	}
	g.warped(e) // by a waystone (#633)
	if e.Who != me {
		if f := g.fightRun().fallenOf(e.Who); f != nil && !f.rising {
			f.up, f.rising = g.now(), true // the body gets up, then the entry goes
		}
		if o := g.others[e.Who]; o != nil {
			o.pos, o.yaw = e.Pos, e.Yaw
		}
		return
	}
	g.standUp(e.Pos, e.Yaw)
	g.vitals.health = max(0, min(e.Health, g.vitals.most))
	g.vitals.loss.mend(g.vitals.health)
	if s := g.fightRun(); s != nil {
		s.downed = false
		if s.wasDowned {
			s.upAt = g.now() // an Up with no Downed before it shows no "Up you get!"
		}
	}
}

// standUp moves the player's own body to where the server put it, facing
// yaw, as coming into a world does: the server has moved the player, and
// the body must not walk back.
func (g *game) standUp(pos [3]float64, yaw float64) {
	g.player = physics.Player{Pos: pos}
	g.from = eye(&g.player)
	g.to, g.eye = g.from, g.from
	pitch := g.cam.Pitch
	g.cam = flycam.Camera{X: float32(g.to[0]), Y: float32(g.to[1]), Z: float32(g.to[2])}
	sin, cos := math.Sincos(yaw)
	g.cam.LookAt(float32(g.to[0]+cos*8), float32(g.to[1]), float32(g.to[2]+sin*8))
	g.cam.Look(0, pitch-g.cam.Pitch)
	g.facing, g.turned, g.bodyAim = g.cam.Yaw, yaw, yaw
	g.reported, g.reportedYaw = pos, yaw
}

// sparVitals takes what a player's health is.
func (g *game) sparVitals(e proto.Vitals) {
	if e.Who != me || e.Most <= 0 || e.Most > 10000 {
		return
	}
	before := g.vitals.health
	g.potions.restHeals(before, e, g.now())
	g.vitals.most = e.Most
	g.vitals.health = max(0, min(e.Health, e.Most))
	if g.vitals.health < before {
		g.vitals.loss.lose(before)
	} else {
		g.vitals.loss.mend(g.vitals.health)
	}
}

// sparDodged takes a clean dodge.
func (g *game) sparDodged(e proto.Dodged) {
	if !finite(e.At) {
		return
	}
	at := g.sclock.local(e.At)
	s := g.fightRun()
	if e.Who != me || s == nil {
		return
	}
	s.dodges.add()
	s.dodges.since = max(0, g.now()-at)
	if e.Count > 0 {
		s.dodges.n = e.Count // the server counts
	}
	s.plusAt, s.plused = at, true
	if s.streak++; s.streak%niceEvery == 0 {
		s.niceAt, s.niced = at, true
	}
}

// downed says the player is down: the body does not move or strike.
func (g *game) downed() bool { s := g.fightRun(); return s != nil && s.downed }

// fightRun gives the run the player fights in, for going down and getting
// up: Sparring, a dungeon, a ward or a quest fight.
func (g *game) fightRun() *sparring {
	if g.spar != nil {
		return g.spar
	}
	if g.dungeon != nil {
		return &g.dungeon.body
	}
	if g.ward != nil {
		return &g.ward.body // a ward of the Keep (#443)
	}
	if g.quests.fight != nil {
		return g.quests.fight
	}
	return nil
}

// held gives the input the body takes: none, but the way it faces, while
// the player is down. The body stays where it fell until the server puts
// it on the ring's edge.
func (g *game) held(in physics.Input) physics.Input {
	if g.downed() || g.dueling() && g.duel.said.Phase == proto.DuelCounting {
		return physics.Input{Yaw: in.Yaw}
	}
	return in
}

// sparPass lets time pass for Sparring.
func (g *game) sparPass(dt float64) {
	if !(dt > 0) {
		return
	}
	g.duelPass() // #635
	s := g.fightRun()
	if s == nil {
		return
	}
	s.pass(dt)
	for who, f := range s.fallen {
		if f.rising && g.now() >= f.up+downOut {
			delete(s.fallen, who)
		}
	}
	if s.filling && g.now() >= s.fillAt {
		s.filling = false
		s.waves.fill(s.fillTo)
	}
}

// --- What the player does ---

// sparOpen opens "Ready to spar?".
func (g *game) sparOpen() {
	g.sparShow(modalReady)
	g.fight.PutAway()
}

// sparShow opens a Sparring screen and starts that screen's fade.
func (g *game) sparShow(modal sparModal) {
	// A run can finish while a keeper menu is open. Its result screen
	// takes over, just as a run beginning does.
	if g.rpg.open != rpgNone {
		g.closeRPG()
	}
	g.sparUI.modal, g.sparUI.openedAt = modal, g.now()
	// A server event can open the end screen after the menu fade has
	// already passed for this frame. End it here, at the screen's actual
	// opening, so the two menus are never drawn together.
	g.menu.closing = false
}

// sparClose closes the Sparring screen that is open. The click that
// closed it is not also a blow.
func (g *game) sparClose() {
	if g.sparUI.modal == modalNone {
		return
	}
	g.sparUI.modal = modalNone
	g.settle()
}

// sparStart asks the server to start a run. It judges the ring from where
// it last heard the player stands: tell it now.
func (g *game) sparStart() {
	aim := g.aimYaw()
	g.tell(proto.Moved{Pos: g.player.Pos, Yaw: g.turned, Aim: aim})
	g.reported, g.reportedYaw, g.reportedAim = g.player.Pos, g.turned, aim
	g.tell(proto.Spar{Act: proto.SparStart})
	g.sparClose()
}

// sparPrimary is the screen's main button, or Enter: Start, Go! or
// Again.
func (g *game) sparPrimary() {
	switch g.sparUI.modal {
	case modalReady:
		if !g.settings.SeenSparringCard {
			g.sparShow(modalTeach) // the first time, the card comes first
			return
		}
		g.sparStart()
	case modalTeach:
		g.seenCard()
		g.sparStart()
	case modalEnd:
		g.tell(proto.Spar{Act: proto.SparAgain}) // the screen closes when the new run begins
	}
}

// sparBack is "Back to hearth", or Esc.
func (g *game) sparBack() {
	switch g.sparUI.modal {
	case modalReady:
		g.sparClose()
	case modalTeach:
		g.sparShow(modalReady)
	case modalEnd:
		g.sparLeave()
	}
}

// sparLeave takes the player out of the run: "Back to hearth" on the end
// screen, or "Leave sparring" in the game menu. The player stays where
// they are, in the grounds.
func (g *game) sparLeave() {
	if g.dueling() {
		g.tell(proto.DuelAct{Act: proto.DuelLeave}) // #635
		return
	}
	if g.spar == nil {
		return
	}
	g.tell(proto.Spar{Act: proto.SparLeave})
	g.sparUI.left = g.spar.run
	g.sparEnds()
	g.sparClose()
}

// seenCard keeps that the player has seen the teaching card: later starts
// go straight to wave 1, and "How to play" opens it.
func (g *game) seenCard() {
	if g.settings.SeenSparringCard {
		return
	}
	g.settings.SeenSparringCard = true
	if err := saveSettings(g.keepAt, g.settings); err != nil {
		glog.Printf("could not keep the settings: %v", err)
	}
}

// --- Drawing ---

// The pictures of the Sparring screens, made by design (EMB-17 and EMB-18,
// design/sparring/src on the design branch): original art for Emberkeep.
var (
	//go:embed art/sparring_teach_1.png
	teach1PNG []byte
	//go:embed art/sparring_teach_2.png
	teach2PNG []byte
	//go:embed art/sparring_teach_3.png
	teach3PNG []byte
	//go:embed art/portrait_sproutling.png
	sproutlingPNG []byte
	//go:embed art/portrait_cinderhound.png
	cinderhoundPNG []byte
	//go:embed art/portrait_brambleback.png
	bramblebackPNG []byte
	//go:embed art/ember_lit.png
	emberLitPNG []byte
	//go:embed art/ember_unlit.png
	emberUnlitPNG []byte
	//go:embed art/stars.png
	starsPNG []byte
	//go:embed art/swords.png
	swordsPNG []byte
)

// sparArt holds the pictures, once the window is open.
type sparArt struct {
	teach                [3]rl.Texture2D
	folk                 map[int]rl.Texture2D // portraits, by kind
	lit, unlit, stars, x rl.Texture2D
	twists               map[string]rl.Texture2D // of the Twists and Echoes shown so far, by path (twistpane.go)
}

// loadSparArt loads the pictures. The window must be open.
func loadSparArt() sparArt {
	load := func(b []byte) rl.Texture2D {
		img := rl.LoadImageFromMemory(".png", b, int32(len(b)))
		t := rl.LoadTextureFromImage(img)
		rl.UnloadImage(img)
		rl.GenTextureMipmaps(&t)
		rl.SetTextureFilter(t, rl.FilterTrilinear)
		return t
	}
	return sparArt{
		teach:  [3]rl.Texture2D{load(teach1PNG), load(teach2PNG), load(teach3PNG)},
		folk:   map[int]rl.Texture2D{proto.Sproutling: load(sproutlingPNG), proto.Cinderhound: load(cinderhoundPNG), proto.Brambleback: load(bramblebackPNG)},
		twists: map[string]rl.Texture2D{},
		lit:    load(emberLitPNG), unlit: load(emberUnlitPNG), stars: load(starsPNG), x: load(swordsPNG),
	}
}

// unload gives back what loadSparArt took.
func (a sparArt) unload() {
	for _, t := range a.teach {
		rl.UnloadTexture(t)
	}
	for _, t := range a.folk {
		rl.UnloadTexture(t)
	}
	for _, t := range a.twists {
		rl.UnloadTexture(t)
	}
	for _, t := range []rl.Texture2D{a.lit, a.unlit, a.stars, a.x} {
		rl.UnloadTexture(t)
	}
}

// picture draws a picture in a box, in design units, at an opacity.
func (s *scene) picture(t rl.Texture2D, r ui.Rect, tint color.RGBA) {
	if t.ID == 0 {
		return
	}
	sc := s.hud.Scale()
	src := rl.NewRectangle(0, 0, float32(t.Width), float32(t.Height))
	rl.DrawTexturePro(t, src, rl.NewRectangle(r.X*sc, r.Y*sc, r.W*sc, r.H*sc), rl.Vector2{}, 0, tint)
}

// frame0 gives where the 1280 by 720 design frame starts on the screen:
// the screens are laid out in it, and it is centred.
func frame0(w, h float32) (x, y float32) { return (w - ui.RefWidth) / 2, (h - ui.RefHeight) / 2 }

// at moves a box of the design frame onto the screen.
func at(r ui.Rect, x, y float32) ui.Rect { return ui.Rect{X: r.X + x, Y: r.Y + y, W: r.W, H: r.H} }

// readyPlan is where the parts of "Ready to spar?" go in the design frame.
type readyPlan struct {
	panel, start, back, how ui.Rect
	titleY, folkY           float32 // the middle of the title; the top of the portraits
	folkX                   [3]float32
}

// planReady lays out "Ready to spar?": the first time, or later, with "How
// to play" (screens spec, section 1).
func planReady(later bool) readyPlan {
	p := readyPlan{
		panel:  ui.Rect{X: 380, Y: 200, W: 520, H: 304},
		start:  ui.Rect{X: 500, Y: 356, W: 280, H: 64},
		back:   ui.Rect{X: 530, Y: 432, W: 220, H: 48},
		titleY: 240, folkY: 276, folkX: [3]float32{560, 616, 672},
	}
	if later {
		p.panel = ui.Rect{X: 380, Y: 160, W: 520, H: 392}
		p.titleY = 224
		p.start.Y, p.back.Y = 324, 400
		p.how = ui.Rect{X: 560, Y: 456, W: 160, H: 48}
	}
	return p
}

// The teaching card (screens spec, section 2).
var (
	teachPanel = ui.Rect{X: 96, Y: 96, W: 1088, H: 520}
	teachGo    = ui.Rect{X: 520, Y: 520, W: 240, H: 64}
	teachX     = [3]float32{128, 480, 832}
	teachWords = [3]string{"Step out of orange!", "Hit after it attacks!", "Roll to safety!"}
)

const (
	teachY, teachW, teachH = 128, 320, 220
	teachCaption           = 380 // the middle of the captions
)

// The end screen (screens spec, section 5).
var (
	endPanel = ui.Rect{X: 360, Y: 112, W: 560, H: 500}
	endAgain = ui.Rect{X: 500, Y: 464, W: 280, H: 64}
	endBack  = ui.Rect{X: 530, Y: 540, W: 220, H: 48}
	endX     = [3]float32{472, 592, 712}
)

const (
	endTitle, endEmberY, endEmber = 164, 204, 96
	endTotalY, endGoalY, endLineY = 340, 372, 432
)

// bannerWidth gives a banner's width for a text width: 24 padding each
// side, then icons 40 across, 8 apart, and 16 before the title, then a
// tag 12 after the title.
func bannerWidth(icons int, text, tag float32) float32 {
	w := 2*24 + text
	if icons > 0 {
		w += float32(icons)*40 + float32(icons-1)*8 + 16
	}
	if tag > 0 {
		w += 12 + tag
	}
	return w
}

// The banner and the other parts of the run, in the design frame.
const (
	bannerTop, bannerTall = 72, 64
	bannerTitle           = ui.Size(40)
	tagWide, tagTall      = 75, 28
	upTop, upTall, upPad  = 236, 96, 40
	upSize                = ui.Size(56)
	niceSize              = ui.Size(24)
)

// fadedBy gives a colour at a share of its opacity.
func fadedBy(c color.RGBA, share float32) color.RGBA {
	c.A = uint8(float32(c.A)*max(0, min(share, 1)) + 0.5)
	return c
}

// drawSparOver draws what Sparring shows over the world during a run: the
// marks over friends who are down, the banner and "Up you get!".
func (s *scene) drawSparOver(g *game, cam *flycam.Camera) {
	s.drawDuel(g, cam) // #635
	sp := g.spar
	if sp == nil {
		return
	}
	now, still := g.now(), g.settings.ReducedMotion
	s.drawFallen(g, cam)
	s.drawBanner(sp, now, still)
	if sp.wasDowned {
		s.drawUpYouGet(upLook(now, sp.downAt, sp.upAt))
	}
}

// drawBanner draws the banner showing, if any.
func (s *scene) drawBanner(sp *sparring, now float64, still bool) {
	b := sp.banner
	if b.kind == bannerNone {
		return
	}
	alpha, above := bannerLook(now-b.at, still)
	if alpha <= 0 {
		return
	}
	k := s.hud
	var (
		title string
		ink   = ui.Cream
		icons []rl.Texture2D
		tag   string
	)
	switch b.kind {
	case bannerWave:
		title, ink = fmt.Sprintf("Wave %d", b.wave), ui.Gold
		for _, kind := range waveFolk(b.wave) {
			icons = append(icons, s.sparArt.folk[kind])
		}
		if b.wave == 4 && sp.waves.total >= 4 {
			tag = "Bonus!"
		}
	case bannerClear:
		title, icons = "Wave clear!", []rl.Texture2D{s.sparArt.stars}
	case bannerWon:
		title, icons = "You did it!", []rl.Texture2D{s.sparArt.lit}
	}
	tw := k.Measure(title, bannerTitle, ui.Strong)
	tagW := float32(0)
	if tag != "" {
		tagW = tagWide
	}
	w := bannerWidth(len(icons), tw, tagW)
	r := ui.Rect{X: (k.W() - w) / 2, Y: bannerTop - above, W: w, H: bannerTall}
	if _, y := frame0(k.W(), k.H()); y < 0 {
		r.Y += y // a short window: keep the banner near the top
	}
	k.Box(r, fadedBy(ui.Panel, alpha), fadedBy(ui.Border, alpha), ui.BorderWidth)
	x := r.X + 24
	white := fadedBy(ui.White, alpha)
	for _, t := range icons {
		s.picture(t, ui.Rect{X: x, Y: r.Y + (bannerTall-40)/2, W: 40, H: 40}, white)
		x += 40 + 8
	}
	if len(icons) > 0 {
		x += 16 - 8
	}
	k.Label(x, r.Y+(bannerTall-float32(bannerTitle))/2, title, bannerTitle, ui.Strong, fadedBy(ink, alpha))
	if tag != "" {
		t := ui.Rect{X: x + tw + 12, Y: r.Y + (bannerTall-tagTall)/2, W: tagWide, H: tagTall}
		k.Box(t, fadedBy(ui.Copper, alpha), fadedBy(ui.Copper, alpha), ui.BorderWidth)
		k.LabelIn(t, tag, ui.Heading, ui.Strong, fadedBy(ui.TextOnLight, alpha))
	}
}

// drawUpYouGet draws "Up you get!" for the player who is down, at an
// opacity. There is no scrim: the player sees themselves get up.
func (s *scene) drawUpYouGet(alpha float32) {
	if alpha <= 0 {
		return
	}
	k := s.hud
	const words = "Up you get!"
	w := k.Measure(words, upSize, ui.Strong) + 2*upPad
	_, y := frame0(k.W(), k.H())
	r := ui.Rect{X: (k.W() - w) / 2, Y: y + upTop, W: w, H: upTall}
	k.Box(r, fadedBy(ui.Panel, alpha), fadedBy(ui.Gold, alpha), ui.SelectWidth)
	k.LabelIn(r, words, upSize, ui.Strong, fadedBy(ui.Cream, alpha))
}

// sparLens is the camera the world was drawn with, for marks over it.
func sparLens(cam *flycam.Camera) rl.Camera3D {
	fx, fy, fz := cam.Forward()
	return rl.Camera3D{
		Position:   rl.NewVector3(cam.X, cam.Y, cam.Z),
		Target:     rl.NewVector3(cam.X+fx, cam.Y+fy, cam.Z+fz),
		Up:         rl.NewVector3(0, 1, 0),
		Fovy:       fieldOfView,
		Projection: rl.CameraPerspective,
	}
}

// fallenMark says whether a mark over a point shows, from the camera: it
// is in front, and no further than friendSeen. The mark keeps one size at
// every distance.
func fallenMark(cam *flycam.Camera, p [3]float64) bool {
	fx, fy, fz := cam.Forward()
	dx, dy, dz := p[0]-float64(cam.X), p[1]-float64(cam.Y), p[2]-float64(cam.Z)
	return dx*float64(fx)+dy*float64(fy)+dz*float64(fz) > 0 && math.Sqrt(dx*dx+dy*dy+dz*dz) <= friendSeen
}

// drawFallen draws, over each friend who is down, a cream heart and their
// name (screens spec, section 4.6). The friend's own "Up you get!" is
// theirs alone.
func (s *scene) drawFallen(g *game, cam *flycam.Camera) {
	run := g.fightRun()
	if run == nil || len(run.fallen) == 0 {
		return
	}
	k := s.hud
	lens := sparLens(cam)
	for who, f := range run.fallen {
		o := g.others[who]
		if o == nil || f.rising {
			continue // the mark goes as soon as the friend is up
		}
		top := [3]float64{o.shown[0], o.shown[1] + physics.Height + 0.5, o.shown[2]}
		if !fallenMark(cam, top) {
			continue
		}
		p := rl.GetWorldToScreen(rl.NewVector3(float32(top[0]), float32(top[1]), float32(top[2])), lens)
		x, y := p.X/k.Scale(), p.Y/k.Scale()
		const heart, gap, name = 32, 8, ui.Size(18)
		box := ui.Rect{X: x - heart/2, Y: y - heart - gap - float32(name), W: heart, H: heart}
		drawHeartIn(k.Scale(), box, ui.Ground, ui.Cream)
		words := o.name
		if words == "" {
			words = "Keeper"
		}
		k.Outline(x-k.Measure(words, name, ui.Strong)/2, box.Y+heart+gap, words, name, ui.Strong, ui.Cream, 2)
	}
}

// drawPlus draws the "+1" and "Nice moves!" over the clean-dodge counter,
// whose box is pill (at its rest size).
func (s *scene) drawPlus(sp *sparring, pill ui.Rect, now float64, still bool) {
	k := s.hud
	if sp.plused {
		if alpha, rise := plusLook(now-sp.plusAt, still); alpha > 0 {
			y := pill.Y - 70 + plusRise - rise
			sc := k.Scale()
			rollGlyph(rl.NewRectangle((pill.X+16)*sc, y*sc, 28*sc, 28*sc), fadedBy(ui.Gold, alpha))
			k.Outline(pill.X+48, y, "+1", 28, ui.Strong, fadedBy(ui.Gold, alpha), ui.OutlineWidth)
		}
	}
	if sp.niced {
		if alpha := holdLook(now-sp.niceAt, niceIn, niceHold, niceOut); alpha > 0 {
			const words = "Nice moves!"
			w := k.Measure(words, niceSize, ui.Strong) + 40
			r := ui.Rect{X: min(pill.X+40-w/2, k.W()-hudMargin-w), Y: pill.Y - 112 - 20, W: w, H: 40}
			k.Box(r, fadedBy(ui.Panel, alpha), fadedBy(ui.Gold, alpha), ui.BorderWidth)
			k.LabelIn(r, words, niceSize, ui.Strong, fadedBy(ui.Gold, alpha))
		}
	}
}

// sparShown gives how far the open Sparring screen has faded in.
func (g *game) sparShown() float32 {
	return fadeShare(g.now()-g.sparUI.openedAt, sparFade)
}

// drawSparModal draws the Sparring screen that is open, over a scrim, and
// does what its buttons ask.
func (s *scene) drawSparModal(g *game) {
	k := s.hud
	k.Fill(ui.Scrim)
	x, y := frame0(k.W(), k.H())
	switch g.sparUI.modal {
	case modalReady:
		later := g.settings.SeenSparringCard
		p := planReady(later)
		k.Panel(at(p.panel, x, y))
		s.title(x+ui.RefWidth/2, y+p.titleY, "Ready to spar?")
		for i, kind := range []int{proto.Sproutling, proto.Cinderhound, proto.Brambleback} {
			s.picture(s.sparArt.folk[kind], ui.Rect{X: x + p.folkX[i], Y: y + p.folkY, W: 48, H: 48}, ui.White)
		}
		swords := func(box ui.Rect, ink color.RGBA) { s.picture(s.sparArt.x, box, ui.White) }
		if k.ButtonArt(at(p.start, x, y), "Start", 24, ui.Primary, true, 48, swords) {
			g.sparPrimary()
		}
		if k.Button(at(p.back, x, y), "Back to hearth", ui.Quiet, true) {
			g.sparBack()
		}
		if later && k.TextButton(at(p.how, x, y), "How to play", ui.Heading, true) {
			g.sparShow(modalTeach)
		}
	case modalTeach:
		k.Panel(at(teachPanel, x, y))
		for i, px := range teachX {
			r := ui.Rect{X: x + px, Y: y + teachY, W: teachW, H: teachH}
			s.picture(s.sparArt.teach[i], r, ui.White)
			k.Box(r, color.RGBA{}, ui.Border, ui.BorderWidth)
			k.Dot(r.X+22, y+150, 32, ui.CapFill, ui.Gold, ui.SelectWidth)
			digit := fmt.Sprint(i + 1)
			k.Label(r.X+22-k.Measure(digit, ui.Heading, ui.Strong)/2, y+150-float32(ui.Heading)/2, digit, ui.Heading, ui.Strong, ui.Gold)
			words := teachWords[i]
			k.Label(r.X+teachW/2-k.Measure(words, 28, ui.Strong)/2, y+teachCaption-14, words, 28, ui.Strong, ui.Text)
		}
		if k.ButtonArt(at(teachGo, x, y), "Go!", 28, ui.Primary, true, 0, nil) {
			g.sparPrimary()
		}
	case modalEnd:
		s.drawEnd(g, x, y)
	}
}

// title draws a Sparring title, 40 gold, centred on a point.
func (s *scene) title(cx, cy float32, words string) {
	k := s.hud
	k.Label(cx-k.Measure(words, bannerTitle, ui.Display)/2, cy-float32(bannerTitle)/2, words, bannerTitle, ui.Display, ui.Gold)
}

// drawEnd draws "Sparring done!": the embers, the clean dodges, the goal
// for the next ember, a line, Again and Back to hearth.
func (s *scene) drawEnd(g *game, x, y float32) {
	k := s.hud
	sp := g.spar
	dodges, waves := 0, 3
	if sp != nil {
		dodges, waves = sp.dodges.n, max(3, sp.waves.total)
	}
	embers := embersFor(dodges, waves)
	if sp != nil && sp.result.got {
		dodges, embers = sp.result.dodges, sp.result.embers
	}
	still := g.settings.ReducedMotion
	age := g.now() - g.sparUI.openedAt - sparFade
	k.Panel(at(endPanel, x, y))
	s.title(x+ui.RefWidth/2, y+endTitle, "Sparring done!")
	for i, ex := range endX {
		r := ui.Rect{X: x + ex, Y: y + endEmberY, W: endEmber, H: endEmber}
		if i >= embers {
			s.picture(s.sparArt.unlit, r, ui.White)
			continue
		}
		alpha, scale := emberLook(age, i, still)
		grow := endEmber * (scale - 1) / 2
		s.picture(s.sparArt.lit, ui.Rect{X: r.X - grow, Y: r.Y - grow, W: r.W + 2*grow, H: r.H + 2*grow}, fadedBy(ui.White, alpha))
	}
	// The clean dodges: the roll arrow and the number, centred together.
	n := fmt.Sprint(dodges)
	nw := k.Measure(n, 36, ui.Strong)
	tx := x + ui.RefWidth/2 - (40+10+nw)/2
	sc := k.Scale()
	rollGlyph(rl.NewRectangle(tx*sc, (y+endTotalY-20)*sc, 40*sc, 40*sc), ui.Gold)
	k.Label(tx+50, y+endTotalY-18, n, 36, ui.Strong, ui.Text)
	rest := restLook(age, embers)
	if still {
		rest = fadeShare(age, sparFade)
	}
	if have, need, show := goalRow(dodges, embers, waves); show && rest > 0 {
		words := fmt.Sprintf("%d / %d", have, need)
		w := float32(need)*28 - 4 + 12 + k.Measure(words, 24, ui.Strong)
		gx := x + ui.RefWidth/2 - w/2
		for i := 0; i < need; i++ {
			ink := ui.TextDim
			if i < have {
				ink = ui.Gold
			}
			rollGlyph(rl.NewRectangle((gx+float32(i)*28)*sc, (y+endGoalY)*sc, 24*sc, 24*sc), fadedBy(ink, rest))
		}
		k.Label(gx+float32(need)*28-4+12, y+endGoalY, words, 24, ui.Strong, fadedBy(ui.Text, rest))
	}
	line := endLine(embers)
	k.Label(x+ui.RefWidth/2-k.Measure(line, 28, ui.Strong)/2, y+endLineY-14, line, 28, ui.Strong, fadedBy(ui.Cream, rest))
	if k.ButtonArt(at(endAgain, x, y), "Again", 24, ui.Primary, true, 0, nil) {
		g.sparPrimary()
	}
	if k.Button(at(endBack, x, y), "Back to hearth", ui.Quiet, true) {
		g.sparBack()
	}
}

// --- Pictures ---

// sparScreen is the -spar-screen flag, and sparAt -spar-at: the picture
// shows a Sparring screen, sparAt seconds after it began.
var (
	sparScreen string
	sparAt     float64
)

// sparScreens are the screens -spar-screen shows, and how long after its
// event each is settled: a banner held, the embers landed.
var sparScreens = map[string]float64{
	"ready": 1, "ready-later": 1, "teach": 1,
	"wave1": 1, "wave2": 1, "wave3": 1, "wave4": 1, "clear": 1.4, "won": 1,
	"dodge": 0.09, "hurt": 0.1, "up": 0.5, "friend": 0.5,
	"end1": 2, "end2": 2, "end3": 2,
	"duel-page": 0.5, "duel-asked": 0.5, "duel-count": 0.5, "duel-fight": 0.2, "duel-out": 0.2, "duel-over": 0.5,
}

const sparScreenNames = "ready, ready-later, teach, wave1 to wave4, clear, won, dodge, hurt, up, friend, end1, end2, end3, or duel-page, duel-asked, duel-count, duel-fight, duel-out or duel-over"

// showSpar puts the game in a Sparring screen as the server's events
// would, then lets at seconds pass (a negative at: until it is settled).
func showSpar(g *game, name string, at float64) {
	if at < 0 {
		at = sparScreens[name]
	}
	// The game's clock is held still at t0 and moved only here, so the
	// picture is of the moment asked for. The events below, stamped t0,
	// set the server clock's offset to 0.
	const t0 = 100.0 // server seconds
	clock := t0
	g.wall = func() float64 { return clock }
	g.sclock = serverClock{} // learnt again on the new clock
	pass := func(dt float64) {
		clock += dt
		g.sparPass(dt)
		g.vitals.pass(dt)
	}
	state := func(phase, wave, waves int) {
		g.hear([]proto.Event{proto.SparState{Run: 1, Phase: phase, Wave: wave, Waves: waves, From: t0}})
	}
	switch name {
	case "ready", "ready-later", "teach":
		g.settings.SeenSparringCard = name == "ready-later"
		g.sparOpen()
		if name == "teach" {
			g.sparPrimary()
		}
	case "wave1", "wave2", "wave3":
		state(proto.SparBanner, int(name[4]-'0'), 3)
	case "wave4":
		state(proto.SparBanner, 4, 4)
	case "clear":
		state(proto.SparClear, 1, 3)
	case "won":
		state(proto.SparWon, 3, 3)
	case "dodge":
		state(proto.SparFight, 2, 3)
		for n := 1; n <= niceEvery; n++ {
			g.hear([]proto.Event{proto.Dodged{Who: me, ID: 7, Count: n, At: t0}})
		}
	case "hurt":
		// Two hits close together: their harm stands apart (#168 item 2).
		state(proto.SparFight, 2, 3)
		g.hear([]proto.Event{proto.PlayerHurt{Who: me, By: 7, Harm: 12, Health: 88, At: t0}})
		pass(0.45)
		g.hear([]proto.Event{proto.PlayerHurt{Who: me, By: 8, Harm: 8, Health: 80, At: t0 + 0.45}})
	case "up":
		state(proto.SparFight, 2, 3)
		g.hear([]proto.Event{proto.PlayerHurt{Who: me, By: 7, Harm: 12, Health: 0, At: t0}, proto.Downed{Who: me, At: t0, UpAt: t0 + 3}})
	case "friend":
		state(proto.SparFight, 3, 3)
		sin, cos := math.Sincos(g.turned)
		p := [3]float64{g.player.Pos[0] + cos*6, g.player.Pos[1], g.player.Pos[2] + sin*6}
		g.hear([]proto.Event{proto.Player{Who: me + 1, Name: "Keeper", Pos: p, Yaw: g.turned + math.Pi}})
		g.hear([]proto.Event{proto.Downed{Who: me + 1, At: t0, UpAt: t0 + 3}})
	case "duel-page", "duel-asked", "duel-count", "duel-fight", "duel-out", "duel-over":
		showDuel(g, name, func(e ...proto.Event) { g.hear(e) }, t0) // #635
	case "end1", "end2", "end3":
		dodges := map[string]int{"end1": 2, "end2": 6, "end3": 9}[name]
		state(proto.SparFight, 3, 3)
		for n := 1; n <= dodges; n++ {
			g.hear([]proto.Event{proto.Dodged{Who: me, ID: 7, Count: n, At: t0}})
		}
		pass(1) // the counter's pop is over
		g.hear([]proto.Event{proto.Embers{Who: me, Dodges: dodges, Embers: embersFor(dodges, 3)}})
		state(proto.SparDone, 3, 3)
	}
	pass(at)
}
