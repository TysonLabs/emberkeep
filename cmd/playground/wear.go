package main

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

// wearing is the look every person has on (-wear), or the empty one.
var wearing figure.Look

// lookFrom reads -wear: names with commas between, each put on over the ones
// before it. A tier's id is all its pieces, a boss's piece goes in its own
// slot, and slot=name is one slot, with none for a bare one.
func lookFrom(text string) (figure.Look, error) {
	var look figure.Look
	for _, word := range strings.Split(text, ",") {
		word = strings.TrimSpace(word)
		if word == "" {
			continue
		}
		if name, model, one := strings.Cut(word, "="); one {
			slots := figure.ShownSlots()
			i := slices.IndexFunc(slots, func(s loot.Slot) bool { return s.ID() == name })
			if i < 0 {
				return look, fmt.Errorf("-wear: there is no slot %q", name)
			}
			if model == "none" {
				model = ""
			}
			if err := look.Put(slots[i], model); err != nil {
				return look, fmt.Errorf("-wear: %w", err)
			}
			continue
		}
		if slot, ok := figure.SlotOfUnique(word); ok {
			if err := look.Put(slot, word); err != nil {
				return look, fmt.Errorf("-wear: %w", err)
			}
			continue
		}
		i := slices.IndexFunc(figure.Tiers(), func(t loot.Tier) bool { return t.ID() == word })
		if i < 0 {
			return look, fmt.Errorf("-wear: there is no tier or piece %q: %s", word, wearNames())
		}
		look = figure.LookOf(figure.Tiers()[i])
	}
	return look, nil
}

// wearNames lists what -wear takes.
func wearNames() string {
	var out []string
	for _, t := range figure.Tiers() {
		out = append(out, t.ID())
	}
	return strings.Join(append(out, figure.Uniques()...), ", ")
}

// wearLook puts the look of -wear on every person. Creatures are left as they
// are. The window must be open.
func wearLook(models []figure.Model) error {
	if wearing == (figure.Look{}) {
		return nil
	}
	for i := range models {
		if models[i].Kind != nil {
			continue
		}
		dressed, err := figure.Dress(&models[i], wearing, true)
		if err != nil {
			return err
		}
		figure.Unload(models[i : i+1])
		models[i] = dressed
	}
	return nil
}

// flying gives how far a cape's cloth is off the back in a movement, some
// seconds into it, as the game has it.
func (fx preview) flying(motion string, t float64) float64 {
	in := pose.Motions[motion].Then
	return figure.CapeLift(math.Hypot(in.Forward, in.Right), t, fx.reduced)
}
