// Command playground shows characters on their own, on a small plain
// stage, with no world to load. With no -out it opens a window: the
// character moves, the mouse turns the camera, and a character made in a
// voxel editor is read again when its files change. With -out it saves a
// sheet of pictures: a character from every side, a movement moment by
// moment, or every character side by side. It is a tool for making and
// checking characters, not part of play.
package main

import (
	"errors"
	"flag"
	"fmt"
	"math"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/TysonLabs/emberkeep/cmd/internal/datadir"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
	"github.com/TysonLabs/emberkeep/internal/world"
)

const qualityUsage = "the effects quality: high, low or off; Low and Off keep fewer particles, trail pieces, ripples and embers by the caps in emitters.json and marks.json, and light fewer flashes by the caps in impact.json"

const atUsage = "with -motion (or -move, -vfx), and -out for a sheet or -snap for the window's pictures: the moments to show, by name (start, windup, hit, strike, end; for a creature: start, travel, hit, recover, end) or in ms from the start, split by commas"

// checkTelegraphSheetOptions enforces that -telegraphs is a standalone
// sheet. given is the set of flags the caller explicitly supplied; defaults
// for the ordinary playground do not count.
func checkTelegraphSheetOptions(given []string) error {
	for _, name := range given {
		switch name {
		case "telegraphs", "ground", "material", "at":
		default:
			return fmt.Errorf("-telegraphs makes a sheet of its own: -%s does not go with it; use only -ground (or -material) and -at", name)
		}
	}
	return nil
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "reel" {
		runtime.LockOSThread()
		if err := runReel(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, "playground:", err)
			os.Exit(1)
		}
		return
	}
	// Every body takes the aim twist of data/movement/fluidity.json
	// (#235), as a -data folder changes it.
	pose.AimFrom(fluidity.TunedAim)
	// Every body takes the grounded leans of data/movement/fluidity.json
	// (#235), as a -data folder changes them.
	pose.LeansFrom(fluidity.TunedLeans)
	pose.RelaxedFrom(fluidity.TunedRelaxed)
	out := flag.String("out", "", "save a sheet to this PNG file and exit; with no -out, a window opens")
	pictures := flag.String("pictures", ".", "the folder Ctrl+P saves the window's pictures in")
	notes := flag.String("notes", "playground-notes", "the folder F9 keeps your notes in, with a picture of each moment")
	snap := flag.String("snap", "", "with no -out: save a picture of the window to this PNG file and exit, to check the window itself")
	list := flag.Bool("list", false, "print the characters, movements and parts that can be asked for, and exit")
	model := flag.String("model", "1", "the character: its number, from 1, or its name")
	models := flag.String("models", "models", "a folder of characters made in a voxel editor")
	item := flag.String("item", "", "show this item on its own from every side: its number in -list, or its name")
	flag.StringVar(&handsFrom, "hands", "", "every character wears the hands of this character, its number or name, to see the hands slot show its own piece")
	wear := flag.String("wear", "", "every character wears these loot pieces: a tier's id, a boss's piece, or slot=name, with commas between: "+wearNames()+"; with -item \"Armour stand\" the stand wears them")
	hold := flag.String("hold", "own", "what the character holds: an item's number or name, own for what it came with, or none")
	motion := flag.String("motion", "", "show this movement moment by moment: "+strings.Join(pose.MotionNames(), ", ")+"; for a creature: "+strings.Join(creature.MotionNames(), ", "))
	stood := flag.String("pose", "stand", "for a sheet of views or a line-up: the movement to hold the character in")
	lineup := flag.Bool("lineup", false, "show every character side by side")
	frames := flag.Int("frames", 12, "with -motion: how many moments to show")
	every := flag.Float64("every", 0.05, "with -motion: seconds between moments")
	angle := flag.Float64("angle", 90, "with -motion or -lineup: where the camera stands, in degrees round the character: 0 in front, 90 on its right, 180 behind")
	part := flag.String("focus", "body", "the part to show: "+strings.Join(focusNames, ", "))
	light := flag.String("light", "sun", "the light: sun or shade")
	size := flag.String("cell", "360x480", "the size of one cell, in points")
	tune := flag.Bool("tune", false, "with no -out: open the window with the effect settings' panel (T), to tune how a hit looks and feels")
	flag.StringVar(&tuneGroup, "tune-group", "", "with -tune: choose the first setting of the first group that starts with this, such as \"emitters: moves.slam\" or \"marks: scorch\"")
	viewName := flag.String("view", "third", "with no -out: the window's view: third (third person), first (the game's first-person view, with the arms the player sees) or both, side by side")
	overlay := flag.Bool("overlay", false, "with no -out: show the HUD's safe areas over the first-person view (O)")
	onionName := flag.String("onion", "", "with no -out: onion skin the movement: keys or paths (N)")
	skeleton := flag.Bool("skeleton", false, "with no -out: open the window with the skeleton and the bones' names shown")
	aimDeg := flag.Float64("aim", 0, "the aim of the upper body's twist in fighting mode (#235), in degrees to the right of the way the body starts facing: 0 ahead, 90 to its right; A and D move it in the window")
	feet := flag.Bool("feet", false, "with no -out: open the window with the planted feet marked, and how far each foot slides in a frame (J)")
	effects := flag.Bool("effects", false, "show a hit as the game does: the dummy, the gold shape, and the hit's debris, dust, flash and marks; the window also holds and shakes")
	groundName := flag.String("ground", "grass", "with -effects: the block the ground is made of, for the colour of its debris: "+groundNames())
	reduced := flag.Bool("reduced", false, "with -effects or -view: Reduced motion, as in the game's Settings: no hold and no shake; in first person no sway, a smaller bob and a smaller travel")
	dataDir := flag.String("data", "", "play the clip files and effect settings in this folder (laid out as the source's data folder) instead of the built-in ones; the window plays them again when they are saved")
	framesOut := flag.String("frames-out", "", "with -motion: save the window's picture at each frame of the movement, from its start to its end, as numbered PNG files in this folder, with an animated GIF of them, and exit")
	fps := flag.Int("fps", defaultFPS, "with -frames-out: frames a second")
	frameLabels := flag.Bool("frame-labels", false, "with -frames-out: show the window's words, time, part and HIT on each frame")
	newMove := flag.String("new", "", "with -data: make a new movement, NAME.json in the folder's animation folder, that plays once for a second and sets no joints, and show it (-motion NAME) to key in the window")
	at := flag.String("at", "", atUsage)
	showTelegraph := flag.Bool("telegraph", false, "with a creature's attack (-model Cinderhound -motion attack): show its ground as the game's ember telegraph, filling over the attack's wind-up; with a player's effect (-vfx slam): lay a Cinderhound's Ember Lunge telegraph across the hit")
	telegraphs := flag.String("telegraphs", "", "save a sheet of every designed ember telegraph from above, at 0%, 50%, 90%, 100% and in the fade, to this PNG file and exit; -ground picks the ground (sand if not given), -at times in ms")
	vfxName := flag.String("vfx", "", "show an effect by the design's name, with the movement that makes it: "+effectNames())
	vfxSheet := flag.String("vfx-sheet", "", "save a review sheet of every ability effect of abilities.json, each in third and first person at its clearest moment, to this PNG file and exit")
	moveName := flag.String("move", "", "show a movement by the design's name: "+moveNames())
	materialName := flag.String("material", "", "the ground, as -ground: sand, grass, stone, dirt, snow (no block yet), brick or planks")
	seed := flag.Uint64("seed", 0, "with -effects or -vfx: the seed that scatters the debris; the same seed throws the same pieces")
	qualityName := flag.String("quality", "high", qualityUsage)
	noShake := flag.Bool("noshake", false, "with -effects or -vfx: the view does not shake; the body still holds at the hit")
	camName := flag.String("cam", "", "the camera: "+camNames()+", or yaw,pitch,dist in degrees, degrees and blocks")
	carvedHits := flag.Int("carved", 0, "show the floor as blocks of the ground, carved by this many hits of the movement before it starts (0 to 20), and by the hit itself when it lands: the swing, the slam, or a Sproutling's or Cinderhound's attack")
	carveDepth := flag.Bool("carve-depth", false, "with -carved: colour each carved column by its depth: yellow one layer, red two")
	showProtected := flag.Bool("protected", false, "with -carved: protect the dummy's place as the training grounds protect their target, and colour the blocks that never carve")
	counts := flag.Bool("counts", false, "with the hit preview in the window or -snap: show the effect counts against the caps of the effects quality, and the lights (X)")
	slow := flag.Int("slow", 1, "with -frames-out: N times as many frames over the same movement, so it plays N times slower")
	baseName := flag.String("base", "", "with -motion: lay the clip over this movement in place of standing, to see the upper-body layer: "+strings.Join(baseNames(), ", "))
	thenName := flag.String("then", "", "with -motion: play this movement after it, to see the crossfade from one clip to the next; a list such as slash,chop,slash plays each in turn")
	blendMS := flag.Float64("blend", 0, "with -then: the crossfade time in ms, in place of the blending file's")
	checkOut := flag.String("check", "", "with -motion: write the window's checks as JSON to this file, at each frame (1/60 s) or each -at moment, and exit; no window is shown. -view picks third person, first or both")
	var clipFiles listFlag
	flag.Var(&clipFiles, "clip", "CLIP=FILE: play a clip file as a version of a built-in clip, beside it, for example slash=review/slash_v2.json (-motion slash_v2); may be given again")
	compareName := flag.String("compare", "", "compare the movement with this one, at the same moment: a version such as slash_v2, or any movement")
	compareData := flag.String("compare-data", "", "compare the movement with the same movement in this data folder")
	compareMode := flag.String("compare-mode", "", "with -compare or -compare-data: side (side by side, the default) or overlay (Shift C)")
	validateDir := flag.String("validate", "", "check every data file in this folder (laid out as the source's data folder) with the game's own readers, print each problem with its file and field, and exit; no window is shown. A part not in the folder is skipped and named")
	onionSpan := flag.String("onion-range", "", "with -onion paths: draw the paths only from one time to another, in ms from the start, for example 220,410")
	silhouettes := flag.String("silhouettes", "", "with -out: save the black shape of each skill of a weapon at its hit, with no window (#478): sword_shield, bow, fire_staff or ember_censer")
	see := addPreviewFlags(flag.CommandLine)
	var edits []keyEdit
	addEditFlags(flag.CommandLine, &edits)
	if err := parseWithJoints(flag.CommandLine, os.Args[1:], &edits); err != nil {
		fmt.Fprintln(os.Stderr, "playground:", err)
		os.Exit(2)
	}
	asked, groundGiven := false, false
	var given []string
	flag.Visit(func(f *flag.Flag) {
		asked = asked || f.Name == "models"
		groundGiven = groundGiven || f.Name == "ground" || f.Name == "material"
		given = append(given, f.Name)
	})
	has := func(name string) bool { return slices.Contains(given, name) }
	if has("validate") {
		os.Exit(runValidate(*validateDir, given, flag.NArg()))
	}
	startCounts = *counts
	if see.creatureDir != "" || see.list || see.anim != "" || see.sheet != "" || see.exports() {
		// An explicitly empty option must not silently select a default.
		for _, name := range given {
			if value, ok := flag.Lookup(name).Value.(flag.Getter); ok && value.Get() == "" {
				fmt.Fprintf(os.Stderr, "playground: -%s is empty\n", name)
				os.Exit(1)
			}
		}
	}
	if err := see.check(given); err != nil {
		fmt.Fprintln(os.Stderr, "playground:", err)
		os.Exit(1)
	}
	if see.creatureDir != "" {
		var err error
		if outside, err = openExternal(see.creatureDir, *dataDir); err != nil {
			for _, line := range strictjson.Lines(err) {
				fmt.Fprintln(os.Stderr, "playground:", line)
			}
			os.Exit(1)
		}
		for _, w := range outside.kind.Warnings() {
			fmt.Fprintf(os.Stderr, "playground: %s: %s\n", outside.kind.Name, w)
		}
	}
	if *newMove != "" {
		if *dataDir == "" {
			fmt.Fprintln(os.Stderr, "playground: -new writes a clip file: say into which data folder with -data")
			os.Exit(1)
		}
		path, err := newMoveForOptions(*dataDir, *newMove, edits, given)
		if err != nil {
			fmt.Fprintln(os.Stderr, "playground: -new:", err)
			os.Exit(1)
		}
		fmt.Println("made", path)
		if *motion == "" {
			*motion = *newMove
		}
	}
	extraVersions, err := useClipFlags(clipFiles, *dataDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "playground:", err)
		os.Exit(1)
	}
	if *dataDir != "" && outside == nil { // -data has only clips for a creature from a folder
		d, err := datadir.OpenPlayground(*dataDir, extraVersions)
		if err != nil {
			for _, line := range strictjson.Lines(err) {
				fmt.Fprintln(os.Stderr, "playground: -data:", line)
			}
			os.Exit(1)
		}
		devData = d
	}
	fail := func(err error) {
		fmt.Fprintln(os.Stderr, "playground:", err)
		os.Exit(1)
	}
	if flag.NArg() > 0 {
		fail(fmt.Errorf("unexpected argument %q", flag.Arg(0)))
	}
	if see.list {
		if outside != nil {
			printAnims(os.Stdout, outside.kind)
			return
		}
		if err := listModelAnims(*models, asked, *model); err != nil {
			fail(err)
		}
		return
	}
	if see.anim != "" && !see.exports() {
		// The window opens on it, as on -motion: a creature's clips have
		// more names, which are found when the model is.
		*motion = see.anim
		if see.anim == turntable {
			*motion, spinning = *stood, true
		}
		given = append(given, "motion")
	}
	if wearing, err = lookFrom(*wear); err != nil {
		fail(err)
	}
	if *silhouettes != "" {
		if err := saveSilhouettes(*silhouettes, *out); err != nil {
			fail(err)
		}
		return
	}
	if err := checkEditOptions(edits, *dataDir, given); err != nil {
		fail(err)
	}
	if len(edits) > 0 {
		said, err := runEdits(edits, *model)
		if err != nil {
			fail(err)
		}
		for _, s := range said {
			fmt.Println(s)
		}
		if !has("snap") && !has("frames-out") && !has("check") {
			return // the changes were all that was asked
		}
	}
	if has("hands") && has("item") {
		fail(errors.New("-hands dresses the characters: -item shows an item on its own"))
	}
	if *vfxSheet != "" {
		if err := checkVFXSheet(has); err != nil {
			fail(err)
		}
		*vfxName, *snap = abilityShows[0].name, *vfxSheet // the window plays each in turn
	}
	if *snap != "" && (*out != "" || *list) {
		fail(errors.New("-snap is for the window: it does not go with -out or -list"))
	}
	if err := checkCheckOptions(*checkOut, *motion, has); err != nil {
		fail(err)
	}
	span, err := onionRangeNamed(*onionSpan)
	if err != nil {
		fail(err)
	}
	if span.on && *onionName != "paths" {
		fail(errors.New("-onion-range limits the paths: give -onion paths too"))
	}
	p, err := pickEffect(*vfxName, *moveName, has, picked{model: *model, motion: *motion, effects: *effects, telegraph: *showTelegraph})
	if err != nil {
		fail(err)
	}
	*model, *motion, *effects, *showTelegraph = p.model, p.motion, p.effects, p.telegraph
	defeat := p.defeat
	if *motion, err = composeMotion(layerOptions{motion: *motion, base: *baseName, then: *thenName, blendMS: *blendMS, blend: has("blend"), effects: *effects}); err != nil {
		fail(err)
	}
	compare := compareOptions{motion: *compareName, data: *compareData, mode: *compareMode}
	if err := checkCompareOptions(compare, *motion, given); err != nil {
		fail(err)
	}
	if compare.motion != "" {
		// B goes over the same movement and into the same next one as A.
		if compare.motion, err = composeMotion(layerOptions{motion: compare.motion, base: *baseName, then: *thenName, blendMS: *blendMS, blend: has("blend"), effects: *effects}); err != nil {
			fail(fmt.Errorf("-compare: %w", err))
		}
	}
	compareNote(compare)
	export := frameOptions{dir: *framesOut, fps: *fps, labels: *frameLabels, motion: *motion, slow: *slow}
	if !see.exports() { // -fps and -slow are for the clip's file then
		if err := checkFrameOptions(export, given); err != nil {
			fail(err)
		}
	}
	r := request{kind: "views", item: -1, motion: *stood, frames: *frames, every: *every, angle: *angle}
	block, err := pickGround(*materialName, *groundName, has("material"), has("ground"))
	if err != nil {
		fail(err)
	}
	if *seed > math.MaxUint32 {
		fail(fmt.Errorf("-seed %d: from 0 to %d", *seed, uint64(math.MaxUint32)))
	}
	q, err := impact.ParseQuality(*qualityName)
	if err != nil {
		fail(fmt.Errorf("-quality: %w", err))
	}
	impact.SetQuality(q)
	impact.SetReducedMotion(*reduced) // the ability effects calm down too (#355)
	r.fx = preview{on: *effects, reduced: *reduced, noshake: *noShake, block: block, seed: uint32(*seed), defeat: defeat, build: p.build, ability: p.ability}
	if has("aim") {
		if *out != "" {
			fail(errors.New("-aim goes with the window, -snap and -frames-out, not with -out"))
		}
		if math.IsNaN(*aimDeg) || math.IsInf(*aimDeg, 0) {
			fail(fmt.Errorf("-aim %v: a number of degrees", *aimDeg))
		}
		r.fx.aim, r.fx.aimOn = *aimDeg*math.Pi/180, true
	}
	r.fx.carved = carvedSpec{on: has("carved") || p.regrow || p.carves, prior: *carvedHits, regrow: p.regrow, depth: *carveDepth, protected: *showProtected,
		place: p.build == buildPlace, placeWhole: *reduced}
	if p.regrow && !has("carved") {
		r.fx.carved.prior = 1
	}
	if (*carveDepth || *showProtected) && !r.fx.carved.on {
		fail(errors.New("-carve-depth and -protected colour the carved ground: give -carved N"))
	}
	r.telegraph = *showTelegraph
	if *effects && *showTelegraph {
		// A player's hit under an enemy's telegraph: a Cinderhound's
		// Ember Lunge lies across it (#204).
		r.fx.danger, r.telegraph = true, false
	}
	var cam *camera
	if *camName != "" {
		spec, err := parseCam(*camName)
		if err != nil {
			fail(err)
		}
		if err := checkCam(spec, has, *viewName, *list || see.sheet != "" || see.exports() || (*out != "" && *motion == "")); err != nil {
			fail(err)
		}
		if spec.first {
			*viewName = "first"
			if *out != "" {
				// A first-person sheet (#220): the window's first-person
				// pictures at the moments asked for, on one sheet, as
				// -snap -at makes them.
				*snap, *out = *out, ""
				if *at == "" {
					*at = sheetMoments(*frames, *every)
				}
			}
		} else {
			cam = &spec.cam
			r.cam, r.angle = cam, cam.angle
		}
	}
	if *telegraphs != "" {
		if err := checkTelegraphSheetOptions(given); err != nil {
			fail(err)
		}
		if !groundGiven {
			block = world.Sand // the training grounds
		}
		var moments []string
		if *at != "" {
			moments = strings.Split(*at, ",")
		}
		if err := drawTelegraphSheet(*telegraphs, block, moments); err != nil {
			fail(err)
		}
		return
	}
	if *at != "" {
		r.at = strings.Split(*at, ",")
		if (*out == "" && *snap == "" && *checkOut == "") || *motion == "" {
			fail(errors.New("-at picks moments: it goes with -motion (or -move, -vfx), and -out for a sheet or -snap for the window's pictures"))
		}
	}
	switch {
	case *motion != "" && *lineup:
		fail(errors.New("-motion and -lineup do not go together"))
	case *motion != "":
		r.kind, r.motion = "motion", *motion
	case *lineup:
		r.kind = "lineup"
	}
	if math.IsNaN(r.angle) || math.IsInf(r.angle, 0) {
		fail(errors.New("-angle must be a number of degrees"))
	}
	var sun float32
	switch *light {
	case "sun":
		sun = 1
	case "shade":
	default:
		fail(errors.New("-light must be sun or shade"))
	}
	if !has("cell") {
		switch {
		case see.sheet != "":
			*size = sheetCell
		case see.exports():
			*size = exportCell
		}
	}
	cellW, cellH, err := parseCell(*size)
	if err != nil {
		fail(err)
	}
	if see.exports() {
		e := &exportAsk{previewOptions: *see, models: *models, modelsAsk: asked, model: *model, stance: *stood, fps: *fps, slow: *slow,
			sun: sun, cellW: cellW, cellH: cellH, cam: cam, angle: *angle, angleGiven: has("angle")}
		if err := e.check(); err != nil {
			fail(err)
		}
		if err := e.export(); err != nil {
			fail(err)
		}
		return
	}
	if see.sheet != "" {
		*out, r.fit = see.sheet, true
		if outside != nil {
			if _, err := resolvePose(outside.kind, outside.kind.Name, r.motion); err != nil {
				fail(err)
			}
		}
	}
	if *out == "" && !*list {
		if *lineup {
			fail(errors.New("-lineup makes a sheet: say where to save it with -out"))
		}
		// Checked here so that a mistake does not flash a window open.
		_, creatures := creature.Motions[r.motion] // which it is for is checked when the models are read
		if outside != nil {
			if _, err := resolveAnim(outside.kind, outside.kind.Name, r.motion); err != nil {
				fail(err)
			}
		} else if _, known := pose.Motions[r.motion]; !known && !creatures && see.anim == "" {
			fail(fmt.Errorf("there is no movement called %q; the movements are %s", r.motion, strings.Join(pose.MotionNames(), ", ")))
		}
		if _, err := focusOn(*part, pose.Standard); err != nil {
			fail(err)
		}
		onion, err := onionNamed(*onionName)
		if err != nil {
			fail(err)
		}
		view, err := viewNamed(*viewName)
		if err != nil {
			fail(err)
		}
		if err := show(*models, asked, *model, r.motion, *part, *item, *hold, sun, *snap, r.at, *pictures, *notes, *skeleton, *feet, *tune, view, *overlay, onion, r.fx, r.telegraph, cam, export, windowExtras{span: span, anim: see.anim != "", check: *checkOut, compare: compare, vfxSheet: *vfxSheet != ""}); err != nil {
			fail(err)
		}
		return
	}
	if err := run(r, *model, *item, *hold, *models, asked, *part, sun, cellW, cellH, *out, *list); err != nil {
		fail(err)
	}
}

// checkCheckOptions checks -check against the options it does not go
// with: it writes numbers, not pictures.
func checkCheckOptions(check, motion string, has func(string) bool) error {
	if check == "" {
		return nil
	}
	// -move and -vfx choose their movement just after this early option
	// check, in pickEffect.
	if motion == "" && !has("move") && !has("vfx") {
		return errors.New("-check writes the checks of a movement: give -motion (or -move, -vfx)")
	}
	for _, o := range []string{"out", "snap", "frames-out", "list", "lineup", "item", "telegraphs"} {
		if has(o) {
			return fmt.Errorf("-check writes numbers, not pictures: it does not go with -%s", o)
		}
	}
	return nil
}

// sheetMoments gives the moments of a movement sheet, in ms, as -frames
// and -every pick them, for -at.
func sheetMoments(frames int, every float64) string {
	frames = max(1, min(frames, 64))
	var parts []string
	for i := range frames {
		parts = append(parts, strconv.Itoa(int(math.Round(float64(i)*every*1000))))
	}
	return strings.Join(parts, ",")
}

// length is how far a held thing reaches past the hand, in blocks.
func length(it *figure.Item) float64 {
	if it == nil {
		return 0
	}
	return it.Hi[1]
}

// run opens a window that is not shown, draws the sheet and saves it, or
// with list prints what can be asked for.
func run(r request, model, item, hold, dir string, asked bool, part string, sun float32, cellW, cellH int, out string, list bool) error {
	rl.SetTraceLogLevel(rl.LogWarning)
	rl.SetConfigFlags(rl.FlagWindowHidden)
	rl.InitWindow(320, 240, "Emberkeep playground")
	defer rl.CloseWindow()
	if !rl.IsWindowReady() {
		return errors.New("could not open a window to draw in")
	}
	// The creatures come after the characters, and are chosen as they are.
	models := append(figure.Load(dir, asked, os.Stderr), figure.LoadCreatures()...)
	defer func() { figure.Unload(models) }()
	models, err := addExternal(models)
	if err != nil {
		return err
	}
	if err := wearLook(models); err != nil {
		return err
	}
	if err := wearHands(models); err != nil {
		return err
	}
	for _, k := range creature.Kinds {
		for _, w := range k.Warnings() {
			fmt.Fprintf(os.Stderr, "playground: %s: %s\n", k.Name, w)
		}
	}
	names := make([]string, len(models))
	r.kinds = make([]*creature.Kind, len(models))
	for i := range models {
		names[i], r.kinds[i] = models[i].Name, models[i].Kind
	}
	items := withStarters(figure.Items(models))
	if item != "" || list {
		stand, err := figure.NewStand(wearing, true)
		if err != nil {
			return err
		}
		defer stand.Unload()
		items = append(items, stand.Item())
	}
	itemNames := make([]string, len(items))
	for i, it := range items {
		itemNames[i] = it.Name
	}
	if list {
		for _, creatures := range []bool{false, true} {
			fmt.Println(map[bool]string{false: "characters:", true: "creatures:"}[creatures])
			for i := range models {
				if (models[i].Kind != nil) == creatures {
					fmt.Printf("  %d  %s: %s\n", i+1, models[i].Name, models[i].Note)
				}
			}
		}
		fmt.Println("items:")
		for i, it := range items {
			fmt.Printf("  %d  %s (%s)\n", i+1, it.Name, it.Slot)
		}
		fmt.Println("movements:", strings.Join(pose.MotionNames(), ", "))
		fmt.Println("movements of a creature:", strings.Join(creature.MotionNames(), ", "))
		fmt.Println("parts:", strings.Join(focusNames, ", "))
		return nil
	}
	which, err := pickModel(model, names)
	if err != nil {
		return err
	}
	r.model = which
	body := models[which].Body
	if item != "" {
		if r.item, err = pickItem(item, itemNames, "-item"); err != nil {
			return err
		}
	}
	held, err := pickItem(hold, itemNames, "-hold")
	if err != nil {
		return err
	}
	main, _ := hands(&models[which], items, held)
	r.fx.blade = bladeOf(&models[which], main)
	cells, title, err := r.cells(names, itemNames, body)
	if err != nil {
		return err
	}
	kind := r.kindOf(which)
	if r.kind == "lineup" || r.item >= 0 {
		kind = nil // a line-up is framed for a person, and an item for itself
	}
	var f focus
	if kind != nil {
		if err = checkCreatureOptions(kind, part, held, r.fx.on); err != nil {
			return err
		}
		f = creatureFocus(kind, r.motion, float64(cellW)/float64(cellH))
		if r.fit {
			r.sights = fitViews(&models[which], cells, r.cam, float64(cellW)/float64(cellH))
		}
	} else {
		if r.telegraph {
			return checkTelegraph(nil, r.motion)
		}
		if f, err = focusOn(part, body); err != nil {
			return err
		}
		if m := pose.Motions[r.motion]; r.kind == "motion" && m.Act != nil && part == "body" {
			f = f.wider(swingRoom) // room for the swing and the ground it reaches
		}
	}
	if r.item >= 0 {
		f = focusBox(items[r.item].Lo, items[r.item].Hi)
	} else if held >= 0 {
		title += ", holding " + itemNames[held]
	} else if held == noItems {
		title += ", empty hands"
	}
	if r.kind == "lineup" {
		for _, c := range cells {
			if c.beast != nil {
				f = f.wider(lineRoom) // a creature is longer than a person is wide
				break
			}
		}
	}
	g, err := layout(len(cells), cellW, cellH)
	if err != nil {
		return err
	}
	if part != "body" && r.item < 0 {
		title += ", " + part
	}
	if sun == 0 {
		title += ", in shade"
	}

	st, err := newStage()
	if err != nil {
		return err
	}
	defer st.unload()
	var carved *carvedGround
	if spec := r.fx.carved; spec.on {
		src, err := checkCarved(spec, kind, r.motion)
		if err != nil {
			return err
		}
		if carved, err = newCarvedGround(spec, src, r.fx.block, r.fx.seed); err != nil {
			return err
		}
		defer carved.unload()
		title += ", " + spec.describe()
	}
	w, h := g.size()
	sheet := rl.LoadRenderTexture(int32(w), int32(h))
	defer rl.UnloadRenderTexture(sheet)
	// A cell is drawn at twice its size and then made smaller, which
	// smooths the edges of the voxels.
	const over = 2
	shot := rl.LoadRenderTexture(int32(cellW*over), int32(cellH*over))
	defer rl.UnloadRenderTexture(shot)
	if sheet.ID == 0 || shot.ID == 0 {
		return errors.New("the graphics card could not make a picture to draw the sheet in")
	}
	rl.SetTextureFilter(shot.Texture, rl.FilterBilinear)

	if r.telegraph {
		if err := checkTelegraph(kind, r.motion); err != nil || r.kind != "motion" {
			return checkTelegraph(nil, "")
		}
		title += ", the telegraph on " + strings.ToLower(r.fx.block.String())
		st.paint(groundColour(r.fx.block))
	}
	var puffs *impact.Frames
	if r.fx.on || r.fx.defeat || kind != nil {
		f, err := impact.LoadFrames()
		if err != nil {
			return err
		}
		defer f.Unload()
		puffs = &f // a creature's puffs and marks are drawn with them too
		if r.fx.on {
			st.paint(groundColour(r.fx.block))
		}
	}

	rl.BeginTextureMode(sheet)
	rl.ClearBackground(paper)
	rl.DrawText(title, 10, 6, 20, ink)
	rl.EndTextureMode()
	for i, c := range cells {
		from, at := f.eye(c.angle)
		if r.telegraph {
			from, at = f.eyeAt(c.angle, telegraphRise, 1)
		}
		if r.cam != nil { // -cam: its height and distance, from each cell's side
			cam := *r.cam
			cam.angle = c.angle
			from, at = f.eyeFor(cam)
		}
		if i < len(r.sights) { // -out-sheet, of a creature
			from, at = r.sights[i].eye()
		}
		if c.alone >= 0 {
			st.draw(shot, showItem(&figure.Display{Item: items[c.alone], Sun: sun}), from, at)
		} else {
			who := &figure.Figure{Model: &models[c.model], Pose: c.pose, Sun: sun, CapeLift: r.fx.flying(r.motion, c.clock)}
			if b := c.beast; b != nil {
				who.Stance, who.Lift, who.X, who.Squash = b.stance, b.lift, float32(b.shift), float32(b.squash)
			} else {
				who.Main, who.Off = handsIn(&who.Pose, who.Model, items, held)
			}
			s := showFigure(who)
			switch {
			case c.mo != nil && r.fx.on:
				s.extra = func(l rl.Camera3D) { r.fx.draw(c.mo, c.act, c.since, l, puffs) }
				s.glows = c.mo.glows.Shown()
			case c.beast != nil && r.fx.defeat:
				s = defeatShown(who, c.since, r.fx.seed, puffs)
			case c.beast != nil:
				if c.act != nil {
					s.extra = beastCues(kind, c.since, c.beast.shift, r.telegraph, r.fx.block, r.fx.seed, puffs)
					s.extra = eventPlay{kind: kind, motion: creature.Motions[r.motion], clip: kind.AttackClip}.with(s.extra, c.since, r.fx.seed, puffs)
				}
			case c.act != nil:
				shape := blowShape(c.act, c.since)
				s.reach, s.arc, s.wide, s.hit = shape.ReachWith(length(who.Main)), shape.Arc, shape.Wide, c.hit
			}
			if carved != nil {
				clock := carved.spec.clock(c.clock)
				s.ground = func() { carved.drawGround(clock, sun) }
				s.shimmer = func() { carved.drawShimmer(clock) }
			}
			st.draw(shot, s, from, at)
		}
		x, y := g.place(i)
		rl.BeginTextureMode(sheet)
		// A picture drawn into a texture is upside down; a height below
		// zero turns it over.
		src := rl.NewRectangle(0, 0, float32(shot.Texture.Width), -float32(shot.Texture.Height))
		dst := rl.NewRectangle(float32(x), float32(y), float32(cellW), float32(cellH))
		rl.DrawTexturePro(shot.Texture, src, dst, rl.Vector2{}, 0, rl.White)
		rl.DrawText(c.label, int32(x)+8, int32(y+cellH)+3, 16, ink)
		rl.EndTextureMode()
	}
	img := rl.LoadImageFromTexture(sheet.Texture)
	if img == nil || img.Width == 0 {
		return errors.New("could not read the sheet back from the graphics card")
	}
	defer rl.UnloadImage(img)
	rl.ImageFlipVertical(img)
	if !rl.ExportImage(*img, out) {
		return fmt.Errorf("could not save the sheet to %s", out)
	}
	fmt.Printf("%s: %d cells, %dx%d\n", out, len(cells), w, h)
	return nil
}
