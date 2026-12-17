package main

import (
	"fmt"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

// Warnings at the top of the window (#220): when a check or a path needs a
// shield or a sword and the character chosen holds none, and when the
// first-person keys follow a third-person key's body joints. They show in
// the window, in -snap pictures and -frames-out frames, and in -check. No
// other character is chosen in its place.

// gearNeeds says what the movement shown, the view and the onion skin
// need held: a sword for an armed action or the edge's paths, a shield for
// the shield's blows and the first-person view's shield and fist checks.
func (v *viewer) gearNeeds() (sword, shield string) {
	if v.beast.Kind != nil || v.clip == nil {
		return "", ""
	}
	act := v.clip.m.Act
	switch {
	case act != nil && act.Armed:
		sword = "the " + act.Name
	case v.onion.mode == onionPath:
		sword = "the edge ticks"
	}
	switch {
	case act == pose.Slam || act == pose.Block:
		shield = "the " + act.Name
	case v.view != thirdView:
		shield = "the first-person shield and fist checks"
	}
	return sword, shield
}

// gearWarnings gives a warning for each thing the movement needs held that
// the character chosen does not hold, naming a character that does.
func (v *viewer) gearWarnings() []string {
	sword, shield := v.gearNeeds()
	if sword == "" && shield == "" {
		return nil
	}
	m := &v.models[v.model]
	main, off := hands(m, v.items, v.hold)
	var out []string
	if sword != "" && main == nil {
		out = append(out, fmt.Sprintf("warning: %s holds no sword (needed by %s): try -model %s", m.Name, sword, v.modelWith(figure.MainHand)))
	}
	if shield != "" && off == nil {
		out = append(out, fmt.Sprintf("warning: %s holds no shield (needed by %s): try -model %s", m.Name, shield, v.modelWith(figure.OffHand)))
	}
	return out
}

// modelWith names a character that comes with something for a hand:
// Ironbound when it does, else the first that does.
func (v *viewer) modelWith(slot figure.Slot) string {
	first := ""
	for i := range v.models {
		m := &v.models[i]
		if m.Kind != nil {
			continue
		}
		it := m.Weapon
		if slot == figure.OffHand {
			it = m.Shield
		}
		if it == nil {
			continue
		}
		if strings.EqualFold(m.Name, "Ironbound") {
			return m.Name
		}
		if first == "" {
			first = m.Name
		}
	}
	if first == "" {
		return "a character that holds one"
	}
	return first
}

// windowWarnings are the lines drawn at the top of the window.
func (v *viewer) windowWarnings() []string {
	out := v.gearWarnings()
	if v.view != thirdView || (v.posed.on && v.posed.fp) {
		for _, w := range v.fpFollows() {
			out = append(out, "warning: "+w)
		}
	}
	return out
}

// drawWarnings draws the warnings across the top of the window, under the
// first two lines of words, on a band of their own so they read over the
// scene and the first-person view.
func (v *viewer) drawWarnings() {
	lines := v.windowWarnings()
	if len(lines) == 0 {
		return
	}
	const size, step = 18, 22
	y := int32(62)
	if v.onion.edge.words() != "" && v.onion.mode == onionPath && v.view != firstView {
		y += 24 // under the third-person edge readout
	}
	w := int32(0)
	for _, l := range lines {
		w = max(w, rl.MeasureText(l, size))
	}
	rl.DrawRectangle(6, y-4, w+12, int32(len(lines))*step+6, rl.NewColor(255, 236, 232, 235))
	for i, l := range lines {
		rl.DrawText(l, 12, y+int32(i)*step, size, warn)
	}
}
