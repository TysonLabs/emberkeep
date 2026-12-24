package main

import (
	"fmt"
	"io"
	"math"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/synth"
)

// The limits of check. docs/soundtool.md explains each.
const (
	truePeakMost = -0.5  // dBFS
	stepMost     = 0.05  // a start or an end, of the peak
	seamMost     = 3.0   // times the largest usual step
	meanMost     = 0.01  // DC
	quietLeast   = -60.0 // LUFS: below it nobody hears a sound
	leadMost     = 0.12  // seconds
	tailMost     = 1.0
	shortest     = 0.02
	alikeLeast   = 0.5 // dB apart
)

// band is how loud a family's sounds are in the game at their nearest, in
// LUFS of their loudest 400 ms with the event's gain.
type band struct{ least, most float64 }

// bands are by family. One that is not here has anyBand. Danger and the
// player's own blows are the loudest, what is heard all the time the
// quietest.
var (
	bands = map[string]band{
		"weapons": {-34, -12}, "skills": {-34, -10}, "creatures": {-36, -12}, "bosses": {-34, -9},
		"hits": {-32, -11}, "movement": {-46, -20}, "building": {-38, -14},
		"places": {-52, -18}, "keep": {-46, -14}, "wildlife": {-52, -20},
		"menus": {-46, -20}, "progress": {-36, -12}, "quests": {-40, -12},
		"music": {-42, -12},
		"mixes": {-30, -14}, "old_keeper": {-34, -12}, "echoes": {-34, -15}, "codex": {-38, -16},
	}
	anyBand = band{-52, -9}
)

// faults says what is wrong with one sound.
func faults(it item, n numbers) []string {
	var out []string
	bad := func(wrong bool, format string, a ...any) {
		if wrong {
			out = append(out, fmt.Sprintf(format, a...))
		}
	}
	if n.loud < quietLeast {
		return []string{fmt.Sprintf("silent: %.0f LUFS", n.loud)}
	}
	loop := it.recipe != nil && it.recipe.Loop != nil
	bad(n.peak >= -0.01, "clipping: its peak is %.1f dB", n.peak)
	bad(n.truePeak > truePeakMost, "true peak %.1f dB: at most %.1f (lower the recipe's peak)", n.truePeak, truePeakMost)
	bad(math.Abs(n.mean) > meanMost, "DC: it stands %.3f off the middle", n.mean)
	bad(n.seconds < shortest, "only %.0f ms long", n.seconds*1000)
	if loop {
		want := it.recipe.LengthMS - it.recipe.Loop.CrossMS
		bad(math.Abs(n.seconds*1000-want) > 1, "%.0f ms long, not %.0f", n.seconds*1000, want)
		bad(n.seam > seamMost, "a click at the loop's seam: a step %.0f times the usual", n.seam)
	} else {
		bad(n.start > stepMost, "a click at the start: it begins at %.0f%% of its peak", n.start*100)
		bad(n.end > stepMost, "a click at the end: it stops at %.0f%% of its peak", n.end*100)
		bad(n.lead > leadMost, "it is silent for its first %.0f ms", n.lead*1000)
		bad(n.tail > tailMost, "it is silent for its last %.1f s", n.tail)
	}
	if it.use.as != "" {
		family, _, _ := strings.Cut(it.name, ".")
		b, ok := bands[family]
		if !ok {
			b = anyBand
		}
		played := n.loud + db(it.use.gain)
		bad(played < b.least || played > b.most, "loudness %.0f LUFS as it is played: %s is from %.0f to %.0f", played, family, b.least, b.most)
	}
	return out
}

// check lists what is wrong and gives errFound when there is anything.
func check(items []item, long bool, w io.Writer) error {
	ns := make([]numbers, len(items))
	like := make([][][likeBands]float64, len(items))
	err := each(items, func(i int, s *synth.Sound) error {
		s.Loop = s.Loop && items[i].recipe != nil
		ns[i], like[i] = measure(s), likeness(s)
		return nil
	})
	if err != nil {
		return err
	}
	bad, seconds := 0, 0.0
	for i, it := range items {
		n := ns[i]
		seconds += n.seconds
		fs := faults(it, n)
		if it.recipe != nil && it.use.variations > 1 {
			for j := range i {
				if items[j].name != it.name || items[j].recipe == nil {
					continue
				}
				if d := apart(like[i], like[j]); d < alikeLeast {
					fs = append(fs, fmt.Sprintf("nearly the same as variation %d (%.1f dB apart): give it more vary", items[j].variation, d))
					break
				}
			}
		}
		if long {
			fmt.Fprintf(w, "%-32s %6.2f s  peak %5.1f  true %5.1f  %5.1f LUFS  middle %5.0f Hz", it.label(), n.seconds, n.peak, n.truePeak, n.loud, n.bright)
			if it.use.as != "" {
				fmt.Fprintf(w, "  %s, played at %.1f LUFS", it.use.as, n.loud+db(it.use.gain))
			}
			fmt.Fprintln(w)
		}
		for _, f := range fs {
			bad++
			fmt.Fprintf(w, "FAULT %s: %s\n", it.label(), f)
		}
	}
	fmt.Fprintf(w, "%d sounds, %.0f s, %d faults\n", len(items), seconds, bad)
	if bad > 0 {
		return errFound
	}
	return nil
}
