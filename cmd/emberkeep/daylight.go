package main

import (
	"github.com/TysonLabs/emberkeep/internal/daytime"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Day and night (#400). The server owns the time of day and tells the
// game (proto.Clock); the game runs the clock on between. The numbers are
// in data/daytime/daytime.json.

// otherWorldHour is the hour of the workshop, the training grounds and the
// dungeons: they are not the land, and keep the full day's light.
const otherWorldHour = 12

// hearClock takes the time of day from the server.
func (g *game) hearClock(e proto.Clock) {
	if !finite(e.Phase, e.Length) {
		return
	}
	g.day.Set(e.Phase, e.Length, g.now())
}

// hour gives the hour: the day's on the land, or the full day's in
// another world.
func (g *game) hour() float64 {
	d := daytime.Built()
	switch {
	case g.at.realm != proto.Land:
		return otherWorldHour
	case !g.day.Known():
		return d.StartHour
	}
	return d.Hour(g.day.Phase(g.now()))
}

// night says whether it is night on the land, for the night's animals.
func (g *game) night() bool { return daytime.Built().Night(g.hour()) }
