package main

import (
	"net"
	"time"
)

// Playing alone. A game played alone is played on a server too: one the
// launcher starts on this computer, for this computer only, and stops when
// the game is closed. So the world is saved, and it is the same world a
// hosted game is played in.

// soloWait is how long a server is given to open the world for a game
// played alone.
const soloWait = 90 * time.Second

// portBusy says whether something answers at an address on this
// computer: a server that is already running. A test changes it.
var portBusy = func(addr string) bool {
	c, err := net.DialTimeout("tcp", addr, 300*time.Millisecond)
	if err != nil {
		return false
	}
	c.Close()
	return true
}

// alone starts a game for one player, or gets the newer version that is out.
func (u *ui) alone() {
	s := u.f.status()
	if _, ok := u.player(); !ok || u.game != nil || u.waiting {
		return
	}
	if s.newer != "" && !u.busy() {
		u.update()
		return
	}
	if s.stage != ready {
		return
	}
	switch {
	case u.srv != nil:
		// This launcher hosts: the game is played there.
		u.play(local(), u.hostPass.text)
		return
	case s.server == "":
		// No server program for this kind of computer: the game makes a
		// world of its own, as it did before. It is not saved.
		u.play("", "")
		if u.game != nil {
			u.say("The game is running. This version cannot save a world on this kind of computer.", false)
		}
		return
	case portBusy(local()):
		u.say("A server is already running on this computer. Stop it, or press JOIN A GAME and join "+local()+".", true)
		return
	}
	if !u.serve("", loopback()) {
		return
	}
	u.solo, u.waiting, u.waitFrom = true, true, time.Now()
	u.say("Opening your world...", false)
}

// loopback is the address a server for a game played alone listens on:
// this computer only, so nobody else can join.
func loopback() string { return local() }

// watchSolo sees to a game played alone: it starts the game when the
// server has opened the world, and stops the server when the game is
// closed.
func (u *ui) watchSolo() {
	if !u.solo {
		return
	}
	switch {
	case u.srv == nil:
		// The server ended by itself; watch has said why.
		u.solo, u.waiting = false, false
	case u.waiting:
		if listening, _ := u.info.state(); listening {
			u.waiting = false
			u.play(local(), "")
			if u.game == nil {
				why, bad := u.msg, u.msgBad
				u.endSolo()
				u.say(why, bad)
			}
		} else if time.Since(u.waitFrom) > soloWait {
			u.endSolo()
			u.say("Your world could not be opened in time. The LOGS button shows the server's log.", true)
		}
	case u.game == nil:
		// The game was closed: the world is saved and the server stops.
		why, bad := u.msg, u.msgBad
		u.endSolo()
		if why != "" {
			u.say(why, bad) // what the game ended with matters more
		} else if !u.msgBad {
			u.say("Your world is saved.", false)
		}
	}
}

// endSolo stops the server of a game played alone.
func (u *ui) endSolo() {
	u.saving()
	u.stopServer()
	u.solo, u.waiting = false, false
}
