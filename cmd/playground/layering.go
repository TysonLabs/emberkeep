package main

import (
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

// -base and -then (issue #202): a preview of the upper-body layer and of
// the crossfade between two clips. -motion slash -base walk plays the
// swing over a walk, with the legs walking under it as the blending
// file's mask says. -motion slash -then chop -blend 120 plays the swing
// and then the chop, with the crossfade from one to the other taking 120
// ms (or the blending file's time, with no -blend). Each makes a movement
// of its own, named after its parts, so the window, a sheet and
// -frames-out show it as any other. See "Layers and crossfades" in
// docs/playground.md.

// layerOptions are what -base, -then and -blend ask for.
type layerOptions struct {
	motion, base, then string
	blendMS            float64
	blend              bool // -blend was given
	effects            bool // -effects was given
}

// baseAliases are names -base takes besides the movements': the design's
// name for the dodge roll.
var baseAliases = map[string]string{"dodge": "roll"}

// composedOptions remembers the flags behind the synthetic movements in
// pose.Motions, so a -data reload can rebuild them from the clips just
// read instead of retaining a pointer to a removed movement.
var composedOptions = map[string]layerOptions{}

// baseNames are the movements -base takes: the code's movements on foot
// and in the air that lay no clip, by name.
func baseNames() []string {
	var out []string
	for _, n := range pose.MotionNames() {
		if isBase(n) {
			out = append(out, n)
		}
	}
	return append(out, "dodge")
}

// isBase says a movement can be a base: it lays no action and no stance,
// and is not in fighting mode or in the water.
func isBase(name string) bool {
	m, ok := pose.Motions[name]
	return ok && m.Act == nil && m.Stance == nil && !m.Then.Ready && !m.Then.Swim && pose.Moves[name] == nil && m.Next == nil && m.Script == nil
}

// composeMotion makes the movement -base and -then ask for, puts it in
// pose.Motions, and gives its name. With neither it gives the movement
// asked for.
func composeMotion(o layerOptions) (string, error) {
	if o.base == "" && o.then == "" {
		if o.blend {
			return "", errors.New("-blend is the crossfade time of -then: it goes with -then")
		}
		return o.motion, nil
	}
	switch {
	case o.motion == "":
		return "", errors.New("-base and -then go with -motion: the clip to play")
	case o.blend && o.then == "":
		return "", errors.New("-blend is the crossfade time of -then: it goes with -then")
	case o.blend && (math.IsNaN(o.blendMS) || o.blendMS < 0 || o.blendMS > 2000):
		return "", fmt.Errorf("-blend %v: from 0 to 2000 ms", o.blendMS)
	case o.then != "" && o.effects:
		return "", errors.New("-then does not go with -effects: the hit's hold would move the next clip's start")
	}
	first, ok := pose.Motions[o.motion]
	if !ok {
		return "", fmt.Errorf("there is no movement called %q; the movements are %s", o.motion, strings.Join(pose.MotionNames(), ", "))
	}
	if first.Next != nil {
		return "", fmt.Errorf("%s is a chain already", o.motion)
	}
	if first.Script != nil {
		return "", fmt.Errorf("%s is a scripted preview of grounded movement: it plays alone, with no -base or -then", o.motion)
	}
	name := o.motion
	var base pose.Motion
	if o.base != "" {
		b := o.base
		if alias, ok := baseAliases[b]; ok {
			b = alias
		}
		if !isBase(b) {
			return "", fmt.Errorf("-base %s: the base is a movement that lays no clip: %s", o.base, strings.Join(baseNames(), ", "))
		}
		if first.Act == nil && first.Stance == nil {
			return "", fmt.Errorf("-base lays a clip over a movement: %s has no clip; use an action, a stance or a new movement", o.motion)
		}
		base = pose.Motions[b]
		first = first.OnBase(base)
		name += " on " + o.base
	}
	if o.then != "" {
		next, ok := pose.Motions[o.then]
		if !ok {
			return "", fmt.Errorf("-then: there is no movement called %q; the movements are %s", o.then, strings.Join(pose.MotionNames(), ", "))
		}
		if next.Next != nil {
			return "", fmt.Errorf("-then %s is a chain already", o.then)
		}
		if next.Script != nil {
			return "", fmt.Errorf("-then %s is a scripted preview of grounded movement: it plays alone", o.then)
		}
		if first.Through && first.Act == nil {
			return "", fmt.Errorf("-then goes after a clip or a movement that holds; %s runs through once", o.motion)
		}
		if o.base != "" && (next.Act != nil || next.Stance != nil) {
			next = next.OnBase(base) // the next clip is laid over the same base
		}
		fade := -1.0
		if o.blend {
			fade = o.blendMS / 1000
		} else if comboPair(first.Act, next.Act) {
			// The one-button combo (#235) blends over its own time.
			fade = fluidity.Tuned().Combo.CrossfadeMS / 1000
		}
		first = first.Chain(next, fade)
		name += " then " + o.then
		if o.blend {
			name += fmt.Sprintf(" in %g ms", o.blendMS)
		}
	}
	pose.Motions[name] = first
	composedOptions[name] = o
	return name, nil
}

// comboPair says two clips are the one-button combo's: the slash into
// slash-back, or slash-back into the slash.
func comboPair(a, b *pose.Action) bool {
	return (a == pose.Slash && b == pose.SlashBack) || (a == pose.SlashBack && b == pose.Slash)
}

// refreshComposedMotions rebuilds the movements made by -base and -then
// after a -data reload. A composition whose source was removed disappears
// too, and the viewer's ordinary missing-movement path selects stand.
func refreshComposedMotions() {
	old := composedOptions
	composedOptions = map[string]layerOptions{}
	for name, o := range old {
		delete(pose.Motions, name)
		_, _ = composeMotion(o)
	}
}
