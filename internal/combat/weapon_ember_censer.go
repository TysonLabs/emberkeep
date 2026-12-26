package combat

import "fmt"

// The Ember Censer's own parts (#606, docs/skills.md). The server's half is
// internal/server/weapon_ember_censer.go.

var (
	_ = OwnPart("hearth_mend", HearthMend{})
	_ = OwnPart("sanctuary_pulse", SanctuaryPulse{})
)

// HearthMend makes a shot find its own way, so that aiming costs nothing: to
// the nearest hurt friend within its range who can be seen, whom it heals for
// Heal; else to the enemy nearest the aim, at most Aim degrees off it, for the
// skill's harm, and on through them if the shot pierces; else straight ahead. One that has somebody to go to may fly
// Past blocks further than its range, for one who runs from it.
type HearthMend struct {
	Heal int     `json:"heal"`
	Aim  float64 `json:"aim_deg"`
	Past float64 `json:"past_blocks"`
}

// Check gives what is wrong with its numbers.
func (h HearthMend) Check(at string) error {
	if h.Heal < 1 || h.Heal > 100 {
		return fmt.Errorf("%s: heal %d is not from 1 to 100", at, h.Heal)
	}
	return first(within(at, "aim_deg", h.Aim, 1, 180), within(at, "past_blocks", h.Past, 0, 16))
}

// Scaled gives a copy with its heal changed.
func (h HearthMend) Scaled(_, heal func(int) int) Part {
	h.Heal = heal(h.Heal)
	return h
}

// SanctuaryPulse heals the keeper and every friend in the skill's circle for
// Heal, and leaves a friend who is down there Down of the time they still have
// to wait: once for each fall, so that two Pulses cannot get them up at once.
type SanctuaryPulse struct {
	Heal int     `json:"heal"`
	Down float64 `json:"down_share"`
}

// Check gives what is wrong with its numbers.
func (h SanctuaryPulse) Check(at string) error {
	if h.Heal < 1 || h.Heal > 100 {
		return fmt.Errorf("%s: heal %d is not from 1 to 100", at, h.Heal)
	}
	return within(at, "down_share", h.Down, 0.25, 1)
}

// Scaled gives a copy with its heal changed.
func (h SanctuaryPulse) Scaled(_, heal func(int) int) Part {
	h.Heal = heal(h.Heal)
	return h
}
