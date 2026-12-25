package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// settings is what the launcher remembers between runs. A password is
// never one of them.
type settings struct {
	Name   string   `json:"name"`             // the player's name
	Join   string   `json:"join"`             // the address last typed
	Recent []recent `json:"recent,omitempty"` // the servers joined, the latest first
	// Files is the folder the game's files are kept in, if it is not the
	// launcher's own folder.
	Files string `json:"files,omitempty"`
	// Worlds are the worlds of the list, and World the id of the one that
	// is chosen. With none, there is the first world only.
	Worlds []world `json:"worlds,omitempty"`
	World  string  `json:"world,omitempty"`
	// SeenNews is the version whose What's New was opened last. Launchers
	// from before #540 do not know it, and leave it out when they save.
	SeenNews string `json:"seen_news,omitempty"`
	// Avatar is the player's picture in the launcher, one of avatars. It is
	// as new as SeenNews.
	Avatar string `json:"avatar,omitempty"`
}

// recent is a server the player has joined.
type recent struct {
	Addr string `json:"addr"` // as the player typed it
	At   int64  `json:"at"`   // when it was last joined, in seconds since 1970; 0 if it never was
	// Name is what a grown-up called it, such as "Dad's game". Launchers
	// from before #540 have none, and leave it out when they save.
	Name string `json:"name,omitempty"`
}

const (
	recentKept  = 8 // how many servers are remembered
	recentShown = 3 // how many the join screen shows
)

// addRecent gives the list with a server joined now put first. A server
// is in the list once, whatever the case of its letters, and the list
// holds at most recentKept.
func addRecent(list []recent, addr string, now time.Time) []recent {
	addr = clip(strings.TrimSpace(addr), addrMax)
	if addr == "" {
		return list
	}
	out := []recent{{Addr: addr, At: now.Unix()}}
	for _, r := range list {
		if strings.EqualFold(r.Addr, addr) {
			out[0].Name = r.Name
		}
		if len(out) < recentKept && r.Addr != "" && !strings.EqualFold(r.Addr, addr) {
			out = append(out, r)
		}
	}
	return out
}

// nameGames gives each game with no name of its own a name, such as
// "Friend's game 2", so that a child can tell the cards apart. The name is
// kept like one that was typed: it stays when the order changes, and a
// grown-up sees it and can change it. An address is not a name.
func nameGames(list []recent) []recent {
	out := append([]recent(nil), list...)
	taken := map[string]bool{}
	for i, r := range out {
		if strings.EqualFold(r.Name, r.Addr) || anAddress.MatchString(r.Name) {
			out[i].Name = ""
		}
		taken[strings.ToLower(out[i].Name)] = true
	}
	n := 1
	for i := range out {
		for out[i].Name == "" {
			if name := fmt.Sprintf("Friend's game %d", n); !taken[strings.ToLower(name)] {
				out[i].Name = name
			}
			n++
		}
	}
	return out
}

// keepRecent gives the list with a server named. One that is in it stays in
// its place; one that is not is put first, as never joined.
func keepRecent(list []recent, addr, name string) []recent {
	addr, name = clip(strings.TrimSpace(addr), addrMax), strings.TrimSpace(clip(name, nameMax))
	out := append([]recent(nil), list...)
	for i := range out {
		if strings.EqualFold(out[i].Addr, addr) {
			out[i].Name = name
			return out
		}
	}
	return tidy(append([]recent{{Addr: addr, Name: name}}, out...))
}

// tidy gives a list read from a file as addRecent would have made it:
// what a field can hold, each server once, no more than are kept.
func tidy(list []recent) []recent {
	var out []recent
	for _, r := range list {
		r.Addr, r.Name = clip(strings.TrimSpace(r.Addr), addrMax), strings.TrimSpace(clip(r.Name, nameMax))
		again := false
		for _, o := range out {
			again = again || strings.EqualFold(o.Addr, r.Addr)
		}
		if r.Addr != "" && !again && len(out) < recentKept {
			out = append(out, r)
		}
	}
	return out
}

// ago says how long ago a time was, in the words the join screen shows.
func ago(at int64, now time.Time) string {
	if at <= 0 {
		return ""
	}
	midnight := func(t time.Time) time.Time {
		y, m, d := t.In(now.Location()).Date()
		return time.Date(y, m, d, 0, 0, 0, 0, now.Location())
	}
	// Whole days between the two dates. A day is 23 to 25 hours long.
	switch days := int(math.Round(midnight(now).Sub(midnight(time.Unix(at, 0))).Hours() / 24)); {
	case days <= 0:
		return "today" // or a clock that was wrong: not worth a word
	case days == 1:
		return "yesterday"
	case days < 60:
		return fmt.Sprintf("%d days ago", days)
	}
	return "long ago"
}

const settingsFile = "launcher.json"

// loadSettings reads what the launcher remembered. A file that is not
// there, or cannot be read, gives empty settings: nothing in it is needed.
func loadSettings(dir string) settings {
	s, _ := loadSettingsAndWorlds(dir)
	return s
}

// An explicit list can contain only "My world", even before its first save.
func loadSettingsAndWorlds(dir string) (settings, bool) {
	var s settings
	f, err := os.Open(filepath.Join(dir, settingsFile))
	if err != nil {
		return s, false
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, 64<<10))
	if err != nil || json.Unmarshal(b, &s) != nil {
		return settings{}, false
	}
	s.Name, s.Join, s.Recent = clip(s.Name, nameMax), clip(s.Join, addrMax), tidy(s.Recent)
	listed := len(s.Worlds) > 0
	s.Worlds = tidyWorlds(s.Worlds)
	s.World = chosenWorld(s.Worlds, s.World)
	if !filepath.IsAbs(s.Files) || len(s.Files) > 4*pathMax {
		s.Files = "" // not a folder the launcher noted
	}
	s.Files = filepath.Clean(s.Files)
	if s.Files == "." {
		s.Files = ""
	}
	return s, listed
}

// save keeps the settings. The file is replaced in one step.
func (s settings) save(dir string) error {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".launcher-*")
	if err != nil {
		return err
	}
	_, werr := tmp.Write(append(b, '\n'))
	cerr := tmp.Close()
	if werr != nil || cerr != nil {
		os.Remove(tmp.Name())
		if werr != nil {
			return werr
		}
		return cerr
	}
	if err := os.Rename(tmp.Name(), filepath.Join(dir, settingsFile)); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return nil
}

// clip keeps the letters of a text that can be typed in a field, up to max
// of them.
func clip(text string, max int) string {
	return typeInto("", []rune(text), 0, max)
}

// typeInto gives the text of a field after letters are typed and backspace
// is pressed some number of times. Letters that cannot be shown are left
// out, and the text holds at most max letters.
func typeInto(text string, typed []rune, backspaces, max int) string {
	r := []rune(text)
	for ; backspaces > 0 && len(r) > 0; backspaces-- {
		r = r[:len(r)-1]
	}
	for _, c := range typed {
		if c < 32 || c > 126 || len(r) >= max {
			continue
		}
		r = append(r, c)
	}
	return string(r)
}
