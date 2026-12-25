package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Worlds. The launcher keeps a short list of worlds, each with a name.
// One is chosen: PLAY ALONE and HOST A GAME open that one. Each world has
// a folder of its own, with its saves and its copies:
//
//	Emberkeep/
//	  world/, backups/             the first world, where it has always been
//	  worlds/w1/world/, worlds/w1/backups/      another world
//	  worlds/removed/w1-20261215-173000/        a world taken off the list: its files are kept
//
// The names and the choice are in launcher.json.

const (
	firstWorld = "main"     // the id of the world in the launcher's own folder
	worldsMax  = 6          // how many worlds the list holds
	firstName  = "My world" // what the first world is called until it is renamed
)

var worldForm = regexp.MustCompile(`^w[1-9][0-9]{0,3}$`)

// world is one world of the list.
type world struct {
	ID   string `json:"id"`   // "main", or the name of its folder in worlds
	Name string `json:"name"` // what the player called it
}

// worldHome gives the folder that holds a world's saves and copies.
func worldHome(dir, id string) string {
	if worldForm.MatchString(id) {
		return filepath.Join(dir, "worlds", id)
	}
	return dir
}

// worldName gives a name as the list takes it: what a field can hold,
// with no space at either end. ok is false for a name that is empty.
func worldName(text string) (string, bool) {
	name := strings.TrimSpace(clip(text, nameMax))
	return name, name != ""
}

// tidyWorlds gives a list read from a file as the launcher would have
// made it: the first world first, each world once, ids of the right
// form, names that can be shown, no more than the list holds.
func tidyWorlds(list []world) []world {
	out := []world{{ID: firstWorld, Name: firstName}}
	seen := map[string]bool{firstWorld: true}
	for _, w := range list {
		name, named := worldName(w.Name)
		switch {
		case w.ID == firstWorld:
			if named {
				out[0].Name = name
			}
		case worldForm.MatchString(w.ID) && !seen[w.ID] && len(out) < worldsMax:
			if !named {
				name = "World " + w.ID[1:]
			}
			seen[w.ID] = true
			out = append(out, world{ID: w.ID, Name: name})
		}
	}
	return out
}

// chosenWorld gives the id of the world that is chosen: the one asked
// for if it is in the list, and the first one if not.
func chosenWorld(list []world, id string) string {
	for _, w := range list {
		if w.ID == id {
			return id
		}
	}
	return firstWorld
}

// errWorlds is the error of a list that is full.
var errWorlds = fmt.Errorf("the list holds %d worlds: remove one first", worldsMax)

// addWorld gives the list with a new world at the end, and the new world.
// It reserves an empty folder that is not in the list and was not on disk,
// so two launchers cannot give different new worlds the same folder.
func addWorld(dir string, list []world, name string) ([]world, world, error) {
	name, ok := worldName(name)
	if !ok {
		return list, world{}, errors.New("give the world a name")
	}
	if len(list) >= worldsMax {
		return list, world{}, errWorlds
	}
	used := map[string]bool{}
	for _, w := range list {
		used[w.ID] = true
	}
	if err := os.MkdirAll(filepath.Join(dir, "worlds"), 0o755); err != nil {
		return list, world{}, fmt.Errorf("make the worlds folder: %w", err)
	}
	for n := 1; n <= 9999; n++ {
		id := fmt.Sprintf("w%d", n)
		if used[id] {
			continue
		}
		if err := os.Mkdir(worldHome(dir, id), 0o755); errors.Is(err, os.ErrExist) {
			continue // a folder from before, perhaps put back by hand
		} else if err != nil {
			return list, world{}, fmt.Errorf("reserve the new world's folder: %w", err)
		}
		w := world{ID: id, Name: name}
		return append(append([]world(nil), list...), w), w, nil
	}
	return list, world{}, errWorlds
}

// removeWorld takes a world's folder out of use: it is moved to
// worlds/removed, and nothing in it is deleted. The first world cannot be
// removed: its folder is the launcher's own. It gives where the files
// went, and "" if the world had none yet.
func removeWorld(dir, id string, now time.Time) (string, error) {
	if !worldForm.MatchString(id) {
		return "", errors.New("the first world cannot be removed")
	}
	from := worldHome(dir, id)
	if _, err := os.Lstat(from); errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	gone := filepath.Join(dir, "worlds", "removed")
	if err := os.MkdirAll(gone, 0o755); err != nil {
		return "", err
	}
	to := filepath.Join(gone, id+"-"+now.UTC().Format(stamp))
	if _, err := os.Lstat(to); err == nil {
		return "", fmt.Errorf("%s is there already", to)
	}
	if err := os.Rename(from, to); err != nil {
		return "", err
	}
	return to, nil
}

// home is the folder of the world that is chosen.
func (u *ui) home() string { return worldHome(u.dir, u.world) }

// named gives the name of a world of the list.
func (u *ui) named(id string) string {
	for _, w := range u.worlds {
		if w.ID == id {
			return w.Name
		}
	}
	return firstName
}

// worldOpen says whether this launcher has a world open: a server of its
// own runs, or a game, or one is about to.
func (u *ui) worldOpen() bool { return u.game != nil || u.srv != nil || u.waiting }

// choose makes a world the one PLAY ALONE and HOST A GAME open.
func (u *ui) chooseWorld(id string) {
	if u.worldOpen() || chosenWorld(u.worlds, id) != id {
		return
	}
	was := u.world
	u.world = id
	if err := u.save(); err != nil {
		u.world = was
		u.say("The choice could not be kept: "+err.Error(), true)
		return
	}
	u.say("", false)
}

// nameWorld does what the name screen was opened for: makes a new world
// with the name typed, or gives the chosen world that name.
func (u *ui) nameWorld() {
	name, ok := worldName(u.wname.text)
	if !ok {
		u.say("Type a name first.", true)
		return
	}
	was, chosen := u.worlds, u.world
	if u.renaming {
		u.worlds = append([]world(nil), u.worlds...)
		for i := range u.worlds {
			if u.worlds[i].ID == u.world {
				u.worlds[i].Name = name
			}
		}
	} else {
		if u.worldOpen() {
			u.say("Close the game and stop the server first.", true)
			return
		}
		list, w, err := addWorld(u.dir, u.worlds, name)
		if err != nil {
			u.say(strings.ToUpper(err.Error()[:1])+err.Error()[1:]+".", true)
			return
		}
		u.worlds, u.world = list, w.ID // a new world is the one to play next
	}
	begun := u.begun
	u.begun = true
	if err := u.save(); err != nil {
		u.begun = begun
		if !u.renaming {
			// addWorld reserved only this empty container. Remove it when
			// possible so a failed settings write does not consume an id.
			_ = os.Remove(worldHome(u.dir, u.world))
		}
		u.worlds, u.world = was, chosen
		u.say("The name could not be kept: "+err.Error(), true)
		return
	}
	u.wname.text = ""
	u.leaveWorldName()
}

// dropWorld takes the chosen world off the list. Its files are kept.
func (u *ui) dropWorld() {
	u.removing = false
	id := u.world
	if u.worldOpen() {
		u.say("Close the game and stop the server first.", true)
		return
	}
	if id == firstWorld {
		u.say("Your first world cannot be removed.", true)
		return
	}
	// The list first: a world that is off the list with its folder still
	// in place is found again by nothing, and loses nothing.
	was := u.worlds
	var list []world
	for _, w := range u.worlds {
		if w.ID != id {
			list = append(list, w)
		}
	}
	name := u.named(id)
	u.worlds, u.world = list, firstWorld
	if err := u.save(); err != nil {
		u.worlds, u.world = was, id
		u.say("The world could not be removed: "+err.Error(), true)
		return
	}
	u.pics.forget(u.dir, id)
	to, err := removeWorld(u.dir, id, time.Now())
	if err != nil {
		llog.Printf("the folder of the removed world %s could not be moved: %v", id, err)
	}
	llog.Printf("the world %q (%s) was taken off the list; its files are in %q", name, id, to)
	u.say(name+" was removed. Its files are kept in the launcher's folder, under worlds/removed.", false)
}
