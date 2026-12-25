package catalogue

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/playtest"
	"github.com/TysonLabs/emberkeep/internal/playtest/preset"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// Changes says what may be changed of a scene in a command, for its help.
const Changes = `level=1..10      the keeper's level, and the weapon's
weapon=bow       the weapon in hand
weaponlevel=1..10  the weapon's level alone
gear=usual       or best, or bare
hour=22          the hour of the day, 0 up to but excluding 24
party=1..4       encounter health for this many keepers (outside dungeons)
creature=ID      this creature in place of those there
count=N foe=N    how many of it, and its level
stage=0..4       the Home Keep's stage
quest=ID step=N  a quest, and the step to start on
noharm           nothing hurts you
nocooldown       every skill is ready at once`

// flat makes words comparable: "Crystal-Troll" is crystal_troll.
func flat(s string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9')
	}), "_")
}

// Search gives the scenes that have every word in their id, name or group, in
// the list's order. No words give all of them.
func Search(words string) ([]Entry, error) {
	a, err := All()
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(a, func(e Entry) bool {
		in := flat(e.Scene.ID + " " + e.Short + " " + e.Scene.Name + " " + e.Group)
		for _, w := range strings.Split(flat(words), "_") {
			if !strings.Contains(in, w) {
				return true
			}
		}
		return false
	}), nil
}

// Find gives the scene some words name: its id, its short word, or words that
// only one id has. When none is meant, the error gives the nearest names.
func Find(words string) (*Entry, error) {
	a, err := All()
	if err != nil {
		return nil, err
	}
	want := flat(words)
	if want == "" {
		return nil, fmt.Errorf("say which scene: list shows them all")
	}
	for i := range a {
		if a[i].Scene.ID == want {
			return &a[i], nil
		}
	}
	for i := range a {
		if a[i].Short == want {
			return &a[i], nil
		}
	}
	var fit []int
	for i := range a {
		has := strings.Split(a[i].Scene.ID, "_")
		if !slices.ContainsFunc(strings.Split(want, "_"), func(w string) bool { return !slices.Contains(has, w) }) {
			fit = append(fit, i)
		}
	}
	if len(fit) == 1 {
		return &a[fit[0]], nil
	}
	if len(fit) > 1 {
		var ids []string
		for _, i := range fit[:min(len(fit), 6)] {
			ids = append(ids, a[i].Scene.ID)
		}
		return nil, fmt.Errorf("%q is %d scenes: %s", words, len(fit), strings.Join(ids, ", "))
	}
	var names []string
	for _, e := range a {
		names = append(names, e.Scene.ID)
		if e.Short != "" {
			names = append(names, e.Short)
		}
	}
	return nil, fmt.Errorf("there is no scene %q. The nearest: %s", words, strings.Join(nearest(want, names), ", "))
}

// nearest gives the three names with the fewest letters to change.
func nearest(want string, names []string) []string {
	far := make(map[string]int, len(names))
	for _, n := range names {
		far[n] = letters(want, n)
	}
	names = slices.Clone(names)
	slices.SortStableFunc(names, func(a, b string) int { return far[a] - far[b] })
	names = slices.Compact(names)
	return names[:min(3, len(names))]
}

// letters counts the letters to add, take away or change to make b of a.
func letters(a, b string) int {
	row := make([]int, len(b)+1)
	for j := range row {
		row[j] = j
	}
	for i := range len(a) {
		diag := row[0]
		row[0] = i + 1
		for j := range len(b) {
			cost := diag
			if a[i] != b[j] {
				cost++
			}
			diag = row[j+1]
			row[j+1] = min(cost, row[j]+1, row[j+1]+1)
		}
	}
	return row[len(b)]
}

func validWord(s string) bool {
	return flat(s) != "" && flat(s) == strings.ReplaceAll(strings.ToLower(s), "-", "_")
}

var keys = []string{"level", "weapon", "weaponlevel", "gear", "hour", "party", "creature", "count", "foe", "stage", "quest", "step", "noharm", "nocooldown"}

// Parse gives the scene a command asks for, checked: the words that name one,
// and the changes to it, in any order. A change of the level, a weapon or the
// gear dresses the keeper anew from a preset: the usual one, if gear= names no
// other.
func Parse(command string) (playtest.Scene, error) {
	none := playtest.Scene{}
	var name []string
	set := map[string]string{}
	for _, f := range strings.Fields(command) {
		key, value, is := strings.Cut(f, "=")
		key = strings.ToLower(key)
		switch {
		case !is && key != "noharm" && key != "nocooldown":
			if !validWord(f) {
				return none, fmt.Errorf("invalid scene word %q: use letters, digits, underscores or hyphens", f)
			}
			name = append(name, f)
			continue
		case !slices.Contains(keys, key):
			return none, fmt.Errorf("nothing is called %q. The nearest: %s", key, strings.Join(nearest(key, keys), ", "))
		case is && value == "":
			return none, fmt.Errorf("%s= wants a value", key)
		case is && (key == "noharm" || key == "nocooldown"):
			return none, fmt.Errorf("%s has no value: leave out %q", key, "="+value)
		}
		if _, twice := set[key]; twice {
			return none, fmt.Errorf("%s is there twice", key)
		}
		switch key {
		case "weapon", "quest", "creature":
			if !validWord(value) {
				return none, fmt.Errorf("%s=%s: want an id with letters, digits, underscores or hyphens", key, value)
			}
		}
		set[key] = value
	}
	e, err := Find(strings.Join(name, " "))
	if err != nil {
		return none, err
	}
	s := e.Scene.Clone()
	numbers := map[string]int{}
	for _, key := range []string{"level", "weaponlevel", "party", "stage", "count", "foe"} {
		v, ok := set[key]
		if !ok {
			continue
		}
		n, bad := strconv.Atoi(v)
		if bad != nil {
			return none, fmt.Errorf("%s=%s: want a whole number", key, v)
		}
		if n < 1 && (key == "party" || key == "count" || key == "foe") {
			return none, fmt.Errorf("%s=%s: want at least 1", key, v)
		}
		numbers[key] = n
	}
	number := func(key string, was int) int {
		if n, ok := numbers[key]; ok {
			return n
		}
		return was
	}
	s.Party = number("party", s.Party)
	s.HomeStage = number("stage", s.HomeStage)
	if q, ok := set["quest"]; ok {
		s.Quest, s.Step, s.Place = flat(q), "", nil // it starts where the quest does
		if quest.Built().Quest(s.Quest) == nil {
			var ids []string
			for _, q := range quest.Built().Quests {
				ids = append(ids, q.ID)
			}
			return none, fmt.Errorf("there is no quest %q. The nearest: %s", q, strings.Join(nearest(s.Quest, ids), ", "))
		}
	}
	if v, ok := set["step"]; ok {
		s.Step = v
	}
	if s.Quest != "" {
		// Choose the hand from the weapons still available in this quest.
		limitQuestWeapons(&s)
	}
	if s, err = redress(s, set, number); err != nil {
		return none, err
	}
	if s.Quest != "" {
		if v, ok := set["weapon"]; ok && (len(s.Weapons) == 0 || s.Weapons[0].ID != flat(v)) {
			return none, fmt.Errorf("weapon=%s is not unlocked before quest %s", v, s.Quest)
		}
		if _, ok := set["weaponlevel"]; ok && len(s.Weapons) == 0 {
			return none, fmt.Errorf("weaponlevel needs a weapon, quest %s starts empty-handed", s.Quest)
		}
	}
	if v, ok := set["hour"]; ok {
		h, bad := strconv.ParseFloat(v, 64)
		if bad != nil {
			return none, fmt.Errorf("hour=%s: want a number", v)
		}
		s.Hour = &h
	}
	if err := creatures(&s, set, number); err != nil {
		return none, err
	}
	if s.Party != 0 && s.Place != nil && s.Place.Dungeon != "" {
		return none, fmt.Errorf("party changes encounter sites only, not dungeons")
	}
	_, s.NoHarm = orHas(set, "noharm", s.NoHarm)
	_, s.NoCooldown = orHas(set, "nocooldown", s.NoCooldown)
	if len(set) > 0 { // the journal keeps the tries of one fight apart by it
		var said []string
		for _, k := range keys {
			if v, ok := set[k]; ok {
				said = append(said, strings.TrimSpace(k+" "+v))
			}
		}
		s.Name += " (" + strings.Join(said, ", ") + ")"
	}
	return s, s.Check()
}

func orHas(set map[string]string, key string, was bool) (string, bool) {
	v, ok := set[key]
	return v, ok || was
}

func redress(s playtest.Scene, set map[string]string, number func(string, int) int) (playtest.Scene, error) {
	touched := false
	for _, k := range []string{"level", "weapon", "weaponlevel", "gear"} {
		_, ok := set[k]
		touched = touched || ok
	}
	if !touched {
		return s, nil
	}
	hand := usualHand
	if len(s.Weapons) > 0 {
		hand, _ = progress.TypeByID(s.Weapons[0].ID)
	}
	if v, ok := set["weapon"]; ok {
		t, there := progress.TypeByID(flat(v))
		if !there || !t.Built() {
			var ids []string
			for _, t := range progress.AllBuilt() {
				ids = append(ids, t.ID())
			}
			return s, fmt.Errorf("there is no weapon %q. The nearest: %s", v, strings.Join(nearest(flat(v), ids), ", "))
		}
		hand = t
	}
	level := number("level", s.Level)
	weapon := number("weaponlevel", level)
	return Dress(s, cmpOr(strings.ToLower(set["gear"]), preset.NameUsual), level, weapon, hand)
}

// creatures puts other creatures out, at a site of the zone that has them.
func creatures(s *playtest.Scene, set map[string]string, number func(string, int) int) error {
	id, named := set["creature"]
	_, count := set["count"]
	_, foe := set["foe"]
	if !named && !count && !foe {
		return nil
	}
	var ids []string
	var at *playtest.Place
	if !named { // the one that is there
		if s.Place == nil || s.Place.Zone == "" {
			return fmt.Errorf("count= and foe= are for a scene in a zone, or with creature=")
		}
		for _, t := range encounter.Built() {
			if cs := t.Of(s.Place.Site); t.Zone == s.Place.Zone && len(cs) == 1 {
				id = cs[0].ID
			}
		}
		if id == "" {
			return fmt.Errorf("several kinds are out there: say which with creature=")
		}
		at = s.Place
	} else {
		id = flat(id)
		for _, t := range encounter.Built() {
			for _, role := range playtest.Roles {
				for _, c := range t.Of(role) {
					ids = append(ids, c.ID)
					here := s.Place != nil && s.Place.Zone == t.Zone && s.Place.Site == role
					if c.ID == id && (at == nil || here) {
						at = &playtest.Place{Zone: t.Zone, Site: role}
					}
				}
			}
		}
		if at == nil {
			slices.Sort(ids)
			return fmt.Errorf("there is no creature %q. The nearest: %s", set["creature"], strings.Join(nearest(id, ids), ", "))
		}
	}
	s.Place = at
	s.Creatures = []playtest.Creature{{ID: id, Count: number("count", 1), Level: number("foe", 0)}}
	return nil
}
