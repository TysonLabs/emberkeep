package main

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"strings"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// The silhouette sheet (#478): each attack and skill of a weapon at its
// hit, as a black shape, from the side and from in front. It opens no
// window. The sheet has no words, so it can be shown to someone who has
// not seen it; the order is printed.

const (
	shapeCell = 300
	shapeGap  = 10
)

var shapeAngles = [...]float64{90, 35}

func saveSilhouettes(weapon, out string) error {
	fam, ok := progress.Family(0), false
	var ids []string
	for f := progress.Family(0); f < progress.Families; f++ {
		ids = append(ids, f.ID())
		if f.ID() == weapon {
			fam, ok = f, true
		}
	}
	if !ok {
		return fmt.Errorf("-silhouettes %q: want one of %s", weapon, strings.Join(ids, ", "))
	}
	if out == "" {
		return errors.New("-silhouettes needs -out")
	}
	m := &figure.Shapes()[0]
	main, off := m.Weapon, m.Shield
	for _, it := range figure.StarterItems(false) {
		if name := map[progress.Family]string{progress.Bow: figure.BowName, progress.FireStaff: figure.StaffName, progress.EmberCenser: figure.CenserName}[fam]; it.Name == name {
			main, off = it, nil
			if it.Slot == figure.OffHand {
				main, off = nil, it
			}
		}
	}
	w := combat.Of(fam)
	type shape struct {
		name string
		act  *pose.Action
	}
	shapes := []shape{{w.Basic.Name, w.Basic.Act}}
	for _, s := range w.Skills {
		shapes = append(shapes, shape{s.Name, s.Act})
	}
	const step = shapeCell + shapeGap
	sheet := image.NewRGBA(image.Rect(0, 0, step*len(shapes)+shapeGap, step*len(shapeAngles)+shapeGap))
	draw.Draw(sheet, sheet.Bounds(), image.NewUniform(color.RGBA{24, 22, 20, 255}), image.Point{}, draw.Src)
	for i, s := range shapes {
		fmt.Printf("%d  %s (%s)\n", i+1, s.name, s.act.Name)
		for row, angle := range shapeAngles {
			g := figure.SilhouetteAt(m, main, off, pose.Motions[s.act.Name], s.act.HitTime(), shapeCell, angle)
			for y := range shapeCell {
				for x := range shapeCell {
					c := color.RGBA{232, 220, 194, 255}
					if g.GrayAt(x, y).Y == 0 {
						c = color.RGBA{12, 10, 9, 255}
					}
					sheet.SetRGBA(shapeGap+i*step+x, shapeGap+row*step+y, c)
				}
			}
		}
	}
	f, err := os.Create(out)
	if err != nil {
		return err
	}
	if err := png.Encode(f, sheet); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
