package main

import (
	"fmt"
	"math"
)

// stats counts what the player has done in this game. Nothing saves it per
// player yet, so the Progress pane says "This session". See issue #90.
type stats struct {
	played  float64 // seconds the game has run with the land loaded
	placed  int     // edits that placed blocks
	broken  int     // edits that broke blocks
	chipped int     // chips taken off blocks
	hits    int     // the player's own blows that landed on a dummy
	rolls   int
	visits  int     // times the player arrived at the training grounds
	backs   int     // times the player came home from the training grounds
	walked  float64 // blocks moved on the ground
}

// walk adds a step's distance across the ground. A step longer than a body
// can go in a tick is a jump of place (arriving, being put back), not a
// walk.
func (s *stats) walk(from, to [3]float64) {
	if d := math.Hypot(to[0]-from[0], to[2]-from[2]); d < 1 {
		s.walked += d
	}
}

// playedFor says how long in words: "45 s", "12 min", "1 h 5 min".
func playedFor(seconds float64) string {
	s := int(seconds)
	switch {
	case s < 60:
		return fmt.Sprintf("%d s", s)
	case s < 3600:
		return fmt.Sprintf("%d min", s/60)
	}
	return fmt.Sprintf("%d h %d min", s/3600, s/60%60)
}

// blocksAway says a distance in blocks, in words.
func blocksAway(d float64) string {
	n := int(d)
	if n == 1 {
		return "1 block"
	}
	return fmt.Sprintf("%d blocks", n)
}
