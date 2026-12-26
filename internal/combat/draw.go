package combat

import (
	"math"
)

// Draw is how a drawn shot is fired (#341): the Bow's Arrow. Holding the
// attack button draws the string, and letting go looses the arrow.
// Letting go always shoots: a quick tap looses a light shot at TapPower
// of the harm and TapSpeed of the speed, and a draw held Full seconds or
// longer looses a full shot, the whole harm at the whole speed, times
// FullBonus (#366). In between, the speed grows evenly with the time held
// and the power grows slowly at first and fast at the end, so the last
// part of the pull is what pays: a full draw beats tapping.
//
// A button let go before Starts is a tap, the quick shot; from there on it is
// a power shot, which also goes on through enemies (#606).
type Draw struct {
	Starts   float64 `json:"starts_s,omitempty"`
	Full     float64 `json:"full_s"`
	TapPower float64 `json:"tap_power"`
	TapSpeed float64 `json:"tap_speed"`
	// FullBonus multiplies the harm of a full draw only. Left out (0) is 1.
	FullBonus float64 `json:"full_bonus,omitempty"`
	// FullThrough is how many enemies a full shot goes on through before it
	// stops. Half a draw goes through half as many (Through).
	FullThrough int `json:"full_through,omitempty"`
	// ThroughShare is the share of the harm that the enemies after the first
	// take, so that a power shot is no better than other weapons on a crowd.
	ThroughShare float64 `json:"through_share,omitempty"`
}

// Share gives how far a draw held for ms milliseconds is drawn, from 0 (a
// tap) to 1 (full). A time that is not a number, or below 0, is a tap.
func (d *Draw) Share(ms float64) float64 {
	if d == nil || !(ms > d.Starts*1000) || !(d.Full > d.Starts) {
		return 0
	}
	return math.Min(1, (ms/1000-d.Starts)/(d.Full-d.Starts))
}

// Pull gives how far back the string is, 0 to 1, after ms milliseconds: it
// moves from the press on, also before Starts, so that the body never waits.
func (d *Draw) Pull(ms float64) float64 {
	if d == nil || !(ms > 0) || !(d.Full > 0) {
		return 0
	}
	return math.Min(1, ms/(d.Full*1000))
}

// Through gives how many enemies a shot drawn that far goes on through.
func (d *Draw) Through(share float64) int {
	return int(float64(d.FullThrough)*clampShare(share) + 1e-9)
}

// Power gives the share of the harm a shot drawn that far takes: from
// TapPower, growing with the square of the share, to the whole, and
// FullBonus times the whole at a full draw.
func (d *Draw) Power(share float64) float64 {
	s := clampShare(share)
	p := d.TapPower + (1-d.TapPower)*s*s
	if s >= 1 && d.FullBonus > 0 {
		p *= d.FullBonus
	}
	return p
}

// Speed gives the share of the speed a shot drawn that far flies at.
func (d *Draw) Speed(share float64) float64 {
	return d.TapSpeed + (1-d.TapSpeed)*clampShare(share)
}

func clampShare(s float64) float64 {
	if !(s > 0) {
		return 0
	}
	return math.Min(1, s)
}

// Drawn gives a drawn shot as it flies after a draw held ms milliseconds:
// its harm, its speed and what it goes through (Draw). A skill that is not
// drawn is given back as it is. The harm is never below 1.
func Drawn(s *Skill, ms float64) *Skill {
	if s == nil || s.Draw == nil || s.Shot == nil {
		return s
	}
	share := s.Draw.Share(ms)
	c, sh := *s, *s.Shot
	c.Harm = max(1, int(math.Round(float64(s.Harm)*s.Draw.Power(share))))
	sh.Speed = s.Shot.Speed * s.Draw.Speed(share)
	sh.Through, sh.ThroughShare = s.Draw.Through(share), s.Draw.ThroughShare
	c.Shot = &sh
	return &c
}

// LooseIn gives how long after the draw is let go the shot leaves, in
// seconds: the clip's strike up to its hit. The draw is the clip's
// wind-up, and the body goes on from its end however long it was held.
func LooseIn(s *Skill) float64 { return s.Act.HitTime() - s.Act.WindUp }
