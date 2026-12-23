package main

import (
	"errors"
	"fmt"
	"io"
	"math"

	"github.com/TysonLabs/emberkeep/internal/synth"
)

// compare puts two sounds side by side, or every named sound of two data
// folders.
func compare(b *book, against string, names []string, variations int, out string, w io.Writer) error {
	var old, now []item
	if against == "" {
		var err error
		if now, err = b.pick(names, variations); err != nil {
			return err
		}
		if len(names) == 2 && len(now) != 2 { // hits.stone hits.soft: the first of each
			now = nil
			for _, n := range names {
				one, err := b.pick([]string{n}, 1)
				if err != nil {
					return err
				}
				now = append(now, one[0])
			}
		}
		if len(now) != 2 {
			return errors.New("compare takes two sounds, or -against an older data folder")
		}
		old, now = now[:1], now[1:]
	} else {
		o, err := open(against)
		if err != nil {
			return err
		}
		all, err := b.pick(names, variations)
		if err != nil {
			return err
		}
		for _, it := range all {
			switch {
			case it.recipe == nil:
				return errors.New("-against compares recipes, not files")
			case o.tables.Recipes[it.name] == nil:
				fmt.Fprintf(w, "%s: new\n", it.label())
			default:
				old, now = append(old, o.item(it.name, it.variation)), append(now, it)
			}
		}
		if len(names) == 0 {
			for _, n := range sorted(o.tables.Recipes) {
				if b.tables.Recipes[n] == nil {
					fmt.Fprintf(w, "%s: gone\n", n)
				}
			}
		}
	}
	type side struct {
		numbers
		like [][likeBands]float64
	}
	both := append(append([]item{}, old...), now...)
	sides := make([]side, len(both))
	err := each(both, func(i int, s *synth.Sound) error {
		sides[i] = side{measure(s), likeness(s)}
		return nil
	})
	if err != nil {
		return err
	}
	var show []item
	for i := range old {
		a, b := sides[i], sides[len(old)+i]
		d := apart(a.like, b.like)
		if against != "" && d < 0.05 && math.Abs(a.loud-b.loud) < 0.05 {
			continue
		}
		before, after := old[i], now[i]
		before.note, after.note = "before", "after"
		show = append(show, before, after)
		fmt.Fprintf(w, "%s to %s: %.1f dB apart\n", old[i].label(), now[i].label(), d)
		for _, r := range []struct {
			what, unit string
			a, b       float64
		}{{"length", "s", a.seconds, b.seconds}, {"loudness", "LUFS", a.loud, b.loud}, {"true peak", "dB", a.truePeak, b.truePeak}, {"middle", "Hz", a.bright, b.bright}} {
			fmt.Fprintf(w, "  %-10s %8.2f  to %8.2f %s\n", r.what, r.a, r.b, r.unit)
		}
	}
	if against != "" {
		fmt.Fprintf(w, "%d of %d sounds differ\n", len(show)/2, len(old))
	}
	if out != "" && len(show) > 0 {
		return sheet(show, out, w)
	}
	return nil
}
