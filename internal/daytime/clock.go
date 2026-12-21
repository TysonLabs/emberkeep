package daytime

// Clock follows the server's day on a game, between the times the server
// says what it is (proto.Clock). Times are the game's own, in seconds.
type Clock struct {
	phase  float64 // the phase the server last gave
	at     float64 // when it came
	length float64 // seconds a whole day takes; 0 stands still
	set    bool
}

// Set takes what the server said: the phase of the day, how many seconds
// a day takes, and the game's time when it came.
func (c *Clock) Set(phase, length, now float64) {
	*c = Clock{phase: Wrap(phase), at: now, length: max(length, 0), set: true}
}

// Known says whether the server has said what time it is.
func (c *Clock) Known() bool { return c.set }

// Length gives how many real seconds a whole day takes, as the server
// last said. Zero means the clock stands still or has not been set.
func (c *Clock) Length() float64 { return c.length }

// Phase gives the phase of the day at the game's time now.
func (c *Clock) Phase(now float64) float64 {
	if c.length <= 0 {
		return c.phase
	}
	return Wrap(c.phase + (now-c.at)/c.length)
}
