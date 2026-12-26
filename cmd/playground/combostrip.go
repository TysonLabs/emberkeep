package main

import (
	"errors"
	"fmt"
	"math"
	"os"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/cmd/internal/telegraph"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/combos"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// A boss's combos as a strip (-combos): every blow of its first combo, before
// its roar and after, at the moments that matter, with the ground telegraph,
// from behind a keeper as in the game (#635). The clips play one into the next
// as in the game, by data/world/combos.json. See "Previewing a boss's combos"
// in docs/playground.md.

// The picture of one moment, and the game's camera: how far behind the keeper
// it is, how steeply it looks down, how far it is turned round them so that
// they do not hide the boss, and its field of view, cut to the middle.
const (
	comboCellW, comboCellH = 400, 280
	comboCols              = 6
	comboBoom              = 8.0
	comboPitch             = 18.0
	comboTurn              = 35.0
	comboView              = 48
	comboGlint             = 0.4 // seconds before the rest ends, as in the game
	comboEvery             = 1.0 / 60
)

// comboMoment is one cell of the strip, seconds into its blow.
type comboMoment struct {
	at   float64
	name string
}

// comboMoments gives the moments of a blow: its raise, its wait, its hit, and
// after the last the rest and the glint before its end.
func comboMoments(s *combos.Step, rest float64) []comboMoment {
	a := s.Blow()
	hit := a.WindUp + s.Delay
	out := []comboMoment{{0, "starts"}, {0.06, "fades in"}}
	if s.Delay > 0 && a.Hold > 0 {
		out = append(out, comboMoment{a.Hold, "raised"}, comboMoment{a.Hold + s.Delay, "still raised"})
	} else {
		out = append(out, comboMoment{hit * 0.6, "60%"})
	}
	out = append(out, comboMoment{hit - 0.07, "just before"}, comboMoment{hit, "hits"})
	if rest > 0 {
		out = append(out, comboMoment{hit + rest/2, "rests"}, comboMoment{hit + rest - comboGlint + 0.1, "glint"}, comboMoment{hit + rest - 0.05, "rest ends"})
	}
	return out
}

// comboShape gives a blow's ground, as the server's strikes lays it.
func comboShape(a *creature.Attack, from, aim [3]float64) (telegraph.Shape, float64) {
	area, facing := a.Area(from, aim)
	at := [3]float32{float32(area.At[0]), float32(area.At[1]), float32(area.At[2])}
	sh := telegraph.Shape{Form: telegraph.Rect, At: at, Facing: float32(facing), Length: float32(area.Length), Width: float32(area.Width)}
	switch area.Form {
	case combat.Circle:
		sh = telegraph.Shape{Form: telegraph.Circle, At: at, Radius: float32(area.Radius)}
	case combat.Sector:
		sh = telegraph.Shape{Form: telegraph.Sector, At: at, Facing: float32(facing), Radius: float32(area.Radius), Arc: float32(area.Arc)}
	case combat.Ring:
		sh = telegraph.Shape{Form: telegraph.Ring, At: at, Radius: float32(area.Radius), Inner: float32(area.Inner)}
	}
	return sh, facing
}

// drawCombos saves the strip of one boss.
func drawCombos(out, asked string) error {
	var kind *creature.Kind
	for _, k := range creature.Kinds {
		if k.Name == asked || k.Folder == asked {
			kind = k
		}
	}
	if kind == nil || combos.Built().Of(kind.Folder) == nil {
		return fmt.Errorf("-combos: %q has no combo in %s; give one of its bosses with -model", asked, combos.File)
	}
	rl.SetTraceLogLevel(rl.LogWarning)
	rl.SetConfigFlags(rl.FlagWindowHidden)
	rl.InitWindow(320, 240, "Emberkeep playground")
	defer rl.CloseWindow()
	if !rl.IsWindowReady() {
		return errors.New("could not open a window to draw in")
	}
	beast, err := figure.LoadCreature(kind)
	if err != nil {
		return err
	}
	people := figure.Load("models", false, os.Stderr)
	defer func() { figure.Unload(people) }()
	st, err := newStage()
	if err != nil {
		return err
	}
	defer st.unload()
	st.paint(groundColour(world.Grass))
	puffs, err := impact.LoadFrames()
	if err != nil {
		return err
	}
	defer puffs.Unload()

	var strips [][]combos.Step
	var rests []float64
	rows := 0
	for _, half := range []bool{false, true} {
		for _, m := range combos.Built().Of(kind.Folder).Moves(half) {
			if len(m.Steps) < 2 {
				continue
			}
			strips, rests = append(strips, m.Steps), append(rests, m.Rest)
			n := 0
			for i := range m.Steps {
				last := 0.0
				if i == len(m.Steps)-1 {
					last = m.Rest
				}
				n += len(comboMoments(&m.Steps[i], last))
			}
			rows += (n + comboCols - 1) / comboCols
		}
	}
	w, h := comboCols*comboCellW, titleRoom+rows*(comboCellH+labelRoom)
	sheet := rl.LoadRenderTexture(int32(w), int32(h))
	defer rl.UnloadRenderTexture(sheet)
	shot := rl.LoadRenderTexture(comboCellW*2, comboCellH*2)
	defer rl.UnloadRenderTexture(shot)
	if sheet.ID == 0 || shot.ID == 0 {
		return errors.New("the graphics card could not make a picture to draw the strip in")
	}
	rl.SetTextureFilter(shot.Texture, rl.FilterBilinear)
	rl.BeginTextureMode(sheet)
	rl.ClearBackground(paper)
	rl.DrawText(kind.Name+": its combo, and after its roar", 10, 6, 20, ink)
	rl.EndTextureMode()

	var stands pose.Pose
	body := pose.Animator{Body: people[0].Body}
	body.Settle(pose.Motions["stand"])
	body.Watch(pose.Motions["stand"], 1, comboEvery, func(_ int, p pose.Pose) { stands = p })

	row := 0
	for c, steps := range strips {
		col := 0
		anim := creature.Animator{Kind: kind, Eases: true}
		first := steps[0].Blow()
		keeper := [3]float64{first.Range * 0.8, 0, 0}
		at, way := [3]float64{}, 0.0
		var ground []telegraph.Telegraph
		clock, slump := 0.0, 0.0
		for i := range steps {
			s, a := &steps[i], steps[i].Blow()
			t := creature.Timing{Attack: a, Shift: s.Delay}
			until, rest := a.WindUp+s.Delay, 0.0
			if i == len(steps)-1 {
				rest = rests[c]
				t.Rest = rest - (a.RecoverEnd - a.WindUp)
				until += rest
			} else {
				until += steps[i+1].After
			}
			aim := keeper
			if i > 0 && !s.Aim {
				aim = [3]float64{at[0] + math.Cos(way)*a.Range*0.6, 0, at[2] + math.Sin(way)*a.Range*0.6}
			}
			sh, facing := comboShape(a, at, aim)
			way = facing
			far := math.Hypot(aim[0]-at[0], aim[2]-at[2])
			ground = append(ground, telegraph.Telegraph{Shape: sh, Start: clock, WindUp: a.WindUp + s.Delay})
			moments := comboMoments(s, rest)
			from := at
			for n := 0; float64(n)*comboEvery < until; n++ {
				since := float64(n) * comboEvery
				anim.Advance(creature.Input{}, comboEvery)
				if left := until - since; rest > 0 && since >= a.WindUp+s.Delay {
					slump = min(1, left/comboGlint, slump+8*comboEvery)
				}
				anim.Slump(slump)
				anim.PlayAttackAt(a, kind.ClipAt(t, since), far)
				f := a.Forward(a.Clock(since, s.Delay), far)
				at = [3]float64{from[0] + math.Cos(way)*f, 0, from[2] + math.Sin(way)*f}
				if len(moments) == 0 || since < moments[0].at-1e-9 {
					continue
				}
				mo := moments[0]
				moments = moments[1:]
				stance, lift := anim.Stance(nil)
				who := &figure.Figure{Model: &beast, Stance: stance, Lift: lift, X: float32(at[0]), Z: float32(at[2]), Yaw: float32(way), Squash: float32(anim.Squash()), Sun: 1, Hidden: anim.Hidden()}
				me := &figure.Figure{Model: &people[0], Pose: stands, X: float32(keeper[0]), Yaw: math.Pi, Sun: 1, Main: people[0].Weapon, Off: people[0].Shield}
				now := clock + since
				var e impact.Effects
				spent := since - a.WindUp - s.Delay
				if left := rest - spent; rest > 0 && left <= comboGlint {
					high := kind.Tall
					e.BurstFor(1, "cue", "glint", 7, [3]float64{at[0], high * 0.6, at[2]}, [3]float64{0, 1, 0}, impact.ClearOf(high))
					for p := 0.0; p < comboGlint-left-1e-9; p += tick {
						e.Pass(math.Min(tick, comboGlint-left-p))
					}
				}
				scene := shown{cast: func() { figure.CastShadow(who) }, draw: func() { who.Draw(); me.Draw() }, sun: 1}
				scene.extra = func(l rl.Camera3D) {
					telegraph.Draw(ground, now)
					e.DrawThrown(l, &puffs)
					e.DrawAbilities(l, &puffs)
					e.DrawCreatureEffects(l)
					if rest > 0 {
						sin, cos := math.Sincos(way)
						figure.DrawStars([3]float64{at[0] + cos*kind.Over[0], kind.Over[1], at[2] + sin*kind.Over[0]}, creature.StarsShow(spent, spent-rest), max(0, spent)/creature.StarsTurn, l.Position)
					}
				}
				tilt, round := comboPitch*math.Pi/180, comboTurn*math.Pi/180
				eye := rl.NewVector3(float32(keeper[0]+comboBoom*math.Cos(tilt)*math.Cos(round)), float32(1.6+comboBoom*math.Sin(tilt)), float32(comboBoom*math.Cos(tilt)*math.Sin(round)))
				look := rl.Camera3D{Position: eye, Target: rl.NewVector3(float32(keeper[0]/2), 1.6, 0), Up: rl.NewVector3(0, 1, 0), Fovy: comboView}
				st.light(scene)
				rl.BeginTextureMode(shot)
				rl.ClearBackground(sky)
				st.sceneThrough(scene, look)
				rl.EndTextureMode()
				if col == comboCols {
					col, row = 0, row+1
				}
				x, y := col*comboCellW, titleRoom+row*(comboCellH+labelRoom)
				col++
				rl.BeginTextureMode(sheet)
				rl.DrawTexturePro(shot.Texture, rl.NewRectangle(0, 0, float32(shot.Texture.Width), -float32(shot.Texture.Height)),
					rl.NewRectangle(float32(x), float32(y), comboCellW-4, comboCellH), rl.Vector2{}, 0, rl.White)
				rl.DrawText(fmt.Sprintf("%d %s %s %.2f s", i+1, a.Name, mo.name, since), int32(x)+6, int32(y+comboCellH)+3, 16, ink)
				rl.EndTextureMode()
			}
			clock += until
		}
		row++
	}
	img := rl.LoadImageFromTexture(sheet.Texture)
	if img == nil || img.Width == 0 {
		return errors.New("could not read the strip back from the graphics card")
	}
	defer rl.UnloadImage(img)
	rl.ImageFlipVertical(img)
	if !rl.ExportImage(*img, out) {
		return fmt.Errorf("could not save the strip to %s", out)
	}
	fmt.Printf("%s: the combos of %s, %dx%d\n", out, kind.Name, w, h)
	return nil
}
