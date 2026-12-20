// Package dungeon is a tier's dungeons (#324): what each is called, the
// rooms it is made of, the enemies in each room, its challenge hook, and
// how its blocks are laid out for one run. The numbers come from
// data/dungeons/spring.json (File). A keeper's cleared dungeons and done
// challenges are kept in Deeds.
//
// It does not use the graphics library. The server builds each run's
// world with Build; the game reads the same file for the Game Guide's
// cards and each dungeon's look.
package dungeon

import (
	"fmt"
	"sync"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// File is where the Spring tier's dungeons are, in the data folder.
const File = "dungeons/spring.json"

// version is the version of the file format this package reads.
const version = 1

// The challenge hooks a run keeps track of (data/challenges/spring.json).
// A dungeon names at most one.
const (
	// Glass: finish without breaking a glass pane.
	Glass = "untouched_garden"
	// Flood: finish before the water goes down (Dungeon.FloodSeconds).
	Flood = "against_the_flood"
	// Lights: finish without lighting a lantern.
	Lights = "lights_out"
)

// The looks of a dungeon: which blocks and props Build lays.
const (
	Cellar     = "cellar"     // old stone, roots and shallow water
	Glasshouse = "glasshouse" // glass panes, vines and flower beds, open to the sun
	Hollow     = "hollow"     // earth and roots under a roof, lanterns and glowing mushrooms
)

// The enemy kinds a room may have. The Brambleback has no model in the
// game yet, so it is not one.
const (
	Sproutling  = "sproutling"
	Cinderhound = "cinderhound"
)

// The loot a foe drops (gear.Source): enemy, strong_enemy or boss.
const (
	LootEnemy  = "enemy"
	LootStrong = "strong_enemy"
	LootBoss   = "boss"
)

// Limits the file is checked against.
const (
	MinRooms, MaxRooms = 3, 5
	MinSide, MaxSide   = 12, 28 // a room's width and depth inside its walls, in blocks
	MaxFoes            = 10     // the most foes in one room
	MaxLevel           = 10     // the keeper level cap (progress.MaxLevel)
)

// Tier is a tier's dungeons, as the file has them. It is never changed
// once read.
type Tier struct {
	Version int    `json:"$schema_version"`
	Note    string `json:"note,omitempty"`
	ID      string `json:"tier"`
	// Title is the Game Guide's list title: "Spring Dungeons".
	Title    string     `json:"title"`
	Dungeons []*Dungeon `json:"dungeons"`
	End      End        `json:"end"`
}

// End is the tier's end dungeon, as its card shows it. It opens for a
// keeper who has cleared each solo dungeon once (Tier.EndOpen). Its rooms
// and boss come with #325.
type End struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Line   string `json:"line"`
	Levels [2]int `json:"levels"`
	// Locked is the card's words while it is locked.
	Locked string `json:"locked"`
}

// Dungeon is one solo dungeon.
type Dungeon struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Line is the one-line description, on its card and its start banner.
	Line string `json:"line"`
	// Levels are the keeper levels it is best for, lowest first.
	Levels [2]int `json:"levels"`
	Look   string `json:"look"`
	// Challenge is the challenge hook a run keeps track of, "" for none.
	Challenge string `json:"challenge,omitempty"`
	// FloodSeconds is when the water goes down, from the start, for the
	// Flood challenge.
	FloodSeconds float64 `json:"flood_seconds,omitempty"`
	// Health and Harm make every enemy's health and every enemy hit's harm
	// more, for the dungeon's level band: 1 is as in Sparring.
	Health float64 `json:"health"`
	Harm   float64 `json:"harm"`
	// Shuffle lets the middle rooms without a chest change places each
	// run.
	Shuffle bool   `json:"shuffle,omitempty"`
	Rooms   []Room `json:"rooms"`
}

// Room is one room of a dungeon. A keeper comes in at its near end; the
// door at its far end opens when its foes are beaten.
type Room struct {
	Width int   `json:"width"`
	Depth int   `json:"depth"`
	Chest bool  `json:"chest,omitempty"`
	Foes  []Foe `json:"foes"`
}

// Foe is some enemies of one kind in a room.
type Foe struct {
	Kind  string `json:"kind"`
	Count int    `json:"count"`
	// Health makes these foes stronger still: 2 is twice the dungeon's
	// health. 0 is 1.
	Health float64 `json:"health,omitempty"`
	// Loot is what each drops: LootEnemy when left out.
	Loot string `json:"loot,omitempty"`
}

// Strength gives how many times its kind's health a foe has.
func (f Foe) Strength() float64 {
	if f.Health == 0 {
		return 1
	}
	return f.Health
}

// Drops gives what a foe drops: LootEnemy when the file leaves it out.
func (f Foe) Drops() string {
	if f.Loot == "" {
		return LootEnemy
	}
	return f.Loot
}

// Count gives how many foes a room has.
func (r Room) Count() int {
	n := 0
	for _, f := range r.Foes {
		n += f.Count
	}
	return n
}

// Read reads a tier's dungeons file. name is the file's name, for
// messages.
func Read(name string, b []byte) (*Tier, error) {
	t, err := read(b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return t, nil
}

func read(b []byte) (*Tier, error) {
	if _, err := strictjson.Version(b, version); err != nil {
		return nil, err
	}
	t := new(Tier)
	if err := strictjson.Decode(b, t); err != nil {
		return nil, err
	}
	return t, t.check()
}

// Find gives the solo dungeon of an ID, or nil.
func (t *Tier) Find(id string) *Dungeon {
	for _, d := range t.Dungeons {
		if d.ID == id {
			return d
		}
	}
	return nil
}

// EndOpen says whether a keeper's deeds open the end dungeon: each solo
// dungeon of the tier cleared once (the design default, #324 item 6).
func (t *Tier) EndOpen(d Deeds) bool {
	for _, s := range t.Dungeons {
		if !d.HasCleared(s.ID) {
			return false
		}
	}
	return true
}

func levels(l [2]int) error {
	if l[0] < 1 || l[1] < l[0] || l[1] > MaxLevel {
		return fmt.Errorf("levels %v: from 1 to %d, lowest first", l, MaxLevel)
	}
	return nil
}

func (t *Tier) check() error {
	if !IDOK(t.ID) || t.Title == "" {
		return fmt.Errorf("the tier needs an id and a title")
	}
	if len(t.Dungeons) == 0 {
		return fmt.Errorf("the tier has no dungeons")
	}
	seen := map[string]bool{}
	for i, d := range t.Dungeons {
		if d == nil {
			return fmt.Errorf("dungeon %d is null", i+1)
		}
		if !IDOK(d.ID) || seen[d.ID] {
			return fmt.Errorf("dungeon %d: the id %q is not one, or is used twice", i+1, d.ID)
		}
		seen[d.ID] = true
		if err := d.check(); err != nil {
			return fmt.Errorf("dungeon %s: %w", d.ID, err)
		}
	}
	e := t.End
	if !IDOK(e.ID) || seen[e.ID] || e.Name == "" || e.Line == "" || e.Locked == "" {
		return fmt.Errorf("the end dungeon needs an id of its own, a name, a line and its locked words")
	}
	if err := levels(e.Levels); err != nil {
		return fmt.Errorf("the end dungeon: %w", err)
	}
	return nil
}

func (d *Dungeon) check() error {
	switch {
	case d.Name == "" || d.Line == "":
		return fmt.Errorf("it needs a name and a line")
	case d.Look != Cellar && d.Look != Glasshouse && d.Look != Hollow:
		return fmt.Errorf("look %q is not %s, %s or %s", d.Look, Cellar, Glasshouse, Hollow)
	case !(d.Health >= 0.5 && d.Health <= 5) || !(d.Harm >= 0.5 && d.Harm <= 5):
		return fmt.Errorf("health and harm are from 0.5 to 5")
	case len(d.Rooms) < MinRooms || len(d.Rooms) > MaxRooms:
		return fmt.Errorf("it has %d rooms, want %d to %d", len(d.Rooms), MinRooms, MaxRooms)
	case !(d.FloodSeconds >= 0 && d.FloodSeconds <= 3600):
		return fmt.Errorf("flood_seconds is from 0 to 3600")
	}
	if err := levels(d.Levels); err != nil {
		return err
	}
	// Each hook needs what it keeps track of: water to go down, glass to
	// break, lanterns to light.
	switch d.Challenge {
	case "":
	case Flood:
		if d.Look != Cellar || d.FloodSeconds <= 0 {
			return fmt.Errorf("%s needs the %s look and flood_seconds", Flood, Cellar)
		}
	case Glass:
		if d.Look != Glasshouse {
			return fmt.Errorf("%s needs the %s look", Glass, Glasshouse)
		}
	case Lights:
		if d.Look != Hollow {
			return fmt.Errorf("%s needs the %s look", Lights, Hollow)
		}
	default:
		return fmt.Errorf("challenge %q is not %s, %s or %s", d.Challenge, Glass, Flood, Lights)
	}
	if d.Challenge != Flood && d.FloodSeconds != 0 {
		return fmt.Errorf("flood_seconds is only for %s", Flood)
	}
	chests := 0
	for i, r := range d.Rooms {
		if r.Width < MinSide || r.Width > MaxSide || r.Depth < MinSide || r.Depth > MaxSide {
			return fmt.Errorf("room %d is %d by %d, want each side from %d to %d", i+1, r.Width, r.Depth, MinSide, MaxSide)
		}
		if r.Chest {
			if i < len(d.Rooms)-2 {
				return fmt.Errorf("room %d has a chest: chests are in the last room or two", i+1)
			}
			chests++
		}
		if n := r.Count(); n < 1 || n > MaxFoes {
			return fmt.Errorf("room %d has %d foes, want 1 to %d", i+1, n, MaxFoes)
		}
		for _, f := range r.Foes {
			switch {
			case f.Kind != Sproutling && f.Kind != Cinderhound:
				return fmt.Errorf("room %d: kind %q is not %s or %s", i+1, f.Kind, Sproutling, Cinderhound)
			case f.Count < 1:
				return fmt.Errorf("room %d: a count is less than 1", i+1)
			case f.Health != 0 && !(f.Health >= 1 && f.Health <= 5):
				return fmt.Errorf("room %d: a foe's health is from 1 to 5", i+1)
			case f.Loot != "" && f.Loot != LootEnemy && f.Loot != LootStrong && f.Loot != LootBoss:
				return fmt.Errorf("room %d: loot %q is not %s, %s or %s", i+1, f.Loot, LootEnemy, LootStrong, LootBoss)
			}
		}
	}
	if chests == 0 {
		return fmt.Errorf("it has no chest")
	}
	return nil
}

var (
	builtOnce sync.Once
	built     *Tier
)

// Built gives the Spring tier's dungeons built into the program. A bad
// file is a fault of the build: it panics.
func Built() *Tier {
	builtOnce.Do(func() {
		b, err := data.Dungeons.ReadFile(File)
		if err == nil {
			built, err = Read(File, b)
		}
		if err != nil {
			panic(err)
		}
	})
	return built
}
