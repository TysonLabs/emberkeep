package server

import (
	"errors"

	"github.com/TysonLabs/emberkeep/internal/playtest"
)

// Playtest scenes (#624, docs/playtest-scenes.md): a server made with
// Config.Playtest puts a keeper into a playtest.Scene.

// ErrNoPlaytest is what ApplyScene answers on a server for players.
var ErrNoPlaytest = errors.New("server: scenes are for a playtest world only")

// ApplyScene puts keeper who into a scene, and into it again as it was at its
// start: at any time, also from a dungeon or another world. Nothing is changed
// when it gives an error, which says in words what is wrong.
//
// Only a server made with Config.Playtest does it. It is a call of the game
// that runs the server itself, and there is no request for it: nobody can ask
// a server for it over the network.
//
// Call it as every method of a Server, never at the same time as another: a
// Server has no lock of its own. The game alone has its server on the frame
// thread, which ticks it as it asks the link for events, so the frame thread
// may call this between frames.
func (s *Server) ApplyScene(who int, scene playtest.Scene) error {
	if !s.playtest {
		return ErrNoPlaytest
	}
	return errors.New("server: scenes are not written yet")
}
