package main

import (
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// The lasting things quests give (quest.Rewards.Opens, quest.Lasting), each
// for the keeper who did the quest alone: their game draws them from their
// journal, over the blocks everyone shares. The party banner is in
// quest_banner.go.
const (
	houseBell    = "house_bell"    // by the hearth: it rings the three notes
	starMap      = "star_map"      // by the hearth, the roof of an arbour
	twoShadows   = "two_shadows"   // at night at the lamplighter's window
	teapotFamily = "teapot_family" // in the yard, east of the fountain
	psstWind     = "psst_wind"     // on the Causeway
	mapKey       = "map_"          // and a key's id: its door is on the map
)

// opensWords are what the end of a quest says of each: its name, and what it
// does.
var opensWords = map[string][2]string{
	partyBanner:          {"The party banner", "It stands by your hearth. Its signs light up for your party."},
	houseBell:            {"A small bell for your home", "It hangs by your hearth. Walk past, and it rings the three notes."},
	starMap:              {"A star map", "It is a roof by your hearth. Its stars glow at night."},
	twoShadows:           {"Two small shadows", "Look at the lamplighter's window at night."},
	teapotFamily:         {"New neighbours", "The sproutlings live by the teapot now. They wave at you."},
	quest.BlanketCape:    {"The blanket cape", "It is on you, whatever you wear. Your friends see it too."},
	quest.HighLantern:    {"The high lantern", "Touch it, and it takes you to its twin, up on the wall and down again."},
	psstWind:             {"A small wind", "It says something when you cross the Causeway."},
	"toy_marble":         {"A marble", "It is in the Library, under Gifts. Put it down anywhere at home."},
	"toy_paper_boat":     {"A paper boat", "It is in the Library, under Gifts."},
	"rag_mouse":          {"A rag mouse", "It is in the Library, under Gifts."},
	"childs_drawing":     {"The Child's drawing", "Hang it on a wall. It is in the Library, under Gifts."},
	quest.ChildVisits:    {"A small visitor", "The Child comes to play in your house now and then."},
	"giant_daisy":        {"A giant daisy", "Build with it! It is in the Library, under Gifts."},
	"giant_tulip":        {"A giant tulip", "Build with it! It is in the Library, under Gifts."},
	"giant_sunflower":    {"A giant sunflower", "Build with it! It is in the Library, under Gifts."},
	"first_prize_ribbon": {"A first prize ribbon", "Hang it where you like. It is in the Library, under Gifts."},
	"trophy_stand":       {"A trophy stand", "Put it down at home, and your keepsakes stand on it."},
	quest.CaptainVisits:  {"An evening guest", "The Captain sits in your big chair on some evenings."},
	"map_librarians_key": {"A mark on your map", "The Librarian's Key opens the Smith's Vault."},
	"map_smiths_key":     {"A mark on your map", "The Smith's Key opens the Captain's Strongroom."},
}

// opened says whether the keeper has a lasting thing.
func (g *game) opened(id string) bool { return slices.Contains(g.quests.journal.Opens, id) }

// Where the things by the hearth stand, from its middle, in blocks: clear of
// the signpost, the anvil and the party banner.
var (
	bellAt   = [2]float64{3.2, -3.6}
	arbourAt = [2]float64{5.6, 3.6}
)

const (
	bellHigh   = 3.6 // the arm the bells hang from
	arbourHigh = 5.0 // the map over the floor: a keeper walks under it
	arbourHalf = 1.9 // from its middle to a post
)

// hearthSpot gives a place by the keeper's own hearth on its floor, while the
// keeper is near.
func (g *game) hearthSpot(by [2]float64) (at [3]float64, ok bool) {
	if g.at.realm != proto.Land || g.valley == nil {
		return at, false
	}
	x, z := g.land.Grid().Centre(g.land.Layout.Place(me))
	at = [3]float64{x + by[0], 0, z + by[1]}
	if math.Hypot(at[0]-float64(g.cam.X), at[2]-float64(g.cam.Z)) > questThingSeen {
		return at, false
	}
	ground := float64(g.land.Ground(int(x), int(z)) + 1)
	at[1] = floorUnder(g.valley, at[0], ground+3, at[2])
	return at, true
}

// lastingPost is a box of wood a lasting thing hangs on.
type lastingPost struct{ at, size [3]float64 }

// lastingShown is what of the lasting things is not made of pieces.
type lastingShown struct {
	posts []lastingPost
	stars [][3]float64 // lights of the star map, at night
	lamps [][3]float64 // of the high lanterns
	// window is the lower middle of a pane two shadows stand at.
	window  [3]float64
	shadows bool
	sway    float64
}

// The lamplighter's lit window beside his door, from the Keep's middle: over
// its flower box, on the face of the wall to the north. Where no Keep stands
// there is no such wall, and they are not shown.
var shadowsAt = [3]float64{-83.5, 2.4, 170}

// The sproutling family by the teapot, from the Keep's middle, and who hops.
var (
	teapotAt     = [3]float64{100, 0, 110}
	teapotFolk   = [...]string{"father", "mother", "girl", "boy", "small"}
	teapotStands = [...][2]float64{{-3.4, 3.4}, {-1.7, 3.9}, {0, 4.1}, {1.3, 4.0}, {2.4, 3.7}}
)

// waveNear is how near a keeper is for the sproutlings to wave, in blocks, and
// waveEvery how long one of them does before the next, in seconds.
const (
	waveNear  = 24.0
	waveEvery = 0.45
)

// addLasting puts the lasting things that are near in what is shown.
func (g *game) addLasting(out *questShown) {
	if len(g.quests.journal.Opens) == 0 || g.at.realm != proto.Land {
		return
	}
	l := &out.lasting
	if at, ok := g.hearthSpot(bellAt); ok && g.opened(houseBell) {
		l.posts = append(l.posts,
			lastingPost{[3]float64{at[0], at[1] + bellHigh/2, at[2]}, [3]float64{0.3, bellHigh, 0.3}},
			lastingPost{[3]float64{at[0] + 1.5, at[1] + bellHigh, at[2]}, [3]float64{3.6, 0.25, 0.25}})
		out.pieces = append(out.pieces, setPiece{name: "quest_house_bell", at: [3]float64{at[0] + 1.7, at[1] + bellHigh - 0.1, at[2]}})
	}
	if at, ok := g.hearthSpot(arbourAt); ok && g.opened(starMap) {
		for _, dx := range [2]float64{-arbourHalf, arbourHalf} {
			for _, dz := range [2]float64{-arbourHalf, arbourHalf} {
				l.posts = append(l.posts, lastingPost{[3]float64{at[0] + dx, at[1] + arbourHigh/2, at[2] + dz}, [3]float64{0.25, arbourHigh, 0.25}})
			}
			l.posts = append(l.posts, lastingPost{[3]float64{at[0] + dx, at[1] + arbourHigh + 0.1, at[2]}, [3]float64{0.25, 0.25, 2*arbourHalf + 0.5}})
		}
		out.pieces = append(out.pieces, setPiece{name: "quest_star_map", at: [3]float64{at[0], at[1] + arbourHigh, at[2]}})
		if g.night() {
			for i := range 14 { // the same stars each night
				u, v := math.Mod(float64(i)*0.618+0.13, 1), math.Mod(float64(i)*0.377+0.31, 1)
				l.stars = append(l.stars, [3]float64{at[0] + (u-0.5)*3.4, at[1] + arbourHigh - 0.22, at[2] + (v-0.5)*3.4})
			}
		}
	}
	g.addKeepsakes(out) // quest_film.go
	g.addLanterns(out)  // quest_high_lantern.go
	near := func(p [3]float64, far float64) ([3]float64, bool) {
		at, ok := g.keepSpot(&p)
		return at, ok && math.Hypot(at[0]-float64(g.cam.X), at[2]-float64(g.cam.Z)) < far
	}
	if at, ok := near(shadowsAt, questThingSeen); ok && g.opened(twoShadows) && g.night() && g.land.HasKeep() {
		l.window, l.shadows = at, true
		if !out.still {
			l.sway = 0.03 * math.Sin(out.t*0.9)
		}
	}
	if at, ok := near(teapotAt, questThingSeen); ok && g.opened(teapotFamily) {
		pot := at
		pot[1] = floorUnder(g.valley, pot[0], at[1]+3, pot[2])
		out.bodies = append(out.bodies, questBody{name: "quest_house_teapot", at: pot, times: 1})
		p := g.player.Pos
		hops := -1
		if !out.still && math.Hypot(p[0]-at[0], p[2]-at[2]) < waveNear {
			hops = int(out.t/waveEvery) % (2 * len(teapotFolk))
		}
		for i, who := range teapotFolk {
			s := [3]float64{at[0] + teapotStands[i][0], 0, at[2] + teapotStands[i][1]}
			s[1] = floorUnder(g.valley, s[0], at[1]+3, s[2])
			if i == hops {
				s[1] += 0.45
			}
			out.pieces = append(out.pieces, setPiece{name: "quest_sprout_" + who, at: s})
		}
	}
}

// drawLasting draws the posts, and the two shadows on their pane.
func drawLasting(l lastingShown) {
	v := func(p [3]float64) rl.Vector3 { return rl.NewVector3(float32(p[0]), float32(p[1]), float32(p[2])) }
	for _, p := range l.posts {
		c := rl.NewColor(0x6B, 0x4A, 0x2E, 0xFF)
		if p.size[1] < 1 {
			c = rl.NewColor(0x7D, 0x58, 0x38, 0xFF)
		}
		rl.DrawCubeV(v(p.at), v(p.size), c)
	}
	if !l.shadows {
		return
	}
	// One who is a ghost, all round, and one in a nightcap.
	ink := rl.NewColor(0x2A, 0x1C, 0x16, 0xFF)
	box := func(x, y, wide, tall float64) {
		rl.DrawCubeV(v([3]float64{l.window[0] + x, l.window[1] + y + tall/2, l.window[2] - 0.02}), v([3]float64{wide, tall, 0.03}), ink)
	}
	s := l.sway
	box(-0.18+s, 0, 0.30, 0.72)
	box(-0.18+s, 0.72, 0.22, 0.12)
	box(-0.18+s, 0.84, 0.12, 0.06)
	box(0.17-s, 0, 0.18, 0.40)
	box(0.17-s, 0.40, 0.24, 0.20)
	box(0.17-s, 0.60, 0.15, 0.08)
	box(0.23-s, 0.68, 0.07, 0.08)
}

// --- On the map ---

// mapDoor is a door the keeper knows the key of, from the Keep's middle.
type mapDoor struct {
	x, y, z float64
	name    string // its room's
}

// mapDoors gives the doors on the keeper's map: a reward "map_" and a key's
// id marks the room that key opens (data/keep/keep.json).
func (g *game) mapDoors() (out []mapDoor) {
	if len(g.quests.journal.Opens) == 0 {
		return nil
	}
	s := keep.MustShipped().Secrets
	if _, _, _, _, ok := g.land.KeepFar(); !ok || s == nil {
		return nil
	}
	x, y, z := g.land.KeepOrigin()
	for _, r := range s.Rooms {
		if r.Key != "" && g.opened(mapKey+r.Key) {
			fx, fz := r.Front()
			out = append(out, mapDoor{float64(x+fx) + 0.5, float64(y + r.Base), float64(z+fz) + 0.5, r.Name})
		}
	}
	return out
}

// drawKeyhole draws a gold keyhole at (x, y) with a dark edge.
func drawKeyhole(sc, x, y float32) {
	at := func(u, w float32) rl.Vector2 { return rl.NewVector2((x+u)*sc, (y+w)*sc) }
	for _, l := range [...]struct {
		more float32
		c    rl.Color
	}{{1.5, ui.Ground}, {0, ui.Gold}} {
		rl.DrawCircleV(at(0, -2), (4+l.more)*sc, l.c)
		rl.DrawRectangleV(at(-2-l.more, 0-l.more), rl.NewVector2((4+2*l.more)*sc, (7+2*l.more)*sc), l.c)
	}
}

// --- To hear ---

// lastingHeard is what the director knows of the lasting things.
type lastingHeard struct {
	bell, wind bool // the keeper was near it a moment ago
	notes      int  // how many of the bell's notes are still to come
	noteAt     float64
}

const (
	bellNear  = 3.5 // blocks from the bells at which they ring
	bellLeave = 6.0
	noteEvery = 0.7 // seconds between the notes
	// psstWide and psstLong are how far from the middle of the Causeway to
	// a side, and along, the wind blows, in blocks.
	psstWide = 26.0
	psstLong = 14.0
)

// psstAt is on the Causeway between the guardians, from the Keep's middle.
var psstAt = [3]float64{0.5, -98, 288.5}

var bellNotes = [...]string{"quests.bell_note_1", "quests.bell_note_2", "quests.bell_note_3"}

// hearLasting rings the bells by the hearth for one who walks past, and lets
// the wind on the Causeway say what it says.
func (d *director) hearLasting(g *game) {
	h := &d.lasting
	if g.at.realm != proto.Land || g.busy() {
		*h = lastingHeard{bell: true, wind: true} // who comes back beside it did not walk past
		return
	}
	p := g.player.Pos
	if at, ok := g.hearthSpot(bellAt); ok && g.opened(houseBell) {
		far := math.Hypot(p[0]-at[0]-1.7, p[2]-at[2])
		if far < bellNear && !h.bell {
			h.bell, h.notes, h.noteAt = true, len(bellNotes), g.now()
		}
		h.bell = h.bell && far < bellLeave
		if h.notes > 0 && g.now() >= h.noteAt {
			d.cue(bellNotes[len(bellNotes)-h.notes], up(at, bellHigh))
			h.notes--
			h.noteAt += noteEvery
		}
	}
	if at, ok := g.keepSpot(&psstAt); ok && g.opened(psstWind) {
		dx, dz := math.Abs(p[0]-at[0]), math.Abs(p[2]-at[2])
		in := dx < psstWide && dz < psstLong && math.Abs(p[1]-at[1]) < 20
		if in && !h.wind {
			g.say("Psst.")
			d.cue("places.leaves", up(p, 3))
		}
		h.wind = in || h.wind && dx < psstWide*2 && dz < psstLong*3
	}
}

// opensArt gives the picture a lasting thing has on its card, where its id is
// not the picture's.
func opensArt(id string) string {
	switch id {
	case quest.BlanketCape:
		return "cape_blanket"
	case quest.HighLantern:
		return "stair_lantern"
	}
	return id
}

// opensInHome are the same for a Home world (#549), where the thing has
// another place, or nothing to show: no lantern on a wall, no window of the
// lamplighter's and no locked room on the map.
var opensInHome = map[string][2]string{
	twoShadows:           {"Two small shadows", "The ghost and the burglar share the house now."},
	quest.HighLantern:    {"The high lantern", "You lit it, and it goes on shining."},
	psstWind:             {"A small wind", "It says something when you walk between the statues."},
	"map_librarians_key": {"The Librarian's Key", "It is yours to keep."},
	"map_smiths_key":     {"The Smith's Key", "It is yours to keep."},
	supperAny:            {"Supper, any time", "Go south, past the old wall, to the supper spot."},
}

// rewardOpens gives the words of a lasting thing, in a Home world or another.
func rewardOpens(id string, home bool) (name, does string) {
	if w, ok := opensInHome[id]; home && ok {
		return w[0], w[1]
	}
	if w, ok := opensWords[id]; ok {
		return w[0], w[1]
	}
	return idWords(id), "It is there for you from now on."
}
