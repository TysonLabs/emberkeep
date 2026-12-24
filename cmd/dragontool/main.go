// Command dragontool draws the dragon under the mountain and its egg (#473)
// to a picture, with no window and no graphics card. See docs/dragon.md.
//
//	go run ./cmd/dragontool -out d.png                            from all sides, asleep
//	go run ./cmd/dragontool -out d.png -move look_up              a movement, moment by moment
//	go run ./cmd/dragontool -out d.png -move idle -at 9,12 -view face
//	go run ./cmd/dragontool -out e.png -egg tap                   the egg's
//	go run ./cmd/dragontool -out d.png -all                       every movement, a row each
//	go run ./cmd/dragontool -count                                how many faces there are
package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/dragon"
)

// The places to look from: the eye, what it looks at, and the lens in
// degrees from top to bottom.
type look struct {
	name     string
	eye, mid dragon.V3
	lens     float64
}

var looks = []look{
	{"front", dragon.V3{-6, 15, 62}, dragon.V3{0, 6, 0}, 40},
	{"face", dragon.V3{-4, 9, 46}, dragon.V3{2.5, 9, 12}, 38},
	{"keeper", dragon.V3{-3, 2.69, 32}, dragon.V3{0, 6, 10}, 60},
	{"above", dragon.V3{0, 72, 30}, dragon.V3{0, 0, 0}, 38},
	{"left", dragon.V3{-62, 14, 8}, dragon.V3{0, 5, 0}, 36},
	{"right", dragon.V3{62, 14, 14}, dragon.V3{0, 5, 0}, 36},
	{"back", dragon.V3{8, 16, -66}, dragon.V3{0, 5, 0}, 36},
	{"egg", dragon.V3{-2.4, 4.2, 14.5}, dragon.V3{-1, 2.2, 6.2}, 38},
}

func main() {
	out := flag.String("out", "dragon.png", "the picture to write")
	move := flag.String("move", "", "a movement of the dragon: "+strings.Join(dragon.Moves, ", ")+"; empty for all sides of it asleep")
	egg := flag.String("egg", "", "a movement of the egg alone: "+strings.Join(dragon.EggMoves, ", "))
	all := flag.Bool("all", false, "every movement of the dragon, a row each")
	view := flag.String("view", "", "where to look from: front, face, keeper, above, left, right, back or egg")
	at := flag.String("at", "", "the seconds of the pictures, with commas between (default: -frames of them, evenly)")
	frames := flag.Int("frames", 6, "how many moments of a movement")
	cols := flag.Int("cols", 3, "pictures in a row")
	size := flag.String("size", "640x400", "one picture's size")
	keeper := flag.Bool("keeper", true, "stand a keeper there, for the size")
	loose := flag.Bool("loose", false, "the corner of the egg's blanket has slipped")
	coarse := flag.Bool("coarse", false, "with the larger voxels of a slow computer")
	count := flag.Bool("count", false, "write how many faces and parts there are, and no picture")
	flag.Parse()
	if *count {
		counts()
		return
	}
	if err := run(*out, *move, *egg, *all, *view, *at, *frames, *cols, *size, *keeper, *loose, !*coarse); err != nil {
		fmt.Fprintln(os.Stderr, "dragontool:", err)
		os.Exit(1)
	}
}

func counts() {
	of := func(name string, parts []dragon.Part, p dragon.Pose) {
		all, shown, n := 0, 0, 0
		for _, q := range parts {
			all += len(q.Quads)
			if p.Shows(q.Show) {
				shown += len(q.Quads)
				n++
			}
		}
		fmt.Printf("%s: %d faces in all, %d shown at a time in %d parts\n", name, all, shown, n)
	}
	of("dragon", dragon.Sculpt(true), dragon.New().Pose())
	of("dragon, coarse", dragon.Sculpt(false), dragon.New().Pose())
	of("egg", dragon.SculptEgg(), dragon.NewEgg().Pose())
}

type shot struct {
	move, egg string
	t         float64
	look      look
}

func run(out, move, egg string, all bool, view, at string, frames, cols int, size string, keeper, loose, fine bool) error {
	var w, h int
	if _, err := fmt.Sscanf(size, "%dx%d", &w, &h); err != nil || w < 16 || h < 16 || w > 4096 || h > 4096 {
		return fmt.Errorf("-size %q: want for example 640x400", size)
	}
	if frames < 1 || cols < 1 {
		return fmt.Errorf("-frames and -cols are 1 or more")
	}
	from := func(name string) (look, error) {
		if i := slices.IndexFunc(looks, func(l look) bool { return l.name == name }); i >= 0 {
			return looks[i], nil
		}
		return look{}, fmt.Errorf("-view: there is no %q", name)
	}
	var times []float64
	for _, s := range strings.Split(at, ",") {
		if s == "" {
			continue
		}
		t, err := strconv.ParseFloat(s, 64)
		if err != nil || !(t >= 0 && t <= 600) {
			return fmt.Errorf("-at: %q is not a number from 0 to 600", s)
		}
		times = append(times, t)
	}
	evenly := func(long float64) []float64 {
		if times != nil {
			return times
		}
		var ts []float64
		for i := range frames {
			ts = append(ts, long*(float64(i)+0.5)/float64(frames))
		}
		return ts
	}
	var shots []shot
	switch {
	case all:
		cols = frames
		if times != nil {
			cols = len(times)
		}
		l, err := from(or(view, "face"))
		if err != nil {
			return err
		}
		for _, m := range dragon.Moves {
			for _, t := range evenly(dragon.Seconds(m)) {
				shots = append(shots, shot{move: m, t: t, look: l})
			}
		}
	case egg != "":
		if dragon.EggSeconds(egg) == 0 {
			return fmt.Errorf("-egg: there is no %q", egg)
		}
		l, err := from(or(view, "egg"))
		if err != nil {
			return err
		}
		for _, t := range evenly(dragon.EggSeconds(egg)) {
			shots = append(shots, shot{move: dragon.SleepOpen, egg: egg, t: t, look: l})
		}
	case move == "" && view == "":
		for _, l := range looks[:7] {
			shots = append(shots, shot{move: dragon.Sleep, t: 1, look: l})
		}
		shots = append(shots, shot{move: dragon.SleepOpen, t: 6, look: looks[2]}, shot{move: dragon.Idle, t: 1, look: looks[1]})
	default:
		m := or(move, dragon.Sleep)
		if dragon.Seconds(m) == 0 {
			return fmt.Errorf("-move: there is no %q", m)
		}
		l, err := from(or(view, "face"))
		if err != nil {
			return err
		}
		for _, t := range evenly(dragon.Seconds(m)) {
			shots = append(shots, shot{move: m, t: t, look: l})
		}
	}
	cols = min(cols, len(shots))
	img := image.NewRGBA(image.Rect(0, 0, cols*w, (len(shots)+cols-1)/cols*h))
	for i, s := range shots {
		s.draw(img, i%cols*w, i/cols*h, w, h, keeper, loose, fine)
	}
	f, err := os.Create(out)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

func or(a, b string) string {
	if a == "" {
		return b
	}
	return a
}

// before is what the dragon does before a movement, as in the quest.
func before(move string) string {
	switch move {
	case dragon.Idle, dragon.HideFace:
		return dragon.Idle
	case dragon.Pat, dragon.SleepOpen:
		return dragon.SleepOpen
	case dragon.Hum:
		return dragon.Stir
	}
	return dragon.Sleep
}

func (s shot) draw(img *image.RGBA, x0, y0, w, h int, keeper, loose, fine bool) {
	const step = 1.0 / 60
	d, e := dragon.New(), dragon.NewEgg()
	e.Loose = loose
	first := before(s.move)
	d.Play(first)
	for t := 0.0; t < 5; t += step {
		d.Update(step)
	}
	d.Play(s.move)
	if s.egg != "" {
		e.Play(s.egg)
	}
	for t := step / 2; t < s.t; t += step {
		d.Update(step)
		e.Update(step)
	}
	p := newPicture(w, h, s.look)
	p.body(dragon.Sculpt(fine), d.Pose(), dragon.V3{})
	p.body(dragon.SculptEgg(), e.Pose(), dragon.EggAt)
	p.fire(dragon.FireAt)
	if keeper && s.egg == "" {
		at := dragon.V3{-13, 0, 24}
		if s.move == dragon.Pat {
			at = dragon.PatAt
		}
		p.keeper(at)
	}
	p.finish(img, x0, y0)
}
