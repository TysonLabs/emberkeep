// Package animcheck holds the limits of the playground's animation checks
// (#220): data/checks/checks.json, read strictly as the clip files are.
// The playground marks a frame whose blade edge turns further off the
// tip's path than the limit, in the window and in -check output.
package animcheck

import (
	"fmt"
	"math"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// File is where the checks file is in a data folder.
const File = "checks/checks.json"

// version is the version of the file this code reads.
const version = 1

// Settings is the checks file.
type Settings struct {
	Version int `json:"$schema_version"`
	// EdgeLimit is how many degrees the blade's edge may turn off the
	// tip's way of travel before a frame is marked.
	EdgeLimit float64 `json:"edge_vs_path_limit_deg"`
	// Still is the tip's speed, in blocks a second, below which the blade
	// counts as still: it has no way of travel, so no angle.
	Still float64 `json:"still_blocks_per_second"`
}

// Field is one number of the file: its name, its least and most, and how
// to reach it.
type Field struct {
	Name   string
	Lo, Hi float64
	Of     func(*Settings) *float64
}

// Fields are the numbers of the file, in its order.
var Fields = []Field{
	{"edge_vs_path_limit_deg", 0, 180, func(s *Settings) *float64 { return &s.EdgeLimit }},
	{"still_blocks_per_second", 0, 10, func(s *Settings) *float64 { return &s.Still }},
}

// Read reads a checks file. name is for messages.
func Read(name string, b []byte) (Settings, error) {
	var s Settings
	if err := strictjson.Decode(b, &s); err != nil {
		return Settings{}, fmt.Errorf("%s: %w", name, err)
	}
	if s.Version != version {
		return Settings{}, fmt.Errorf("%s: $schema_version %d: this game reads version %d", name, s.Version, version)
	}
	for _, f := range Fields {
		if v := *f.Of(&s); math.IsNaN(v) || v < f.Lo || v > f.Hi {
			return Settings{}, fmt.Errorf("%s: %s is %v: it is from %v to %v", name, f.Name, v, f.Lo, f.Hi)
		}
	}
	return s, nil
}

var inUse Settings

// Current gives the settings in use.
func Current() Settings { return inUse }

// Use puts settings in use. They must have been read with Read.
func Use(s Settings) { inUse = s }

// BuiltIn reads the settings built into the program.
func BuiltIn() (Settings, error) {
	b, err := data.Checks.ReadFile(File)
	if err != nil {
		return Settings{}, err
	}
	return Read("checks.json", b)
}

func init() {
	s, err := BuiltIn()
	if err != nil {
		panic("emberkeep: the built-in checks settings: " + err.Error())
	}
	Use(s)
}
