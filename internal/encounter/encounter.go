// Package encounter reads and checks world/encounters.json, the tuning of the
// zones' encounter pockets on the open land (#567, The Bubbling Bog; #570, The
// Mossy Meadowlands; #575, #576 and #578): which creatures a pocket has, how far off players must
// be for it to come back, and after how long. The server runs the pockets (internal/server,
// pockets.go); the design tools check the file too (cmd/playground
// -validate). See "world/encounters.json" in docs/tooling.md.
//
// It does not use the graphics library.
package encounter

import (
	"fmt"
	"io/fs"
	"math"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/aggro"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
	"github.com/TysonLabs/emberkeep/internal/zones/zonefile"
)

// Name is where the file is, in the data folder.
const Name = "world/encounters.json"

// version is the version of encounters.json this code reads.
const version = 2

// The roles a site has. A zone need not have sites of each.
const (
	Pocket       = "pocket"       // a pack
	Roam         = "roam"         // an elite that walks about
	Arena        = "arena"        // the zone's mini-boss
	Conservatory = "conservatory" // the meadow's glass house, with creatures of its own
	Stream       = "stream"       // a bank of a stream
	Bridge       = "bridge"       // the mountain's guard, on its bridge
	Vent         = "vent"         // the ground among the mountain's ember vents
	Wall         = "wall"         // the terrace where the mountain's gargoyle waits
	Court        = "court"        // the courtyard of the mountain's keep
)

var roles = []string{Pocket, Roam, Arena, Conservatory, Stream, Bridge, Vent, Wall, Court}

// Site is one place of the land where creatures may be: a circle round a
// point on the ground, in blocks.
type Site struct {
	ID, Role     string
	X, Z, Radius float64
}

// What happens to a cleared pocket's count when a player comes back.
const (
	Pause = "pause" // it goes on from there when they are out of range again
	Reset = "reset" // it starts again
)

// What a creature drops.
const (
	LootNone   = "none"
	LootCommon = "common"
	LootStrong = "strong"
)

// The most the file may ask for: they bound the server's work.
const (
	MaxAwake = 160 // creatures awake at once, in one zone and in all of them together
	MaxCount = 20  // of one creature in a site
	MaxReach = 256 // blocks
)

// MaxParty is the most keepers who make a site harder.
const MaxParty = 4

// file is an encounters.json as it is read.
type file struct {
	Version int       `json:"$schema_version"`
	Zones   []*Tuning `json:"zones"`
}

// Tuning is one zone's pockets.
type Tuning struct {
	Note string `json:"note,omitempty"`
	// Zone is the id of the zone (world/zones.json) the pockets are in.
	Zone string `json:"zone"`
	// ClearReach is how far from a site's edge every player must be for
	// its count to go on and for its creatures to appear; WakeReach, a
	// little more, is where its creatures come out and are told.
	ClearReach float64 `json:"clear_reach"`
	WakeReach  float64 `json:"wake_reach"`
	// SleepAfter is how long after the last player left the wake reach a
	// site sleeps, and HealAfter how long after the last left the pocket
	// its survivors are whole again.
	SleepAfter float64 `json:"sleep_after_s"`
	HealAfter  float64 `json:"heal_after_s"`
	// Notice is how near one of a site's creatures, in blocks, a keeper must
	// come to be noticed. In an arena or a court all its creatures then go
	// for them together, until no keeper has been within Leash for GiveUp
	// seconds. A pack goes by Aggro.
	Notice float64 `json:"notice"`
	GiveUp float64 `json:"give_up_s"`
	// Leash is how far past a site's edge its creatures go after a keeper.
	// JoinReach is how far past that a player counts as being there.
	Leash     float64 `json:"leash"`
	JoinReach float64 `json:"join_reach"`
	// Aggro is how the zone's packs notice keepers and give them up (#670):
	// every site but its arena and its court, which go by Leash and GiveUp.
	// Nil, or left out, all go by those.
	Aggro *aggro.Tuning `json:"aggro,omitempty"`
	// Respawn is the least and the most time a cleared site is empty,
	// counted only while every player is out of its clear reach, and
	// OnReturn what a player who comes back does to the count.
	Respawn  [2]float64 `json:"respawn_s"`
	OnReturn string     `json:"on_return"`
	// BossRespawn is Respawn for the zone's boss, in its arena or its
	// court. Nil, or left out, is as Respawn.
	BossRespawn *[2]float64 `json:"boss_respawn_s,omitempty"`
	// AboveBand makes the XP of the zone less for a keeper well above its
	// levels, or is nil.
	AboveBand *AboveBand `json:"above_band,omitempty"`
	// PieceShare is what share of the pieces the loot catalogue rolls for the
	// zone's leaders and bosses drop (#604): less than 1 where they are beaten
	// often. 0, or left out, is all of them.
	PieceShare float64 `json:"piece_share,omitempty"`
	// MostAwake is the most creatures awake at once in every site of the
	// zone. The zones may ask for more than MaxAwake together: the server
	// holds them all to it as they come out.
	MostAwake int `json:"most_awake"`
	// PartyHealth is how many times healthier the creatures are for 1 to
	// 4 players at the site as its fight starts.
	PartyHealth [MaxParty]float64 `json:"party_health"`
	// NightSpeed is the share of their speed creatures walk at by night.
	NightSpeed float64 `json:"night_speed"`
	Stroll     Stroll  `json:"stroll"`

	// The creatures of a site of each role; none for a role the zone's
	// land has no site of.
	Pocket       []Creature `json:"pocket,omitempty"`
	Roam         []Creature `json:"roam,omitempty"`
	Arena        []Creature `json:"arena,omitempty"`
	Conservatory []Creature `json:"conservatory,omitempty"`
	Stream       []Creature `json:"stream,omitempty"`
	Bridge       []Creature `json:"bridge,omitempty"`
	Vent         []Creature `json:"vent,omitempty"`
	Wall         []Creature `json:"wall,omitempty"`
	Court        []Creature `json:"court,omitempty"`
	// FirstPockets makes the first of the zone's pockets gentler, or nil.
	FirstPockets *FirstPockets `json:"first_pockets,omitempty"`
}

// AboveBand is what share of a creature's XP a keeper above the zone's levels
// has. It is each keeper's own: a friend within the levels has all of theirs.
type AboveBand struct {
	Free  int     `json:"free"`  // so many levels above the zone's highest cost nothing
	Each  float64 `json:"each"`  // the share each level more takes off
	Least float64 `json:"least"` // the share that is always left
}

// FirstPockets is what the first pockets of a zone have in place of the
// others' creatures. A land gives its sites with the nearest to a way in
// first.
type FirstPockets struct {
	Sites  int        `json:"sites"` // how many pockets
	Pocket []Creature `json:"pocket"`
}

// Stroll is how creatures walk with nobody to fight: home, or for one that
// roams from place to place.
type Stroll struct {
	Speed float64    `json:"speed"`  // the share of their speed
	Rest  [2]float64 `json:"rest_s"` // how long one that roams stands between
}

// Creature is one kind of creature of a site.
type Creature struct {
	ID         string  `json:"creature"`
	Count      [2]int  `json:"count"`       // the least and the most
	NightExtra int     `json:"night_extra"` // more by night, never past the most
	Levels     [2]int  `json:"levels"`      // the least and the most
	Health     float64 `json:"health"`      // times the kind's own
	Harm       float64 `json:"harm"`        // times the kind's own
	XPShare    float64 `json:"xp_share"`    // of an ordinary enemy's XP
	Loot       string  `json:"loot"`
	// LootChance is how often it drops its loot at all. Nil, or left out,
	// is always.
	LootChance *float64 `json:"loot_chance,omitempty"`
	// Notice is how near, in blocks, a keeper must come before it stops
	// waiting in its place (#578), alone: it is no part of the site's own
	// Notice. 0, or left out, is with the site's others.
	Notice float64 `json:"notice,omitempty"`
	// Share is a name for those of a list with one count between them (#576):
	// the count is rolled once, and each one of it is any of them, all as
	// likely. "", or left out, is a count of its own.
	Share string `json:"share,omitempty"`
	// ByParty says that how many there are goes by the keepers who come
	// (CountFor), and not by a roll between the two of Count (#578).
	ByParty bool `json:"by_party,omitempty"`
}

// CountFor gives how many of a creature with ByParty there are by day for so
// many keepers: the least for one, the most for four or more, and evenly
// between, to the nearest whole one.
func (c *Creature) CountFor(keepers int) int {
	const steps = MaxParty - 1
	more := max(1, min(keepers, MaxParty)) - 1
	return c.Count[0] + (2*(c.Count[1]-c.Count[0])*more+steps)/(2*steps)
}

// Of gives the creatures of a role; none for a role there is none of.
func (t *Tuning) Of(role string) []Creature {
	switch role {
	case Pocket:
		return t.Pocket
	case Roam:
		return t.Roam
	case Arena:
		return t.Arena
	case Conservatory:
		return t.Conservatory
	case Stream:
		return t.Stream
	case Bridge:
		return t.Bridge
	case Vent:
		return t.Vent
	case Wall:
		return t.Wall
	case Court:
		return t.Court
	}
	return nil
}

// OfPocket gives the creatures of the nth pocket of the zone, from 0.
func (t *Tuning) OfPocket(n int) []Creature {
	if f := t.FirstPockets; f != nil && n < f.Sites {
		return f.Pocket
	}
	return t.Pocket
}

// RespawnOf gives the least and the most time a cleared site of a role is
// empty.
func (t *Tuning) RespawnOf(role string) [2]float64 {
	if t.BossRespawn != nil && (role == Arena || role == Court) {
		return *t.BossRespawn
	}
	return t.Respawn
}

// XPFor gives the share of the zone's XP a keeper of a level has, in a zone
// whose highest level is top.
func (t *Tuning) XPFor(level, top int) float64 {
	a := t.AboveBand
	if a == nil {
		return 1
	}
	return max(a.Least, 1-a.Each*float64(max(0, level-top-a.Free)))
}

// Party gives how many times healthier creatures are for so many players.
func (t *Tuning) Party(n int) float64 {
	return t.PartyHealth[max(1, min(n, len(t.PartyHealth)))-1]
}

// Read reads an encounters.json: each zone's tuning, in the file's order.
// name is the file's name, for messages: each error starts with it. A file
// with a mistake gives no Tuning.
func Read(name string, b []byte) ([]*Tuning, []error) {
	var f file
	_, err := strictjson.Version(b, version)
	if err == nil {
		err = strictjson.Decode(b, &f)
	}
	if err != nil {
		return nil, []error{fmt.Errorf("%s: %w", name, err)}
	}
	var errs []error
	bad := func(format string, a ...any) {
		errs = append(errs, fmt.Errorf("%s: %s", name, fmt.Sprintf(format, a...)))
	}
	if len(f.Zones) == 0 {
		bad("zones: want a zone or more")
	}
	seen := map[string]bool{}
	for i, t := range f.Zones {
		if t == nil {
			bad("zones[%d] is null", i+1)
			continue
		}
		if seen[t.Zone] {
			bad("zones[%d]: the zone %q is there twice", i+1, t.Zone)
		}
		seen[t.Zone] = true
		errs = append(errs, t.check(fmt.Sprintf("%s: %s", name, t.Zone))...)
	}
	if len(errs) > 0 {
		return nil, errs
	}
	return f.Zones, nil
}

var idForm = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

func (t *Tuning) check(name string) (errs []error) {
	bad := func(format string, a ...any) {
		errs = append(errs, fmt.Errorf("%s: %s", name, fmt.Sprintf(format, a...)))
	}
	within := func(key string, v, lo, hi float64) {
		if !(v >= lo && v <= hi) {
			bad("%s %g: want %g to %g", key, v, lo, hi)
		}
	}
	span := func(key string, v [2]float64, lo, hi float64) {
		if !(v[0] >= lo && v[1] >= v[0] && v[1] <= hi) {
			bad("%s [%g, %g]: want the least and the most, from %g to %g", key, v[0], v[1], lo, hi)
		}
	}
	if !idForm.MatchString(t.Zone) {
		bad("zone %q: want small letters, digits and _, a letter first", t.Zone)
	}
	within("notice", t.Notice, 1, 64)
	within("give_up_s", t.GiveUp, 0, 60)
	within("leash", t.Leash, 0, 64)
	within("join_reach", t.JoinReach, 0, 64)
	within("wake_reach", t.WakeReach, 0, MaxReach)
	// Whoever is in the pocket's reach is in range, and a player crosses
	// the band between the two reaches in more than one tick.
	if least := t.Leash + t.JoinReach; !(t.ClearReach >= least) {
		bad("clear_reach %g: want %g or more, the leash and the join reach", t.ClearReach, least)
	}
	if a := t.Aggro; a != nil {
		for _, err := range a.Check() {
			bad("%v", err)
		}
		if a.Notice != 0 {
			bad("aggro: notice: the zone's own notice is for its packs too")
		}
		if a.Leash > t.Leash+t.JoinReach {
			bad("aggro: leash %g: want %g or less, the zone's leash and its join reach", a.Leash, t.Leash+t.JoinReach)
		}
	}
	if !(t.WakeReach >= t.ClearReach+8) {
		bad("wake_reach %g: want at least 8 more than clear_reach %g", t.WakeReach, t.ClearReach)
	}
	within("sleep_after_s", t.SleepAfter, 0, 600)
	within("heal_after_s", t.HealAfter, 0, 600)
	span("respawn_s", t.Respawn, 1, 3600)
	if t.BossRespawn != nil {
		span("boss_respawn_s", *t.BossRespawn, 1, 3600)
	}
	within("piece_share", t.PieceShare, 0, 1)
	if a := t.AboveBand; a != nil {
		within("above_band: free", float64(a.Free), 0, float64(progress.MaxLevel))
		within("above_band: each", a.Each, 0, 1)
		within("above_band: least", a.Least, 0, 1)
	}
	if t.OnReturn != Pause && t.OnReturn != Reset {
		bad("on_return %q: want %q or %q", t.OnReturn, Pause, Reset)
	}
	if t.MostAwake < 1 || t.MostAwake > MaxAwake {
		bad("most_awake %d: want 1 to %d", t.MostAwake, MaxAwake)
	}
	for i, v := range t.PartyHealth {
		if !(v >= 1 && v <= 10) || i > 0 && v < t.PartyHealth[i-1] {
			bad("party_health[%d] %g: want 1 to 10, and no less than the one before", i, v)
		}
	}
	within("night_speed", t.NightSpeed, 0.5, 1.5)
	within("stroll speed", t.Stroll.Speed, 0.1, 1)
	span("stroll rest_s", t.Stroll.Rest, 0, 60)
	lists := t.lists()
	if len(lists) == 0 {
		bad("want the creatures of one role or more: %s", strings.Join(roles, ", "))
	}
	if f := t.FirstPockets; f != nil {
		if f.Sites < 1 || f.Sites > MaxCount {
			bad("first_pockets: sites %d: want 1 to %d", f.Sites, MaxCount)
		}
		if t.Pocket == nil {
			bad("first_pockets: want pocket too, for the others")
		}
	}
	for _, l := range lists {
		role, list, most := l.name, l.creatures, 0
		if len(list) == 0 {
			bad("%s: want a creature or more, or leave it out: the land has no such site", role)
		}
		seen := map[string]bool{}
		sharing := map[string][]Creature{}
		for i, c := range list {
			at := fmt.Sprintf("%s[%d] (%s)", role, i+1, c.ID)
			if !idForm.MatchString(c.ID) {
				bad("%s: creature: want small letters, digits and _, a letter first", at)
			}
			if seen[c.ID] {
				bad("%s: the creature is there twice", at)
			}
			seen[c.ID] = true
			if c.Count[0] < 1 || c.Count[1] < c.Count[0] || c.Count[1] > MaxCount {
				bad("%s: count [%d, %d]: want the least and the most, from 1 to %d", at, c.Count[0], c.Count[1], MaxCount)
			}
			if c.NightExtra < 0 || c.NightExtra > MaxCount {
				bad("%s: night_extra %d: want 0 to %d", at, c.NightExtra, MaxCount)
			}
			if c.Levels[0] < 1 || c.Levels[1] < c.Levels[0] || c.Levels[1] > progress.MaxLevel {
				bad("%s: levels [%d, %d]: want the least and the most, from 1 to %d", at, c.Levels[0], c.Levels[1], progress.MaxLevel)
			}
			within(at+": health", c.Health, 0.1, 20)
			within(at+": harm", c.Harm, 0.1, 10)
			within(at+": xp_share", c.XPShare, 0, 5)
			if c.Notice != 0 {
				within(at+": notice", c.Notice, 1, 64)
			}
			if c.Loot != LootNone && c.Loot != LootCommon && c.Loot != LootStrong {
				bad("%s: loot %q: want %q, %q or %q", at, c.Loot, LootNone, LootCommon, LootStrong)
			}
			if c.LootChance != nil {
				within(at+": loot_chance", *c.LootChance, 0.01, 1)
				if c.Loot == LootNone {
					bad("%s: loot_chance %g: it has no loot", at, *c.LootChance)
				}
			}
			if c.Share != "" {
				if !idForm.MatchString(c.Share) {
					bad("%s: share %q: want small letters, digits and _, a letter first", at, c.Share)
				}
				with := sharing[c.Share]
				sharing[c.Share] = append(with, c)
				if len(with) > 0 {
					if one := with[0]; c.Count != one.Count || c.NightExtra != one.NightExtra {
						bad("%s: count [%d, %d] and night_extra %d: want those of %s, [%d, %d] and %d: the share %q has one count", at,
							c.Count[0], c.Count[1], c.NightExtra, one.ID, one.Count[0], one.Count[1], one.NightExtra, c.Share)
					}
					if c.ByParty != with[0].ByParty {
						bad("%s: by_party %t: want that of %s: the share %q has one count", at, c.ByParty, with[0].ID, c.Share)
					}
					continue // its count is in most already
				}
			}
			most += c.Count[1]
		}
		for i, c := range list {
			if c.Share != "" && len(sharing[c.Share]) == 1 {
				bad("%s[%d] (%s): share %q: no other creature here has it: want two or more, or leave it out", role, i+1, c.ID, c.Share)
			}
		}
		if most > t.MostAwake {
			bad("%s: up to %d creatures, more than most_awake %d: it could never come out", role, most, t.MostAwake)
		}
	}
	return errs
}

// Has says whether a creature is in any of the zone's sites, by its id.
func (t *Tuning) Has(creature string) bool {
	for _, l := range t.lists() {
		for _, c := range l.creatures {
			if c.ID == creature {
				return true
			}
		}
	}
	return false
}

// lists gives every list of creatures there is, with its name in the file.
func (t *Tuning) lists() (out []list) {
	for _, role := range roles {
		if of := t.Of(role); of != nil {
			out = append(out, list{role, of})
		}
	}
	if f := t.FirstPockets; f != nil {
		out = append(out, list{"first_pockets", f.Pocket})
	}
	return out
}

type list struct {
	name      string
	creatures []Creature
}

// CheckZone checks that the zone is one of zones.json's, and that every
// creature's levels are in its band.
func (t *Tuning) CheckZone(name string, zones *zonefile.File) (errs []error) {
	for _, z := range zones.Zones {
		if z.ID != t.Zone {
			continue
		}
		for _, l := range t.lists() {
			for i, c := range l.creatures {
				if c.Levels[0] < z.Levels[0] || c.Levels[1] > z.Levels[1] {
					errs = append(errs, fmt.Errorf("%s: %s: %s[%d] (%s): levels [%d, %d] are outside the zone's, [%d, %d]",
						name, t.Zone, l.name, i+1, c.ID, c.Levels[0], c.Levels[1], z.Levels[0], z.Levels[1]))
				}
			}
		}
		return errs
	}
	return []error{fmt.Errorf("%s: there is no zone %q", name, t.Zone)}
}

// Built gives the game's own tuning, zone by zone.
var Built = sync.OnceValue(func() []*Tuning {
	b, err := fs.ReadFile(data.World, Name)
	if err != nil {
		panic(err)
	}
	t, errs := Read(Name, b)
	if len(errs) > 0 {
		panic(errs[0])
	}
	return t
})

// Usable says whether a site can hold creatures: a role there is, finite
// numbers and a circle of some size.
func (s Site) Usable() bool {
	for _, v := range []float64{s.X, s.Z, s.Radius} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false
		}
	}
	return s.Radius > 0 && s.Radius <= MaxReach && slices.Contains(roles, s.Role)
}
