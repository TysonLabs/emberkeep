// Package world holds the block types and chunk storage shared by the client
// and the server. It must not import a graphics library.
package world

// BlocksPerMetre is the world scale: one block is 0.5 m.
const BlocksPerMetre = 2

// BlockID identifies a block type. The zero value is Air. Built-in types
// are below CustomBase; a player's own blocks (My Blocks, #297) are from
// it up (custom.go).
type BlockID uint16

// Block types. New types are added at the end so stored IDs stay stable.
const (
	Air BlockID = iota
	Grass
	Dirt
	Stone
	Sand
	Water
	Log
	Leaves
	Planks
	Brick
	// EmberOre is rock with veins of ember in it, in the roofs and floors
	// of the caverns (#368). It glows: it lights itself and what is near
	// it (Glows).
	EmberOre
	// Flowing water (#388, water.go): water that has run out of a source.
	// FlowN is N eighths of a block deep. Falling is water falling: fed
	// from above, it is as deep as a block.
	Flow1
	Flow2
	Flow3
	Flow4
	Flow5
	Flow6
	Flow7
	Falling
	// Torch, Lantern and LitWindow give light to build with (#400). A
	// torch and a lantern are small shapes in their cell (Shape): they
	// hide nothing, and keepers walk through them. A lit window is a whole
	// block of stone with warm glass, for houses and the Keep.
	Torch
	Lantern
	LitWindow
	// Embers are the glowing heart of a hearth (#400): the middle block
	// of each one burns.
	Embers
	// The Keep's own stone (#420, docs/keep.md "K3"): the giants' cut
	// stone in three shades, slate and red tile for roofs, stone grown over
	// with ivy, iron, banner cloth, the Crag's rock in two shades, and
	// worn flagstones for its floors. Only the Keep is built of them.
	KeepStone
	KeepStonePale
	KeepStoneDark
	Slate
	RoofTile
	Ivy
	Iron
	Banner
	CragRock
	CragRockDark
	Flagstone
	// The Hearthyard's and the Keep's insides (#429, docs/keep.md "K5"
	// and "K6"): the keepers' timber-frame houses (cream plaster and dark
	// timber), crates, barrels and chests, iron bars in a row along X and
	// in a row along Z, keep stone grown over with moss, the Hearthyard's
	// blue banner cloth, the giants' bookshelves, and stained glass that
	// glows. Only the Keep is built of them.
	Plaster
	Timber
	Crate
	Barrel
	Chest
	IronBars
	IronBarsZ
	MossStone
	BannerBlue
	Bookshelf
	StainedGlass
	// The Keep's secrets (#444, docs/keep.md "Secrets"): a wall of cracked
	// stone that a keeper pushes open, a lever (up, and pulled down with
	// its knob glowing), a gold key on its rest and the gold lock of a
	// locked door. Only the Keep is built of them, and only the server
	// moves them.
	CrackedStone
	Lever
	LeverPulled
	GoldKey
	GoldLock
	// The Bubbling Bog's own (#567, docs/bog.md): dark peat, peat grown
	// over with moss, the swamp-slate of its outcrops, the glowing pools
	// (still slime over a bed: it hides what is under it, and keepers and
	// creatures wade through it), the gnarled cypress's wood and leaves
	// and the vines that hang from it, weathered planks, the lantern of
	// the boardwalks, the caps and the stem of the great mushrooms, a
	// cluster of small ones, and a lily pad. Only the bog is built of
	// them.
	Peat
	PeatMoss
	SwampSlate
	BogPool
	CypressLog
	CypressLeaves
	HangingVine
	BogPlanks
	BogLantern
	GlowCapTeal
	GlowCapLime
	GlowStem
	GlowShrooms
	LilyPad
	// The Mossy Meadowlands' own (#570, docs/meadow.md): deep green
	// clover, its tall grass and its wildflowers in three colours, the
	// reeds of its streams, and the old conservatory's glass, which holds
	// a soft light, in three colours. Only the meadow is built of them.
	Clover
	MeadowGrass
	FlowerGold
	FlowerPink
	FlowerBlue
	Reeds
	GlassAqua
	GlassLavender
	GlassGold
	// The Goblin Crags' own (#575, docs/crags.md): the trodden earth, the
	// three beds of terracotta and the slate of the cliffs, the quarry's
	// cyan crystal, which glows, and what the goblins build with: scrap,
	// hides, the pale embers of their fires and the points of their
	// palisades. Only the crags are built of them.
	CragEarth
	Terracotta
	TerracottaPale
	TerracottaDark
	CragScree
	QuarrySlate
	QuarrySlateDark
	CrystalVein
	CyanCrystal
	CrystalShards
	ScrapMetal
	ScrapPlate
	TentHide
	TentHideDark
	GoblinEmbers
	CragScrub
	StakeTip
	// The Whispering Amberwood's own (#576, docs/amberwood.md): its ground of
	// fallen leaves, moss and dark earth, the bark and the three crowns of its
	// trees, the stone of its shrines and bridges, and the lantern mushrooms,
	// whose gills glow pale gold. Only the wood is built of them.
	AmberLitter
	AmberMoss
	AmberEarth
	AmberBark
	AmberLeavesGold
	AmberLeavesHoney
	AmberLeavesRusset
	ShrineStone
	ShrineRune
	BridgeStone
	LanternCap
	LanternGill
	LanternShrooms
	LeafPile
	AmberFern

	// Dragon's Mountain Keep (#578, docs/mountain.md): the basalt of its
	// cliffs, its slate brick, the pale stone, the horn and the amber eyes
	// its dragons are carved of, and its amber-gold vents. Only the mountain
	// is built of them.
	Basalt
	BasaltPale
	AshEarth
	MountainBrick
	MountainBrickWorn
	CourtPaving
	DragonScale
	DragonHorn
	DragonEye
	EmberVent
	EmberCrack
	FireBowl
	SummitDoor
	AshTuft

	blockCount // number of defined block types; keep last
)

// GlowReach is how far, in blocks, the light of a glowing block reaches:
// the most any block's Light is. Edits use it to name every chunk whose
// lighting may have changed.
const GlowReach = 9

// Face is the side of a block a texture is applied to.
type Face uint8

// Block faces, as far as texturing is concerned.
const (
	FaceTop Face = iota
	FaceSide
	FaceBottom
)

// Tile identifies one 32×32 texture in the block atlas. The built-in
// tiles are below TileCount; each custom block has three after them
// (custom.go).
type Tile uint16

// Atlas tiles. TileMissing marks a block type that has no definition, so a bad
// ID shows up on screen instead of vanishing.
const (
	TileMissing Tile = iota
	TileGrassTop
	TileGrassSide
	TileDirt
	TileStone
	TileSand
	TileWater
	TileLogSide
	TileLogTop
	TileLeaves
	TilePlanks
	TileBrick
	// The faces a carve or a chip lays bare (see BlockID.Exposed): the
	// tile they are made from, a little darker or lighter. The atlas
	// paints them by the share the caller gives (internal/carve).
	TileSandExposed
	TileDirtExposed
	TileStoneExposed
	TileEmberOre
	// Flowing water (#388): the water tile with streaks that the block
	// shader moves the way each is named, on the tile as painted:
	// TileFlowDown towards its bottom edge (the sides of flowing water,
	// and a top flowing to +Z), TileFlowUp towards its top (-Z),
	// TileFlowRight to +X and TileFlowLeft to -X.
	TileFlowDown
	TileFlowUp
	TileFlowRight
	TileFlowLeft
	TileTorch
	TileTorchTop
	TileLantern
	TileLanternTop
	TileLitWindow
	TileEmbers
	TileKeepStone
	TileKeepStonePale
	TileKeepStoneDark
	TileSlate
	TileRoofTile
	TileIvy
	TileIron
	TileBanner
	TileCragRock
	TileCragRockDark
	TileFlagstone
	TilePlaster
	TileTimber
	TileTimberEnd
	TileCrate
	TileBarrel
	TileBarrelTop
	TileChest
	TileChestTop
	TileIronBars
	TileMossStone
	TileBannerBlue
	TileBookshelf
	TileStainedGlass
	TileCrackedStone
	TileLever
	TileLeverPulled
	TileGoldKey
	TileGoldLock
	TilePeat
	TilePeatMoss
	TilePeatMossSide
	TileSwampSlate
	TileBogPool
	TileCypressLog
	TileCypressTop
	TileCypressLeaves
	TileHangingVine
	TileBogPlanks
	TileBogLantern
	TileGlowCapTeal
	TileGlowCapLime
	TileGlowStem
	TileGlowShrooms
	TileLilyPad
	TileClover
	TileCloverSide
	TileMeadowGrass
	TileFlowerGold
	TileFlowerGoldTop
	TileFlowerPink
	TileFlowerPinkTop
	TileFlowerBlue
	TileFlowerBlueTop
	TileReeds
	TileGlassAqua
	TileGlassLavender
	TileGlassGold
	TileCragEarth
	TileTerracotta
	TileTerracottaPale
	TileTerracottaDark
	TileCragScree
	TileQuarrySlate
	TileQuarrySlateDark
	TileCrystalVein
	TileCyanCrystal
	TileCrystalShards
	TileScrapMetal
	TileScrapPlate
	TileTentHide
	TileTentHideDark
	TileGoblinEmbers
	TileCragScrub
	TileStakeTip
	TileAmberLitter
	TileAmberMoss
	TileAmberEarth
	TileAmberBark
	TileAmberBarkTop
	TileAmberLeavesGold
	TileAmberLeavesHoney
	TileAmberLeavesRusset
	TileShrineStone
	TileShrineRune
	TileBridgeStone
	TileLanternCap
	TileLanternGill
	TileLanternShrooms
	TileLeafPile
	TileAmberFern
	TileBasalt
	TileBasaltPale
	TileAshEarth
	TileMountainBrick
	TileMountainBrickWorn
	TileCourtPaving
	TileDragonScale
	TileDragonHorn
	TileDragonEye
	TileEmberVent
	TileEmberCrack
	TileFireBowl
	TileSummitDoor
	TileAshTuft

	TileCount // number of tiles; keep last
)

type blockInfo struct {
	name   string
	solid  bool    // fills its cell: things cannot move through it
	opaque bool    // hides whatever is behind it
	tiles  [3]Tile // indexed by Face
	// exposed is the tile of a face laid bare inside the block; 0 for its
	// bottom tile.
	exposed Tile
	// light is how far the block's own light reaches, in blocks, up to
	// GlowReach; 0 for a block that gives none.
	light int
	// shape is the small cubes a block that does not fill its cell is
	// made of, or nil for a whole block.
	shape *Part
}

func uniform(t Tile) [3]Tile { return [3]Tile{t, t, t} }

var blocks = [blockCount]blockInfo{
	Air:    {name: "air"},
	Grass:  {name: "grass", solid: true, opaque: true, tiles: [3]Tile{FaceTop: TileGrassTop, FaceSide: TileGrassSide, FaceBottom: TileDirt}},
	Dirt:   {name: "dirt", solid: true, opaque: true, tiles: uniform(TileDirt), exposed: TileDirtExposed},
	Stone:  {name: "stone", solid: true, opaque: true, tiles: uniform(TileStone), exposed: TileStoneExposed},
	Sand:   {name: "sand", solid: true, opaque: true, tiles: uniform(TileSand), exposed: TileSandExposed},
	Water:  {name: "water", tiles: uniform(TileWater)},
	Log:    {name: "log", solid: true, opaque: true, tiles: [3]Tile{FaceTop: TileLogTop, FaceSide: TileLogSide, FaceBottom: TileLogTop}},
	Leaves: {name: "leaves", solid: true, opaque: true, tiles: uniform(TileLeaves)},
	Planks: {name: "planks", solid: true, opaque: true, tiles: uniform(TilePlanks)},
	Brick:  {name: "brick", solid: true, opaque: true, tiles: uniform(TileBrick)},
	// Inside, ember ore looks like the stone it is set in.
	EmberOre:  {name: "ember ore", solid: true, opaque: true, tiles: uniform(TileEmberOre), exposed: TileStoneExposed, light: 7},
	Flow1:     flowing,
	Flow2:     flowing,
	Flow3:     flowing,
	Flow4:     flowing,
	Flow5:     flowing,
	Flow6:     flowing,
	Flow7:     flowing,
	Falling:   flowing,
	Torch:     {name: "torch", tiles: [3]Tile{FaceTop: TileTorchTop, FaceSide: TileTorch, FaceBottom: TileTorch}, light: 9, shape: torchShape},
	Lantern:   {name: "lantern", tiles: [3]Tile{FaceTop: TileLanternTop, FaceSide: TileLantern, FaceBottom: TileLanternTop}, light: 9, shape: lanternShape},
	LitWindow: {name: "lit window", solid: true, opaque: true, tiles: uniform(TileLitWindow), exposed: TileStoneExposed, light: 7},
	Embers:    {name: "embers", solid: true, opaque: true, tiles: uniform(TileEmbers), light: 9},
	// The Keep's blocks: nobody can break or chip the Keep, so a face laid
	// bare inside one is plain stone's.
	KeepStone:     keepBlock("keep stone", TileKeepStone),
	KeepStonePale: keepBlock("pale keep stone", TileKeepStonePale),
	KeepStoneDark: keepBlock("dark keep stone", TileKeepStoneDark),
	Slate:         keepBlock("slate", TileSlate),
	RoofTile:      keepBlock("roof tile", TileRoofTile),
	Ivy:           {name: "ivy", solid: true, opaque: true, tiles: [3]Tile{FaceTop: TileIvy, FaceSide: TileIvy, FaceBottom: TileKeepStone}, exposed: TileStoneExposed},
	Iron:          keepBlock("iron", TileIron),
	Banner:        keepBlock("banner", TileBanner),
	CragRock:      keepBlock("crag rock", TileCragRock),
	CragRockDark:  keepBlock("dark crag rock", TileCragRockDark),
	Flagstone:     {name: "flagstone", solid: true, opaque: true, tiles: [3]Tile{FaceTop: TileFlagstone, FaceSide: TileKeepStone, FaceBottom: TileKeepStone}, exposed: TileStoneExposed},
	Plaster:       keepBlock("plaster", TilePlaster),
	Timber:        {name: "timber", solid: true, opaque: true, tiles: [3]Tile{FaceTop: TileTimberEnd, FaceSide: TileTimber, FaceBottom: TileTimberEnd}, exposed: TileStoneExposed},
	Crate:         keepBlock("crate", TileCrate),
	Barrel:        {name: "barrel", solid: true, opaque: true, tiles: [3]Tile{FaceTop: TileBarrelTop, FaceSide: TileBarrel, FaceBottom: TileBarrelTop}, exposed: TileStoneExposed},
	Chest:         {name: "chest", solid: true, opaque: true, tiles: [3]Tile{FaceTop: TileChestTop, FaceSide: TileChest, FaceBottom: TilePlanks}, exposed: TileStoneExposed},
	IronBars:      {name: "iron bars", solid: true, tiles: uniform(TileIronBars), shape: barsShape(false)},
	IronBarsZ:     {name: "iron bars", solid: true, tiles: uniform(TileIronBars), shape: barsShape(true)},
	MossStone:     keepBlock("mossy keep stone", TileMossStone),
	BannerBlue:    keepBlock("blue banner", TileBannerBlue),
	Bookshelf:     {name: "bookshelf", solid: true, opaque: true, tiles: [3]Tile{FaceTop: TilePlanks, FaceSide: TileBookshelf, FaceBottom: TilePlanks}, exposed: TileStoneExposed},
	StainedGlass:  {name: "stained glass", solid: true, opaque: true, tiles: uniform(TileStainedGlass), exposed: TileStoneExposed, light: 7},
	CrackedStone:  keepBlock("cracked keep stone", TileCrackedStone),
	Lever:         {name: "lever", tiles: uniform(TileLever), light: 2, shape: leverShape(false)},
	LeverPulled:   {name: "pulled lever", tiles: uniform(TileLeverPulled), light: 4, shape: leverShape(true)},
	GoldKey:       {name: "gold key", tiles: uniform(TileGoldKey), light: 5, shape: keyShape},
	GoldLock:      {name: "gold lock", solid: true, opaque: true, tiles: uniform(TileGoldLock), exposed: TileStoneExposed, light: 3},
	Peat:          {name: "peat", solid: true, opaque: true, tiles: uniform(TilePeat)},
	PeatMoss:      {name: "mossy peat", solid: true, opaque: true, tiles: [3]Tile{FaceTop: TilePeatMoss, FaceSide: TilePeatMossSide, FaceBottom: TilePeat}},
	SwampSlate:    {name: "swamp-slate", solid: true, opaque: true, tiles: uniform(TileSwampSlate)},
	// A pool is opaque but not solid: one block deep, over its bed.
	BogPool:         {name: "bog pool", opaque: true, tiles: uniform(TileBogPool), light: 9},
	CypressLog:      {name: "cypress", solid: true, opaque: true, tiles: [3]Tile{FaceTop: TileCypressTop, FaceSide: TileCypressLog, FaceBottom: TileCypressTop}},
	CypressLeaves:   {name: "cypress leaves", solid: true, opaque: true, tiles: uniform(TileCypressLeaves)},
	HangingVine:     {name: "hanging vine", tiles: uniform(TileHangingVine), shape: vineShape},
	BogPlanks:       {name: "weathered planks", solid: true, opaque: true, tiles: uniform(TileBogPlanks)},
	BogLantern:      {name: "bog lantern", tiles: [3]Tile{FaceTop: TileLanternTop, FaceSide: TileBogLantern, FaceBottom: TileLanternTop}, light: 2, shape: lanternShape},
	GlowCapTeal:     {name: "teal glowcap", solid: true, opaque: true, tiles: uniform(TileGlowCapTeal), light: 8},
	GlowCapLime:     {name: "lime glowcap", solid: true, opaque: true, tiles: uniform(TileGlowCapLime), light: 8},
	GlowStem:        {name: "glowcap stem", solid: true, opaque: true, tiles: uniform(TileGlowStem)},
	GlowShrooms:     {name: "small glowcaps", tiles: uniform(TileGlowShrooms), light: 5, shape: shroomShape},
	LilyPad:         {name: "lily pad", tiles: uniform(TileLilyPad), shape: lilyShape},
	Clover:          {name: "clover", solid: true, opaque: true, tiles: [3]Tile{FaceTop: TileClover, FaceSide: TileCloverSide, FaceBottom: TileDirt}},
	MeadowGrass:     {name: "meadow grass", tiles: uniform(TileMeadowGrass), shape: meadowGrassShape},
	FlowerGold:      {name: "golden wildflower", tiles: [3]Tile{FaceTop: TileFlowerGoldTop, FaceSide: TileFlowerGold, FaceBottom: TileFlowerGold}, shape: flowerShape(3, 4, 6)},
	FlowerPink:      {name: "pink wildflower", tiles: [3]Tile{FaceTop: TileFlowerPinkTop, FaceSide: TileFlowerPink, FaceBottom: TileFlowerPink}, shape: flowerShape(4, 3, 7)},
	FlowerBlue:      {name: "blue wildflower", tiles: [3]Tile{FaceTop: TileFlowerBlueTop, FaceSide: TileFlowerBlue, FaceBottom: TileFlowerBlue}, shape: flowerShape(3, 3, 5)},
	Reeds:           {name: "reeds", tiles: uniform(TileReeds), shape: reedShape},
	GlassAqua:       {name: "aqua glass", solid: true, opaque: true, tiles: uniform(TileGlassAqua), light: 5},
	GlassLavender:   {name: "lavender glass", solid: true, opaque: true, tiles: uniform(TileGlassLavender), light: 5},
	GlassGold:       {name: "pale gold glass", solid: true, opaque: true, tiles: uniform(TileGlassGold), light: 5},
	CragEarth:       {name: "crag earth", solid: true, opaque: true, tiles: [3]Tile{FaceTop: TileCragEarth, FaceSide: TileCragEarth, FaceBottom: TileTerracotta}},
	Terracotta:      {name: "terracotta rock", solid: true, opaque: true, tiles: uniform(TileTerracotta)},
	TerracottaPale:  {name: "pale terracotta rock", solid: true, opaque: true, tiles: uniform(TileTerracottaPale)},
	TerracottaDark:  {name: "dark terracotta rock", solid: true, opaque: true, tiles: uniform(TileTerracottaDark)},
	CragScree:       {name: "slate scree", solid: true, opaque: true, tiles: uniform(TileCragScree)},
	QuarrySlate:     {name: "quarry slate", solid: true, opaque: true, tiles: uniform(TileQuarrySlate)},
	QuarrySlateDark: {name: "dark quarry slate", solid: true, opaque: true, tiles: uniform(TileQuarrySlateDark)},
	CrystalVein:     {name: "crystal vein", solid: true, opaque: true, tiles: uniform(TileCrystalVein), light: 4},
	CyanCrystal:     {name: "cyan crystal", solid: true, opaque: true, tiles: uniform(TileCyanCrystal), light: 9},
	CrystalShards:   {name: "crystal shards", tiles: uniform(TileCrystalShards), light: 5, shape: shardShape},
	ScrapMetal:      {name: "scrap metal", solid: true, opaque: true, tiles: uniform(TileScrapMetal)},
	ScrapPlate:      {name: "scrap plate", solid: true, opaque: true, tiles: uniform(TileScrapPlate)},
	TentHide:        {name: "tent hide", solid: true, opaque: true, tiles: uniform(TileTentHide)},
	TentHideDark:    {name: "dark tent hide", solid: true, opaque: true, tiles: uniform(TileTentHideDark)},
	GoblinEmbers:    {name: "campfire embers", solid: true, opaque: true, tiles: uniform(TileGoblinEmbers), light: 9},
	CragScrub:       {name: "dry scrub", tiles: uniform(TileCragScrub), shape: scrubShape},
	StakeTip:        {name: "sharpened stake", tiles: uniform(TileStakeTip), shape: stakeShape},

	AmberLitter:       {name: "leaf litter", solid: true, opaque: true, tiles: [3]Tile{FaceTop: TileAmberLitter, FaceSide: TileAmberEarth, FaceBottom: TileAmberEarth}},
	AmberMoss:         {name: "amberwood moss", solid: true, opaque: true, tiles: uniform(TileAmberMoss)},
	AmberEarth:        {name: "amberwood earth", solid: true, opaque: true, tiles: uniform(TileAmberEarth)},
	AmberBark:         {name: "amberwood trunk", solid: true, opaque: true, tiles: [3]Tile{FaceTop: TileAmberBarkTop, FaceSide: TileAmberBark, FaceBottom: TileAmberBarkTop}},
	AmberLeavesGold:   {name: "golden leaves", solid: true, opaque: true, tiles: uniform(TileAmberLeavesGold)},
	AmberLeavesHoney:  {name: "honey leaves", solid: true, opaque: true, tiles: uniform(TileAmberLeavesHoney)},
	AmberLeavesRusset: {name: "russet leaves", solid: true, opaque: true, tiles: uniform(TileAmberLeavesRusset)},
	ShrineStone:       {name: "mossy shrine stone", solid: true, opaque: true, tiles: uniform(TileShrineStone)},
	ShrineRune:        {name: "carved shrine stone", solid: true, opaque: true, tiles: uniform(TileShrineRune), light: 7},
	BridgeStone:       {name: "old bridge stone", solid: true, opaque: true, tiles: uniform(TileBridgeStone)},
	LanternCap:        {name: "lantern mushroom cap", solid: true, opaque: true, tiles: uniform(TileLanternCap)},
	LanternGill:       {name: "lantern mushroom gills", solid: true, opaque: true, tiles: uniform(TileLanternGill), light: 8},
	LanternShrooms:    {name: "small lantern mushrooms", tiles: uniform(TileLanternShrooms), light: 5, shape: shroomShape},
	LeafPile:          {name: "fallen leaves", tiles: uniform(TileLeafPile), shape: leafPileShape},
	AmberFern:         {name: "bronze fern", tiles: uniform(TileAmberFern), shape: fernShape},

	Basalt:            {name: "basalt", solid: true, opaque: true, tiles: uniform(TileBasalt)},
	BasaltPale:        {name: "pale basalt", solid: true, opaque: true, tiles: uniform(TileBasaltPale)},
	AshEarth:          {name: "ash", solid: true, opaque: true, tiles: [3]Tile{FaceTop: TileAshEarth, FaceSide: TileAshEarth, FaceBottom: TileBasalt}},
	MountainBrick:     {name: "slate brick", solid: true, opaque: true, tiles: uniform(TileMountainBrick)},
	MountainBrickWorn: {name: "worn slate brick", solid: true, opaque: true, tiles: uniform(TileMountainBrickWorn)},
	CourtPaving:       {name: "courtyard paving", solid: true, opaque: true, tiles: [3]Tile{FaceTop: TileCourtPaving, FaceSide: TileMountainBrick, FaceBottom: TileMountainBrick}},
	DragonScale:       {name: "carved scales", solid: true, opaque: true, tiles: uniform(TileDragonScale)},
	DragonHorn:        {name: "carved horn", solid: true, opaque: true, tiles: uniform(TileDragonHorn)},
	DragonEye:         {name: "dragon's eye", solid: true, opaque: true, tiles: uniform(TileDragonEye), light: 6},
	EmberVent:         {name: "ember vent", solid: true, opaque: true, tiles: uniform(TileEmberVent), light: 9},
	EmberCrack:        {name: "ember crack", solid: true, opaque: true, tiles: uniform(TileEmberCrack), light: 5},
	FireBowl:          {name: "fire bowl", solid: true, opaque: true, tiles: [3]Tile{FaceTop: TileEmberVent, FaceSide: TileFireBowl, FaceBottom: TileMountainBrick}, light: 9},
	SummitDoor:        {name: "summit door", solid: true, opaque: true, tiles: uniform(TileSummitDoor)},
	AshTuft:           {name: "ash tuft", tiles: uniform(TileAshTuft), shape: scrubShape},
}

// keepBlock is a whole block of the Keep with one tile on every face.
func keepBlock(name string, t Tile) blockInfo {
	return blockInfo{name: name, solid: true, opaque: true, tiles: uniform(t), exposed: TileStoneExposed}
}

// The shapes of the blocks that do not fill their cell, in small cubes
// (Parts on a side): a torch is a stick 2 small cubes square with its
// flame on top, as tall as the block; a lantern is a box 4 square and 6
// tall with a ring on top.
var (
	torchShape   = shape(func(x, y, z int) bool { return x >= 3 && x <= 4 && z >= 3 && z <= 4 })
	lanternShape = shape(func(x, y, z int) bool {
		return y <= 5 && x >= 2 && x <= 5 && z >= 2 && z <= 5 || y >= 6 && x >= 3 && x <= 4 && z >= 3 && z <= 4
	})
)

// leverShape is a lever on the floor: an iron plate 4 square and a
// handle 2 square with a knob, standing up, or pulled down on its side
// along x.
func leverShape(pulled bool) *Part {
	return shape(func(x, y, z int) bool {
		if y == 0 && x >= 2 && x <= 5 && z >= 2 && z <= 5 {
			return true // the plate
		}
		if !pulled {
			return x >= 3 && x <= 4 && z >= 3 && z <= 4 && y <= 6 || y == 7 && x >= 2 && x <= 5 && z >= 2 && z <= 5 && (x == 3 || x == 4 || z == 3 || z == 4)
		}
		// Pulled: the handle lies over from the plate to the cell's side.
		return y >= 1 && y <= 2 && z >= 3 && z <= 4 && x >= 4 || y >= 1 && y <= 3 && x == 7 && z >= 2 && z <= 5
	})
}

// keyShape is a key lying on its rest: a ring, a shaft and two teeth.
var keyShape = shape(func(x, y, z int) bool {
	if y > 1 {
		return false
	}
	ring := z >= 1 && z <= 3 && x >= 2 && x <= 5 && !(z == 2 && (x == 3 || x == 4))
	shaft := x >= 3 && x <= 4 && z >= 4 && z <= 7
	teeth := z >= 5 && z <= 6 && x == 5 || z == 7 && x == 5
	return ring || shaft || teeth
})

// barsShape is a row of iron bars across the middle of the cell, along X
// (or along Z): two upright bars, a quarter of a block apart, and two
// rails, at the foot and the top. Bars are solid: keepers see through them but do
// not pass.
func barsShape(alongZ bool) *Part {
	return shape(func(x, y, z int) bool {
		if alongZ {
			x, z = z, x
		}
		upright := x%4 == 1
		return (z == 3 || z == 4) && upright || z == 3 && (y == 0 || y == Parts-1)
	})
}

// The bog's small shapes (#567): three strands of vine that hang the whole
// height of the cell, three small mushrooms, and a lily pad lying on the
// pool under it, with the notch every lily pad has.
var (
	vineShape = shape(func(x, y, z int) bool {
		return x == 2 && z == 3 || x == 5 && z == 5 || x == 4 && z == 1 && y >= 2 ||
			y%4 == 1 && (x == 3 && z == 3 || x == 5 && z == 6) || y%4 == 3 && x == 2 && z == 2
	})
	shroomShape = shape(func(x, y, z int) bool {
		one := func(cx, cz, high, r int) bool {
			dx, dz := x-cx, z-cz
			return dx == 0 && dz == 0 && y < high || y == high && dx*dx+dz*dz <= r || y == high+1 && dx == 0 && dz == 0
		}
		return one(2, 2, 4, 2) || one(5, 4, 2, 2) || one(2, 6, 1, 1)
	})
	lilyShape = shape(func(x, y, z int) bool {
		dx, dz := 2*x-7, 2*z-7
		return y == 0 && dx*dx+dz*dz <= 50 && !(dz > 0 && dx >= -dz/2 && dx <= dz/2)
	})
)

// The meadow's plants (#570). Each is a few plain boxes: there are many.
var (
	meadowGrassShape = shape(func(x, y, z int) bool {
		return x == 1 && z == 2 && y < 6 || x == 4 && z == 4 && y < 8 || x == 6 && z == 1 && y < 5 || x == 2 && z == 6 && y < 7
	})
	reedShape = shape(func(x, y, z int) bool {
		return x == 2 && z == 2 || x == 5 && z == 4 && y < 7 || x == 3 && z == 6 && y < 6
	})
)

// The crags' small things (#575).
var (
	scrubShape = shape(func(x, y, z int) bool {
		return x == 2 && z == 3 && y < 6 || x == 5 && z == 2 && y < 5 || x == 4 && z == 6 && y < 7 || y == 4 && z == 3 && x >= 2 && x <= 3
	})
	shardShape = shape(func(x, y, z int) bool {
		return x >= 2 && x <= 3 && z >= 2 && z <= 3 && y < 7 || x >= 5 && x <= 6 && z >= 4 && z <= 5 && y < 4 || x == 2 && z == 6 && y < 3
	})
	stakeShape = shape(func(x, y, z int) bool { // a point, a pixel in for every two up
		in := min(x, 7-x, z, 7-z)
		return in*2 >= y
	})
)

// The Amberwood's small things (#576): a low heap of leaves and a fern.
var (
	leafPileShape = shape(func(x, y, z int) bool {
		dx, dz := 2*x-7, 2*z-7
		return y == 0 && dx*dx+dz*dz <= 60 || y == 1 && dx*dx+dz*dz <= 26
	})
	fernShape = shape(func(x, y, z int) bool { // four fronds that bend out
		return z == 3 && (x == 3 && y < 4 || x == 2 && y >= 3 && y < 6 || x == 1 && y == 5 || x == 4 && y < 5 || x == 5 && y >= 4 && y < 7 || x == 6 && y == 6) ||
			x == 4 && (z == 2 && y >= 2 && y < 5 || z == 1 && y == 4 || z == 5 && y >= 2 && y < 6 || z == 6 && y == 5)
	})
)

// flowerShape is a flower on a stem at (cx, cz), with its bloom high up.
func flowerShape(cx, cz, high int) *Part {
	return shape(func(x, y, z int) bool {
		dx, dz := max(x-cx, cx-x), max(z-cz, cz-z)
		return dx+dz == 0 && y < high || y == high && dx <= 1 && dz <= 1
	})
}

// shape makes the small cubes of a block's shape.
func shape(has func(x, y, z int) bool) *Part {
	var there [partBytes]byte
	for y := range Parts {
		for z := range Parts {
			for x := range Parts {
				if has(x, y, z) {
					i, bit := partIndex(x, y, z)
					there[i] |= bit
				}
			}
		}
	}
	return newPart(&there, "")
}

// flowing is every flowing water block: water, with streaks on its sides.
// The mesher gives a flowing top the streaks of the way it runs.
var flowing = blockInfo{name: "water", tiles: [3]Tile{FaceTop: TileWater, FaceSide: TileFlowDown, FaceBottom: TileWater}}

// Known reports whether b is a defined block type: a built-in one, or an
// ID in the custom range (whether a player has painted it or not).
// Keep says whether a block is one of the Keep's own (KeepStone to
// Flagstone, and Plaster to GoldLock): only the Keep is built of them.
func (b BlockID) Keep() bool {
	return b >= KeepStone && b <= Flagstone || b >= Plaster && b <= GoldLock
}

func (b BlockID) Known() bool { return b < blockCount || b.custom() }

// Solid reports whether the block fills its cell, so nothing can move through
// it. Water, still or flowing, is not solid. An unknown ID counts as solid.
func (b BlockID) Solid() bool {
	if !b.Known() || b.custom() {
		return true
	}
	return blocks[b].solid
}

// Opaque reports whether the block hides whatever is behind it. Air and water
// (still or flowing) are not opaque. An unknown ID counts as opaque, so it is drawn as a full
// block and not skipped.
func (b BlockID) Opaque() bool {
	if !b.Known() || b.custom() {
		return true
	}
	return blocks[b].opaque
}

// Glows reports whether the block gives light of its own: it is drawn
// lit whatever is round it, and lights the faces near it. Only built-in
// blocks glow.
func (b BlockID) Glows() bool { return b.Light() > 0 }

// Light is how far, in blocks, the block's own light reaches through the
// air round it: up to GlowReach, and 0 for a block that gives none.
func (b BlockID) Light() int {
	if b >= blockCount {
		return 0
	}
	return blocks[b].light
}

// Shape gives the small cubes of a block that does not fill its cell, a
// torch, a lantern or iron bars, or nil for a whole block. It is shared: never change
// it.
func (b BlockID) Shape() *Part {
	if b >= blockCount {
		return nil
	}
	return blocks[b].shape
}

// Tile returns the atlas tile for one face of the block. An unknown ID, or a
// face outside the three defined ones, gives TileMissing.
func (b BlockID) Tile(f Face) Tile {
	if !b.Known() || f > FaceBottom {
		return TileMissing
	}
	if b.custom() {
		return customTile(b, f)
	}
	return blocks[b].tiles[f]
}

// Exposed returns the tile of a face that a carve or a chip lays bare: one
// that was inside the block. It is what the block is made of: the dirt
// tile for grass, and for sand, dirt and stone a tile of their own (see
// Tile.MadeFrom) that the atlas paints darker or lighter. Any other block
// shows its bottom tile.
func (b BlockID) Exposed() Tile {
	if !b.Known() {
		return TileMissing
	}
	if b.custom() {
		return customTile(b, FaceSide) // inside, a custom block looks like its side
	}
	if t := blocks[b].exposed; t != 0 {
		return t
	}
	return blocks[b].tiles[FaceBottom]
}

// MadeFrom gives the tile an exposed tile is painted from, and true; for
// any other tile, the tile itself and false.
func (t Tile) MadeFrom() (Tile, bool) {
	switch t {
	case TileSandExposed:
		return TileSand, true
	case TileDirtExposed:
		return TileDirt, true
	case TileStoneExposed:
		return TileStone, true
	}
	return t, false
}

// String returns the block's name.
func (b BlockID) String() string {
	if !b.Known() {
		return "unknown"
	}
	if b.custom() {
		return "my block"
	}
	return blocks[b].name
}
