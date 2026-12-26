// Package aggro is how packs of creatures notice keepers and give them up
// (#670): the "aggro" object of a zone in data/world/encounters.json and of a
// dungeon in data/dungeons. The server's aggro.go plays it.
package aggro

import "fmt"

// Tuning is one place's numbers. Lengths are in blocks across the ground,
// times in seconds.
type Tuning struct {
	// Notice is how near a creature notices a keeper it can see. A zone has
	// it as its own notice, for its bosses too, and leaves it out here.
	Notice float64 `json:"notice,omitempty"`
	// FastNotice is Notice for a keeper who goes at FastSpeed blocks a second
	// or faster for about a second.
	FastNotice float64 `json:"fast_notice"`
	FastSpeed  float64 `json:"fast_speed"`
	// Ledge is the difference in height from which a creature must have a
	// clear view of all of a keeper, not only of their head or chest.
	Ledge float64 `json:"ledge"`
	// Call is how near the one who notices, or is hit, the others of its
	// own pack come too.
	Call float64 `json:"call"`
	// Alert is how long they turn to the keeper before they go for them.
	Alert float64 `json:"alert_s"`
	// Leash is how far from its home a creature goes, and Sight how long it
	// looks for keepers it does not see.
	Leash float64 `json:"leash"`
	Sight float64 `json:"lose_sight_s"`
	// HomeSpeed is how many times its speed it runs home at, and Heal how
	// long it takes there to be whole.
	HomeSpeed float64 `json:"home_speed"`
	Heal      float64 `json:"reset_heal_s"`
}

// Check gives what is wrong with the numbers of a place.
func (t *Tuning) Check() (errs []error) {
	within := func(key string, v, lo, hi float64) {
		if !(v >= lo && v <= hi) {
			errs = append(errs, fmt.Errorf("aggro: %s %g: want %g to %g", key, v, lo, hi))
		}
	}
	within("fast_notice", t.FastNotice, 1, 64)
	within("fast_speed", t.FastSpeed, 1, 64)
	within("ledge", t.Ledge, 0, 64)
	within("call", t.Call, 0, 64)
	within("alert_s", t.Alert, 0.4, 5) // under 0.4 s a child does not see the pull coming
	within("leash", t.Leash, 1, 64)
	within("lose_sight_s", t.Sight, 1, 60)
	within("home_speed", t.HomeSpeed, 1, 4)
	within("reset_heal_s", t.Heal, 0, 30)
	return errs
}
