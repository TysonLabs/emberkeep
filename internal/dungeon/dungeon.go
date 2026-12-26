// Package dungeon is a tier's dungeons (#324): what each is called, the
// rooms it is made of, the enemies in each room, its challenge hook, and
// how its blocks are laid out for one run. The tier's end dungeon (#325)
// is one more, with its boss's numbers. The numbers come from
// data/dungeons/spring.json (File), the enemies' too. A keeper's cleared
// dungeons, done challenges and hearth are kept in Deeds.
//
// It does not use the graphics library. The server builds each run's
// world with Build; the game reads the same file for the Game Guide's
// cards and each dungeon's look.
package dungeon

import (
	"fmt"
	"slices"
	"sync"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/aggro"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// File is where the Spring tier's dungeons are, in the data folder.
const File = "dungeons/spring.json"

// version is the version of the file format this package reads.
const version = 1

// The challenge hooks a run keeps track of (data/challenges/spring.json).
// A solo dungeon names at most one; the end dungeon keeps the boss's own
// (#325), and any dungeon a keeper runs alone keeps BraveAndBold.
const (
	// Glass: finish without breaking a glass pane.
	Glass = "untouched_garden"
	// Flood: finish before the water goes down (Dungeon.FloodSeconds).
	Flood = "against_the_flood"
	// Lights: finish without lighting a lantern.
	Lights = "lights_out"
	// The end dungeon's (#325).
	LetThemGrow      = "let_them_grow"       // beat the boss without breaking a seedling
	RootAndBranch    = "root_and_branch"     // break every seedling, then beat the boss
	WrongTools       = "wrong_tools"         // beat the boss with no fire staff in the party
	AloneInTheGarden = "alone_in_the_garden" // beat the boss alone
	TwoAgainstFour   = "two_against_four"    // with two keepers, while it is strong enough for four (#326)
	BraveAndBold     = "brave_and_bold"      // finish a dungeon alone with no shield and no dodge
)

// The looks of a dungeon: which blocks and props Build lays.
const (
	Cellar     = "cellar"     // old stone, roots and shallow water
	Glasshouse = "glasshouse" // glass panes, vines and flower beds, open to the sun
	Hollow     = "hollow"     // earth and roots under a roof, lanterns and glowing mushrooms
	Garden     = "garden"     // a wild garden in bloom, open to the sky: the end dungeon's (#325)
)

// The enemy kinds a room may have, and the end boss's.
const (
	Sproutling  = "sproutling"
	Cinderhound = "cinderhound"
	// The Spring enemies of #325.
	Brambleback  = "brambleback"   // the bruiser: a slow, armoured roll
	MireNewt     = "mire_newt"     // a lobber of the Flooded Root Cellar
	BloomSpitter = "bloom_spitter" // a lobber of the Elemental's Garden
	// The solo dungeons' mini-bosses, each in its last room.
	DrownedGardener = "drowned_gardener"
	Bloomwarden     = "bloomwarden"
	OldRootmother   = "old_rootmother"
	// NatureElemental is the end boss: only in the end dungeon's last room.
	NatureElemental = "nature_elemental"
)

// Kinds are the enemy kinds, in the order the file is checked against.
var Kinds = []string{Sproutling, Cinderhound, Brambleback, MireNewt, BloomSpitter, DrownedGardener, Bloomwarden, OldRootmother, NatureElemental}

// MiniBoss says whether a kind is a mini-boss, with a health bar of its
// own at the top of the screen.
func MiniBoss(kind string) bool {
	return kind == DrownedGardener || kind == Bloomwarden || kind == OldRootmother
}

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
	// MinWindUp is the shortest an enemy's wind-up may be in the spring
	// tier, in seconds (skill-shot rule 5).
	MinWindUp = 0.65 // #339
	MaxParty  = 4    // the most keepers in a party (#326)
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
	// Enemies are each enemy kind's numbers in a dungeon, before its
	// dungeon's Health and Harm.
	Enemies map[string]Enemy `json:"enemies"`
	// Party is how the size of a party changes a run, and the downed and
	// revive numbers (#326).
	Party Party `json:"party"`
}

// Party is what a party of one to four keepers changes in a run, as the
// party is at the start: a run is never changed after it starts (#326).
// The end dungeon's health is End.PartyHealth.
type Party struct {
	// SoloHealth makes a solo dungeon's enemies stronger for a party of
	// one to four: 1 for one, and never more than the end's.
	SoloHealth [MaxParty]float64 `json:"solo_health"`
	// SoloFoes and EndFoes are how many more foes each room brings out
	// for a party of one to four: 0 for one, the solo dungeons' never more
	// than the end's.
	SoloFoes [MaxParty]int `json:"solo_foes"`
	EndFoes  [MaxParty]int `json:"end_foes"`
	Revive   Revive        `json:"revive"`
}

// Revive is going down and getting up in a dungeon run (#326).
type Revive struct {
	// Seconds is how long a friend stands within Reach blocks of a downed
	// keeper to help them up. They get up with Health, and cannot be hurt
	// for Safe seconds.
	Seconds float64 `json:"seconds"`
	Reach   float64 `json:"reach"`
	Health  int     `json:"health"`
	Safe    float64 `json:"safe"`
	// SecondWinds are how many times a keeper alone in a solo dungeon run
	// gets up by themself, EndSecondWinds in the end dungeon: each after
	// WindSeconds down. On screen it is a hearth ember.
	WindSeconds    float64 `json:"wind_seconds"`
	SecondWinds    int     `json:"second_winds"`
	EndSecondWinds int     `json:"end_second_winds"`
}

// Health gives how many times stronger a dungeon's enemies are for a
// party of n keepers at its start.
func (t *Tier) Health(d *Dungeon, n int) float64 {
	i := max(1, min(n, MaxParty)) - 1
	if t.IsEnd(d) {
		return t.End.PartyHealth[i]
	}
	return t.Party.SoloHealth[i]
}

// MoreFoes gives how many more foes each room of a dungeon brings out for
// a party of n keepers at its start.
func (t *Tier) MoreFoes(d *Dungeon, n int) int {
	i := max(1, min(n, MaxParty)) - 1
	if t.IsEnd(d) {
		return t.Party.EndFoes[i]
	}
	return t.Party.SoloFoes[i]
}

// SecondWinds gives how many second winds a run of a dungeon gives a
// keeper alone; a party gets none.
func (t *Tier) SecondWinds(d *Dungeon, n int) int {
	switch {
	case n != 1:
		return 0
	case t.IsEnd(d):
		return t.Party.Revive.EndSecondWinds
	}
	return t.Party.Revive.SecondWinds
}

// Enemy is an enemy kind's numbers in a dungeon run.
type Enemy struct {
	Health int     `json:"health"`
	Speed  float64 `json:"speed"` // blocks a second; 0 for one rooted where it stands
	Harm   int     `json:"harm"`  // of a hit, before the dungeon's Harm
	Range  float64 `json:"range"` // it starts an attack when its target is this near, between middles
	Wait   float64 `json:"wait"`  // seconds after an attack's recovery before the next
}

// End is the tier's end dungeon (#325): a short run of garden rooms, then
// the boss's arena, its last room. It opens for a keeper who has cleared
// each solo dungeon once (Tier.EndOpen).
type End struct {
	Dungeon
	// Locked is the card's words while it is locked.
	Locked string `json:"locked"`
	Boss   Boss   `json:"boss"`
	// PartyHealth makes the end dungeon's enemies and boss stronger for a
	// party of one to four keepers, as it is at the start: 1 for one.
	PartyHealth [MaxParty]float64 `json:"party_health"`
}

// Boss is the Nature Elemental's numbers.
type Boss struct {
	Health int `json:"health"` // before the end dungeon's Health
	// Phases are the shares of its most health at which the Thorns and
	// the Blossom phases start: 0.66 and 0.33.
	Phases [2]float64 `json:"phases"`
	// Seedlings are how many seedlings rise as the fight starts, and the
	// health each has.
	Seedlings      int `json:"seedlings"`
	SeedlingHealth int `json:"seedling_health"`
	// Pause is the time between the end of one of its attacks and the
	// start of the next, in seconds.
	Pause float64 `json:"pause"`
	// Weak makes a hit on its glowing gold weak spot, while it charges
	// its Bloom Blast, take this many times the harm.
	Weak    float64            `json:"weak"`
	Mend    Mend               `json:"mend"`
	Attacks map[string]Pattern `json:"attacks"`
}

// Mend is Blossom Mending: the boss heals in a blossom-pink patch round
// it for Seconds, Heal in all, and PerSeedling more for each seedling
// still growing.
type Mend struct {
	Seconds     float64 `json:"seconds"`
	Heal        int     `json:"heal"`
	PerSeedling int     `json:"per_seedling"`
	Radius      float64 `json:"radius"`
}

// The boss's attack patterns, by phase: Roots (sweep and slam), Thorns
// (walls and blast) and Blossom (petals, and its mending).
const (
	PatternSweep  = "root_sweep"
	PatternSlam   = "root_slam"
	PatternWalls  = "thorn_walls"
	PatternBlast  = "bloom_blast"
	PatternPetals = "falling_petals"
)

// Patterns are the boss's attack patterns the file gives numbers for.
var Patterns = []string{PatternSweep, PatternSlam, PatternWalls, PatternBlast, PatternPetals}

// Pattern is one of the boss's attack patterns: its harm, its wind-up
// and its sizes, in blocks. Radius is a circle's or a fan's; Arc a fan's
// in degrees; Width a thorn wall's; Gap the safe gap in each wall; Count
// how many walls, or how many falling petals.
type Pattern struct {
	Harm   int     `json:"harm"`
	WindUp float64 `json:"windup"`
	Radius float64 `json:"radius,omitempty"`
	Arc    float64 `json:"arc,omitempty"`
	Width  float64 `json:"width,omitempty"`
	Gap    float64 `json:"gap,omitempty"`
	Count  int     `json:"count,omitempty"`
}

// Dungeon is one solo dungeon.
type Dungeon struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Line is the one-line description, on its card and its start banner.
	Line string `json:"line"`
	// Levels are the keeper levels it is best for, lowest first.
	Levels [2]int `json:"levels"`
	// FoeLevel is the level of its foes (#367 part 2), within Levels: a
	// keeper below it does less harm to them. A foe may have its own.
	FoeLevel int    `json:"foe_level"`
	Look     string `json:"look"`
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
	Shuffle bool `json:"shuffle,omitempty"`
	// Aggro is how its foes, but no mini-boss and no end boss, notice
	// keepers and give them up (#670). Nil has them all come at once.
	Aggro *aggro.Tuning `json:"aggro,omitempty"`
	Rooms []Room        `json:"rooms"`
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
	// Level is these foes' own level (#367 part 2), within the dungeon's
	// Levels: 0 is the dungeon's FoeLevel. A mini-boss or the end boss
	// has one higher than its dungeon's foes.
	Level int `json:"level,omitempty"`
}

// LevelOf gives a foe's level in a dungeon: its own, or the dungeon's
// foes'.
func (d *Dungeon) LevelOf(f Foe) int {
	if f.Level == 0 {
		return d.FoeLevel
	}
	return f.Level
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

// Any gives the dungeon of an ID, a solo dungeon or the end dungeon, or
// nil.
func (t *Tier) Any(id string) *Dungeon {
	if id == t.End.ID {
		return &t.End.Dungeon
	}
	return t.Find(id)
}

// IsEnd says whether a dungeon is the tier's end dungeon.
func (t *Tier) IsEnd(d *Dungeon) bool { return d == &t.End.Dungeon }

// Party gives how many times stronger the end dungeon is for a party of n
// keepers at its start (#326).
func (e *End) Party(n int) float64 {
	return e.PartyHealth[max(1, min(n, MaxParty))-1]
}

// Band gives how many times stronger an enemy of a level is out of a
// dungeon (the Keep's wards, #443): the health and harm of the tier's
// dungeon whose foes' level is the highest at or below it, the end
// dungeon's too; below them all, the lowest dungeon's. So a creature of a
// level is as strong as the dungeon a keeper of that level is sent to.
func (t *Tier) Band(level int) (health, harm float64) {
	var best, low *Dungeon
	for _, d := range append(slices.Clone(t.Dungeons), &t.End.Dungeon) {
		if low == nil || d.FoeLevel < low.FoeLevel {
			low = d
		}
		if d.FoeLevel <= level && (best == nil || d.FoeLevel > best.FoeLevel) {
			best = d
		}
	}
	if best == nil {
		best = low
	}
	if best == nil {
		return 1, 1
	}
	return best.Health, best.Harm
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

// inBand says whether a level is within a dungeon's Levels.
func (d *Dungeon) inBand(level int) bool { return level >= d.Levels[0] && level <= d.Levels[1] }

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
	e := &t.End
	if !IDOK(e.ID) || seen[e.ID] || e.Name == "" || e.Line == "" || e.Locked == "" {
		return fmt.Errorf("the end dungeon needs an id of its own, a name, a line and its locked words")
	}
	if err := e.check(); err != nil {
		return fmt.Errorf("the end dungeon: %w", err)
	}
	for _, k := range Kinds {
		if k == NatureElemental {
			continue // the boss's numbers are its own
		}
		n, ok := t.Enemies[k]
		switch {
		case !ok:
			return fmt.Errorf("enemies: %s has no numbers", k)
		case n.Health < 1 || n.Health > 2000 || n.Harm < 1 || n.Harm > 200:
			return fmt.Errorf("enemies: %s: health is from 1 to 2000 and harm from 1 to 200", k)
		case !(n.Speed >= 0 && n.Speed <= 10) || !(n.Range > 0 && n.Range <= 32) || !(n.Wait >= 0 && n.Wait <= 30):
			return fmt.Errorf("enemies: %s: speed is from 0 to 10, range above 0 to 32 and wait from 0 to 30", k)
		}
	}
	for k := range t.Enemies {
		if !slices.Contains(Kinds, k) || k == NatureElemental {
			return fmt.Errorf("enemies: %q is not an enemy kind", k)
		}
	}
	return t.Party.check(&t.End)
}

// check checks the party numbers: each rises with the party, a party of
// one is as the file's dungeons are, and the solo dungeons rise less than
// the end dungeon.
func (p *Party) check(e *End) error {
	for i := range MaxParty {
		h, f, ef := p.SoloHealth[i], p.SoloFoes[i], p.EndFoes[i]
		switch {
		case !(h >= 1 && h <= 5) || i > 0 && (h < p.SoloHealth[i-1] || h >= e.PartyHealth[i]):
			return fmt.Errorf("party: solo_health is from 1 to 5, does not go down, and after one keeper is less than party_health")
		case f < 0 || f > MaxFoes || ef < 0 || ef > MaxFoes || i > 0 && (f < p.SoloFoes[i-1] || ef < p.EndFoes[i-1]) || f > ef:
			return fmt.Errorf("party: solo_foes and end_foes are from 0 to %d, do not go down, and solo_foes is never more than end_foes", MaxFoes)
		}
	}
	if p.SoloHealth[0] != 1 || p.SoloFoes[0] != 0 || p.EndFoes[0] != 0 {
		return fmt.Errorf("party: one keeper meets the dungeons as the file has them: solo_health 1, no more foes")
	}
	r := &p.Revive
	switch {
	case !(r.Seconds >= 1 && r.Seconds <= 10) || !(r.Reach >= 1 && r.Reach <= 6):
		return fmt.Errorf("party: revive: seconds is from 1 to 10 and reach from 1 to 6 blocks")
	case r.Health < 1 || r.Health > 100 || !(r.Safe >= 0 && r.Safe <= 5):
		return fmt.Errorf("party: revive: health is from 1 to 100 and safe from 0 to 5 seconds")
	case !(r.WindSeconds >= 0.5 && r.WindSeconds <= 5) || r.SecondWinds < 0 || r.SecondWinds > 5 || r.EndSecondWinds < 0 || r.EndSecondWinds > 5:
		return fmt.Errorf("party: revive: wind_seconds is from 0.5 to 5, and second_winds and end_second_winds from 0 to 5")
	}
	return nil
}

// check checks the end dungeon: its rooms as a solo dungeon's, but the
// garden look, the boss alone in its last room and nowhere else, and its
// boss's numbers.
func (e *End) check() error {
	d := &e.Dungeon
	if err := d.checkAs(true); err != nil {
		return err
	}
	last := d.Rooms[len(d.Rooms)-1]
	if len(last.Foes) != 1 || last.Foes[0].Kind != NatureElemental || last.Foes[0].Count != 1 {
		return fmt.Errorf("its last room is the boss's arena: one %s and nothing else", NatureElemental)
	}
	if e.PartyHealth[0] != 1 {
		return fmt.Errorf("party_health is 1 for one keeper, from 1 to 5 for each party size, and does not go down")
	}
	for i := range e.PartyHealth {
		if !(e.PartyHealth[i] >= 1 && e.PartyHealth[i] <= 5) || i > 0 && e.PartyHealth[i] < e.PartyHealth[i-1] {
			return fmt.Errorf("party_health is 1 for one keeper, from 1 to 5 for each party size, and does not go down")
		}
	}
	b := &e.Boss
	switch {
	case b.Health < 100 || b.Health > 20000:
		return fmt.Errorf("boss: health is from 100 to 20000")
	case !(b.Phases[0] < 1 && b.Phases[1] > 0 && b.Phases[1] < b.Phases[0]):
		return fmt.Errorf("boss: phases are two shares of its health, falling, between 0 and 1")
	case b.Seedlings < 1 || b.Seedlings > 8 || b.SeedlingHealth < 1 || b.SeedlingHealth > 500:
		return fmt.Errorf("boss: from 1 to 8 seedlings, each with 1 to 500 health")
	case !(b.Pause >= 0.3 && b.Pause <= 10) || !(b.Weak >= 1 && b.Weak <= 5):
		return fmt.Errorf("boss: pause is from 0.3 to 10 seconds and weak from 1 to 5")
	case !(b.Mend.Seconds >= 1 && b.Mend.Seconds <= 10) || b.Mend.Heal < 0 || b.Mend.PerSeedling < 0 || !(b.Mend.Radius >= 1.5 && b.Mend.Radius <= 10):
		return fmt.Errorf("boss: mend lasts 1 to 10 seconds, heals 0 or more, and its patch is 1.5 to 10 blocks")
	}
	for _, name := range Patterns {
		p, ok := b.Attacks[name]
		if !ok {
			return fmt.Errorf("boss: attacks: %s has no numbers", name)
		}
		if err := p.check(name); err != nil {
			return fmt.Errorf("boss: attacks: %s: %w", name, err)
		}
	}
	if len(b.Attacks) != len(Patterns) {
		return fmt.Errorf("boss: attacks are %v, and no others", Patterns)
	}
	return nil
}

// check checks a pattern's numbers against the skill-shot rules' floors
// (rule 4): a circle's radius at least 1.5 blocks, a fan at least 25°, a
// wall at least a block wide, and a gap a keeper walks through.
func (p Pattern) check(name string) error {
	if p.Harm < 1 || p.Harm > 200 || !(p.WindUp >= MinWindUp && p.WindUp <= 5) {
		return fmt.Errorf("harm is from 1 to 200, and the wind-up from %v to 5 seconds", MinWindUp)
	}
	switch name {
	case PatternSweep:
		if !(p.Radius >= 3 && p.Radius <= 16) || !(p.Arc >= 25 && p.Arc <= 180) {
			return fmt.Errorf("a fan is 3 to 16 blocks long and 25 to 180 degrees wide")
		}
	case PatternSlam, PatternBlast:
		if !(p.Radius >= 1.5 && p.Radius <= 12) {
			return fmt.Errorf("a circle's radius is from 1.5 to 12 blocks")
		}
	case PatternPetals:
		if !(p.Radius >= 1.5 && p.Radius <= 4) || p.Count < 1 || p.Count > 12 {
			return fmt.Errorf("a petal circle is 1.5 to 4 blocks, and 1 to 12 fall")
		}
	case PatternWalls:
		if !(p.Width >= 1 && p.Width <= 4) || !(p.Gap >= 3 && p.Gap <= 8) || p.Count < 1 || p.Count > 3 {
			return fmt.Errorf("a wall is 1 to 4 blocks wide with a gap of 3 to 8, and 1 to 3 rise")
		}
	}
	return nil
}

func (d *Dungeon) check() error { return d.checkAs(false) }

// checkAs checks a solo dungeon, or with end the end dungeon: the garden
// look, no challenge hook of a solo dungeon, and a chest only if it
// wants one.
func (d *Dungeon) checkAs(end bool) error {
	if a := d.Aggro; a != nil {
		if errs := a.Check(); len(errs) > 0 {
			return errs[0]
		}
		if !(a.Notice >= 1 && a.Notice <= 64) {
			return fmt.Errorf("aggro: notice is from 1 to 64")
		}
	}
	switch {
	case d.Name == "" || d.Line == "":
		return fmt.Errorf("it needs a name and a line")
	case end && d.Look != Garden:
		return fmt.Errorf("look %q: the end dungeon is a %s", d.Look, Garden)
	case !end && d.Look != Cellar && d.Look != Glasshouse && d.Look != Hollow:
		return fmt.Errorf("look %q is not %s, %s or %s", d.Look, Cellar, Glasshouse, Hollow)
	case end && (d.Challenge != "" || d.Shuffle):
		return fmt.Errorf("the end dungeon keeps its boss's challenges, and its rooms in order")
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
	if !d.inBand(d.FoeLevel) {
		return fmt.Errorf("foe_level %d is not within its levels %v", d.FoeLevel, d.Levels)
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
	miniBosses := 0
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
			case !slices.Contains(Kinds, f.Kind):
				return fmt.Errorf("room %d: kind %q is not one of %v", i+1, f.Kind, Kinds)
			case f.Kind == NatureElemental && (!end || i != len(d.Rooms)-1):
				return fmt.Errorf("room %d: the %s is only in the end dungeon's last room", i+1, NatureElemental)
			case MiniBoss(f.Kind) && (i != len(d.Rooms)-1 || f.Count != 1):
				return fmt.Errorf("room %d: a mini-boss is one, in the last room", i+1)
			case MiniBoss(f.Kind) && f.Drops() != LootBoss:
				return fmt.Errorf("room %d: a mini-boss has %s loot", i+1, LootBoss)
			case f.Count < 1:
				return fmt.Errorf("room %d: a count is less than 1", i+1)
			case f.Health != 0 && !(f.Health >= 1 && f.Health <= 5):
				return fmt.Errorf("room %d: a foe's health is from 1 to 5", i+1)
			case f.Loot != "" && f.Loot != LootEnemy && f.Loot != LootStrong && f.Loot != LootBoss:
				return fmt.Errorf("room %d: loot %q is not %s, %s or %s", i+1, f.Loot, LootEnemy, LootStrong, LootBoss)
			case f.Level != 0 && !d.inBand(f.Level):
				return fmt.Errorf("room %d: a foe's level %d is not within its levels %v", i+1, f.Level, d.Levels)
			}
			if MiniBoss(f.Kind) {
				miniBosses++
			}
		}
	}
	if !end && miniBosses != 1 {
		return fmt.Errorf("its last room has one mini-boss, with %s loot", LootBoss)
	}
	if chests == 0 && !end {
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
