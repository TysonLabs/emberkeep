package server

import (
	"fmt"
	"math"

	"github.com/TysonLabs/emberkeep/internal/daytime"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The time of day on the land (#400). The server owns it: it counts the
// phase of the day on with Tick, keeps it in the saved world, and tells
// every player (proto.Clock) when they join and every proto.ClockEvery
// seconds, so all of them see the same hour. The server decides by it which
// evenings somebody drops in at a keeper's land (quest_visit.go), and the
// encounter pockets' sunrise and nights (pockets.go).

// startPhase is the phase of the day a new world starts at.
func startPhase() float64 { return daytime.Built().Phase(daytime.Built().StartHour) }

// dayLength gives the seconds a whole day takes for a length in real
// minutes, 0 meaning the data's.
func dayLength(minutes float64) (float64, error) {
	if minutes == 0 {
		minutes = daytime.Built().DayMinutes
	}
	if !(minutes >= daytime.MinDayMinutes && minutes <= daytime.MaxDayMinutes) {
		return 0, fmt.Errorf("server: a day is from %d to %d minutes, not %g", daytime.MinDayMinutes, daytime.MaxDayMinutes, minutes)
	}
	return minutes * 60, nil
}

// SetDayMinutes sets how long a whole day takes, in real minutes, from
// daytime.MinDayMinutes to daytime.MaxDayMinutes; 0 is the data's. The
// hour stays as it is. Every player is told.
func (s *Server) SetDayMinutes(minutes float64) error {
	length, err := dayLength(minutes)
	if err != nil {
		return err
	}
	s.dayLength = length
	s.tellClock()
	return nil
}

// DayMinutes gives how long a whole day takes, in real minutes.
func (s *Server) DayMinutes() float64 { return s.dayLength / 60 }

// Phase gives the phase of the day: 0 at sunrise to 1 at the next.
func (s *Server) Phase() float64 { return s.day }

// dayClock is the time of day as a player is told it.
func (s *Server) dayClock() proto.Clock { return proto.Clock{Phase: s.day, Length: s.dayLength} }

// passDay moves the day on by dt seconds, and tells the players the time
// again when it is due.
func (s *Server) passDay(dt float64) {
	if s.dayLength > 0 {
		on := s.day + dt/s.dayLength
		s.dawns += int(math.Floor(on)) // as many as went by
		s.day = daytime.Wrap(on)
	}
	if s.now-s.clockTold >= proto.ClockEvery {
		s.tellClock()
	}
}

// tellClock tells every player here the time of day.
func (s *Server) tellClock() {
	s.clockTold = s.now
	c := s.dayClock()
	for _, p := range s.players {
		if p.here {
			p.out = append(p.out, c)
		}
	}
}
