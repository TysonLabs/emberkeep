package worldgen

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Where a place of the Keep's plan is in a land (#549). The quests and their
// cast stand at places from the Keep's middle. In the Old layout the Keep is
// there. In the Home layout it is not, and each part of the plan the quests
// use has a spot of open ground of its own in the Home Hex, outside the Home
// Keep's walls and between its six ways out. Everything that asks where a
// quest's place is asks here: there is no second table.

// planSite is a part of the Keep's plan and where the Home Hex has it.
type planSite struct {
	// lo and hi are the part's corners in the plan. A place is in the first
	// part that holds it.
	lo, hi [3]float64
	// from is the place of the plan that is at to, in blocks east and south
	// of the Home Hex's middle.
	from [3]float64
	to   [2]float64
	// wide and deep say how long a block of the plan is there, to the east
	// and to the south.
	wide, deep float64
	// tall is how high over the ground a block over from is. down is how far east a block up is, for a way that
	// winds down: its turns lie beside each other.
	tall, down float64
}

// planSites are the parts of the plan in the Home Hex. Two pairs share a spot:
// the guardians' faces are over the guardians, and the Ember Root is where the
// top of the great stair is, since the_warm_thing needs careful_scratches done
// first. They keep clear of all that the Home Keep has at any stage
// (TestTheHomeKeepStandsClearOfTheQuestsPlaces): change the two together.
var planSites = [...]planSite{
	{lo: [3]float64{-200, -9, 10}, hi: [3]float64{-190, 9, 25}, from: [3]float64{-196, 0, 18}, to: [2]float64{-74, -15}, wide: 1, deep: 1, tall: 1},           // the Gardener's place
	{lo: [3]float64{-180, -9, 0}, hi: [3]float64{-149, 9, 30}, from: [3]float64{-163, 0, 16}, to: [2]float64{-70, -14}, wide: 0.8, deep: 0.8, tall: 1},        // the garden: brazier, beds, wheels, the talking flowers
	{lo: [3]float64{-180, -9, -50}, hi: [3]float64{-150, 9, -25}, from: [3]float64{-166, 0, -38}, to: [2]float64{-71, 8}, wide: 0.5, deep: 0.5, tall: 1},      // the way of the hopping drop
	{lo: [3]float64{-145, -9, 125}, hi: [3]float64{-135, 9, 135}, from: [3]float64{-140, 0, 130}, to: [2]float64{-70, -1}, wide: 1, deep: 1, tall: 1},         // the Gardener's key by the herb house
	{lo: [3]float64{-160, -9, -101}, hi: [3]float64{-129, 9, -90}, from: [3]float64{-144, 0, -97}, to: [2]float64{-33, -61}, wide: 1, deep: 1, tall: 1},       // the library: shelves, books, the Librarian
	{lo: [3]float64{-152, -9, -160}, hi: [3]float64{-110, 9, -120}, from: [3]float64{-131, 0, -140}, to: [2]float64{-45, -47}, wide: 0.4, deep: 0.4, tall: 1}, // where the books fly
	{lo: [3]float64{-118, -9, -176}, hi: [3]float64{-110, 9, -168}, from: [3]float64{-115, 0, -172}, to: [2]float64{-30, -53}, wide: 1, deep: 1, tall: 1},     // the locked stacks' lock
	{lo: [3]float64{129, -9, -99}, hi: [3]float64{152, 9, -90}, from: [3]float64{140, 0, -94}, to: [2]float64{43, -53}, wide: 1, deep: 1, tall: 1},            // the forge: the Smith, brazier and anvil
	{lo: [3]float64{110, -9, -160}, hi: [3]float64{132, 9, -138}, from: [3]float64{121, 0, -148}, to: [2]float64{33, -66}, wide: 0.6, deep: 0.6, tall: 1},     // two of the cold furnaces
	{lo: [3]float64{158, -9, -110}, hi: [3]float64{162, 9, -104}, from: [3]float64{160, 0, -107}, to: [2]float64{42, -69}, wide: 1, deep: 1, tall: 1},         // the third furnace's wall
	{lo: [3]float64{112, -9, -176}, hi: [3]float64{118, 9, -168}, from: [3]float64{115, 0, -172}, to: [2]float64{26, -63}, wide: 1, deep: 1, tall: 1},         // the smith's vault's lock
	{lo: [3]float64{164, -9, 0}, hi: [3]float64{180, 9, 16}, from: [3]float64{171, 0, 10}, to: [2]float64{64, -13}, wide: 1, deep: 1, tall: 1},                // the barracks: the Captain, brazier and notes
	{lo: [3]float64{158, -9, -42}, hi: [3]float64{180, 9, -18}, from: [3]float64{168, 0, -30}, to: [2]float64{73, 4}, wide: 0.5, deep: 0.5, tall: 1},          // the way of the pepper
	{lo: [3]float64{181, -9, -2}, hi: [3]float64{202, 9, 20}, from: [3]float64{180, 0, 25}, to: [2]float64{52, 0}, wide: 0.3, deep: 0.3, tall: 1},             // the footprints and the boot house
	{lo: [3]float64{158, -9, 17}, hi: [3]float64{180, 9, 55}, from: [3]float64{180, 0, 25}, to: [2]float64{52, 0}, wide: 0.3, deep: 0.3, tall: 1},             // the footprints and the boot house
	{lo: [3]float64{125.5, -9, 92.5}, hi: [3]float64{161, 9, 112}, from: [3]float64{141, 0, 103}, to: [2]float64{62, 17}, wide: 0.6, deep: 0.6, tall: 1},      // the stores: the Quartermaster, brazier and labels
	{lo: [3]float64{155, -9, 66}, hi: [3]float64{161, 9, 90}, from: [3]float64{158, 0, 79}, to: [2]float64{27, 55}, wide: 0.4, deep: 0.4, tall: 1},            // more footprints
	{lo: [3]float64{124, -9, 76}, hi: [3]float64{139.5, 9, 92}, from: [3]float64{131, 0, 83}, to: [2]float64{-18, 67}, wide: 1, deep: 1, tall: 1},             // the song pictures by the well
	{lo: [3]float64{85, -9, 85}, hi: [3]float64{105, 9, 112}, from: [3]float64{95, 0, 100}, to: [2]float64{44, 57}, wide: 0.3, deep: 0.3, tall: 1},            // the sproutlings' teapot
	{lo: [3]float64{140, -147.5, 72}, hi: [3]float64{152, 9, 90}, from: [3]float64{146, 0, 82}, to: [2]float64{41, 43}, wide: 0.6, deep: 0.6, down: -0.13},    // the thread down the well, its spiral laid out on the ground
	{lo: [3]float64{149, -150, 44}, hi: [3]float64{170, -147, 62}, from: [3]float64{159, -148, 52}, to: [2]float64{33, 61}, wide: 1, deep: 1, tall: 1},        // the thief and the letters in the cavern
	{lo: [3]float64{158, -150, 18}, hi: [3]float64{178, -147, 31}, from: [3]float64{168, -148, 25}, to: [2]float64{65, 6}, wide: 0.5, deep: 0.5, tall: 1},     // the tangles in the cavern
	{lo: [3]float64{-30, -50, 280}, hi: [3]float64{30, -10, 295}, from: [3]float64{0, -98, 290}, to: [2]float64{-29, 71}, wide: 0.32, deep: 1, tall: 0.25},    // the gate guardians' faces, over where they stand
	{lo: [3]float64{-4, -101, 287}, hi: [3]float64{5, -97, 294}, from: [3]float64{0, -98, 290}, to: [2]float64{-29, 71}, wide: 3, deep: 1, tall: 1},           // the Causeway: guardians, star and bread, farther apart since bodies stand there
	{lo: [3]float64{-10, -108, 308}, hi: [3]float64{-6, -104, 312}, from: [3]float64{-8, -106, 310}, to: [2]float64{17, 60}, wide: 1, deep: 1, tall: 1},       // the stone lamp under the Causeway
	{lo: [3]float64{-2, -150, -80}, hi: [3]float64{2, -138, -60}, from: [3]float64{0, -148, -71}, to: [2]float64{12, -62}, wide: 0.5, deep: 0.5, tall: 1},     // the Ember Root
	{lo: [3]float64{-8, 70, 74}, hi: [3]float64{16, 74, 77}, from: [3]float64{4, 72, 76}, to: [2]float64{-20, -67}, wide: 1, deep: 1, tall: 1},                // the wall-walk: the Mason and the bricks
	{lo: [3]float64{-6, 30, 64}, hi: [3]float64{1, 34, 68}, from: [3]float64{-2, 32, 66}, to: [2]float64{12, -62}, wide: 1, deep: 1, tall: 1},                 // the top of the great stair
	{lo: [3]float64{-2, -9, 200}, hi: [3]float64{2, 9, 206}, from: [3]float64{0, 0, 204}, to: [2]float64{12, 56}, wide: 1, deep: 1, tall: 1},                  // the front gate
	{lo: [3]float64{-20, -9, 124}, hi: [3]float64{25, 9, 136}, from: [3]float64{2, 0, 130}, to: [2]float64{15, 61}, wide: 0.3, deep: 0.3, tall: 1},            // the great stair's foot, the way to supper
	{lo: [3]float64{-80, 30, -172}, hi: [3]float64{-60, 34, -148}, from: [3]float64{-71, 32, -160}, to: [2]float64{22, -65}, wide: 0.8, deep: 0.8, tall: 1},   // the nursery: the Giant Child, brazier and sling
	{lo: [3]float64{-134, 30, -78}, hi: [3]float64{-120, 34, -54}, from: [3]float64{-127, 32, -66}, to: [2]float64{-63, 15}, wide: 1, deep: 1, tall: 1},       // the hiding places
	{lo: [3]float64{-82, 30, 38}, hi: [3]float64{-78, 34, 42}, from: [3]float64{-80, 32, 40}, to: [2]float64{-54, 0}, wide: 1, deep: 1, tall: 1},              // the giggling barrel
	{lo: [3]float64{-42, 30, 64}, hi: [3]float64{-38, 34, 68}, from: [3]float64{-40, 32, 66}, to: [2]float64{-32, 65}, wide: 1, deep: 1, tall: 1},             // the banner with feet
	{lo: [3]float64{8, -9, -190}, hi: [3]float64{20, 9, -182}, from: [3]float64{14, 0, -186}, to: [2]float64{-14, -47}, wide: 1, deep: 1, tall: 1},            // the Bell-Ringer and brazier
	{lo: [3]float64{-122, 18, 194}, hi: [3]float64{-99, 30, 205}, from: [3]float64{-110, 20, 199}, to: [2]float64{-37, 55}, wide: 1, deep: 1, tall: 1},        // the soup kitchen: the Cook, brazier and pot
	{lo: [3]float64{-114, 38, 202}, hi: [3]float64{-110, 42, 206}, from: [3]float64{-112, 40, 204}, to: [2]float64{-29, 57}, wide: 1, deep: 1, tall: 1},       // the carrot over the pot
	{lo: [3]float64{116, 38, 204}, hi: [3]float64{120, 42, 208}, from: [3]float64{118, 40, 206}, to: [2]float64{27, 62}, wide: 1, deep: 1, tall: 1},           // the rag mouse
	{lo: [3]float64{-117, -9, 174}, hi: [3]float64{-113, 9, 178}, from: [3]float64{-115, 0, 176}, to: [2]float64{-42, 42}, wide: 1, deep: 1, tall: 1},         // the tureen
	{lo: [3]float64{-121, 78, 204}, hi: [3]float64{-110, 82, 208}, from: [3]float64{-116, 80, 206}, to: [2]float64{-46, 51}, wide: 1, deep: 1, tall: 1},       // the Stargazer and brazier
	{lo: [3]float64{-94, 58, 198}, hi: [3]float64{-90, 62, 202}, from: [3]float64{-92, 60, 200}, to: [2]float64{-64, 6}, wide: 1, deep: 1, tall: 1},           // the sun that suns itself
	{lo: [3]float64{-86, -9, 166}, hi: [3]float64{-78, 9, 172}, from: [3]float64{-82, 0, 169}, to: [2]float64{-32, 61}, wide: 1, deep: 1, tall: 1},            // the haunted house
	{lo: [3]float64{-2, 180, -92}, hi: [3]float64{2, 190, -88}, from: [3]float64{0, 144, -90}, wide: 1, deep: 1, tall: 1},                                     // the Spire's bell: in the air over the hearth
}

// planRooms are the middles of the hidden rooms' spots in the Home Hex. No
// wall stands round them.
var planRooms = map[string][2]float64{
	"herb_nook":     {-65, -8},
	"reading_nook":  {-25, -48},
	"locked_stacks": {-35, -67},
	"cold_furnace":  {35, -69},
	"smiths_vault":  {31, -62},
}

// has says whether a place of the plan is in the part.
func (s *planSite) has(at [3]float64) bool {
	for i, v := range at {
		if v < s.lo[i] || v > s.hi[i] {
			return false
		}
	}
	return true
}

// KeepPlace gives where a place of the Keep's plan is in this land, in the
// world's blocks: at is from the Keep's middle at the Crag's top, as in
// data/keep/keep.json. In the Home layout that is on the open ground of the
// Home Hex, and ok is false for a place of the plan that no quest uses.
func (l Land) KeepPlace(at [3]float64) (pos [3]float64, ok bool) {
	x, y, z := l.KeepOrigin()
	if l.HasKeep() {
		return [3]float64{float64(x) + at[0], float64(y) + at[1], float64(z) + at[2]}, true
	}
	for i := range planSites {
		s := &planSites[i]
		if !s.has(at) {
			continue
		}
		// Each product is rounded by itself, so that no computer joins two
		// steps in one and comes to another place.
		up := at[1] - s.from[1]
		pos[0] = float64(x) + s.to[0] + float64((at[0]-s.from[0])*s.wide) + float64(up*s.down)
		pos[2] = float64(z) + s.to[1] + float64((at[2]-s.from[2])*s.deep)
		pos[1] = l.openGround(pos[0], pos[2]) + float64(up*s.tall)
		return pos, true
	}
	return pos, false
}

// KeepRoomPlace gives the middle of a hidden room of the Keep, on its floor,
// or where the Home Hex has what the quests keep in it.
func (l Land) KeepRoomPlace(id string) (pos [3]float64, ok bool) {
	if l.HasKeep() {
		r, ok := l.KeepSecrets().Room(id)
		return [3]float64{float64(r.X0+r.X1) / 2, float64(r.Y0), float64(r.Z0+r.Z1) / 2}, ok
	}
	to, ok := planRooms[id]
	if !ok {
		return pos, false
	}
	x, _, z := l.KeepOrigin()
	pos = [3]float64{float64(x) + to[0], 0, float64(z) + to[1]}
	pos[1] = l.openGround(pos[0], pos[2])
	return pos, true
}

// openGround is where feet stand on the land at a place, before anything is
// built there.
func (l Land) openGround(x, z float64) float64 {
	return float64(l.Ground(int(math.Floor(x)), int(math.Floor(z))) + 1)
}

// KeepPlan gives the land whose Keep the quests' set pieces are copies of:
// this one, or in the Home layout the Old land of the same seed.
func (l Land) KeepPlan() Land {
	if l.HasKeep() {
		return l
	}
	return FreshOld(l.Seed, l.Players)
}

// KeepCopy makes the blocks that the quests' set pieces copy from the Keep,
// for a land that has none: the Heart of KeepPlan. It takes about as long as
// a Keep takes to be made again.
func (l Land) KeepCopy() *world.World {
	p, w := l.KeepPlan(), new(world.World)
	p.fill(w, p.nearHeart())
	return w
}

// nearHeart lists the Heart's hexagons and those round it.
func (l Land) nearHeart() []hexgrid.Hex {
	near := map[hexgrid.Hex]bool{}
	for _, h := range l.Layout.Heart() {
		near[h] = true
		for _, n := range h.Neighbours() {
			near[n] = true
		}
	}
	var hexes []hexgrid.Hex
	for _, h := range l.Hexes() {
		if near[h] {
			hexes = append(hexes, h)
		}
	}
	return hexes
}
