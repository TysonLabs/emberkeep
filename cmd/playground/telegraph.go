package main

import (
	"errors"
	"fmt"
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/cmd/internal/telegraph"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The playground shows an enemy's ground telegraph, drawn by the game's
// own code (cmd/internal/telegraph), in two ways: under a creature's
// attack (-telegraph), and on a sheet of every designed shape seen from
// above (-telegraphs), to set beside the design's sheets. See issue #163
// and "Previewing a telegraph" in docs/playground.md.

// attackTelegraph gives the telegraph of a creature's attack, begun at 0:
// the creature stands at the middle of the stage and faces +X. A strip
// runs from its middle; a circle is where circleOf says.
func attackTelegraph(k *creature.Kind) telegraph.Telegraph {
	a := k.Attack
	shape := telegraph.Shape{Form: telegraph.Rect, Length: float32(a.Length), Width: float32(a.Width)}
	switch a.Form {
	case combat.Circle:
		shape = telegraph.Shape{Form: telegraph.Circle, Radius: float32(a.Radius), At: [3]float32{float32(circleOf(k, a)), 0, 0}}
	case combat.Sector:
		shape = telegraph.Shape{Form: telegraph.Sector, Radius: float32(a.Radius), Arc: float32(a.Arc)}
	case combat.Ring:
		shape = telegraph.Shape{Form: telegraph.Ring, Radius: float32(a.Radius), Inner: float32(a.Inner)}
	}
	return telegraph.Telegraph{Shape: shape, WindUp: a.WindUp}
}

// leapOf is how far a creature's attack is drawn to travel: the end of
// its path.
func leapOf(a *creature.Attack) float64 {
	if len(a.Path) == 0 {
		return 0 // it stands where it is
	}
	return a.Path[len(a.Path)-1].Forward
}

// attackReach is how far ahead of a creature's middle its attack's ground
// goes, in blocks.
func attackReach(a *creature.Attack) float64 {
	switch a.Form {
	case combat.Circle:
		if a.Around {
			return a.Radius
		}
		return leapOf(a) + a.Radius
	case combat.Sector, combat.Ring:
		return a.Radius
	}
	return math.Max(a.Length, leapOf(a)+1)
}

// circleOf is how far ahead of where a creature starts the middle of its
// attack's circle is drawn: on the creature for one Around it, where its
// leap lands, or for any other where its target stood, a little ahead of
// the creature (#325).
func circleOf(k *creature.Kind, a *creature.Attack) float64 {
	switch {
	case a.Around:
		return 0
	case a.Leap:
		return leapOf(a)
	}
	return a.Radius + k.Long/2 + 1
}

// attackFar is the furthest part of an attack preview: its ground, the
// creature after its travel, or the open cue circling over it.
func attackFar(k *creature.Kind) float64 {
	if k.Attack == nil {
		return k.Long / 2 // the seedling: it does not attack
	}
	travel := leapOf(k.Attack)
	reach := attackReach(k.Attack)
	if a := k.Attack; a.Form == combat.Circle {
		reach = circleOf(k, a) + a.Radius
	}
	return max(reach, travel+k.Long/2, travel+k.Over[0]+figure.StarPath+figure.StarOutline)
}

// telegraphRise is how high the camera stands to see a telegraph, as a
// share of its distance: well above it, as the game's camera is.
const telegraphRise = 0.8

// attackFocus is the space to show a creature through its attack, and
// its telegraph when asked, in a picture aspect times as wide as it is
// high: from the rear edge of the creature or its ground to the far end
// of its attack, with a little room round them.
func attackFocus(k *creature.Kind, aspect float64) focus {
	f, _ := focusKind("body", k)
	back, far := k.Long/2, attackFar(k)
	// A ring, and a circle Around it, is centred on the creature and reaches behind it too.
	if k.Attack != nil && (k.Attack.Form == combat.Ring || k.Attack.Around) {
		back = math.Max(back, k.Attack.Radius)
	}
	f.along = (far - back) / 2
	wide := (far + back) * 1.15
	f.span = math.Max(f.span, wide/math.Max(aspect, 0.25))
	return f
}

// creatureFocus gives the space for one creature movement. An attack is
// framed over its whole forward path; another movement stays at the
// creature's middle.
func creatureFocus(k *creature.Kind, motion string, aspect float64) focus {
	if creature.Motions[motion].Attack {
		return attackFocus(k, aspect)
	}
	f, _ := focusKind("body", k)
	return f
}

// checkTelegraph checks that -telegraph has a creature's attack to show.
func checkTelegraph(k *creature.Kind, motion string) error {
	if k == nil || k.Attack == nil || !creature.Motions[motion].Attack {
		return errors.New("-telegraph shows a creature's attack on the ground: it goes with a creature's attack, such as -model Cinderhound -motion attack")
	}
	return nil
}

// beastCues draws what shows with a creature's attack since seconds into
// it, when its middle is shift blocks along: the open cue's stars, and
// with telegraph its ground telegraph. Nil is nothing to draw.
func beastCues(k *creature.Kind, since, shift float64, telegraphed bool, ground world.BlockID, seed uint32, frames *impact.Frames) func(rl.Camera3D) {
	a := k.Attack
	if a == nil {
		return nil
	}
	show := creature.StarsShow(since-a.WindUp, since-a.OpenEnd)
	turn := math.Max(0, since-a.WindUp) / creature.StarsTurn
	tg := []telegraph.Telegraph{attackTelegraph(k)}
	thrown := creatureThrown(k, since, ground, seed)
	return func(l rl.Camera3D) {
		if thrown != nil {
			thrown.DrawDecals(frames)
			thrown.DrawThrown(l, frames)
		}
		if telegraphed {
			telegraph.Draw(tg, since)
		}
		// A creature's embers show over its telegraph (#204).
		if thrown != nil {
			thrown.DrawCreatureEffects(l)
		}
		figure.DrawStars([3]float64{shift + k.Over[0], k.Over[1], 0}, show, turn, l.Position)
	}
}

// creatureThrown gives what a creature's attack has thrown up since
// seconds into it, as the game throws it when the attack lands (#204):
// the Sproutling's landing in the middle of its circle, with puffs round
// its edge; the Cinderhound's scorch along its strip from the start of
// its travel, its skid where its travel ends, sprayed back, and the
// embers that rise from its paws after. It is worked out from the hit
// each time, so any moment shows the same. Nil before anything shows, and
// for an attack that throws nothing yet.
func creatureThrown(k *creature.Kind, since float64, ground world.BlockID, seed uint32) *impact.Effects {
	a := k.Attack
	var m impact.Move
	switch a.ID {
	case proto.SeedlingHop:
		m = impact.MoveSproutlingLand
	case proto.EmberLunge:
		m = impact.MoveCinderhoundSkid
	default:
		return nil
	}
	// The lunge's scorch burns along the strip from the start of its
	// travel; everything else starts at the hit (#204).
	lunge := a.ID == proto.EmberLunge
	from := a.WindUp
	if lunge {
		from = a.Travel
	}
	if since < from {
		return nil
	}
	at := [3]float64{leapOf(a), 0, 0}
	var e impact.Effects
	h := impact.Hit{Move: m, Seed: impact.HitSeed(int64(seed), int64(m)), At: at, From: at,
		Ground: func(float64, float64) world.BlockID { return ground }}
	if lunge {
		e.Scorch(1, h.Seed, [3]float64{}, 0, a.Forward(a.WindUp, 0), 0, a.WindUp-a.Travel)
	}
	hit := false
	// clock is where the time line is as the effects pass: the embers rise
	// from where the hound is then, as it skids on after the hit.
	clock := from
	for t := from; ; {
		if !hit && t >= a.WindUp-nearly {
			e.Emit(h)
			if lunge { // embers rise from its paws after the hit
				e.EmbersFrom(1, h.Seed, 0, func() ([3]float64, bool) {
					return [3]float64{a.Forward(clock, 0), 0, 0}, true
				})
			}
			hit = true
		}
		if t >= since-nearly {
			return &e
		}
		step := math.Min(tick, since-t)
		if !hit {
			step = math.Min(step, a.WindUp-t)
		}
		clock = t + step
		e.Pass(step)
		t += step
	}
}

// defeatLoop is how often the defeat preview (-vfx defeat) plays again,
// in seconds: the shrink, the puffs and the sparkles, and a short rest.
const defeatLoop = 1.5

// defeatShown shows a creature t seconds into its defeat, played again
// every defeatLoop: it shrinks away, and puffs and sparkles rise where it
// stood (#204, marks.json defeat). It is worked out from the defeat each
// time, so any moment shows the same.
func defeatShown(who *figure.Figure, t float64, seed uint32, frames *impact.Frames) shown {
	t = math.Mod(math.Max(0, t), defeatLoop)
	feet := [3]float64{float64(who.X), float64(who.Y), float64(who.Z)}
	var e impact.Effects
	e.Defeat(impact.HitSeed(int64(seed), defeatTag), feet)
	for at := 0.0; at < t-nearly; at += tick {
		e.Pass(math.Min(tick, t-at))
	}
	size, gone := impact.DefeatShrink(t)
	if gone {
		size = 1e-4 // 0 would be taken as whole; this casts no shadow left over
	}
	who.Scale = float32(size)
	s := showFigure(who)
	s.extra = func(l rl.Camera3D) {
		e.DrawThrown(l, frames)
		e.DrawCreatureEffects(l)
	}
	return s
}

// defeatTimeNamed gives a moment of the repeating defeat preview.
func defeatTimeNamed(asked string) (float64, string, error) {
	asked = strings.ToLower(strings.TrimSpace(asked))
	switch asked {
	case "start":
		return 0, asked, nil
	case "end":
		return defeatLoop, asked, nil
	}
	ms, ok := typed(asked)
	if !ok || ms < 0 {
		return 0, "", fmt.Errorf("-at %q: give start, end or a time in ms from 0", asked)
	}
	if t := ms / 1000; t <= defeatLoop+nearly {
		return t, "", nil
	}
	return 0, "", fmt.Errorf("-at %s: the defeat preview plays every %d ms", asked, int(math.Round(defeatLoop*1000)))
}

// defeatAtCells gives the cells of a defeat sheet at the moments -at
// names. The creature stands while the defeat effect plays over it.
func (r request) defeatAtCells(k *creature.Kind) ([]cell, string, error) {
	m, known := creature.Motions[r.motion]
	if !known {
		return nil, "", fmt.Errorf("a creature has no movement called %q", r.motion)
	}
	a := creature.Animator{Kind: k}
	a.Settle(m)
	b := standing(&a)
	out := make([]cell, 0, len(r.at))
	for i, asked := range r.at {
		t, said, err := defeatTimeNamed(asked)
		if err != nil {
			return nil, "", err
		}
		label := fmt.Sprintf("%d  %d ms", i+1, int(math.Round(t*1000)))
		if said != "" {
			label += "  " + said
		}
		out = append(out, cell{alone: -1, model: r.model, beast: b, angle: r.angle, label: label, since: t})
	}
	return out, fmt.Sprintf("%s: defeat at %s", k.Name, strings.Join(r.at, ", ")), nil
}

// defeatTag marks the defeat in the seed of its puffs.
const defeatTag = -1

// attackMoments are the names -at takes for the moments of an attack.
var attackMoments = []string{"start", "travel", "hit", "recover", "end"}

// attackTimeNamed gives a moment of an attack, asked for by name or in ms
// from the start of its wind-up, and the name to label it with.
func attackTimeNamed(a *creature.Attack, asked string) (float64, string, error) {
	asked = strings.ToLower(strings.TrimSpace(asked))
	for i, name := range attackMoments {
		if asked == name {
			return []float64{0, a.Travel, a.WindUp, a.OpenEnd, a.RecoverEnd}[i], name, nil
		}
	}
	ms, ok := typed(asked)
	if !ok || ms < 0 {
		return 0, "", fmt.Errorf("-at %q: give a moment by name (%s) or a time in ms from 0", asked, strings.Join(attackMoments, ", "))
	}
	if t := ms / 1000; t <= attackLasts(a)+nearly {
		return t, "", nil
	}
	return 0, "", fmt.Errorf("-at %s: the %s plays for %d ms", asked, a.Name, int(math.Round(attackLasts(a)*1000)))
}

// attackLasts is how long an attack can be looked at, in seconds: to the
// end of its recovery, or for the Ember Lunge until its scorch is gone,
// and 2 s more, so its fade and its end can be seen (#204). Each part of
// the scorch stays and then fades from when it is laid; the last is laid
// at the hit.
func attackLasts(a *creature.Attack) float64 {
	l := a.RecoverEnd
	if a.ID == proto.EmberLunge {
		sc := impact.TunedMarks().Scorch
		l = math.Max(l, a.WindUp+(sc.StayMS+sc.FadeMS)/1000+2)
	}
	return l
}

// attackPart names the part of an attack at t: the wind-up, the travel
// at its end, the open time after the hit, and the recovery.
func attackPart(a *creature.Attack, t float64) string {
	switch {
	case t < 0 || t >= a.RecoverEnd:
		return ""
	case t < a.Travel:
		return "wind-up"
	case t < a.WindUp:
		return "travel"
	case t < a.OpenEnd:
		return "open"
	}
	return "recovery"
}

// attackLabel is how a sheet labels the i'th moment of an attack, at t:
// its number, its time, its name, its part, the telegraph's fill, and HIT
// on the hit.
func attackLabel(i int, a *creature.Attack, t float64, said string, shown bool) (label string, hit bool) {
	label = fmt.Sprintf("%d  %d ms", i+1, int(math.Round(t*1000)))
	if said != "" {
		label += "  " + said
	}
	if part := attackPart(a, t+nearly); part != said && part != "" {
		label += ", " + part
	}
	if shown {
		if l := (&telegraph.Telegraph{WindUp: a.WindUp}).Look(t); l.Shown {
			label += fmt.Sprintf("  fill %d%%", int(math.Round(100*l.Fill)))
		}
	}
	hit = math.Abs(t-a.WindUp) < nearly
	if hit {
		label += "  HIT"
	}
	return label, hit
}

// attackAtCells gives the cells of a sheet of a creature's attack at the
// moments -at names.
func (r request) attackAtCells(k *creature.Kind) ([]cell, string, error) {
	m := creature.Motions[r.motion]
	if !m.Attack {
		return nil, "", fmt.Errorf("-at picks moments of a creature's attack: use -motion attack")
	}
	if k.Attack == nil {
		return nil, "", fmt.Errorf("%s has no attack in the game", k.Name)
	}
	out := make([]cell, 0, len(r.at))
	for i, asked := range r.at {
		t, said, err := attackTimeNamed(k.Attack, asked)
		if err != nil {
			return nil, "", err
		}
		a := creature.Animator{Kind: k}
		a.At(m, t)
		c := cell{alone: -1, model: r.model, beast: standing(&a), angle: r.angle, act: k.Act, since: t, clock: t}
		c.label, c.hit = attackLabel(i, k.Attack, t, said, r.telegraph)
		out = append(out, c)
	}
	return out, fmt.Sprintf("%s: %s at %s", k.Name, k.Attack.Name, strings.Join(r.at, ", ")), nil
}

// A row of the sheet of telegraphs: one attack of the design, or several
// at once.
type telegraphRow struct {
	name string
	ts   []telegraph.Telegraph // the first gives the row's time
}

// telegraphRows are the shapes of the design (issue #163), each in a
// space 9.5 blocks wide and 4.5 deep, and wave 3's overlap: a lunge
// across two hops, one of them in its flash.
var telegraphRows = []telegraphRow{
	{"Sproutling, Seedling Hop: circle r 1.5, 1,000 ms", []telegraph.Telegraph{
		{Shape: telegraph.Shape{Form: telegraph.Circle, Radius: 1.5}, WindUp: 1}}},
	{"Cinderhound, Ember Lunge: 6 x 1.5, 800 ms", []telegraph.Telegraph{
		{Shape: telegraph.Shape{Form: telegraph.Rect, At: [3]float32{-3, 0, 0}, Length: 6, Width: 1.5}, WindUp: 0.8}}},
	{"Brambleback, Bramble Roll: 8 x 2, 1,000 ms", []telegraph.Telegraph{
		{Shape: telegraph.Shape{Form: telegraph.Rect, At: [3]float32{-4, 0, 0}, Length: 8, Width: 2}, WindUp: 1}}},
	{"Overlap, wave 3: a lunge over two hops; the left hop starts 100 ms after the lunge, the right one 200 ms before", []telegraph.Telegraph{
		{Shape: telegraph.Shape{Form: telegraph.Rect, At: [3]float32{-3.5, 0, 0.3}, Length: 6, Width: 1.5}, WindUp: 0.8},
		{Shape: telegraph.Shape{Form: telegraph.Circle, At: [3]float32{-1.6, 0, -0.6}, Radius: 1.5}, WindUp: 1, Start: 0.1},
		{Shape: telegraph.Shape{Form: telegraph.Circle, At: [3]float32{1.9, 0, 0.6}, Radius: 1.5}, WindUp: 1, Start: -0.2}}},
}

// The space each cell of the sheet of telegraphs shows, in blocks, and
// how many points a block is drawn.
const (
	telegraphCellW   = 9.5
	telegraphCellH   = 4.5
	telegraphPerBlck = 44
	telegraphLabel   = 22 // the label under each row of cells
)

// telegraphColumn is one moment of every row: a share of the row's
// wind-up, or with -at a time in ms from its start.
type telegraphColumn struct {
	name  string
	at    func(windUp float64) float64
	fixed bool
}

// telegraphColumns gives the moments the sheet shows: those -at names in
// ms, or the design's own (0%, 50%, 90% in the flash, 100% at the hit)
// and one in the fade after the hit.
func telegraphColumns(at []string) ([]telegraphColumn, error) {
	if len(at) == 0 {
		share := func(name string, s float64) telegraphColumn {
			return telegraphColumn{name: name, at: func(w float64) float64 { return s * w }}
		}
		return []telegraphColumn{
			share("0%: the wind-up starts", 0), share("50%", 0.5), share("90%: the flash", 0.9), share("100%: the hit lands", 1),
			{name: "hit + 140 ms: fading", at: func(w float64) float64 { return w + telegraph.HitHold + telegraph.FadeOut/2 }},
		}, nil
	}
	out := make([]telegraphColumn, 0, len(at))
	for _, asked := range at {
		ms, ok := typed(strings.TrimSpace(asked))
		if !ok || ms < 0 || ms > 5000 {
			return nil, fmt.Errorf("-at %q: with -telegraphs give times in ms from the start of the wind-up, 0 to 5000", asked)
		}
		t := ms / 1000
		out = append(out, telegraphColumn{name: fmt.Sprintf("%d ms", int(math.Round(ms))), at: func(float64) float64 { return t }, fixed: true})
	}
	return out, nil
}

// drawTelegraphSheet draws every designed shape at each moment, from
// straight above, on a ground of a block, and saves the sheet.
func drawTelegraphSheet(out string, block world.BlockID, at []string) error {
	cols, err := telegraphColumns(at)
	if err != nil {
		return err
	}
	cellW, cellH := int(telegraphCellW*telegraphPerBlck), int(telegraphCellH*telegraphPerBlck)
	w := len(cols) * cellW
	h := titleRoom + len(telegraphRows)*(labelRoom+cellH+telegraphLabel)
	if w > maxSheet || h > maxSheet {
		return fmt.Errorf("%d moments do not fit on one sheet", len(cols))
	}
	rl.SetTraceLogLevel(rl.LogWarning)
	rl.SetConfigFlags(rl.FlagWindowHidden)
	rl.InitWindow(320, 240, "Emberkeep playground")
	defer rl.CloseWindow()
	if !rl.IsWindowReady() {
		return errors.New("could not open a window to draw in")
	}
	st, err := newStage()
	if err != nil {
		return err
	}
	defer st.unload()
	st.paint(groundColour(block))
	sheet := rl.LoadRenderTexture(int32(w), int32(h))
	defer rl.UnloadRenderTexture(sheet)
	const over = 2
	shot := rl.LoadRenderTexture(int32(cellW*over), int32(cellH*over))
	defer rl.UnloadRenderTexture(shot)
	if sheet.ID == 0 || shot.ID == 0 {
		return errors.New("the graphics card could not make a picture to draw the sheet in")
	}
	rl.SetTextureFilter(shot.Texture, rl.FilterBilinear)
	rl.BeginTextureMode(sheet)
	rl.ClearBackground(paper)
	rl.DrawText(fmt.Sprintf("Ember telegraphs on %s, from above, %d points a block, a line every block", strings.ToLower(block.String()), telegraphPerBlck), 10, 6, 20, ink)
	rl.EndTextureMode()
	// Straight down, with +X to the right and +Z down the picture.
	top := rl.Camera3D{
		Position: rl.NewVector3(0, 20, 0), Target: rl.NewVector3(0, 0, 0), Up: rl.NewVector3(0, 0, -1),
		Fovy: telegraphCellH, Projection: rl.CameraOrthographic,
	}
	calm := shown{cast: func() { figure.CastShadow(nil) }, draw: func() {}, sun: 1}
	for r, row := range telegraphRows {
		y := titleRoom + r*(labelRoom+cellH+telegraphLabel)
		rl.BeginTextureMode(sheet)
		rl.DrawText(row.name, 10, int32(y+3), 18, ink)
		rl.EndTextureMode()
		for c, col := range cols {
			now := row.ts[0].Start + col.at(row.ts[0].WindUp)
			s := calm
			s.extra = func(rl.Camera3D) { telegraph.Draw(row.ts, now) }
			st.light(s)
			rl.BeginTextureMode(shot)
			rl.ClearBackground(sky)
			st.sceneThrough(s, top)
			rl.EndTextureMode()
			x := c * cellW
			rl.BeginTextureMode(sheet)
			src := rl.NewRectangle(0, 0, float32(shot.Texture.Width), -float32(shot.Texture.Height))
			dst := rl.NewRectangle(float32(x), float32(y+labelRoom), float32(cellW), float32(cellH))
			rl.DrawTexturePro(shot.Texture, src, dst, rl.Vector2{}, 0, rl.White)
			label := col.name
			if !col.fixed {
				label = fmt.Sprintf("%s  (%d ms)", col.name, int(math.Round(1000*(now-row.ts[0].Start))))
			}
			rl.DrawText(label, int32(x)+8, int32(y+labelRoom+cellH)+3, 16, ink)
			rl.EndTextureMode()
		}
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
	fmt.Printf("%s: %d shapes at %d moments, %dx%d\n", out, len(telegraphRows), len(cols), w, h)
	return nil
}
