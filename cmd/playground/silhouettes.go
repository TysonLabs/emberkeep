package main

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"slices"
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

// silhouetteItems gives what the hands hold with a weapon in the game: the
// Sword & Shield is two things, each other weapon one.
func silhouetteItems(models []figure.Model, fam progress.Type) (main, off *figure.Item, err error) {
	names := map[progress.Type][]string{progress.SwordShield: {"Arming sword", "Keep shield"}, progress.Bow: {figure.BowName}, progress.FireStaff: {figure.StaffName}, progress.EmberCenser: {figure.CenserName}}[fam]
	if later := laterShapes[fam]; later != nil {
		for _, it := range later() {
			if it.Slot == figure.OffHand {
				off = it
			} else {
				main = it
			}
		}
		return main, off, nil
	}
	if len(names) == 0 {
		return nil, nil, fmt.Errorf("no items are named for %s", fam.ID())
	}
	items := append(figure.Items(models), figure.StarterItems(false)...)
	for _, name := range names {
		i := slices.IndexFunc(items, func(it *figure.Item) bool { return it.Name == name })
		switch {
		case i < 0:
			return nil, nil, fmt.Errorf("there is no %s for the hands", name)
		case items[i].Slot == figure.OffHand:
			off = items[i]
		default:
			main = items[i]
		}
	}
	return main, off, nil
}

// laterShapes are what the hands hold of the weapons after the first four, as
// they look at level 1. What is worn is not in it.
var laterShapes = map[progress.Type]func() []*figure.Item{
	progress.GreatAxe:     func() []*figure.Item { return []*figure.Item{figure.GreatAxe(0, false).Main} },
	progress.Spear:        func() []*figure.Item { return []*figure.Item{figure.SpearItem(false)} },
	progress.TwinDaggers:  func() []*figure.Item { return figure.TwinDaggersItems(0, false) },
	progress.Crossbow:     func() []*figure.Item { return []*figure.Item{figure.CrossbowItem(false)} },
	progress.ThrowingAxes: func() []*figure.Item { return figure.ThrowingAxesItems(0, false) },
	progress.Sling:        func() []*figure.Item { return figure.SlingItems(0, 0, false) },
	progress.FrostStaff:   func() []*figure.Item { return []*figure.Item{figure.FrostStaff(0, false).Main} },
	progress.StormRod:     func() []*figure.Item { return []*figure.Item{figure.StormRodItem(false)} },
	progress.StoneWand:    func() []*figure.Item { return []*figure.Item{figure.StoneWandItem(false)} },
	progress.WardingBell:  func() []*figure.Item { return figure.WardingBellItems(0, false) },
	progress.WarDrum:      func() []*figure.Item { return []*figure.Item{figure.WarDrum(0, false).Main} },
	progress.HerbSatchel:  func() []*figure.Item { return []*figure.Item{figure.HerbSatchel(0, 0, false).Main} },
}

func saveSilhouettes(weapon, out string) error {
	fam, ok := progress.Type(0), false
	var ids []string
	for _, f := range progress.AllBuilt() {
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
	models := figure.Shapes()
	m := &models[0]
	main, off, err := silhouetteItems(models, fam)
	if err != nil {
		return err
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
