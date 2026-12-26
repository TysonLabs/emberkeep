package main

import (
	"math"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/homekeep"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
	"github.com/TysonLabs/emberkeep/internal/zones"
)

// What tells and sends a player, in a world with the Home layout (#549): it
// has no giant Keep, so nothing here may name a place of it, and in an Old
// world everything is as it was.

// guidesHome is a Home land with its Home Keep at a stage.
func guidesHome(t *testing.T, players int, stage uint8) worldgen.Land {
	t.Helper()
	l, err := worldgen.Make(7, players, hexgrid.Home, stage, worldgen.FreshHome(7, players).Zones())
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// guidesKeeper is a keeper in a land who has found every secret of the Keep
// and knows every key's door.
func guidesKeeper(l worldgen.Land) *game {
	g := fighter()
	g.land = l
	for _, r := range keep.MustShipped().Secrets.Rooms {
		g.secrets.finds.Found = append(g.secrets.finds.Found, r.ID)
		if r.Key != "" {
			g.quests.journal.Opens = append(g.quests.journal.Opens, mapKey+r.Key)
		}
	}
	slices.Sort(g.secrets.finds.Found)
	return g
}

// oldKeepWords is a place of the old Keep in words. "The Home Keep" and
// "Dragon's Mountain Keep" are none.
var oldKeepWords = regexp.MustCompile(`(?i)\b(wards?|spire|chasm|crag|caverns?|causeway|hearthyard|heartfire|rim road|the keep|keep's)\b`)

func namesTheOldKeep(words string) bool {
	return oldKeepWords.MatchString(strings.ReplaceAll(words, "Home Keep's", ""))
}

func TestAHomeMapHasNoMarkOfTheOldKeep(t *testing.T) {
	for stage := uint8(0); stage <= worldgen.MaxKeepStage; stage++ {
		l := guidesHome(t, 4, stage)
		hearth, arches := 0, 0
		for _, m := range guidesKeeper(l).mapMarks() {
			switch m.kind {
			case mapWard, mapFound, mapDoorMark:
				t.Errorf("stage %d: %q is marked", stage, m.title())
			case mapArch:
				arches++
			case mapKeep:
				hearth++
				if want := "The Home Keep: " + homekeep.Built().Stages[stage].Name; m.line != want {
					t.Errorf("stage %d: the hearth says %q, want %q", stage, m.line, want)
				}
				if h := l.Hearths()[0]; math.Hypot(m.x-h[0], m.z-h[1]) > 1 {
					t.Errorf("stage %d: the middle's hearth is marked at %v %v, and is at %v", stage, m.x, m.z, h)
				}
			}
			if words := m.title() + ". " + m.line; namesTheOldKeep(words) {
				t.Errorf("stage %d: a mark says %q", stage, words)
			}
		}
		if hearth != 1 || arches != len(l.KeepArches()) {
			t.Errorf("stage %d: %d hearths and %d arches of %d", stage, hearth, arches, len(l.KeepArches()))
		}
	}
	for kind := mapKind(0); kind < mapKinds; kind++ {
		if words := kind.words(guidesHome(t, 1, 0)); kind != mapWard && namesTheOldKeep(words) {
			t.Errorf("the list says %q", words)
		}
	}
}

// The marks of an Old land, as they were before there was a Home layout.
func TestAnOldMapsMarksStay(t *testing.T) {
	l := worldgen.New(7, 4)
	n := map[mapKind]int{}
	for _, m := range guidesKeeper(l).mapMarks() {
		n[m.kind]++
		if x, _, z, _ := l.KeepHearth(); m.kind == mapKeep && (m.name != "The Central Hearth" || m.line != "The warm middle of the Keep." || m.x != float64(x)+0.5 || m.z != float64(z)+0.5) {
			t.Errorf("the hearth's mark is %+v", m)
		}
	}
	rooms, keys := keep.MustShipped().Secrets.Rooms, 0
	for _, r := range rooms {
		if r.Key != "" {
			keys++
		}
	}
	for kind, want := range map[mapKind]int{mapKeep: 1, mapWard: 6, mapFound: len(rooms), mapDoorMark: keys, mapArch: len(l.KeepArches()), mapHome: 1, mapYou: 1} {
		if n[kind] != want || want == 0 {
			t.Errorf("%q is marked %d times, want %d", mapKindOf[kind].words, n[kind], want)
		}
	}
	if got := mapKeep.words(l); got != "The Keep's hearth" {
		t.Errorf("the list says %q", got)
	}
}

func TestAHomeMapsWords(t *testing.T) {
	for _, level := range []mapLevel{mapWorld, mapLocal} {
		for stage := uint8(0); stage <= worldgen.MaxKeepStage; stage++ {
			l := guidesHome(t, 4, stage)
			g, grid := guidesKeeper(l), l.Grid()
			said := map[string]landLabel{}
			for _, w := range g.landLabels(level) {
				said[w.text] = w
				if namesTheOldKeep(w.text + ". " + w.more) {
					t.Errorf("the land says %q %q", w.text, w.more)
				}
			}
			for _, want := range []string{"Your land", "A friend's land", "The Home Keep", "The wild", "The Bubbling Bog", "Mossy Meadowlands", "Goblin Crags", "Whispering Amberwood", "Dragon's Mountain Keep"} {
				if len(said[want].at) == 0 {
					t.Errorf("stage %d: %q is not named", stage, want)
				}
			}
			at := said["The Home Keep"]
			if h := grid.At(at.at[0][0], at.at[0][1]); h != (hexgrid.Hex{}) || at.more != homeKeepStage(stage) {
				t.Errorf("stage %d: the Home Keep is named at %v with %q", stage, h, at.more)
			}
			for _, p := range said["The wild"].at {
				if k := l.Kind(grid.At(p[0], p[1])); k != worldgen.Wild {
					t.Errorf("the wild is named on land of kind %v", k)
				}
			}
		}
	}
}

// An Old land's words are what they were: no Home Keep, no wild, and a plot's
// name has the places it had.
func TestAnOldMapsWordsStay(t *testing.T) {
	var words []string
	for _, l := range guidesKeeper(worldgen.New(7, 3)).landLabels(mapWorld) {
		words = append(words, l.text)
		if l.beside || l.notUnder || l.notOver {
			t.Errorf("%q has other places than it had", l.text)
		}
	}
	if want := []string{"Your land", "The Keep", "A friend's land", "A friend's land"}; !slices.Equal(words, want) {
		t.Errorf("the words are %q, want %q", words, want)
	}
}

// Seen from so far that a friend's name does not fit in their hexagon, it is
// on no other keeper's, no zone's and not on the Home Hex.
func TestAFriendsNameIsOnNobodyElsesLand(t *testing.T) {
	l := guidesHome(t, worldgen.MaxPlayers, 0)
	g, grid := guidesKeeper(l), l.Grid()
	v := aMap(896, 896)
	named := 0
	for _, w := range g.landLabels(mapWorld) {
		if !w.plot {
			continue
		}
		own := grid.At(w.at[0][0], w.at[0][1])
		w.beside = false // that is on either side, and looked at in the pictures
		for _, p := range w.places(grid.Side, 5000, v) {
			named++
			x, z := v.block(float64(p[0]), float64(p[1]))
			if h := grid.At(x, z); h != own && l.Kind(h) != worldgen.Wild {
				t.Errorf("%q of %v may be on %v", w.text, own, h)
			}
		}
	}
	if named == 0 {
		t.Error("no friend's land is named from far away")
	}
}

// The Home Keep's name goes beside it on the side where no keeper lives.
func TestTheHomeKeepsNameIsBesideNoPlot(t *testing.T) {
	for players, right := range map[int]bool{1: true, 2: false, 4: false} {
		g := guidesKeeper(guidesHome(t, players, 0))
		v := aMap(896, 896)
		for _, w := range g.landLabels(mapWorld) {
			if w.text != "The Home Keep" {
				continue
			}
			at := w.places(g.land.Grid().Side, 5000, v)
			want := 1 // on a keeper's land never
			if right {
				want = 2
			}
			if len(at) != want || (at[0][0] > 0) != right || at[want-1][0] > 0 {
				t.Errorf("with %d keepers it may be at %v", players, at)
			}
		}
	}
}

// A zone keeps its name where the Home Keep's would take its place, and the
// Home Keep's comes first everywhere else.
func TestAZoneKeepsItsNameBesideTheHomeKeep(t *testing.T) {
	pic := ui.Rect{W: 400, H: 400}
	at := func(ps ...[2]float32) [][2]float32 { return ps }
	keep := mapLabel{text: "The Home Keep", w: 80, yields: true, at: at([2]float32{200, 200})}
	zone := mapLabel{text: "Goblin Crags", w: 80, zone: true, at: at([2]float32{180, 205})}
	plot := mapLabel{text: "A friend's land", w: 80, at: at([2]float32{200, 210})}
	names := func(ls []mapLabel) (out []string) {
		for _, l := range ls {
			out = append(out, l.text)
		}
		return out
	}
	if got := names(fitLand([]mapLabel{keep, zone, plot}, nil, pic)); !slices.Equal(got, []string{zone.text}) {
		t.Errorf("one place for all gives %q", got)
	}
	zone.at = append(zone.at, [2]float32{180, 300})
	if got := names(fitLand([]mapLabel{keep, zone, plot}, nil, pic)); !slices.Equal(got, []string{keep.text, zone.text}) {
		t.Errorf("a second place for the zone gives %q", got)
	}
	g := guidesKeeper(guidesHome(t, 4, 0))
	zones, yields := 0, 0
	for _, l := range g.landLabels(mapWorld) {
		if l.zone {
			zones++
		}
		if l.yields {
			yields++
		}
	}
	if zones != 5 || yields != 1 {
		t.Errorf("%d zones and %d that yield", zones, yields)
	}
}

// A new stage of the Home Keep is told once, on the land: not while the player
// is in a dungeon or the land still arrives, not for the stage it has as they
// join, and never in an Old world.
func TestANewStageOfTheHomeKeepIsToldOnce(t *testing.T) {
	g := keeperOnTheLand(t)
	told := func() []dungeonBanner {
		g.tellKeepRose()
		out := g.wardBanners
		g.wardBanners = nil
		return out
	}
	g.land = guidesHome(t, 1, 1)
	g.hear([]proto.Event{proto.KeepStage{Stage: 1}})
	if b := told(); len(b) != 0 {
		t.Errorf("the stage it had is told: %+v", b)
	}
	g.hear([]proto.Event{proto.KeepStage{Stage: 2}})
	if b := told(); len(b) != 1 || b[0].kind != homeKeepRose || b[0].say != "The Workshop Plaza" || b[0].line != "The Home Keep" {
		t.Errorf("stage 2 is told as %+v", b)
	}
	if b := told(); len(b) != 0 {
		t.Errorf("it is told again: %+v", b)
	}
	g.at.realm = proto.Dungeon
	g.hear([]proto.Event{proto.KeepStage{Stage: 3}})
	if b := told(); len(b) != 0 {
		t.Errorf("it is told in a dungeon: %+v", b)
	}
	g.hear([]proto.Event{proto.Entered{World: proto.Land, Chunks: 3}})
	if b := told(); len(b) != 0 {
		t.Errorf("it is told as the land arrives: %+v", b)
	}
	g.at.arriving = 0
	if b := told(); len(b) != 1 || b[0].say != "The Trophy & Keepsake Hall" {
		t.Errorf("back on the land it is told as %+v", b)
	}
	// The Map, Character and the game's menu lie over the banner.
	g.land = guidesHome(t, 1, 1)
	g.hear([]proto.Event{proto.KeepStage{Stage: 2}})
	for _, over := range []func(bool){
		func(on bool) { g.rpg.open = map[bool]rpgPane{true: rpgMap, false: rpgNone}[on] },
		func(on bool) { g.menu.open = on },
	} {
		if over(true); len(told()) != 0 {
			t.Error("it is told under a menu")
		}
		over(false)
	}
	if b := told(); len(b) != 1 || b[0].say != "The Workshop Plaza" {
		t.Errorf("after the menu it is told as %+v", b)
	}
	g.land = worldgen.New(7, 1)
	g.hear([]proto.Event{proto.KeepStage{Stage: 4}})
	if b := told(); len(b) != 0 {
		t.Errorf("an Old world tells %+v", b)
	}
}

// The stage's name is under the Home Keep's only where there is room in the
// hexagon, and a zone's levels are always under its name.
func TestAStagesNameStaysInItsHexagon(t *testing.T) {
	const side, wide = 88, 100
	home, zone := landLabel{more: "First Warmth", plot: true, beside: true}, landLabel{more: "Lv 1-3"}
	for per, want := range map[float64]string{0.8: "", 0.83: "First Warmth"} { // 108 is 132 blocks at 0.818
		v := &mapView{per: per}
		if got := home.under(side, wide, v); got != want {
			t.Errorf("at %v the stage's line is %q, want %q", per, got, want)
		}
		if got := zone.under(side, wide, v); got != zone.more {
			t.Errorf("at %v the zone's line is %q", per, got)
		}
	}
}

// The picture of a new stage has its banner.
func TestThePictureOfANewStage(t *testing.T) {
	g := keeperOnTheLand(t)
	g.land = guidesHome(t, 1, 2)
	showMenu(g, "keeprise")
	if len(g.wardBanners) != 1 {
		t.Fatalf("the banners are %+v", g.wardBanners)
	}
	if alpha, _ := bannerLook(g.now()-g.wardBanners[0].at, false); alpha < 1 {
		t.Errorf("the banner shows at %v", alpha)
	}
}

// Every -menu picture of the Map is made in both layouts.
func TestTheMapsPicturesInBothLayouts(t *testing.T) {
	for name, pane := range rpgPictures {
		if pane != rpgMap {
			continue
		}
		for _, l := range []worldgen.Land{worldgen.New(7, 4), guidesHome(t, 4, 2)} {
			g := fighter()
			g.land = l
			demoMap(g, name)
			for _, m := range g.mapMarks() {
				if h := l.Grid().At(m.x, m.z); l.Layout == hexgrid.Home && m.kind == mapNew && h != (hexgrid.Hex{}) && math.Hypot(m.x-g.player.Pos[0], m.z-g.player.Pos[2]) > 20 {
					t.Errorf("%s: %q is on %v", name, m.title(), h)
				}
			}
		}
	}
}

// No sound's place and no zone of the sounds in a Home land is the old Keep's.
func TestAHomeLandSoundsLikeNoKeep(t *testing.T) {
	hear := func(l worldgen.Land) (*placesHeard, map[string]bool) {
		g := fighter()
		g.land, g.valley = l, new(world.World)
		p := new(placesHeard)
		p.make(g)
		zones := map[string]bool{}
		ox, oy, oz := l.KeepOrigin()
		for x := -300; x <= 300; x += 12 {
			for z := -300; z <= 300; z += 12 {
				for _, y := range []int{-140, -60, 2, 12, 40, 80} {
					for _, zone := range p.zonesNow(g, [3]float64{float64(ox + x), float64(oy + y), float64(oz + z)}) {
						zones[zone] = true
					}
				}
			}
		}
		return p, zones
	}
	const arch = "keep.arch_hum"
	leveling := map[string]bool{} // the land's own zones (#607)
	for _, z := range zones.Built().All() {
		leveling[z.ID] = true
	}
	for stage := uint8(0); stage <= worldgen.MaxKeepStage; stage++ {
		p, zones := hear(guidesHome(t, 4, stage))
		for _, f := range p.fixed {
			if f.event != arch {
				t.Errorf("stage %d: %s is heard at %v", stage, f.event, f.pos)
			}
		}
		if len(p.falls) != 0 || p.inKeep {
			t.Errorf("stage %d: %d falls, in the Keep %v", stage, len(p.falls), p.inKeep)
		}
		for z := range zones {
			if z != "land" && z != "friend" && z != "hearth" && !leveling[z] {
				t.Errorf("stage %d: it sounds like %q", stage, z)
			}
		}
	}
	p, zones := hear(worldgen.New(7, 4))
	if len(p.fixed) < len(keepThings) || len(p.falls) != len(keep.MustShipped().Falls()) || !p.inKeep {
		t.Errorf("an Old land has %d things and %d falls", len(p.fixed), len(p.falls))
	}
	for _, want := range []string{"keep", "great_hall", "great_cavern", "garden_ward", "barracks_ward", "library_ward", "forge_ward", "middle_ward", "spire_court"} {
		if !zones[want] {
			t.Errorf("an Old land has no zone %q", want)
		}
	}
}

// Nothing of the Keep is drawn far away, lit, alive or to be used in a Home
// land, and an Old one has it all.
func TestAHomeLandShowsNoKeep(t *testing.T) {
	parts := func(l worldgen.Land) map[string]bool {
		_, _, _, _, far := l.KeepFar()
		_, _, _, _, _, _, mist := l.KeepMist()
		_, _, _, fire := l.KeepHeartfire()
		_, _, _, _, _, hidden := l.KeepHidden()
		_, _, _, _, _, hall := l.KeepHall()
		g := fighter()
		g.land = l
		return map[string]bool{
			"the far view": far, "the mist": mist, "the Heartfire": fire, "hidden rock": hidden, "the great cavern": hall,
			"the light": keepLightOf(l) != keepLight{}, "the signs of life": keepSiteOf(l) != nil,
			"the wards' life": newKeepAlive(l, new(world.World)) != nil,
			"secret rooms":    len(g.keepSecrets().Rooms) > 0, "the set": l.HasKeep(),
		}
	}
	for stage := uint8(0); stage <= worldgen.MaxKeepStage; stage++ {
		for what, there := range parts(guidesHome(t, 1, stage)) {
			if there {
				t.Errorf("stage %d has %s", stage, what)
			}
		}
	}
	for what, there := range parts(worldgen.New(7, 1)) {
		if !there {
			t.Errorf("an Old land has not %s", what)
		}
	}
}

// The tips, the ideas and the Guide speak to every world, so they name no
// place of the old Keep.
func TestTheGeneralWordsNameNoKeepPlace(t *testing.T) {
	words := slices.Concat(loadTips, guideText[:])
	for _, i := range ideas {
		words = append(words, i.title, i.text)
	}
	for _, w := range words {
		if namesTheOldKeep(w) {
			t.Errorf("%q", w)
		}
	}
	for w, want := range map[string]bool{"The Keep": true, "The warm middle of the Keep.": true, "Forge Ward": true, "The warm middle of the Home Keep.": false, "The Home Keep's hearth": false, "Dragon's Mountain Keep": false} {
		if namesTheOldKeep(w) != want {
			t.Errorf("%q names the old Keep: %v", w, !want)
		}
	}
}

// A keeper of a Home world reads and hears the words that are true there, and
// one of an older world the old ones (quest.Book.Home).
func TestAQuestSpeaksOfTheWorldItIsIn(t *testing.T) {
	home, old := guidesKeeper(guidesHome(t, 1, 0)), guidesKeeper(worldgen.Land{})
	in := func(g *game) (string, string, string) {
		q := g.questBook().Quest("who_took_blankets")
		s := q.Steps[q.Step("thread")]
		return s.Objective, s.Hints.Nudge, q.HintID("thread", false)
	}
	if o, n, id := in(old); o != "Find the red thread by the well." || n != "The big square well on the east side." || id != "who_took_blankets-thread-nudge" {
		t.Errorf("an old world says %q and %q, and plays %s", o, n, id)
	}
	if o, n, id := in(home); o != "Find the red thread in the grass." || n != "South and east, past the old wall." || id != "who_took_blankets-thread-nudge-home" {
		t.Errorf("a Home world says %q and %q, and plays %s", o, n, id)
	}
	q := home.questBook().Quest("polite_weeds")
	stairs, _ := q.Talk("stairs")
	if id := q.LineID("stairs", stairs.Lines[0]); id != "polite_weeds-stairs-1-home" {
		t.Errorf("Pip's words of the stairs play %s", id)
	}
}

// goneRewards is what a reward's card may not name in a Home world.
var goneRewards = regexp.MustCompile(`(?i)\b(great stair|wall|vault|strongroom|causeway|window|map|great hall)\b`)

func TestTheRewardsOfAHomeWorldNameNoGonePlace(t *testing.T) {
	may := map[string]string{
		ownSeat:          "the Hall at supper is a set piece in every world",
		supperAny:        "the old wall stands round the yard",
		"childs_drawing": "a wall of the keeper's own house",
		starMap:          "a map of the stars, over the hearth",
	}
	for _, q := range quest.Built().Quests {
		for _, id := range q.Rewards.Opens {
			name, does := rewardOpens(id, true)
			if w := goneRewards.FindString(name + " " + does); w != "" && may[id] == "" || namesTheOldKeep(does) {
				t.Errorf("%s: %q, %q names %q", id, name, does, w)
			}
			if name, does := rewardOpens(id, false); opensWords[id] != [2]string{name, does} {
				t.Errorf("an old world says %q, %q of %s", name, does, id)
			}
		}
	}
	for id := range opensInHome {
		if _, ok := opensWords[id]; !ok {
			t.Errorf("%s is no lasting thing", id)
		}
	}
}

func TestWhoseLandInAHomeWorld(t *testing.T) {
	l := guidesHome(t, 2, 0)
	for h, want := range map[hexgrid.Hex]string{{}: "the Home Hex", {R: -1}: "your own land", {Q: 1, R: -1}: "the land of player 2", {Q: -1}: "the wild", {R: -5}: "Dragon's Mountain Keep"} {
		x, z := l.Grid().Centre(h)
		if got := whose(l, 1, x, z); got != want {
			t.Errorf("%v is %q, want %q", h, got, want)
		}
	}
}

// The Home Keep's name is never on a friend's plot, with one on each side.
func TestHomeKeepLabelBetweenOccupiedPlots(t *testing.T) {
	l := guidesHome(t, worldgen.MaxPlayers, 0)
	v := aMap(896, 896)
	v.per = v.near(0.86)
	for _, w := range guidesKeeper(l).landLabels(mapWorld) {
		if w.text != "The Home Keep" {
			continue
		}
		for _, p := range w.places(l.Grid().Side, 120, v) {
			x, z := v.block(float64(p[0])+50, float64(p[1])-6)
			if n := l.Owner(l.Grid().At(x, z)); n != 0 {
				t.Errorf("the Home Keep label is on plot %d", n)
			}
		}
	}
}
