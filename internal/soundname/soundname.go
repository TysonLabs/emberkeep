// Package soundname holds the one rule for the names of Emberkeep's sounds,
// shared by the sound tables (internal/synth, internal/audio) and the clip
// files that name a sound. It imports nothing of the game, so the server
// can read clips without the sound code. See docs/audio.md.
package soundname

import (
	"fmt"
	"regexp"
	"strings"
)

var rule = regexp.MustCompile(`^[a-z][a-z0-9_]*\.[a-z][a-z0-9_]*$`)

// Check says why name is not a sound's name, or nil: family.thing, in small
// letters, digits and _, at most 64 letters.
func Check(name string) error {
	if len(name) > 64 || !rule.MatchString(name) {
		return fmt.Errorf("the name %q: it is family.thing in small letters, digits and _, as hits.stone", name)
	}
	return nil
}

// In says why name may not stand in the file of a family, or nil: it is a
// good name and its first part is the family, which is the file's name
// without ".json". So two files never hold the same name.
func In(family, name string) error {
	if err := Check(name); err != nil {
		return err
	}
	if f, _, _ := strings.Cut(name, "."); f != family {
		return fmt.Errorf("%s is not in the family %s: a name starts with its file's name", name, family)
	}
	return nil
}
