// Package data holds the game's data files, built into the program.
package data

import "embed"

// Codex holds the Codex's entries, one JSON file per category, in codex/.
// See docs/codex.md.
//
//go:embed codex/*.json codex/*/*.json
var Codex embed.FS

// Challenges holds each tier's challenges, one JSON file per tier, in
// challenges/. See "Challenges" in docs/ui.md.
//
//go:embed challenges/*.json
var Challenges embed.FS

// Animation holds each action's clip: its timing and its keys, one JSON
// file per action, in animation/. A creature's clips are in a folder of
// their own, named after the creature: animation/cinderhound/. See
// docs/animation.md.
//
//go:embed animation/*.json animation/*/*.json
var Animation embed.FS

// Blending holds the layer masks and the crossfade times between clips:
// blending/blending.json. See "Layers and crossfades" in
// docs/animation.md.
//
//go:embed blending/*.json
var Blending embed.FS

// Effects holds the effect settings: how a hit looks and feels. A later
// weapon's are a file of its own, effects/weapons/ID.json (#469).
//
//go:embed effects
var Effects embed.FS

// Viewmodel holds where the first-person arms are placed in the view.
// See "The first-person view" in docs/animation.md.
//
//go:embed viewmodel/*.json
var Viewmodel embed.FS

// Checks holds the limits of the playground's animation checks: how far
// the blade's edge may turn off its path before a frame is marked.
// See "Checks" in docs/playground.md.
//
//go:embed checks/*.json
var Checks embed.FS

// Movement holds the timings, distances and angles that make movement and
// combat feel fluid: movement/fluidity.json (#235). See "Movement and
// combat fluidity" in docs/movement.md.
//
//go:embed movement/*.json
var Movement embed.FS

// Knockback holds how far hits push creatures and the poise of the strong
// ones: knockback/knockback.json, read by internal/knockback (#639). See
// "knockback/knockback.json" in docs/tooling.md.
//
//go:embed knockback/*.json
var Knockback embed.FS

// Duel holds the numbers of friendly duels: duel/duel.json, read by
// internal/duel (#635). See "duel/duel.json" in docs/tooling.md.
//
//go:embed duel/*.json
var Duel embed.FS

// Rack holds the weapons of the Starter Weapon Rack: rack/rack.json, read by
// internal/rack (#609). See "rack/rack.json" in docs/tooling.md.
//
//go:embed rack/*.json
var Rack embed.FS

// Progress holds Season 1's progression: progress/progress.json, the XP
// each level needs, what each win gives, and the levels that bring a pick
// (#322). See "progress.json" in docs/tooling.md.
//
//go:embed progress/*.json
var Progress embed.FS

// Weapons holds the weapons, one file each, weapons/ID.json: its basic
// attack, skills, Twists and masteries (#321, #371, #469). A weapon type is
// in the game when its file is here. weapons/mixes holds the mixes, one file
// each (#484). See docs/weapons.md.
//
//go:embed weapons/*.json weapons/mixes/*.json
var Weapons embed.FS

// Gear holds Season 1's gear: gear/gear.json, the slots, qualities and
// lines, each slot's stat ranges, the hearth's costs, the pack size and
// what each kind of win drops (#323). See "Season 1 gear" in
// docs/architecture.md.
//
//go:embed gear/*.json
var Gear embed.FS

// Dungeons holds each tier's dungeons: dungeons/spring.json, the Spring
// solo dungeons' rooms, enemies and challenge hooks, and the end
// dungeon's card (#324). See "Dungeon runs" in docs/architecture.md.
//
//go:embed dungeons/*.json
var Dungeons embed.FS

// Wildlife holds the harmless animals of the land: wildlife/wildlife.json,
// each kind's habitats, time of day, group sizes, speeds, shyness and
// figure (#387). See "wildlife/wildlife.json" in docs/tooling.md.
//
//go:embed wildlife/*.json
var Wildlife embed.FS

// Daytime holds the day and night (#400): daytime/daytime.json, how long a
// day takes, how much of it is night, the hour a new world starts at, and
// the colours of the sky and its light through the hours. See
// "daytime/daytime.json" in docs/tooling.md.
//
//go:embed daytime/*.json
var Daytime embed.FS

// Keep holds the plan of the Keep in the Heart: keep/keep.json, read by
// internal/keep. See docs/keep.md.
//
//go:embed keep/*.json keep/pieces
var Keep embed.FS

// Pieces holds the 3 cm models of the world's fine detail (#459): one
// piece a file, pieces/NAME.json, read by internal/detail. See "The piece
// format" in docs/detail.md.
//
//go:embed pieces/*.json
var Pieces embed.FS

// Fittings holds the pieces that players put on their builds (#459):
// fittings/fittings.json, read by internal/fitting. See
// "fittings/fittings.json" in docs/tooling.md.
//
//go:embed fittings/*.json
var Fittings embed.FS

// Quests holds the quests, one JSON file each, the set pieces of quests/scenes
// (#462), and quests/cast.json, who talks in them (#461). Package quest reads
// them. See docs/quests.md.
//
//go:embed quests/*.json quests/scenes/*.json
var Quests embed.FS

// CastModels holds the bodies of those who talk (#463): castmodel/, the
// skeletons, the figures and their movement, read by internal/castmodel.
// See docs/cast.md.
//
//go:embed castmodel/*.json castmodel/figures/*.json castmodel/clips/*.json
var CastModels embed.FS

// Audio holds how the game sounds: audio/recipes, audio/events,
// audio/places, audio/music and audio/voices, one file per family in each,
// read by internal/audio and internal/synth. See docs/audio.md. It also holds
// the spoken lines, speech/<who>/<id>.mp3 (docs/speech.md).
//
//go:embed audio/*/*.json speech/*/*.mp3
var Audio embed.FS

// QuestProps holds how the things of the quests look (#467): models of
// pieces, one file for each set of quests. Package questprop reads them. See
// docs/quests.md.
//
//go:embed questprops/*.json
var QuestProps embed.FS

// Echoes holds the Echoes, the funny copies of the creatures' moves:
// echoes/echoes.json, read by internal/echo (#486). See docs/echoes.md.
//
//go:embed echoes/*.json
var Echoes embed.FS

// Jokes holds what Pip says by himself, jokes/pip.json. See docs/pip.md.
//
//go:embed jokes/*.json
var Jokes embed.FS

// World holds the leveling zones of the land (#549): world/zones.json, read
// by internal/zones. See "world/zones.json" in docs/tooling.md.
//
//go:embed world/*.json
var World embed.FS

// Playtest holds the playtest scenes (#624), one file for each: read by
// internal/playtest. See docs/playtest-scenes.md.
//
//go:embed playtest/*.json
var Playtest embed.FS
