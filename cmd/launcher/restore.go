package main

import (
	"errors"
	"io/fs"
	"path/filepath"
	"time"
)

// The WORLD BACKUPS screen: the copies of the world, a button to put one
// back, and a button to make one now.

const backupsShown = 5 // how many copies the screen lists

// showBackups opens the screen for a world's copies, and remembers the
// screen to go back to.
func (u *ui) showBackups(id string) {
	u.backTo = u.at
	u.backOf = chosenWorld(u.worlds, id)
	u.restoring = ""
	u.say("", false)
	u.show(atBackups)
}

// worldBusy says, for the player, why the world cannot be changed now,
// or "" if it can.
func (u *ui) worldBusy() string {
	// This launcher's own game and server have the chosen world open, and
	// no other.
	mine := u.backOf == u.world
	// Once our server says it is listening, it is the server that the port
	// probe would find. That must not make a different world look busy.
	ours := false
	if u.srv != nil && u.info != nil {
		ours, _ = u.info.state()
	}
	switch {
	case mine && (u.game != nil || u.waiting):
		return "Close the game first."
	case mine && u.srv != nil:
		return "Stop your server first."
	case ours:
		return ""
	case u.otherServer(time.Now()):
		return "A server is running on this computer. Stop it first."
	}
	return ""
}

// otherServer says whether a server this launcher did not start answers
// on this computer. The screen asks each frame: the answer is kept for a
// second.
func (u *ui) otherServer(now time.Time) bool {
	if now.Sub(u.askedAt) >= time.Second || now.Before(u.askedAt) {
		u.askedAt, u.askedBusy = now, portBusy(local())
	}
	return u.askedBusy
}

// backUpNow makes a copy of the world because the player asked.
func (u *ui) backUpNow() {
	name, err := copyWorld(u.backHome(), byHand, time.Now())
	switch {
	case errors.Is(err, fs.ErrExist):
		u.say("That copy was made a moment ago.", false)
	case err != nil:
		llog.Printf("the world could not be copied: %v", err)
		u.say("The world could not be copied: "+err.Error(), true)
	case name == "":
		u.say("There is no world yet. Play first, and it is made.", false)
	default:
		llog.Printf("the player copied the world to %s", filepath.Join(backupsDir(u.backHome()), name))
		u.say(u.named(u.backOf)+" was copied.", false)
	}
}

// restore puts the chosen copy back as the world.
func (u *ui) restore() {
	name := u.restoring
	u.restoring = ""
	if name == "" {
		return
	}
	u.askedAt = time.Time{} // ask now, not a second ago
	if why := u.worldBusy(); why != "" {
		u.say(why, true)
		return
	}
	undo, err := restoreWorld(u.backHome(), name, time.Now())
	if err != nil {
		llog.Printf("the copy %s could not be put back: %v", name, err)
		u.say("The copy could not be put back: "+err.Error(), true)
		return
	}
	llog.Printf("put back the world from %s; the world before it is in %q", name, undo)
	u.say(u.named(u.backOf)+" is as it was on "+describe(name, time.Local)+".", false)
}

// backHome is the folder of the world whose copies are shown.
func (u *ui) backHome() string { return worldHome(u.dir, u.backOf) }
