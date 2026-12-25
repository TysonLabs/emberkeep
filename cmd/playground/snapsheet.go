package main

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/creature"
)

// -snap with -at takes the window's picture at chosen moments of the
// movement, in whatever view the window shows: first person, side by side
// or third person, with the hit preview and the overlays. One moment saves
// one picture; more save a sheet of them, each labelled as an action sheet
// labels its cells. This is how first-person moments are pictured without
// driving the window by hand.

// shot is one moment -snap -at pictures.
type shot struct {
	t     float64 // seconds into the first playing
	label string
	hit   bool
	// ability and view, for -vfx-sheet: the ability effect the stage
	// plays and the view it is pictured in.
	ability string
	view    int
}

// The frames a -snap -at takes: the first picture at snapAfter, then one
// every shotEvery frames. Each moment is jumped to shotSettle frames before
// its picture, so the drawing has caught up with it.
const (
	shotEvery  = 4
	shotSettle = 2
)

// snapShots gives the moments -at asks the window to picture.
func (v *viewer) snapShots(at []string) ([]shot, error) {
	if len(at) == 0 {
		return nil, nil
	}
	out := make([]shot, 0, len(at))
	if k := v.beast.Kind; k != nil {
		if v.fx.defeat {
			for i, asked := range at {
				t, said, err := defeatTimeNamed(asked)
				if err != nil {
					return nil, err
				}
				label := fmt.Sprintf("%d  %d ms", i+1, int(math.Round(t*1000)))
				if said != "" {
					label += "  " + said
				}
				out = append(out, shot{t: t, label: label})
			}
			return out, nil
		}
		if c := v.beastClip(); c != nil && !spinning && (k.Attack == nil || !creature.Motions[v.motions[v.motion]].Attack) {
			return clipShots(c, at)
		}
		if k.Attack == nil || !creature.Motions[v.motions[v.motion]].Attack {
			return nil, errors.New("-at with -snap picks moments of a creature's attack: use -motion attack")
		}
		for i, asked := range at {
			t, said, err := attackTimeNamed(k.Attack, asked)
			if err != nil {
				return nil, err
			}
			label, hit := attackLabel(i, k.Attack, t, said, v.telegraph)
			out = append(out, shot{t: t, label: label, hit: hit})
		}
		return out, nil
	}
	for i, asked := range at {
		t, said, err := v.clip.timeNamed(asked)
		if err != nil {
			return nil, err
		}
		label, hit := v.clip.momentLabel(i, t, said)
		out = append(out, shot{t: t, label: label, hit: hit})
	}
	return out, nil
}

// clipShots gives the moments of a creature's clip that is not an attack
// of the game's: its hit, when it has one, or a time in ms.
func clipShots(c *creature.Clip, at []string) ([]shot, error) {
	var out []shot
	for i, asked := range at {
		t := c.Hit
		if name := strings.TrimSpace(asked); name != "hit" || c.Area == nil {
			ms, err := strconv.ParseFloat(name, 64)
			if err != nil || !(ms >= 0 && ms <= c.Length()*1000) {
				return nil, fmt.Errorf("-at %q: a time in this clip is from 0 to %d ms", asked, int(math.Round(c.Length()*1000)))
			}
			t = ms / 1000
		}
		out = append(out, shot{t: t, label: fmt.Sprintf("%d  %d ms", i+1, int(math.Round(t*1000))), hit: c.Area != nil && math.Abs(t-c.Hit) < nearly})
	}
	return out, nil
}

// shotJump and shotTake say whether frame is when the k'th moment is
// jumped to, and when it is pictured.
func shotJump(frame, k int) bool { return frame == snapAfter+k*shotEvery-shotSettle }
func shotTake(frame, k int) bool { return frame == snapAfter+k*shotEvery }

// jumpForShot selects a picture's moment and makes the first-person safe-area
// counts refresh while that moment is drawn. Shots are closer together than
// the counts' ordinary refresh interval, so leaving the old count current
// would label later pictures with an earlier moment's pixels.
func (v *viewer) jumpForShot(s shot, frame int) {
	if s.ability != "" {
		fx := v.fx
		fx.ability = s.ability
		v.preview(fx)
		v.view = s.view
	}
	v.jump(s.t)
	if s.hit {
		v.landed = v.clock // HIT shows on a frame that crossed the hit too
	}
	v.fp.countedAt = frame + 1 // drawFirst treats a future count as stale
}

// The sizes of a sheet of window pictures, in pixels.
const (
	shotTitle = 34 // the title's band at the top
	shotLabel = 26 // each picture's label below it
	shotGap   = 8
	shotWrap  = 3 // pictures in a row, at most
)

// shotSheetSize gives the size of a sheet of n pictures, each w by h, and
// how many are in a row.
func shotSheetSize(n, w, h int) (sw, sh, cols int) {
	cols = min(n, shotWrap)
	rows := (n + cols - 1) / cols
	return shotGap + cols*(w+shotGap), shotTitle + rows*(h+shotLabel+shotGap), cols
}

// saveShots saves the pictures taken: the one picture as it is, or more on
// a sheet at half size, titled and labelled.
func saveShots(path, title string, shots []shot, pics []*rl.Image) error {
	if len(pics) == 1 {
		if !rl.ExportImage(*pics[0], path) {
			return fmt.Errorf("could not save the picture to %s", path)
		}
		return nil
	}
	w, h := int(pics[0].Width)/2, int(pics[0].Height)/2
	sw, sh, cols := shotSheetSize(len(pics), w, h)
	sheet := rl.GenImageColor(sw, sh, paper)
	defer rl.UnloadImage(sheet)
	rl.ImageDrawText(sheet, shotGap, 8, title, 20, ink)
	for i, p := range pics {
		x := shotGap + (i%cols)*(w+shotGap)
		y := shotTitle + (i/cols)*(h+shotLabel+shotGap)
		src := rl.Rectangle{Width: float32(p.Width), Height: float32(p.Height)}
		dst := rl.Rectangle{X: float32(x), Y: float32(y), Width: float32(w), Height: float32(h)}
		rl.ImageDrawImagePro(sheet, p, src, dst, rl.Vector2{}, 0, rl.White)
		col := ink
		if shots[i].hit {
			col = hitInk
		}
		rl.ImageDrawText(sheet, int32(x)+4, int32(y+h)+5, shots[i].label, 16, col)
	}
	if !rl.ExportImage(*sheet, path) {
		return fmt.Errorf("could not save the sheet to %s", path)
	}
	return nil
}

// shotTitleFor is a sheet's title: the character, the movement, the view
// and the moments.
func (v *viewer) shotTitleFor(at []string) string {
	view := v.view
	if v.beast.Kind != nil {
		view = thirdView // creatures are always drawn in third person
	}
	title := fmt.Sprintf("%s: %s, %s, at %s", v.models[v.model].Name, v.motions[v.motion], viewNames[view], strings.Join(at, ", "))
	if v.telegraph && v.beast.Kind != nil {
		title += ", the telegraph on " + strings.ToLower(v.fx.block.String())
	}
	if v.fx.on {
		title += ", " + v.fx.describe()
	} else if v.fx.defeat {
		title += ", defeat"
	}
	return title
}
