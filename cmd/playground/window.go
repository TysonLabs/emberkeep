package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"slices"
	"strings"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/datadir"
	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// The window shows one character moving on the stage. The mouse turns the
// camera round it, the keys change the character, the movement, the speed
// and the light, and a character made in a voxel editor is read again when
// its files change.

const (
	windowW, windowH = 1100, 800
	slowShare        = 0.25     // of full speed, in slow motion
	stepTime         = 1.0 / 60 // one step with the movement stopped
	lookEvery        = 0.3      // seconds between looks at the models folder
	dataNoteTime     = 3.0      // seconds the window says the -data folder was read
	snapAfter        = 20       // frames drawn before -snap saves the picture

	turnPerPoint = 0.4   // degrees the camera turns for a point the mouse moves
	risePerPoint = 0.004 // how much higher it goes
	zoomPerNotch = 0.9   // how much nearer one notch of the wheel brings it
)

// camera is where the window's camera stands: how far round the character,
// how far above the middle of what it looks at, as a share of its distance,
// and how near, as a share of the distance that shows the whole part. dist,
// when it is not 0, is the straight-line distance in blocks instead
// (-cam yaw,pitch,dist).
type camera struct {
	angle, rise, zoom float64
	dist              float64
}

// How far the mouse and -cam may move the camera.
const (
	minZoom = 0.05
	minDist = 0.5 // blocks
	maxDist = 200
)

// minRise and maxRise are the vertical limits of -cam and the mouse.
var (
	minRise = math.Tan(minPitch * math.Pi / 180)
	maxRise = math.Tan(maxPitch * math.Pi / 180)
)

var homeCamera = camera{angle: 40, rise: 0.18, zoom: 1.15}

// moved gives the camera after the mouse is dragged and the wheel turned.
func (c camera) moved(dx, dy, wheel float64) camera {
	c.angle -= dx * turnPerPoint
	for c.angle < 0 {
		c.angle += 360
	}
	for c.angle >= 360 {
		c.angle -= 360
	}
	c.rise = max(minRise, min(maxRise, c.rise+dy*risePerPoint))
	near := &c.zoom
	if c.dist > 0 {
		near = &c.dist
	}
	for ; wheel >= 1; wheel-- {
		*near *= zoomPerNotch
	}
	for ; wheel <= -1; wheel++ {
		*near /= zoomPerNotch
	}
	c.zoom = max(minZoom, min(4, c.zoom))
	if c.dist > 0 {
		c.dist = max(minDist, min(maxDist, c.dist))
	}
	return c
}

type viewer struct {
	dir   string
	asked bool

	models []figure.Model
	names  []string
	model  int
	items  []*figure.Item
	hold   int    // the place of the item held, ownItems or noItems
	chosen string // the name the player chose, retained while its files are broken

	motions []string
	motion  int
	anim    pose.Animator // the character as it is shown now
	clip    *clip         // a character's movement laid out in time
	clock   float64       // seconds into the movement
	nudge   int           // a step asked for while stopped: 1 on, -1 back
	// landed is the clock of the playing frame that crossed the hit, or
	// 0: HIT shows while the clock is still there, however it got moved.
	landed float64
	// beast moves the chosen model when it is a creature: its Kind is nil
	// while a character is shown. rest is the time since its last bite.
	beast  creature.Animator
	rest   float64
	stance rig.Stance

	paused, slow bool
	sun          float32
	part         int
	cam          camera
	bones        int  // the skeleton drawn over the character: 0 none, 1 bones, 2 with names
	feet         bool // the planted feet and how far they slide are drawn (-feet, J)
	onion        onion
	cmp          comparing // the compare view (-compare, -compare-data)
	// curveDrag is the easing graph's handle being dragged (#202): 1 the
	// first, 2 the second, 0 none; curveKey is the key it is of.
	curveDrag, curveKey int
	curveBefore         *snapshot
	scrubbing           bool // the time bar is being dragged
	posed               posing
	fx                  preview        // how a hit is shown
	mo                  moment         // the moment shown, with the hit's look and feel
	frames              *impact.Frames // the pictures of the puffs, for the preview
	pictures            string         // the folder Ctrl+P saves the window's picture in
	takePicture         bool           // Ctrl+P was pressed: save this frame's picture
	review              reviewing      // the note being made (F9)
	eyeAway             float64        // blocks from the eye to what it looks at, as last drawn
	copied              float32        // seconds the panel still says the joints were copied
	panelHeld           bool           // the mouse was pressed on the joints' panel and is still down

	watch   watcher
	looked  float64 // seconds since the last look at the folder
	trouble string  // what the last read of the folder reported

	ed     editor // the clip editor
	tune   tuning // the effect settings' panel
	view   int    // third person, first person, or both side by side (V)
	noHelp bool   // the keys are hidden (F1); first person starts so
	fp     firstPerson
	side   figure.Canvas // the third-person view, beside the first
	// telegraph shows a creature's bite as the game's ground telegraph
	// (-telegraph), in place of the red mark of its reach.
	telegraph bool
	// counts shows the effect counts overlay (X, -counts).
	counts bool

	dataTrouble string  // a mistake in the -data folder, until it is mended
	dataNote    float64 // seconds the window still says the -data folder was read
}

// startCounts opens the window with the effect counts overlay (-counts).
var startCounts bool

// devData is the folder -data names, or nil.
var devData *datadir.Dir

// load reads the characters, again if they were read before, and keeps the
// same one chosen.
func (v *viewer) load() {
	held, hold := v.held(), v.hold
	figure.Unload(v.models)
	var said bytes.Buffer
	// The creatures come after the characters, and are chosen as they are.
	v.models = append(figure.Load(v.dir, v.asked, io.MultiWriter(os.Stderr, &said)), figure.LoadCreatures()...)
	var err error
	if v.models, err = addExternal(v.models); err != nil {
		fmt.Fprintln(io.MultiWriter(os.Stderr, &said), "playground:", err)
	}
	if err := wearLook(v.models); err != nil {
		fmt.Fprintln(&said, "playground:", err)
	}
	if err := wearHands(v.models); err != nil {
		fmt.Fprintln(&said, "playground:", err)
	}
	v.trouble = strings.TrimSpace(said.String())
	v.names = v.names[:0]
	for i := range v.models {
		v.names = append(v.names, v.models[i].Name)
	}
	v.items = withStarters(figure.Items(v.models))
	if hold >= 0 { // the same item again, by its name, or the character's own
		v.restoreHold(held, hold)
	}
	v.keepChoice()
	v.follow()
}

// follow is called when the chosen model may have changed. A character and
// a creature each have their own movements: going from one to the other
// keeps the movement when both have it, and starts it afresh.
func (v *viewer) follow() {
	m := &v.models[v.model]
	if m.Kind != nil {
		v.fx.on = false // a creature has no hit preview yet
	}
	if m.Kind == v.beast.Kind && len(v.motions) > 0 {
		if m.Kind == nil { // the same movement and time, on this body
			v.clip = newClipWith(pose.Motions[v.motions[v.motion]], m.Body, v.bladed(v.fx))
			v.show(v.clip.at(v.clock))
		}
		return
	}
	name := "stand"
	if v.motion >= 0 && v.motion < len(v.motions) {
		name = v.motions[v.motion]
	}
	v.motions = pose.MotionNames()
	if m.Kind != nil {
		v.motions = beastMotions(m.Kind)
	}
	v.motion = 0
	for _, want := range []string{"stand", name} { // the last found wins
		for i, n := range v.motions {
			if n == want {
				v.motion = i
			}
		}
	}
	v.start()
}

// keepChoice finds the character the player chose after a reload. The
// chosen name is kept when a broken character is temporarily left out, so
// it can be selected again when its files are fixed.
func (v *viewer) keepChoice() {
	wanted := v.chosen
	v.model = keep(wanted, v.names, v.model)
	found := false
	for _, name := range v.names {
		found = found || name == wanted
	}
	// With no load error, a missing name was removed or renamed rather than
	// temporarily rejected. Adopt the valid fallback instead of waiting for
	// a name that will not return.
	if wanted == "" || (!found && v.trouble == "") {
		v.chosen = v.names[v.model]
	}
}

// held names what the character holds, when it is a chosen item.
func (v *viewer) held() string {
	if v.hold >= 0 && v.hold < len(v.items) {
		return v.items[v.hold].Name
	}
	return ""
}

// chooseHold applies the command-line choice to the items now loaded.
func (v *viewer) chooseHold(asked string) error {
	names := make([]string, len(v.items))
	for i, it := range v.items {
		names[i] = it.Name
	}
	hold, err := pickItem(asked, names, "-hold")
	if err != nil {
		return err
	}
	v.hold = hold
	return nil
}

// restoreHold finds a chosen item after a reload. The old place wins when
// names are duplicated, as it does for the chosen character.
func (v *viewer) restoreHold(name string, was int) {
	names := make([]string, len(v.items))
	found := false
	for i, it := range v.items {
		names[i] = it.Name
		found = found || it.Name == name
	}
	v.hold = ownItems
	if found {
		v.hold = keep(name, names, was)
	}
}

// nextHold moves to the next thing a character can hold. A creature has
// no hands, so the choice is left alone while one is shown.
func (v *viewer) nextHold() {
	if v.models[v.model].Kind != nil {
		return
	}
	// Its own, then each item, then empty hands, and round again.
	switch {
	case v.hold == noItems:
		v.hold = ownItems
	case v.hold+1 >= len(v.items):
		v.hold = noItems
	default:
		v.hold++
	}
}

// start begins the chosen movement from its lead.
func (v *viewer) start() {
	v.clock, v.rest = 0, 0
	v.beast = creature.Animator{}
	if k := v.models[v.model].Kind; k != nil {
		v.beast.Kind = k
		if spinning {
			v.beast = *heldMoment(k, v.motions[v.motion])
			return
		}
		if v.beastClip() != nil {
			v.showBeast() // a clip is laid out in time, as a person's movement is
			return
		}
		m := creature.Motions[v.motions[v.motion]]
		v.beast.Settle(m)
		if m.Attack {
			v.beast.StartAttack() // at once, as a character's action is
		}
		return
	}
	// The clip begins an action at its start, so the window (and
	// especially a -snap) does not open on an idle body.
	v.clip = newClipWith(pose.Motions[v.motions[v.motion]], v.models[v.model].Body, v.bladed(v.fx))
	v.show(v.clip.at(0))
}

// turn moves a choice on by one, round the end.
func turn(at, by, n int) int { return ((at+by)%n + n) % n }

// keys acts on the keys and the mouse for one frame.
func (v *viewer) keys() {
	if modDown() && rl.IsKeyPressed(rl.KeyP) {
		v.takePicture = true // in every mode, typing a number too
		return
	}
	if v.review.open {
		v.noteKeys() // every letter goes to the note
		return
	}
	if v.posed.typing {
		v.typeKeys() // every key goes to the number until it is entered
		return
	}
	if v.tune.typing {
		v.tuneKeys()
		return
	}
	if rl.IsKeyPressed(rl.KeyF9) || (!modDown() && rl.IsKeyPressed(rl.KeySlash)) {
		v.askNote()
		return
	}
	v.editKeys()
	mod := modDown()
	if !mod && rl.IsKeyPressed(rl.KeyP) {
		v.tune.on = false // posing and tuning share the right of the window
		v.togglePose()
	}
	if !mod && rl.IsKeyPressed(rl.KeyT) {
		v.toggleTune()
	}
	if !mod && rl.IsKeyPressed(rl.KeyV) && v.beast.Kind == nil {
		v.view = (v.view + 1) % viewCount
		v.noHelp = v.view != thirdView // the keys would lie over the arms
	}
	if rl.IsKeyPressed(rl.KeyF1) {
		v.noHelp = !v.noHelp
	}
	if !mod && rl.IsKeyPressed(rl.KeyO) {
		v.fp.overlay = !v.fp.overlay
	}
	if rl.IsKeyPressed(rl.KeyE) && v.beast.Kind != nil {
		// A creature's hit is previewed as the game's ground telegraph.
		v.telegraph = !v.telegraph && v.beast.Kind.Attack != nil
	} else if rl.IsKeyPressed(rl.KeyE) {
		fx := v.fx
		fx.on = !fx.on
		v.preview(fx)
		if !fx.on {
			v.tune.on = false
		}
	}
	if rl.IsKeyPressed(rl.KeyG) && v.fx.on {
		fx := v.fx
		fx.block = grounds[(slices.Index(grounds, fx.block)+1)%len(grounds)]
		v.preview(fx)
	}
	if !mod && rl.IsKeyPressed(rl.KeyQ) && v.fx.on {
		// The effects quality: High, Low, Off and round again. The hit
		// is laid out again, so what is in the air is thrown again.
		impact.SetQuality(impact.Quality((int(impact.CurrentQuality()) + 1) % 3)) // High, Low, Off
		v.preview(v.fx)
	}
	if !mod && rl.IsKeyPressed(rl.KeyX) && v.fx.on {
		v.counts = !v.counts
	}
	if rl.IsKeyPressed(rl.KeyM) && (v.fx.on || v.view != thirdView) { // reduced motion changes the hit and first person
		fx := v.fx
		fx.reduced = !fx.reduced
		v.preview(fx)
	}
	if v.tune.on {
		v.tuneKeys() // the arrows choose and change a setting
	} else if v.posed.on {
		v.poseKeys() // the arrows choose and turn a joint
	} else {
		if by := btoi(rl.IsKeyPressed(rl.KeyRight)) - btoi(rl.IsKeyPressed(rl.KeyLeft)); by != 0 {
			spinning = false
			v.model = turn(v.model, by, len(v.models))
			v.chosen = v.names[v.model]
			v.follow()
		}
		if by := btoi(rl.IsKeyPressed(rl.KeyDown)) - btoi(rl.IsKeyPressed(rl.KeyUp)); by != 0 {
			spinning = false
			v.motion = turn(v.motion, by, len(v.motions))
			v.start()
		}
	}
	if rl.IsKeyPressed(rl.KeySpace) {
		v.paused = !v.paused
	}
	if v.paused && (rl.IsKeyPressed(rl.KeyPeriod) || rl.IsKeyPressedRepeat(rl.KeyPeriod)) {
		v.nudge = 1
	}
	if v.paused && (rl.IsKeyPressed(rl.KeyComma) || rl.IsKeyPressedRepeat(rl.KeyComma)) {
		v.nudge = -1
	}
	if v.timed() {
		switch {
		case rl.IsKeyPressed(rl.KeyRightBracket):
			v.jump(v.nextMark(v.clock, false))
		case rl.IsKeyPressed(rl.KeyLeftBracket):
			v.jump(v.nextMark(v.clock, true))
		case !mod && rl.IsKeyPressed(rl.KeyH):
			v.jumpToHit()
		case rl.IsKeyPressed(rl.KeyHome):
			v.restart()
		}
	}
	for i, angle := range presetAngles {
		if !mod && rl.IsKeyPressed(int32(rl.KeyOne+i)) {
			v.cam.angle = angle
		}
	}
	if rl.IsKeyPressed(rl.KeyB) {
		v.bones = (v.bones + 1) % 3
	}
	if !mod && rl.IsKeyPressed(rl.KeyJ) {
		v.feet = !v.feet
	}
	// The aim of the upper body's twist (#235): A and D move it 15° left
	// and right, and turn it on.
	if !mod && !v.posed.on && v.beast.Kind == nil && (rl.IsKeyPressed(rl.KeyA) || rl.IsKeyPressed(rl.KeyD)) {
		fx := v.fx
		fx.aim, fx.aimOn = moveAim(fx.aim, rl.IsKeyPressed(rl.KeyD)), true
		v.preview(fx)
	}
	if !mod && rl.IsKeyPressed(rl.KeyN) {
		if rl.IsKeyDown(rl.KeyLeftShift) || rl.IsKeyDown(rl.KeyRightShift) {
			v.setOnionRange()
		} else {
			v.onion.mode = (v.onion.mode + 1) % onionModes
		}
	}
	if !mod && rl.IsKeyPressed(rl.KeyS) {
		v.slow = !v.slow
	}
	if !mod && rl.IsKeyPressed(rl.KeyK) { // painted voxels: off, light, strong
		figure.Paint(map[float32]float32{0: 0.6, 0.6: 1, 1: 0}[figure.PaintOn])
	}
	if rl.IsKeyPressed(rl.KeyL) {
		v.sun = 1 - v.sun
	}
	if rl.IsKeyPressed(rl.KeyW) {
		v.nextHold()
	}
	if !mod && rl.IsKeyPressed(rl.KeyF) {
		v.part = turn(v.part, 1, len(focusNames))
	}
	if (rl.IsKeyDown(rl.KeyLeftShift) || rl.IsKeyDown(rl.KeyRightShift)) && rl.IsKeyPressed(rl.KeyC) {
		v.toggleCompare()
	} else if rl.IsKeyPressed(rl.KeyC) {
		v.cam = homeCamera
	}
	if rl.IsKeyPressed(rl.KeyR) {
		v.load()
		v.watch.loaded = stamp(v.dir)
	}
	v.scrub()
	onHandle := v.curveMouse()
	poseWheel := v.panelMouse()
	wheelUsed := v.tuneMouse() || poseWheel
	var dx, dy float64
	if rl.IsMouseButtonDown(rl.MouseButtonLeft) && !v.scrubbing && !v.panelHeld && !onHandle {
		d := rl.GetMouseDelta()
		dx, dy = float64(d.X), float64(d.Y)
	}
	wheel := float64(rl.GetMouseWheelMove())
	if wheelUsed {
		wheel = 0
	}
	v.cam = v.cam.moved(dx, dy, wheel)
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

// advance moves the movement on by the time of one frame, or by the step
// asked for while it is stopped.
func (v *viewer) advance(dt float64) {
	dt = min(dt, 0.1) // a long stall does not throw the body about
	if v.slow {
		dt *= slowShare
	}
	nudge := v.nudge
	v.nudge = 0
	if v.paused {
		dt = 0
	}
	if spinning && v.beast.Kind != nil {
		if nudge != 0 {
			dt = float64(nudge) * stepTime
		}
		v.clock = max(0, v.clock+dt)
		return
	}
	if v.beast.Kind != nil && v.beastClip() != nil {
		switch {
		case nudge != 0:
			v.clock = stepFromIn(v.beastNextMark, v.clock, nudge < 0)
		case dt > 0:
			v.clock += dt
		default:
			return
		}
		v.showBeast()
		return
	}
	if v.beast.Kind != nil {
		if nudge > 0 {
			dt = stepTime // a creature's gait steps on, but not back
		}
		if dt > 0 {
			v.rest = v.beast.Play(creature.Motions[v.motions[v.motion]], v.rest, dt)
			v.clock += dt
		}
		return
	}
	switch {
	case nudge != 0:
		v.clock = v.clip.stepFrom(v.clock, nudge < 0)
	case dt > 0:
		from := v.clock
		v.clock += dt
		if v.clip.hitBetween(from, v.clock) {
			v.landed = v.clock
		}
	default:
		return
	}
	v.show(v.clip.at(v.clock))
}

// phase names the part of the playing the clock is in, and whether to
// show HIT: at the hit itself, or on the playing frame that crossed it.
func (v *viewer) phase() (phase string, hit bool) {
	if v.beast.Kind != nil {
		phase, hit = v.beastPhase()
	} else {
		phase, hit = v.clip.phaseAt(v.clock)
	}
	return phase, hit || (v.landed == v.clock && v.clock > 0)
}

// show makes a moment of the time line the one on the screen.
func (v *viewer) show(mo moment) {
	v.mo, v.anim = mo, mo.anim
}

// restart plays from the start and resets everything shown there,
// including the hit preview rather than only the body's animator.
func (v *viewer) restart() {
	v.clock, v.paused = 0, false
	v.showNow()
}

// showNow shows the moment the clock is at, of a person's movement or a
// creature's clip.
func (v *viewer) showNow() {
	if v.beast.Kind != nil {
		v.showBeast()
		return
	}
	v.show(v.clip.at(v.clock))
}

// nextMark gives the first mark after a time, or before it when back is
// set, of a person's movement or a creature's clip.
func (v *viewer) nextMark(t float64, back bool) float64 {
	if v.beast.Kind != nil {
		return v.beastNextMark(t, back)
	}
	return v.clip.nextMark(t, back)
}

// preview changes how a hit is shown, and lays the movement out again
// with it, at the same time.
func (v *viewer) preview(fx preview) {
	if v.beast.Kind != nil {
		v.showBeast() // its clip may have been read again
		return
	}
	v.fx = fx
	impact.SetReducedMotion(fx.reduced)
	if v.clip != nil && v.beast.Kind == nil {
		v.clip = newClipWith(v.clip.m, v.clip.body, v.bladed(fx))
		v.show(v.clip.at(v.clock))
	}
}

// jump stops the movement at a time.
func (v *viewer) jump(t float64) {
	if v.beast.Kind != nil && v.beastClip() != nil {
		v.clock, v.paused = max(0, t), true
		v.showBeast()
		return
	}
	if v.beast.Kind != nil {
		v.clock, v.paused = max(0, t), true
		v.beast.At(creature.Motions[v.motions[v.motion]], v.clock)
		return
	}
	v.clock, v.paused = max(0, t), true
	v.show(v.clip.at(v.clock))
}

// jumpToHit stops the movement at the moment its hit lands, in this
// playing, or in the next when this one's hit has passed.
func (v *viewer) jumpToHit() {
	if c := v.beastClip(); c != nil {
		if c.Area == nil {
			return
		}
		start, into := beastCycle(c, v.clock)
		if into > c.Hit+nearly {
			start += beastPeriod(c)
		}
		v.jump(start + c.Hit)
		return
	}
	if v.beast.Kind != nil {
		return
	}
	a := v.clip.m.Act
	if a == nil || !a.ShowsHit() {
		return
	}
	start, into := v.clip.cycle(v.clock)
	if into > a.HitTime()+nearly && v.clip.period > 0 {
		start += v.clip.length()
	}
	v.jump(start + a.HitTime())
}

// look reads the models folder again when its files have changed and
// settled.
func (v *viewer) look(dt float64) {
	v.dataNote = max(0, v.dataNote-dt)
	v.ed.noteFor = max(0, v.ed.noteFor-dt)
	if devData != nil && !v.ed.changed() { // unsaved edits are not read over
		read, err := devData.Poll(dt)
		switch {
		case err != nil:
			v.dataTrouble = "data files not read, still playing the last good ones: " + err.Error()
			for _, line := range strictjson.Lines(err) {
				fmt.Fprintln(os.Stderr, "playground:", line)
			}
		case read:
			v.dataTrouble, v.dataNote = "", dataNoteTime
			v.dataReloaded()
		}
	}
	if v.looked += dt; v.looked < lookEvery {
		return
	}
	v.looked = 0
	if v.watch.settled(stamp(v.dir)) {
		v.load()
	}
	if outside != nil {
		outside.look(v)
	}
}

// dataReloaded lays the movement out again after the data files changed.
// A creature's set of clips may itself have changed, so refresh its
// movements too. Keep the current movement and time when it still exists;
// if it was removed, stand instead of continuing to show the stale clip.
func (v *viewer) dataReloaded() {
	// A grabbed curve handle may still hold an undo snapshot of the Action
	// that the reload just replaced. End that uncommitted drag before a
	// later mouse move can edit the new Action with the stale snapshot.
	v.curveDrag, v.curveBefore = 0, nil
	if v.beast.Kind == nil {
		v.personReloaded()
		return
	}
	name := "stand"
	if v.motion >= 0 && v.motion < len(v.motions) {
		name = v.motions[v.motion]
	}
	v.motions = beastMotions(v.beast.Kind)
	v.motion = slices.Index(v.motions, name)
	if v.motion < 0 {
		v.motion = slices.Index(v.motions, "stand")
		if v.posed.on && v.posed.kind != nil {
			v.posed.on = false
			v.paused = v.posed.paused
		}
		v.start()
		return
	}
	if v.beastClip() != nil {
		v.showBeast()
		if v.posed.on && v.posed.kind == v.beast.Kind {
			// Rebase the panel on the clip just read, preserving only the
			// joints the designer has actually set by hand.
			vals, at := slices.Clone(v.posed.vals), slices.Clone(v.posed.valsAt)
			paused := v.posed.paused
			v.posed.startBeast(v.beast.Kind, v.beast.Values(nil), v.describe())
			v.posed.paused = paused
			for i := range v.posed.vals {
				if i < len(vals) && i < len(at) && vals[i] != at[i] {
					v.posed.vals[i] = vals[i]
				}
			}
			v.ed.posedAt = v.clock
		}
	}
}

// personReloaded lays a person's movement out again after the data files
// changed. A clip file added or taken away adds or takes away a new
// movement, so the movements are listed again. The current movement keeps
// its time when it is still there; if it was taken away, the body stands.
func (v *viewer) personReloaded() {
	refreshComposedMotions()
	name := "stand"
	if v.motion >= 0 && v.motion < len(v.motions) {
		name = v.motions[v.motion]
	}
	v.motions = pose.MotionNames()
	v.motion = slices.Index(v.motions, name)
	if v.motion < 0 {
		v.motion = slices.Index(v.motions, "stand")
		if v.posed.on {
			v.posed.on = false
			v.paused = v.posed.paused
		}
		v.start()
		return
	}
	if v.clip != nil {
		v.clip.m = pose.Motions[name] // a new movement's clip may now loop, or hit
	}
	v.preview(v.fx)
}

// words draws what is chosen, the keys, and any trouble with the files.

func (v *viewer) words() {
	m := &v.models[v.model]
	speed := "full speed"
	switch {
	case v.paused:
		speed = "stopped"
	case v.slow:
		speed = "slow motion"
	}
	light := "sun"
	if v.sun == 0 {
		light = "shade"
	}
	holding := "its own items"
	switch {
	case v.hold == noItems:
		holding = "empty hands"
	case v.hold >= 0:
		holding = "holding " + v.held()
	}
	part := focusNames[v.part]
	if m.Kind != nil { // a creature is looked at whole, and holds nothing
		part, holding = "body", "a creature"
	}
	lines := []string{
		fmt.Sprintf("%d of %d: %s, %s", v.model+1, len(v.models), m.Name, m.Note),
		fmt.Sprintf("%s   %s   %s   %s   %s", v.motions[v.motion], speed, light, part, holding),
	}
	if v.fx.aimOn && m.Kind == nil {
		lines = append(lines, fmt.Sprintf("aim %+.0f°", v.fx.aim*180/math.Pi))
	}
	if v.onion.mode != onionOff && (m.Kind == nil || v.beastClip() != nil) {
		lines[1] += "   " + onionNames[v.onion.mode]
		if v.onion.mode == onionPath && m.Kind == nil {
			lines[1] += v.onionRangeWords()
		}
	}
	if v.cmp.on && m.Kind == nil {
		lines[1] += "   compare: " + [2]string{"side by side", "overlaid"}[v.cmp.mode]
	}
	for i, l := range lines {
		rl.DrawText(l, 12, int32(10+i*24), 20, ink)
	}
	if w := v.onion.edge.words(); w != "" && v.onion.mode == onionPath && v.view != firstView && m.Kind == nil {
		c := ink
		if v.onion.edge.over() {
			c = edgeOverDark
		}
		rl.DrawText(w, 12, int32(10+len(lines)*24), 20, c)
	}
	h := int32(rl.GetScreenHeight()) - barBelow - 14
	x := int32(12)
	columns := helpColumns
	if v.posed.on {
		columns[1] = poseHelp
	}
	if v.tune.on {
		columns[1] = tuneHelp
	}
	if v.noHelp {
		columns = [2][]string{{"F1  the keys"}, nil}
	}
	for _, help := range columns {
		wide := int32(0)
		for i, l := range help {
			rl.DrawText(l, x, h-int32((len(help)-i)*20), 16, ink)
			wide = max(wide, rl.MeasureText(l, 16))
		}
		x += wide + 32
	}
	top := int32(66)
	if v.dataNote > 0 {
		rl.DrawText("data read again from "+devData.Path(), 12, top, 16, ink)
		top += 20
	}
	if trouble := strings.TrimSpace(v.dataTrouble + "\n" + v.trouble); trouble != "" {
		said := strings.Split(strings.ReplaceAll(trouble, "; ", "\n"), "\n")
		if len(said) > 5 {
			said = append(said[:5], fmt.Sprintf("and %d more", len(said)-5))
		}
		for i, l := range said {
			if len(l) > 120 {
				l = l[:120] + "..."
			}
			rl.DrawText(l, 12, top+int32(i*20), 16, warn)
		}
	}
}

// helpColumns are the keys, shown at the bottom left in two columns.
var helpColumns = [2][]string{{
	"left, right  character or creature",
	"up, down  movement",
	"S  slow motion",
	"L  sun or shade",
	"F  part to look at",
	"W  what it holds",
	"drag  turn the camera",
	"wheel  nearer and further",
	"1 2 3 4  front, three-quarter, side, back",
	"C  camera back to the start",
	"R  read the models again",
}, {
	"space  stop and go",
	"Home  play from the start",
	".  ,  a frame on, a frame back (stopped)",
	"]  [  the next mark, the mark before",
	"H  the frame the hit lands",
	"drag the bar  go to a time",
	"B  skeleton, then with names",
	"J  the planted feet and how far they slide",
	"A  D  move the aim 15° left, right",
	"N  onion skin: keys, paths, off",
	"Shift C  compare side by side, overlaid",
	"Shift N  paths from here, to here, all",
	"P  pose by hand",
	"Ctrl P  save a picture",
	"F9 or /  a note on this moment, with its picture",
	"T  tune the effects",
	"E  the hit as the game shows it (a creature: its telegraph)",
	"G  the ground, with E",
	"M  reduced motion, with E",
	"Q  effects quality: high, low, off, with E",
	"X  effect counts against their caps, with E",
	"V  first person, side by side, third",
	"O  the safe areas, in first person",
}}

// tuneHelp takes the place of the second column while tuning the effects.
var tuneHelp = []string{
	"up, down  the setting (wheel chooses)",
	"page up, page down  the group before, after",
	"left, right  change it (shift finer, ctrl ten times)",
	"drag a slider  set it",
	"enter  type a value (a colour as #RRGGBB)",
	"backspace  put it back (shift: every setting)",
	"space, H, ] [  play, the hit, the marks",
	"G  the ground;  M  reduced motion",
	"ctrl Z, ctrl Y  undo, redo;  ctrl S  save to -data",
	"T  close the settings",
}

// poseHelp takes the place of the second column while posing.
var poseHelp = []string{
	"up, down  the joint",
	"left, right  turn it (shift finer, ctrl ten)",
	"drag a slider  set it",
	"enter  type a value",
	"backspace  put it back (shift: every joint)",
	"cmd C or ctrl C  copy the joints as a table",
	"K  key the pose here (in an action or a creature's clip)",
	"U  leave the joint to the movement, in the key here",
	"delete  delete the key here",
	"I  the easing from the key before (the graph shows it)",
	"alt left, right  move the key here (shift 1 ms)",
	"ctrl H, 1, 2, 3  hit, wind-up end, strike end, end here",
	"ctrl F  upper or whole body",
	"ctrl Z, ctrl Y  undo, redo;  ctrl S  save to -data",
	"P  back to the movement",
}

// show opens the window and runs it until it is closed. snap, when not
// empty, saves a picture of the window to that file and ends.
// windowExtras are the window's options from #220: the paths' range and
// the checks file.
type windowExtras struct {
	compare compareOptions // -compare, -compare-data, -compare-mode
	span    onionRange
	anim    bool   // the movement is named as -anim names it
	check   string // -check: write the checks to this file, draw nothing, and end
	// vfxSheet takes -vfx-sheet's pictures: every ability effect, in
	// third and first person (abilityfx.go).
	vfxSheet bool
}

func show(dir string, asked bool, model, motion, part, item, hold string, sun float32, snap string, snapAt []string, pictures, notes string, skeleton, feet, tune bool, view int, overlay bool, onion int, fx preview, showTelegraph bool, cam *camera, frames frameOptions, extra windowExtras) error {
	if item != "" {
		return errors.New("-item makes a sheet: say where to save it with -out")
	}
	rl.SetTraceLogLevel(rl.LogWarning)
	flags := uint32(rl.FlagMsaa4xHint | rl.FlagVsyncHint | rl.FlagWindowResizable)
	if extra.check != "" {
		flags = rl.FlagWindowHidden // the checks draw nothing
	}
	rl.SetConfigFlags(flags)
	rl.InitWindow(windowW, windowH, "Emberkeep playground")
	defer rl.CloseWindow()
	if !rl.IsWindowReady() {
		return errors.New("could not open a window")
	}
	puffs, err := impact.LoadFrames()
	if err != nil {
		return err
	}
	defer puffs.Unload()
	v := &viewer{dir: dir, asked: asked, sun: sun, cam: homeCamera, hold: ownItems, fx: fx, frames: &puffs, pictures: pictures, review: reviewing{dir: notes}, counts: startCounts}
	if skeleton {
		v.bones = 2
	}
	v.feet = feet
	v.view, v.fp.overlay, v.onion.mode, v.onion.span = view, overlay, onion, extra.span
	// The keys' help would lie over the arms in first person, and over the
	// character in a picture taken for review (#220); F1 shows it.
	v.noHelp = view != thirdView || snap != "" || len(snapAt) > 0
	v.load()
	defer func() { figure.Unload(v.models) }()
	defer v.endNote()
	if _, _, err := handsSource(v.models); err != nil {
		return err
	}
	if err := v.chooseHold(hold); err != nil {
		return err
	}
	which, err := pickModel(model, v.names)
	if err != nil {
		return err
	}
	if spinning && v.models[which].Kind == nil {
		return fmt.Errorf("-anim %s turns a creature, and %s is a character", turntable, v.names[which])
	}
	if kind := v.models[which].Kind; extra.anim || isExternal(kind) {
		resolve := resolveAnim
		if spinning {
			resolve = resolvePose
		}
		if motion, err = resolve(kind, v.names[which], motion); err != nil {
			return err
		}
	}
	v.model = which
	v.chosen = v.names[which]
	if err := checkCreatureOptions(v.models[which].Kind, part, v.hold, fx.on); err != nil {
		return err
	}
	if showTelegraph {
		if err := checkTelegraph(v.models[which].Kind, motion); err != nil {
			return err
		}
		v.telegraph = true
		v.cam.rise = telegraphRise
	}
	if cam != nil {
		v.cam = *cam // -cam, over the telegraph's height too
	}
	v.follow() // the movements are those of what was chosen
	v.motion = -1
	for i, name := range v.motions {
		if name == motion {
			v.motion = i
		}
	}
	if v.motion < 0 {
		return fmt.Errorf("there is no movement called %q; the movements are %s", motion, strings.Join(v.motions, ", "))
	}
	v.part = -1
	for i, name := range focusNames {
		if name == part {
			v.part = i
		}
	}
	if v.part < 0 {
		_, err := focusOn(part, pose.Standard)
		return err
	}
	v.start()
	if tune {
		v.toggleTune()
		if tuneGroup != "" {
			row, ok := firstOfGroup(tuneRows(ptr(tunedNow())), tuneGroup)
			if !ok {
				return fmt.Errorf("-tune-group %q: no group of settings starts with it", tuneGroup)
			}
			v.tune.row, v.tune.top = row, row
		}
	}
	if err := v.startCompare(extra.compare); err != nil {
		return err
	}
	defer v.unloadCompare()
	if extra.check != "" {
		return v.writeCheck(extra.check, snapAt, float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight()))
	}
	shots, err := v.snapShots(snapAt)
	if err != nil {
		return err
	}
	title := v.shotTitleFor(snapAt)
	if extra.vfxSheet {
		shots, title = vfxSheetShots(), vfxSheetTitle()
	}
	// -frames-out pictures every frame, as -snap -at pictures its moments,
	// and saves each as it is taken.
	var saving *frameWriter
	if frames.dir != "" {
		slow := max(1, frames.slow)
		if shots, err = v.frameShots(frames.fps * slow); err != nil {
			return err
		}
		length, _ := v.frameSpan()
		// Slowed, the same frames play over a longer time.
		if saving, err = newFrameWriter(frames.dir, len(shots), frames.fps, length*float64(slow)); err != nil {
			return err
		}
		v.noHelp = true
	}
	auto := snap != "" || saving != nil // driven by the program, not the keys
	var pics []*rl.Image
	defer func() {
		for _, p := range pics {
			rl.UnloadImage(p)
		}
	}()
	v.watch.loaded = stamp(dir)
	v.watch.last = v.watch.loaded

	st, err := newStage()
	if err != nil {
		return err
	}
	defer st.unload()
	var carved *carvedGround
	if fx.carved.on {
		src, err := checkCarved(fx.carved, v.models[which].Kind, motion)
		if err != nil {
			return err
		}
		if carved, err = newCarvedGround(fx.carved, src, fx.block, fx.seed); err != nil {
			return err
		}
		defer carved.unload()
	}
	defer v.fp.world.Unload()
	defer v.fp.arms.Unload()
	defer v.side.Unload()
	for frame := 0; !rl.WindowShouldClose(); frame++ {
		dt := float64(rl.GetFrameTime())
		if auto {
			dt = stepTime // the same picture every time
			taken := len(pics)
			if saving != nil {
				taken = saving.next
			}
			if taken < len(shots) && shotJump(frame, taken) {
				v.jumpForShot(shots[taken], frame)
			}
		} else {
			v.keys()
			v.look(dt)
		}
		v.advance(dt)
		v.followClock()

		rl.BeginDrawing()
		rl.ClearBackground(sky)
		if err := v.drawScenes(st, carved, frame); err != nil {
			rl.EndDrawing()
			return err
		}
		if saving == nil || frames.labels {
			v.drawPanel()
			v.drawCurve()
			v.drawTune()
			v.words()
			v.readout()
			v.drawEventList()
			v.drawCounts()
			v.drawBar()
			v.drawNote()
		}
		v.drawWarnings() // in every picture too, -frames-out's included
		rl.EndDrawing()

		if v.takePicture {
			v.takePicture = false
			if path, err := v.savePicture(); err != nil {
				v.ed.say(err.Error(), true)
			} else {
				v.ed.say("saved the picture "+path, false)
			}
		}
		if v.review.due {
			if err := v.takeNote(time.Now()); err != nil {
				v.ed.say(err.Error(), true)
			}
		}
		if saving != nil {
			if shotTake(frame, saving.next) {
				img := rl.LoadImageFromScreen()
				if img == nil || img.Width == 0 {
					return errors.New("could not read the window's picture")
				}
				// The colours raylib gives are its own memory: copied and
				// freed at once, as a long export takes thousands.
				cols := rl.LoadImageColors(img)
				frame := rgbaFrom(cols, int(img.Width), int(img.Height))
				rl.UnloadImageColors(cols)
				rl.UnloadImage(img)
				err := saving.add(frame)
				if err != nil {
					return err
				}
				if saving.next == len(shots) {
					if err := saving.finish(); err != nil {
						return err
					}
					slowed := ""
					if frames.slow > 1 {
						slowed = fmt.Sprintf(", %d times slower", frames.slow)
					}
					fmt.Printf("%s: %d frames at %d a second%s, %s, %s\n", frames.dir, len(shots), frames.fps, slowed, gifName, makeVideo(frames.dir, len(shots), frames.fps))
					return nil
				}
			}
			continue
		}
		if len(shots) > 0 {
			if shotTake(frame, len(pics)) {
				img := rl.LoadImageFromScreen()
				if img == nil || img.Width == 0 {
					return errors.New("could not read the window's picture")
				}
				pics = append(pics, img)
				if len(pics) == len(shots) {
					return saveShots(snap, title, shots, pics)
				}
			}
			continue
		}
		if snap != "" && frame >= snapAfter {
			img := rl.LoadImageFromScreen()
			if img == nil || img.Width == 0 {
				return errors.New("could not read the window's picture")
			}
			saved := rl.ExportImage(*img, snap)
			rl.UnloadImage(img)
			if !saved {
				return fmt.Errorf("could not save the picture to %s", snap)
			}
			return nil
		}
	}
	if auto {
		return errors.New("the window closed before the pictures were taken")
	}
	return nil
}

// bladed gives a preview that reads the swing's tip and trail from the
// weapon the character chosen holds (#204).
func (v *viewer) bladed(fx preview) preview {
	fx.blade = nil
	if v.model >= 0 && v.model < len(v.models) {
		m := &v.models[v.model]
		main, _ := hands(m, v.items, v.hold)
		fx.blade = bladeOf(m, main)
	}
	return fx
}

// drawWorld draws the character and its world, as the view shows them,
// into a part of the window: the whole of it, or one side of a compare
// view (#220). A ghost is drawn at half strength over what is there.
func (v *viewer) drawWorld(st *stage, carved *carvedGround, frame int, region rl.Rectangle, ghost bool) error {
	m := &v.models[v.model]
	who := &figure.Figure{Model: m, Sun: v.sun}
	var f focus
	var err error
	var act *pose.Action // what it is in the middle of, and for how long
	var since float64
	if m.Kind != nil {
		f = creatureFocus(m.Kind, v.motions[v.motion], float64(rl.GetScreenWidth())/float64(max(1, rl.GetScreenHeight())))
		var lift float64
		v.stance, lift = v.beast.Stance(v.stance)
		who.Stance, who.Lift, who.X, who.Z, who.Squash = v.stance, lift, float32(v.beast.Shift()), float32(v.beast.Side()), float32(v.beast.Squash())
		if spinning {
			who.Yaw = float32(math.Mod(v.clock, turnTime) / turnTime * 2 * math.Pi)
		}
		if v.posed.on && v.posed.kind == m.Kind {
			var shift, side, squash float64
			v.stance, lift, shift, side, squash = v.beast.Posed(v.posed.valsAt, v.posed.vals, v.stance)
			who.Stance, who.Lift, who.X, who.Z, who.Squash = v.stance, lift, float32(shift), float32(side), float32(squash)
		}
		if !spinning {
			act, _, since = v.beast.Attacking()
		}
	} else {
		f, err = focusOn(focusNames[v.part], m.Body)
		if v.fx.on && v.part == 0 {
			f = f.wider(previewRoom) // room for the dummy and the ground the blow reaches
		}
		who.Pose = v.anim.Pose()
		who.Yaw = float32(v.anim.Facing())                          // a turn in place
		who.X, who.Z = float32(v.mo.body[0]), float32(v.mo.body[1]) // a blow's forward step (#235)
		if v.posed.on {
			who.Pose, who.Yaw = v.posed.pose, 0
		}
		who.Main, who.Off = handsIn(&who.Pose, m, v.items, v.hold)
		who.CapeLift = v.fx.flying(v.motions[v.motion], v.clock)
		act, _, _, since = v.anim.Acting()
	}
	if err != nil {
		return err
	}
	from, at := f.eyeFor(v.cam)
	v.eyeAway = math.Hypot(math.Hypot(float64(from[0]-at[0]), float64(from[1]-at[1])), float64(from[2]-at[2]))
	s := showFigure(who)
	fx := v.fx.on && m.Kind == nil
	switch {
	case fx:
		mo := v.mo
		s.extra = func(l rl.Camera3D) { v.fx.draw(&mo, act, since, l, v.frames) }
		s.glows = mo.glows.Shown()
		st.paint(groundColour(v.fx.block))
		if v.fx.shakes() {
			side, up := mo.felt.Sway(fieldOfView)
			at = shook(from, at, side, up)
		}
	case m.Kind != nil && v.fx.defeat:
		s = defeatShown(who, v.clock, v.fx.seed, v.frames) // -vfx defeat, played again and again
	case act != nil && m.Kind != nil:
		s.extra = beastCues(m.Kind, since, v.beast.Shift(), v.telegraph, v.fx.block, v.fx.seed, v.frames)
		if v.telegraph {
			st.paint(groundColour(v.fx.block))
		}
	case act != nil:
		// Bright for a moment from when the hit lands.
		shape := blowShape(act, since)
		s.reach, s.arc, s.wide = shape.ReachWith(length(who.Main)), shape.Arc, shape.Wide
		s.hit = justHit(act, since)
	}
	if p, ok := v.clipPlaying(); ok {
		s.extra = p.with(s.extra, v.clock, v.fx.seed, v.frames)
	}
	if !fx && !(v.telegraph && m.Kind != nil) {
		st.paint(ground)
	}
	if carved != nil {
		clock := v.carvedClock(act, since)
		s.ground = func() { carved.drawGround(clock, v.sun) }
		s.shimmer = func() { carved.drawShimmer(clock) }
	}
	// The first-person view shakes as the game's does.
	var swayX, swayY float32
	if fx && v.fx.shakes() {
		swayX, swayY = v.mo.felt.Sway(eyeFieldOfView)
	}
	view := v.view
	if m.Kind != nil {
		view = thirdView // a creature has no eyes to see through yet
	}
	sw, sh := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
	whole := region == rl.NewRectangle(0, 0, sw, sh) && !ghost
	// thirdIn draws the third-person view in a box, through a canvas: half
	// strength for a ghost.
	thirdIn := func(box rl.Rectangle) {
		st.light(s)
		v.side.Begin(int32(box.Width), int32(box.Height))
		rl.ClearBackground(sky)
		st.scene(s, from, at)
		v.drawOnion(who, lens(from, at))
		v.side.End()
		v.side.LayTint(box, ghostTint(ghost))
	}
	switch view {
	case firstView:
		v.drawFirst(st, s, who, swayX, swayY, fpBox(region.X, region.Y, region.Width, region.Height), frame, ghost)
	case bothView:
		box := fpBox(region.X+region.Width/2, region.Y, region.Width/2, region.Height)
		v.drawFirst(st, s, who, swayX, swayY, box, frame, ghost)
		thirdIn(rl.NewRectangle(region.X, box.Y, region.Width/2, box.Height))
	default:
		if !whole {
			thirdIn(region)
			break
		}
		st.light(s)
		st.scene(s, from, at)
		v.drawOnion(who, lens(from, at))
	}
	if !whole {
		return nil // the skeleton and the feet are drawn over the whole window only
	}
	if (v.bones > 0 || v.posed.on) && view == thirdView {
		mark := ""
		if v.posed.on {
			mark = v.posed.row().bone()
		}
		drawSkeleton(who, lens(from, at), v.bones == 2, mark)
	}
	if v.feet && !v.posed.on && m.Kind == nil && view == thirdView {
		drawFeet(who, v.anim.Feet(), lens(from, at))
	}
	return nil
}

// moveAim moves an aim 15° to the right, or to the left, within half a
// turn either way.
func moveAim(aim float64, right bool) float64 {
	step := 15 * math.Pi / 180
	if !right {
		step = -step
	}
	return math.Remainder(aim+step, 2*math.Pi)
}
