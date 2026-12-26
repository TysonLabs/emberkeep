package main

import (
	"cmp"
	"fmt"
	"math"
	"os"
	"path/filepath"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// A reel shows all a creature can do, one thing after another, on the
// move: playground reel DIR [FRAMES-DIR]. DIR holds creature.json, its
// parts and an animation folder. With FRAMES-DIR it saves a picture of
// every twelfth of a second there and exits. A number after it, "" for no
// folder, is the one scene to show.

type scene struct {
	says  string
	long  float64
	speed float64 // blocks a second
	clip  string  // played over and over
	gap   float64 // seconds before it, and between two
	far   float64 // how far the camera stands, or 0
	side  float64 // where the camera goes for it, in radians round him; 0 leaves it
}

var reelScenes = []scene{
	{"Standing: breathes, sniffs, blinks, ears twitch, looks about", 7, 0, "", 0, 0, 0.75},
	{"Habit: nibbles an acorn", 3.6, 0, "nibble", .2, 0, 0.35},
	{"Habit: scratches his ear", 2.8, 0, "scratch", .2, 0, -1.1},
	{"Habit: hears something", 3.4, 0, "listen", .2, 0, 0.4},
	{"Habit: cheeky tail shake", 3.2, 0, "cheeky", .2, 0, 0.5},
	{"Walk", 4.5, 1.5, "", 0, 0, 0.75},
	{"Walk and shoot", 4.4, 1.5, "attack", .4, 0, 1.0},
	{"Run", 4.5, 5, "", 0, 0, 0.75},
	{"Run and shoot", 4.4, 5, "attack", .4, 0, 1.0},
	{"Shot 1: aimed (the one in the game)", 2.6, 0, "attack", .6, 0, 0.9},
	{"Shot 2: hop shot", 2.6, 0, "attack_hop", .6, 0, 0.9},
	{"Shot 3: spin shot", 2.6, 0, "attack_spin", .6, 0, 0.9},
	{"Shot 4: scatter (in the game)", 3.0, 0, "special", .6, 0, 0.9},
	{"Run into a hop shot", 4.4, 5, "attack_hop", .4, 0, 1.0},
	{"Run into a spin shot", 4.4, 5, "attack_spin", .4, 0, 1.0},
	{"Mood: out of acorns", 1.3, 0, "empty", .3, 0, 0.5},
	{"Mood: panics", 3, 6, "panic", 0, 0, 1.0},
	{"Mood: digs for more", 2.8, 0, "dig", .3, 0, 0.7},
	{"Mood: gloats", 2.8, 0, "cheeky", .3, 0, 0.5},
	{"Mood: puffed out", 2.8, 0, "puffed", .3, 0, 0.6},
	{"Mood: his own acorn hit him", 3, 0, "dazed", .3, 0, 0.6},
	{"New: the giant acorn bomb", 5.4, 0, bombScene, .7, 10.5, 1.3},
	{"New: the acorn bazooka", 5.2, 0, bazookaScene, .7, 8.5, 1.35},
	{"New: uh-oh, a keeper!", 2.1, 0, "spots", .3, 0, 0.4},
	{"New: the one that got away is back", 3.2, 0, boastScene, .3, 0, 0.35},
	{"New: a blow lands", 1.2, 0, "hurt", .35, 0, 0.6},
	{"New: his greatest role", 3.6, 0, deathScene, .4, 4.6, 0.7},
}

// boastScene and deathScene are the clips he plays with his bandage on, and
// once, and then lies there.
const (
	boastScene = "boast"
	deathScene = "death"
)

// bombScene is the giant acorn's clip.
const bombScene = "bomb"

type nut struct{ at, v [3]float64 }

func runReel(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("reel: say the creature's folder")
	}
	dir := args[0]
	from := filepath.Join(dir, "animation")
	k, err := creature.ReadKind(os.DirFS(dir), dir, os.DirFS(from), from)
	if err != nil {
		return err
	}
	save := ""
	flags := uint32(rl.FlagWindowResizable | rl.FlagMsaa4xHint | rl.FlagVsyncHint)
	if len(args) > 1 && args[1] != "" {
		save, flags = args[1], rl.FlagWindowHidden|rl.FlagMsaa4xHint
	}
	rl.SetTraceLogLevel(rl.LogWarning)
	rl.SetConfigFlags(flags)
	rl.InitWindow(1280, 800, k.Name+": the reel")
	defer rl.CloseWindow()
	rl.SetTargetFPS(120)
	m, err := figure.LoadCreature(k)
	if err != nil {
		return err
	}
	st, err := newStage()
	if err != nil {
		return err
	}
	a := creature.Animator{Kind: k, Seed: 3}
	var (
		s                   rig.Stance
		x, z, yaw, speed    float64
		at, t               = 0, 0.0
		turn, up, far, look = 0.75, 0.16, 3.9, 0.0
		high                = 0.8
		ahead               = 0.0 // of him, where the camera looks
		nuts                []nut
		big                 = newBomb()
		paused, slow        bool
		was                 = -1.0
		shot                int
		dragged             = -1
	)
	const round = 4.5 // the radius it runs round, in blocks
	z = -round
	only := 0
	if len(args) > 2 {
		fmt.Sscan(args[2], &only)
		at = only - 1
	}
	for n := 0; !rl.WindowShouldClose(); n++ {
		dt := float64(rl.GetFrameTime())
		if save != "" {
			dt = 1.0 / 60
		}
		dt = math.Min(dt, 0.05)
		go2 := func(i int) { at, t, was = (i+len(reelScenes))%len(reelScenes), 0, -1 }
		switch {
		case rl.IsKeyPressed(rl.KeyRight):
			go2(at + 1)
		case rl.IsKeyPressed(rl.KeyLeft):
			go2(at - 1)
		case rl.IsKeyPressed(rl.KeyR):
			go2(at)
		case rl.IsKeyPressed(rl.KeySpace):
			paused = !paused
		case rl.IsKeyPressed(rl.KeyS):
			slow = !slow
		}
		if rl.IsMouseButtonDown(rl.MouseButtonLeft) {
			dragged = at // the camera stays where it is put, for this scene
			d := rl.GetMouseDelta()
			turn, up = turn+float64(d.X)*0.008, math.Max(-0.05, math.Min(1.4, up+float64(d.Y)*0.006))
		}
		far = math.Max(1.6, math.Min(14, far*math.Pow(0.92, float64(rl.GetMouseWheelMove()))))
		if slow {
			dt *= 0.25
		}
		if paused {
			dt = 0
		}
		c := reelScenes[at]
		if t += dt; t >= c.long {
			if !rl.IsKeyDown(rl.KeyL) && (only == 0 || at != only-1 || save != "") { // hold L to stay in this one
				at = (at + 1) % len(reelScenes)
				if (at == 0 || only > 0) && save != "" {
					return nil
				}
			}
			t, was = 0, -1
			c = reelScenes[at]
		}
		speed += (c.speed - speed) * (1 - math.Exp(-5*dt))
		if c.speed == 0 && speed < 0.02 {
			speed = 0
		}
		spin := speed / round
		yaw += spin * dt
		x, z = x+math.Cos(yaw)*speed*dt, z+math.Sin(yaw)*speed*dt
		if dt > 0 {
			a.Advance(creature.Input{Forward: speed, Turn: spin}, dt)
		}
		shift := 0.0
		if clip := k.Clips[c.clip]; clip != nil {
			since := math.Mod(t, clip.Length()+c.gap) - c.gap
			if c.far > 0 { // once: what he threw is still about after it
				since = t - c.gap
			}
			if c.clip == deathScene && since >= 0 {
				since = math.Min(since, clip.Length()-1e-6)
			}
			a.PlayClip(clip, since)
			shift = a.Shift()
			if was < clip.Hit && since >= clip.Hit && (c.clip[0] == 'a' || c.clip == "special") {
				for i := 0; i < 1+2*btoi(c.clip == "special"); i++ {
					w, v := yaw, 15.0
					if c.clip == "special" {
						w, v = yaw+float64(i-1)*0.9, 4
					}
					nuts = append(nuts, nut{[3]float64{x + 0.9*math.Cos(w), 1.0 + a.Raised(), z + 0.9*math.Sin(w)}, [3]float64{v * math.Cos(w), 1.6 + float64(btoi(c.clip == "special"))*3, v * math.Sin(w)}})
				}
			}
			was = since
		} else {
			a.PlayClip(nil, 0)
		}
		stance, lift := a.Stance(s)
		s = stance
		f := &figure.Figure{Model: &m, X: float32(x + shift*math.Cos(yaw)), Z: float32(z + shift*math.Sin(yaw)), Yaw: float32(yaw), Stance: s, Lift: lift, Hidden: a.Hidden(), Squash: float32(a.Squash()), Sun: 1}
		if c.clip == boastScene {
			f.Look = "grudge"
		}
		look += math.Remainder(yaw-look, 2*math.Pi) * (1 - math.Exp(-3*dt))
		if n == 0 {
			look = yaw
		}
		if dragged != at && dt > 0 {
			turn += (c.side - turn) * (1 - math.Exp(-4*dt))
			if to := cmp.Or(c.far, 3.9); c.far > 0 || at > 0 && reelScenes[at-1].far > 0 && t < 1 {
				far += (to - far) * (1 - math.Exp(-5*dt))
			}
		}
		high += (0.8 + 0.6*a.Raised() - high) * (1 - math.Exp(-8*dt))
		if c.far > 0 {
			ahead += (map[string]float64{bombScene: bombFar * 0.5, bazookaScene: 0}[c.clip] - ahead) * (1 - math.Exp(-3*dt))
		} else {
			ahead *= math.Exp(-5 * dt)
		}
		w := look + turn
		ax, az := x+ahead*math.Cos(yaw), z+ahead*math.Sin(yaw)
		eye := [3]float32{float32(ax + far*math.Cos(up)*math.Cos(w)), float32(high + far*math.Sin(up)), float32(az + far*math.Cos(up)*math.Sin(w))}
		who := shown{sun: 1, cast: func() { figure.CastShadow(f) }, draw: f.Draw, extra: func(rl.Camera3D) {
			keep := nuts[:0]
			for _, q := range nuts {
				for i := range q.at {
					q.at[i] += q.v[i] * dt
				}
				q.v[1] -= 9 * dt
				if q.at[1] < 0.06 && q.v[1] < 0 {
					q.at[1], q.v[1] = 0.06, -q.v[1]*0.45
					q.v[0], q.v[2] = q.v[0]*0.6, q.v[2]*0.6
				}
				p := rl.NewVector3(float32(q.at[0]), float32(q.at[1]), float32(q.at[2]))
				rl.DrawCube(p, 0.15, 0.17, 0.15, rl.NewColor(196, 122, 44, 255))
				p.Y += 0.09
				rl.DrawCube(p, 0.18, 0.07, 0.18, rl.NewColor(83, 50, 28, 255))
				if math.Hypot(q.v[0], q.v[2]) > 0.4 && math.Hypot(q.at[0], q.at[2]) < 24 {
					keep = append(keep, q)
				}
			}
			nuts = keep
			if c.clip == bazookaScene {
				r, _ := f.Where("hand_r")
				big.bazooka(was, r, x, z, yaw, shift, a.Raised(), dt)
				big.fly(dt)
			}
			if c.clip == bombScene {
				l, _ := f.Where("hand_l")
				r, _ := f.Where("hand_r")
				big.draw(was, [3]float64{(l[0] + r[0]) / 2, (l[1] + r[1]) / 2, (l[2] + r[2]) / 2}, x, z, yaw, dt)
			}
		}}
		rl.BeginDrawing()
		rl.ClearBackground(sky)
		st.light(who)
		st.scene(who, eye, [3]float32{float32(ax), float32(high), float32(az)})
		rl.DrawText(fmt.Sprintf("%d of %d   %s", at+1, len(reelScenes), c.says), 24, 20, 28, ink)
		if save == "" {
			rl.DrawText("left / right: choose   L (hold): stay   R: again   S: slow   space: stop   drag and wheel: look", 24, int32(rl.GetScreenHeight())-34, 18, ink)
		}
		rl.EndDrawing()
		if save != "" && n%5 == 0 {
			img := rl.LoadImageFromScreen()
			rl.ImageResize(img, 480, 300)
			rl.ExportImage(*img, filepath.Join(save, fmt.Sprintf("%02d-%04d.png", at+1, shot)))
			rl.UnloadImage(img)
			shot++
		}
	}
	return nil
}
