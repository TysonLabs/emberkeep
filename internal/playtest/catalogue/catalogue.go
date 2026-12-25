// Package catalogue is every playtest scene there is (#624), and the short
// words that start one: "troll level=4 weapon=bow gear=best". Most scenes are
// made here from the game's own lists, so a new zone, boss, dungeon, weapon or
// quest has its scenes at once. A file in data/playtest is for a scene with
// words of its own. A replacement with weapons and no gear gets the usual keeper.
//
// All gives them for a list, Search those that fit some words, and Parse the
// scene a command asks for. See docs/playtesting.md.
//
// It does not use the graphics library.
package catalogue

import (
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/homekeep"
	"github.com/TysonLabs/emberkeep/internal/playtest"
	"github.com/TysonLabs/emberkeep/internal/playtest/preset"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/zones"
)

// The groups of the list, in its order.
const (
	Bosses   = "Bosses"
	Roaming  = "Roaming big ones"
	Packs    = "Packs"
	Dungeons = "Dungeons"
	Weapons  = "Weapons"
	Home     = "Home Keep"
	Quests   = "Quests"
	Others   = "Others" // files whose id no made scene has
)

// Groups gives them.
func Groups() []string {
	return []string{Bosses, Roaming, Packs, Dungeons, Weapons, Home, Quests, Others}
}

// Entry is one scene of the list.
type Entry struct {
	Group string
	Short string // a short word that starts it too, or ""
	Scene *playtest.Scene
}

// usualHand is the weapon in hand where a scene is not about one.
const usualHand = progress.SwordShield

// weaponLevels are the levels each weapon is tried at. The middle one is what
// the weapon's name alone starts.
var weaponLevels = []int{1, 5, 10}

var all = sync.OnceValues(func() ([]Entry, error) {
	m := maker{shorts: map[string]bool{}}
	m.bosses()
	m.roaming()
	m.packs()
	m.dungeons()
	m.weapons()
	m.home()
	m.quests()
	files, err := playtest.Built()
	if err != nil {
		return nil, err
	}
	for _, s := range files {
		if i := slices.IndexFunc(m.all, func(e Entry) bool { return e.Scene.ID == s.ID }); i >= 0 {
			if len(s.Gear) == 0 && len(s.Weapons) > 0 { // it has words of its own, and no keeper
				hand, _ := progress.TypeByID(s.Weapons[0].ID)
				dressed := m.dressed(*s, s.Level, hand)
				s = &dressed
			}
			m.all[i].Scene = s
		} else {
			m.all = append(m.all, Entry{Group: Others, Scene: s})
		}
	}
	return m.all, m.err
})

// All gives every scene, group by group, or what is wrong with a scene's file.
// They are shared: change a Clone of a scene.
func All() ([]Entry, error) {
	a, err := all()
	return slices.Clone(a), err
}

// maker makes the scenes.
type maker struct {
	all    []Entry
	shorts map[string]bool // taken: the first to ask has it
	err    error
}

func (m *maker) add(group, short string, s playtest.Scene) {
	if m.shorts[short] {
		short = ""
	}
	if short != "" {
		m.shorts[short] = true
	}
	if s.Hour == nil && s.Place != nil && s.Place.Dungeon == "" {
		h := 11.0 // by day, the same light every time
		s.Hour = &h
	}
	s.Version = playtest.Version
	m.all = append(m.all, Entry{group, short, &s})
}

// dressed dresses a scene as Usual, and keeps what goes wrong.
func (m *maker) dressed(s playtest.Scene, level int, w progress.Type) playtest.Scene {
	o, err := Dress(s, preset.NameUsual, level, level, w)
	if err != nil && m.err == nil {
		m.err = fmt.Errorf("%s: %w", s.ID, err)
	}
	return o
}

// Dress gives the scene with a preset's keeper in it: their levels, weapons,
// picks, gear and what they carry. The place, the quest and the rest stay.
func Dress(s playtest.Scene, name string, level, weaponLevel int, w progress.Type) (playtest.Scene, error) {
	k, err := preset.Named(name, level, weaponLevel, w)
	if err != nil {
		return s, err
	}
	o := s.Clone()
	o.Level, o.Weapons, o.Gear = level, nil, nil
	weapon := func(t progress.Type) {
		has := k.Character.Weapons[t]
		p := playtest.Weapon{ID: t.ID(), Level: has.Level, Mastery: int(has.Twists.Mastery)}
		for _, pick := range has.Twists.Picks {
			p.Twists = append(p.Twists, int(pick))
		}
		if !slices.ContainsFunc(p.Twists, func(n int) bool { return n != 0 }) {
			p.Twists = nil
		}
		o.Weapons = append(o.Weapons, p)
	}
	weapon(w)
	for _, t := range progress.AllBuilt() {
		if t != w && k.Character.Has(t) {
			weapon(t)
		}
	}
	for sl := range gear.Slots {
		p, ok := k.Kit.WornIn(sl)
		switch {
		case !ok || p.Line == gear.Cloth && p.Keepsake == "":
		case p.Keepsake != "":
			o.Gear = append(o.Gear, playtest.Piece{Keepsake: p.Keepsake})
		case sl == gear.Weapon:
			if p.Quality != gear.Common { // the plain one comes with the type
				o.Gear = append(o.Gear, playtest.Piece{Slot: sl.ID(), Quality: p.Quality.ID(), Weapon: w.ID(), Gild: p.Gild})
			}
		default:
			o.Gear = append(o.Gear, playtest.Piece{Slot: sl.ID(), Quality: p.Quality.ID(), Line: p.Line.ID(), Gild: p.Gild})
		}
	}
	o.Essence, o.Fragments, o.Embers, o.Materials = k.Kit.Essence, k.Kit.Fragments, k.Kit.Embers, nil
	for id, n := range k.Kit.Materials {
		if n > 0 {
			if o.Materials == nil {
				o.Materials = map[string]int{}
			}
			o.Materials[id] = n
		}
	}
	if o.Quest != "" {
		limitQuestWeapons(&o)
	}
	return o, nil
}

// nameOf gives a creature's name on screen.
func nameOf(id string) string {
	if k := creature.Named(id); k != nil && k.Name != "" {
		return k.Name
	}
	return title(id)
}

func title(id string) string {
	words := strings.Split(id, "_")
	for i, w := range words {
		if w != "" {
			words[i] = strings.ToUpper(w[:1]) + w[1:]
		}
	}
	return strings.Join(words, " ")
}

func lastWord(id string) string { return id[strings.LastIndex(id, "_")+1:] }

// a boss: a fight there, for a keeper of its level, two under and five under.
func (m *maker) boss(id string, level int, place playtest.Place) {
	id = strings.TrimSuffix(id, "_boss")
	name := strings.TrimSuffix(nameOf(id), " Boss")
	for _, under := range []int{0, 2, 5} {
		if level-under < 1 {
			continue
		}
		at := place
		s := playtest.Scene{ID: id, Name: name, Place: &at,
			Do:  fmt.Sprintf("Go up to the %s and beat it.", name),
			Ask: []string{"Was it too easy, right, or too hard?", "Which of its attacks was the most fun, and which the least?"}}
		short := lastWord(id)
		if under > 0 {
			s.ID, short = fmt.Sprintf("%s_%d_under", id, under), ""
			s.Name = fmt.Sprintf("%s, %d levels under", name, under)
			s.Do = fmt.Sprintf("You are %d levels under the %s. Try to beat it.", under, name)
			s.Ask = []string{"Did you feel you had a chance?", "Would you try again now, or come back stronger?"}
		}
		m.add(Bosses, short, m.dressed(s, level-under, usualHand))
	}
}

// bossRoles are the sites with one strong creature that waits there.
var bossRoles = []string{encounter.Arena, encounter.Wall, encounter.Court}

func (m *maker) bosses() {
	for _, t := range encounter.Built() {
		for _, role := range bossRoles {
			for _, c := range t.Of(role) {
				m.boss(c.ID, c.Levels[1], playtest.Place{Zone: t.Zone, Site: role})
			}
		}
	}
	for _, d := range everyDungeon() {
		for _, f := range d.Rooms[len(d.Rooms)-1].Foes {
			if dungeon.MiniBoss(f.Kind) || f.Kind == dungeon.NatureElemental {
				m.boss(f.Kind, d.LevelOf(f), playtest.Place{Dungeon: d.ID, LastRoom: true})
			}
		}
	}
}

func everyDungeon() []*dungeon.Dungeon {
	t := dungeon.Built()
	return append(slices.Clone(t.Dungeons), &t.End.Dungeon)
}

func (m *maker) roaming() {
	for _, t := range encounter.Built() {
		for _, c := range t.Of(encounter.Roam) {
			name := nameOf(c.ID)
			m.add(Roaming, lastWord(c.ID), m.dressed(playtest.Scene{ID: c.ID, Name: name,
				Place: &playtest.Place{Zone: t.Zone, Site: encounter.Roam},
				Do:    fmt.Sprintf("Find the %s on its walk, and fight it.", name),
				Ask:   []string{"Did you want to fight it when you saw it?", "Did it feel big?"}}, c.Levels[1], usualHand))
		}
	}
}

// packRoles are the sites with a pack, and what the place is called.
var packRoles = []struct{ role, where string }{
	{encounter.Pocket, "pack"}, {encounter.Conservatory, "glass house"}, {encounter.Stream, "stream"},
	{encounter.Bridge, "bridge guard"}, {encounter.Vent, "ember vents"},
}

// zoneShort are the words people have for the zones.
var zoneShort = map[string]string{"mossy_meadowlands": "meadow", "goblin_crags": "crags", "bubbling_bog": "bog",
	"whispering_amberwood": "amberwood", "dragons_mountain_keep": "mountain"}

func zoneName(id string) string {
	for _, z := range zones.Built().All() {
		if z.ID == id {
			return z.Name
		}
	}
	return title(id)
}

// packLevel is the level a keeper meets a pack at: that of its strongest.
func packLevel(cs []encounter.Creature) (level int) {
	for _, c := range cs {
		level = max(level, c.Levels[0])
	}
	return level
}

func (m *maker) packs() {
	for _, t := range encounter.Built() {
		zone := cmpOr(zoneShort[t.Zone], t.Zone)
		for _, r := range packRoles {
			cs := t.Of(r.role)
			if r.role == encounter.Pocket {
				cs = t.OfPocket(0)
			}
			if len(cs) == 0 {
				continue
			}
			short := ""
			if r.role == encounter.Pocket {
				short = zone
			}
			m.add(Packs, short, m.dressed(playtest.Scene{ID: zone + "_" + strings.ReplaceAll(r.where, " ", "_"),
				Name: zoneName(t.Zone) + ": " + r.where, Place: &playtest.Place{Zone: t.Zone, Site: r.role},
				Do:  "Fight everything that comes at you here, then look for more.",
				Ask: []string{"Was there too much going on, too little, or just enough?", "Did beating them feel good?"}}, packLevel(cs), usualHand))
		}
	}
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func (m *maker) dungeons() {
	for _, d := range everyDungeon() {
		m.add(Dungeons, lastWord(d.ID), m.dressed(playtest.Scene{ID: d.ID, Name: d.Name, Place: &playtest.Place{Dungeon: d.ID},
			Do:  "Play the dungeon from its first door to its last fight.",
			Ask: []string{"Was it too long, too short, or right?", "Which room do you remember best?"}}, d.FoeLevel, usualHand))
	}
}

// packAt gives a zone with a pack for a level: the first whose levels have it.
func packAt(level int) string {
	for _, z := range zones.Built().All() {
		if level < z.MinLevel || level > z.MaxLevel {
			continue
		}
		for _, t := range encounter.Built() {
			if t.Zone == z.ID && len(t.OfPocket(0)) > 0 {
				return z.ID
			}
		}
	}
	return ""
}

func (m *maker) weapons() {
	for _, w := range progress.AllBuilt() {
		name := progress.Built().Weapons[w].Name
		for i, level := range weaponLevels {
			short := ""
			if i == len(weaponLevels)/2 {
				short = w.ID()
			}
			m.add(Weapons, short, m.dressed(playtest.Scene{ID: fmt.Sprintf("%s_pack_%d", w.ID(), level),
				Name:  fmt.Sprintf("%s at level %d, against a pack", name, level),
				Place: &playtest.Place{Zone: packAt(level), Site: encounter.Pocket},
				Do:    fmt.Sprintf("Fight the pack with the %s. Use every skill.", name),
				Ask:   []string{"Which skill did you use the most, and why?", "Did you feel strong?"}}, level, w))
			if short != "" {
				short += "_dummy"
			}
			m.add(Weapons, short, m.dressed(playtest.Scene{ID: fmt.Sprintf("%s_dummy_%d", w.ID(), level),
				Name:  fmt.Sprintf("%s at level %d, against the dummy", name, level),
				Place: &playtest.Place{Spot: playtest.TrainingGrounds},
				Do:    fmt.Sprintf("Hit the dummy with the %s: the plain attack first, then each skill.", name),
				Ask:   []string{"Do the hits feel heavy enough?", "Which skill is the most fun to press?"}}, level, w))
		}
	}
}

func (m *maker) home() {
	level := 1
	for _, st := range homekeep.Built().Stages {
		if st.Needs != nil { // the level a keeper is at when they have done it
			if d := dungeon.Built().Any(st.Needs.Dungeon); d != nil {
				level = d.Levels[1]
			}
		}
		m.add(Home, "", m.dressed(playtest.Scene{ID: fmt.Sprintf("home_stage_%d", st.Stage), Name: "Home Keep: " + st.Name,
			Place: &playtest.Place{Spot: playtest.CentralHearth}, HomeStage: st.Stage,
			Do:  "Walk round the Home Keep and look at everything.",
			Ask: []string{"Does it feel like home yet?", "Where did you want to go first?"}}, level, usualHand))
	}
}

func (m *maker) quests() {
	book := quest.Built()
	for _, q := range book.Quests {
		level, before := max(1, q.Needs.Level), book.Before(q)
		for _, b := range before {
			level = max(level, b.Needs.Level)
		}
		s := playtest.Scene{ID: "quest_" + q.ID, Name: "Quest: " + q.Name, Quest: q.ID, Level: level,
			Do:  "Play the quest from its first step to its end.",
			Ask: []string{"Did you always know what to do next?", "Which moment did you like best?"}}
		// A lesson gives a keeper their first weapon: they come to it with
		// bare hands. To the others they come as usual, but without the
		// weapons that this quest or a later one gives.
		if len(before) > 0 {
			s = m.dressed(s, level, usualHand)
		}
		m.add(Quests, "", s)
	}
}

// limitQuestWeapons applies the same reward boundary after command changes
// as when building the catalogue. The first lesson can be Sword & Shield.
func limitQuestWeapons(s *playtest.Scene) {
	book := quest.Written()
	q := book.Quest(s.Quest)
	if q == nil {
		return // Scene.Check reports the unknown quest.
	}
	before := book.Before(q)
	gave := map[string]bool{usualHand.ID(): len(before) > 0}
	for _, q := range before {
		gave[q.Rewards.Weapon] = true
	}
	s.Weapons = slices.DeleteFunc(s.Weapons, func(w playtest.Weapon) bool { return !gave[w.ID] })
	s.Gear = slices.DeleteFunc(s.Gear, func(p playtest.Piece) bool { return p.Weapon != "" && !gave[p.Weapon] })
}
