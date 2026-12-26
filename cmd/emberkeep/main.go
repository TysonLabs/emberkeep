// Command emberkeep is the game client. It generates the valley, draws all of
// it, and lets you walk, swim and fly through it, and break and place blocks.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"math"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/TysonLabs/emberkeep/internal/progress"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/batchring"
	"github.com/TysonLabs/emberkeep/cmd/internal/buildfx"
	"github.com/TysonLabs/emberkeep/cmd/internal/carving"
	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/glow"
	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/cmd/internal/viewmodel"
	"github.com/TysonLabs/emberkeep/cmd/internal/winkeep"
	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/client"
	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/daytime"
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/flycam"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/journal"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/myblock"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/playtest"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/server"
	"github.com/TysonLabs/emberkeep/internal/view"
	"github.com/TysonLabs/emberkeep/internal/workshop"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// The window at the start; a player's can be resized. -window (or -size,
// the same) sets it for a picture.
var windowWidth, windowHeight int32 = ui.RefWidth, ui.RefHeight

// parseSize reads a window size such as 1920x1080, from the smallest window
// to 3840 by 2160.
func parseSize(s string) (w, h int, ok bool) {
	ws, hs, found := strings.Cut(s, "x")
	w, errW := strconv.Atoi(ws)
	h, errH := strconv.Atoi(hs)
	if !found || errW != nil || errH != nil || w < ui.MinWidth || h < ui.MinHeight || w > 3840 || h > 2160 {
		return 0, 0, false
	}
	return w, h, true
}

const (
	flySpeed       = 16.0  // blocks per second (8 m/s) with the fly camera
	fastMultiplier = 5.0   // while the fast key is held, when flying
	mouseSpeed     = 0.003 // radians per pixel of mouse movement

	// The third-person camera's distance behind the player, in blocks.
	boom = 8.0
	// keyTurnSpeed is how fast the turn keys turn the character in third
	// person, in radians a second: half a turn a second.
	keyTurnSpeed = math.Pi
	// boomLift raises the point the third-person camera turns about above
	// the eye, so the character stands below the middle of the screen and
	// does not hide what the player is looking at.
	boomLift = 1.2

	// armReach is how far from the eye a block can be and still be broken or
	// built on, in blocks: 6 m.
	armReach = 12.0

	// screenshotFrames is how many frames to draw after the last chunk has
	// loaded before a -screenshot capture, so the picture has settled.
	screenshotFrames = 10
)

// boomLength is the third-person camera's distance in use. It is boom
// unless a screenshot asks for a closer look.
var boomLength = boom

func init() {
	// The window and the graphics context must stay on the main thread.
	runtime.LockOSThread()
}

func main() {
	// Every body takes the aim twist of data/movement/fluidity.json
	// (#235), as a -data folder changes it.
	pose.AimFrom(fluidity.TunedAim)
	// Every body takes the grounded leans of data/movement/fluidity.json
	// (#235), as a -data folder changes them.
	pose.LeansFrom(fluidity.TunedLeans)
	pose.RelaxedFrom(fluidity.TunedRelaxed)
	seed := flag.Uint("seed", 1, "world seed")
	screenshot := flag.String("screenshot", "", "draw the start view, save it to this PNG file, and exit")
	homeX, homeZ := home(worldgen.Fresh(0, 1))
	startX := flag.Float64("x", homeX, "where to start, in blocks from the west edge of the world (default: beside your hearth)")
	startZ := flag.Float64("z", homeZ, "where to start, in blocks from the north edge of the world (the top of the Map)")
	flag.Float64Var(&startY, "y", math.NaN(), "with -x and -z: start at this height, in blocks, in the first free place at or above it (default: on the ground), for example in a cavern")
	faceFlag := flag.String("face", "", "look towards this column at the start, as x,z in blocks (default: towards the heart)")
	third := flag.Bool("third", false, "start in the third-person view")
	flag.Float64Var(&startPitch, "pitch", 0, "tilt the start view up by this many degrees (down below 0), for example 30 to see the top of the Keep from a plot; 0 keeps the view along the road")
	demo := flag.Bool("demo", false, "with -screenshot: build a small wall in front of the start first, to check building")
	strike := flag.String("pose", "", "with -screenshot -third: show the character in a pose: stand, walk, run, sprint, back, strafe, jump, fall, land, roll, swim or tread, or build idle, build run, fight idle, fight run (#270)")
	design := flag.Int("model", 1, "which gear set the character starts in, from 1")
	fight := flag.Bool("fight", false, "start in fighting mode, with the sword and shield")
	flag.IntVar(&allWeapons, "all-weapons", 0, "playing alone: have every weapon there is, each at this level from 1 to 10, also those no quest gives yet (docs/weapons.md)")
	weapon := flag.String("weapon", "", "with -fight: hold another weapon, one of "+weaponIDs)
	flag.BoolVar(&startInGrounds, "grounds", false, "go to the training grounds as soon as the land is drawn")
	flag.BoolVar(&startInWorkshop, "workshop", false, "go to the player's workshop as soon as the land is drawn")
	flag.Float64Var(&wardWait, "ward-wait", 0, "with -screenshot: wait until the keeper stands in a ward of the Keep, then this many seconds more, for its creatures to come and fight (#443); start on a ward's ground with -x and -z: a start in no ward gives up after 20 s")
	flag.StringVar(&startInDungeon, "dungeon", "", "start a run of this dungeon as soon as the land is drawn: root_cellar, glasshouse, old_tree_hollow or elementals_garden (open for the picture)")
	flag.BoolVar(&startInArena, "arena", false, "with -dungeon: the run starts in its last room, the mini-boss's or the Nature Elemental's arena, with its doors open")
	flag.StringVar(&dungeonScreen, "dungeon-screen", "", "with -screenshot -dungeon: show a dungeon screen, driven by the server's events: "+dungeonScreenNames)
	aim := flag.Int("aim", 0, "with -fight: the skill that is aimed at the start, from 1")
	closeUp := flag.Float64("boom", boom, "with -screenshot -third: how far the camera is behind the character, in blocks")
	orbit := flag.Float64("orbit", 0, "with -screenshot -third: turn the camera round the character by this many degrees")
	style := flag.String("look", "lit", "how the world is lit: lit (sun, shadows and ground cover) or plain (every face lit the same, no ground cover)")
	plotFlag := flag.Bool("plot", false, "show the border of your hexagon of land from the start")
	players := flag.Int("players", 1, fmt.Sprintf("how many players' hexagons are placed at the start, from 1 to %d", worldgen.MaxPlayers))
	bench := flag.Float64("bench", 0, "fly a fixed path for this many seconds once the world has loaded, print how long frames took, and exit")
	flag.Func("demo-wall", "with -demo: build the wall of other blocks: house, for a timber frame with plaster and a course of roof tile, to check their fine detail (#459)", func(v string) error {
		if v != "house" {
			return fmt.Errorf("-demo-wall must be house")
		}
		demoWall = v
		return nil
	})
	chips := flag.Bool("chips", false, "with -demo: also knock pieces out of the wall and the ground, to check chipping")
	brushFlag := flag.String("brush", build.BrushName(build.DefaultBrush), "with -demo: the brush the build preview shows, in blocks: 1/8, 1/4, 1/2, 1, 2, 3, 4, 6 or 8")
	pointerFlag := flag.String("pointer", "", "with -screenshot -third: the mouse is free, as while Left Alt is held, and the pointer is at this pixel, as x,y, for example on a slot of the bar to check its hover")
	aimFlag := flag.String("point", "0,0", "with -demo: the point of the screen the build preview aims at, as x,y from -1 to 1 (0,0 is the middle)")
	flag.StringVar(&menuDemo, "menu", "", "with -screenshot: the picture shows the loading screen (loading, loading-join, loading-stopped), the game menu (hub), its Save and Exit question (ask), the Codex (codex), a found entry (entry, entry-fire_staff, entry-ember_censer), a locked one (locked), a search (search), the Mixes and Echoes (mixes, echoes; a page: mixlocked, mixhalf, mixfound, mixplain, echolocked, echotry, echofound; a mix just found: newmix), Achievements (achievements), Challenges (challenges), Settings (settings) or its Sound page (sound), Reading page (reading), Pip page (pip) or Playtest page (playtest), the box for the note of a marked moment (mark; mark-many with a long note and more to come) or the sign that one is kept (marksign, marksign-later), the Game Guide (guide), at its ideas (ideas), Blueprints (blueprints), Statistics (stats) or Dungeons (dungeons; dungeons-open with each dungeon cleared), Your Party (party; party-family with two melee weapons refused; party-invited with a friend's invitation; party-lesson with no weapon yet), with -dungeon its question to leave (leave-dungeon), Challenges with one done (challenges-done), the Keep's quest board with a bounty taken and one done (board), a Keep chest beside the keeper opened (chestopen: start beside one with -x and -z), the toasts of a ward creature's drop and a bounty done (keepdrop), the toast of a hidden room found (secretfound), with -home-stage and -demo the banner of the Home Keep's new stage (keeprise), a friend in a Hearth-Bubble being helped up (bubble) or the keeper's own (bubble-own), the quest book (quests), the story so far (story) or the Great Hall (greathall) of a sample keeper, with -scene a page of the playtest panel (panel-keeper, panel-skills, panel-gear, panel-weapon, panel-bag, panel-place, panel-creatures, panel-nowhere or panel-quest), or, with -workshop -demo, no menu: the workshop's toolbar (toolbar), the toolbar with a box chosen and layers hidden (box), the ghost of a blueprint being placed (ghost), own blocks built and a bar of blocks, own blocks and blueprints (myblocks), the Build Library over it at Blueprints (library) or My Blocks (librarymine) or Furniture (librarysmall), a lantern about to go where -point aims (small), a barrel there (smallfloor), a table lamp just placed (smalldone), paint with -brush (paint), Put on bar offered after a save (offer), the Guide's My Blocks page (myblockspage) or the block painter (painter); with the sample keeper and kit, Character (character), Weapons (weapons; weapons-bare with bare hands and nothing unlocked; weapons-locked with a locked type chosen), its stats (keeper-stats), Inventory (inventory; inventory-keepsakes with every keepsake), salvage (salvage) or Talents & Abilities (talents), the same menu over made-up loot (paperdoll; paperdoll-pack, -hands, -empty or -busy), making and salvage (lootcraft; lootcraft-weapon, -salvage or -sure), the Map (map; map-world, map-local, map-tip, map-card, map-waypoint, map-waystone, map-spot, map-friends, map-friend, map-zones, and map-no-quests, -family, -secrets or -danger), and its choice screens (twist: a pick that waits; twistchange: one picked; mastery); no menu, but a friend and the player with a keepsake at work (charm- and its id in data/gear/keepsakes.json); no menu, but a Warm Spark between two creatures (perk-warm_spark); no menu, but the trail to a waypoint ahead (waypoint); no menu, but the swirl of fast travel by the Hearth Waystone (waystone); the picker of the Starter Weapon Rack (rack); no menu, but the Heroic Challenge banners on, with made-up best times (heroic); no menu, but friends at an Echo (echo- and its id in data/echoes/echoes.json, then :1 for one friend alone and : with the ms of it to show), the Echoes' wheel (echo-wheel) or leaves lit (echo-leaves); no menu, but a party on the HUD (party-hud), the same party far away (party-warp), its signs (pings) or the wheel of signs (ping-wheel)")
	shotSize := flag.String("size", "", "with -screenshot: the window's size, as 1920x1080 (default 1280x720), to check the UI at another scale")
	flag.StringVar(&skillFX, "skill-fx", "", "with -screenshot -fight: show a starter weapon's attack or effect just before the picture (#341): "+skillFXHelp+"; it puts that weapon in hand")
	flag.BoolVar(&slamDemo, "slam", false, "with -screenshot -fight: a shield slam has just landed before the picture, to check the debris, dust and flash")
	flag.BoolVar(&sparDemo, "sparring", false, "with -screenshot -fight: show the Sparring HUD (wave 2 of 3, 3 clean dodges, no mode pill), to check how it looks")
	flag.StringVar(&sparScreen, "spar-screen", "", "with -screenshot -grounds: show a Sparring screen, driven by the server's events: "+sparScreenNames+"; it sets -fight")
	flag.Float64Var(&sparAt, "spar-at", -1, "with -spar-screen: seconds after the event the picture is taken (default: when the screen is settled), to check a motion")
	flag.BoolVar(&hitsDemo, "hits", false, "with -screenshot -grounds: land blows on the dummy just before the picture, to check how a hit looks")
	flag.BoolVar(&springDemo, "spring", false, "with -screenshot -face X,Z: put a spring on a pillar 2 blocks high at that column, and wait for its water to run over the ground before the picture (#388)")
	flag.Func("secrets", "with -screenshot: open, to open every hidden door of the Keep and pull every lever before the picture (#444)", func(v string) error {
		if v != "open" {
			return errors.New("the only value is open")
		}
		secretsDemo = true
		return nil
	})
	flag.BoolVar(&digDemo, "dig", false, "with -screenshot: dig a trench from the pond nearest the -face column (or the start) into its bank, and wait for the water to run in before the picture (#388)")
	modelsFlag := flag.String("models", "models", "a folder of characters made in a voxel editor; each folder inside it is one character (see docs/models.md)")
	exportTo := flag.String("export-models", "", "write the built-in characters to this folder as .vox files for a voxel editor, and exit")
	join := flag.String("join", "", "play on a server: its address, as 192.168.1.20 or name:port (default: a world of your own inside this program)")
	name := flag.String("name", "", "with -join: the name other players see, 1 to 24 letters, digits, spaces, - or _")
	password := flag.String("password", "", "with -join: the server's password, if it has one (or set "+PasswordEnv+")")
	key := flag.String("key", "", "with -join: the file that holds your player's key (default: player.key in the Emberkeep folder); it is made if it is not there")
	dataDir := flag.String(devFlag, "", "for design: play the clip files and effect settings in this folder (laid out as the source's data folder), and play them again when they are saved")
	hideDevFlag()
	windowFlag := flag.String("window", "", "with -screenshot or -bench: the size of the window, as WxH from 1024x600 to 5120x2880 (default 1280x720), to check the UI at another scale or to measure a large screen")
	mapZonesFlag := flag.String("map-zones", "", "with -screenshot and -menu map: a picture of the Map with the zones of world/zones.json in this folder, in place of the game's; never in play")
	meadowFlag := flag.String("meadow", "", "with -screenshot or -bench, and no -join: make the land with the Mossy Meadowlands on the hexagons they have in world/zones.json in this folder, for example cmd/emberkeep/testdata/meadow, and the players' hexagons with the paths and hedges proposed for them; never in play, and never in a world that is kept (#570, docs/meadow.md)")
	cragsFlag := flag.String("crags", "", "with -screenshot or -bench, and no -join: make the land with the Goblin Crags on the hexagons they have in world/zones.json in this folder, for example cmd/emberkeep/testdata/crags; never in play, and never in a world that is kept (#575, docs/crags.md)")
	amberwoodFlag := flag.String("amberwood", "", "with -screenshot or -bench, and no -join: make the land with the Whispering Amberwood on the hexagons it has in world/zones.json in this folder, for example cmd/emberkeep/testdata/amberwood with -bog and the same folder; never in play, and never in a world that is kept (#576, docs/amberwood.md)")
	oldLandFlag := flag.Bool("old-land", false, "with no -join: make the land of a world from before the Home layout, with the giant Keep in the middle; never in a world that is kept (#549, docs/world_hex_map.md)")
	homeStageFlag := flag.Uint("home-stage", 0, "with -screenshot or -bench, and no -join, -old-land, -bog, -meadow, -crags, -amberwood or -mountain: the stage of the Home Keep, 0 (the ruin) to 4 (whole) (docs/home-keep.md)")
	mountainFlag := flag.String("mountain", "", "with -screenshot or -bench, and no -join: make the land with Dragon's Mountain Keep on the hexagon it has in world/zones.json in this folder, for example cmd/emberkeep/testdata/mountain; never in play, and never in a world that is kept (#578, docs/mountain.md)")
	bogFlag := flag.String("bog", "", "with -screenshot or -bench, and no -join: make the land with the Bubbling Bog on the hexagons it has in world/zones.json in this folder, for example cmd/emberkeep/testdata/bog; never in play, and never in a world that is kept (#567, docs/bog.md)")
	uiSizeFlag := flag.String("ui-size", "", "with -screenshot: the UI size the picture is drawn at: small, auto, large or extra_large (default auto), as in Settings")
	flag.StringVar(&wildMode, "wildlife", wildOn, "the land's animals: on (the day's), off (none, to compare frame times with -bench), night (the night's at any hour: fireflies, owls, hedgehogs, frogs, deer and fish), ducks (with -screenshot: a Duck Family crossing the view) or gallery (with -screenshot: one of each in a row in front of the camera, to check their figures; gallery:fox or gallery:hedgehog shows that one in each of its poses)")
	flag.BoolVar(&lightsDemo, "lights", false, "put torches, lanterns and a lit window round the start, in this game's copy of the world only, to check their light (#400): with -hour 21 at a plot, or with -y in a cavern")
	flag.Float64Var(&fixedHour, "hour", -1, "show the land at this hour, 0 to 24, standing still, instead of the server's time of day (#400): for pictures and the frame bench, for example -hour 21 for the night or -hour 18.2 for the sunset")
	flag.BoolVar(&benchSkills, "bench-skills", false, "with -bench: stay with the player and fire the weapon skills' effects round them all the time, many at once (#415), instead of flying")
	flag.BoolVar(&benchStill, "bench-still", false, "with -bench: keep the camera where it starts (-x, -z, -face, -pitch) instead of flying, for example on a far plot looking at the Keep (#369 K4)")
	detailFlag := flag.String("detail", "", "how finely the world is drawn, whatever Settings says (#459): off, low, medium, high or ultra, for a picture or with -bench")
	flag.Float64Var(&benchLow, "bench-low", 0, "with -bench: fly this many blocks over the ground, low over the land among the animals (#387), instead of high over the hills")
	questFlags()
	sceneFlags()
	logTo := flag.String("log", "", "the file to keep a log of this run in, or none (default: "+LogEnv+", then logs/game.log in the Emberkeep folder)")
	flag.Parse()
	joinAddr, playerName, joinPassword, keyFile = *join, *name, *password, *key
	if joinPassword == "" {
		joinPassword = os.Getenv(PasswordEnv)
	}
	if joinAddr != "" {
		if _, ok := server.CleanName(playerName); !ok {
			fmt.Fprintln(os.Stderr, "emberkeep: -join needs -name: 1 to 24 letters, digits, spaces, - or _")
			os.Exit(2)
		}
	}
	mustQuestFlags(joinAddr)
	mustSceneFlags(joinAddr)
	// With no -x or -z the player stands where the server says.
	startAtWelcome = true
	flag.Visit(func(f *flag.Flag) { startAtWelcome = startAtWelcome && f.Name != "x" && f.Name != "z" })
	modelsDir = *modelsFlag
	if *dataDir != "" {
		openDevData(*dataDir)
	}
	flag.Visit(func(f *flag.Flag) { modelsDirAsked = modelsDirAsked || f.Name == "models" })
	if *exportTo != "" {
		if err := figure.Export(*exportTo, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, "emberkeep:", err)
			os.Exit(1)
		}
		return
	}
	if err := parseDetailFlag(*detailFlag); err != nil {
		fmt.Fprintln(os.Stderr, "emberkeep:", err)
		os.Exit(2)
	}
	switch *style {
	case "lit":
		startLook = lit
	case "plain":
		startLook = plain
	default:
		fmt.Fprintln(os.Stderr, "emberkeep: -look must be lit or plain")
		os.Exit(2)
	}
	if *seed > 1<<32-1 {
		fmt.Fprintln(os.Stderr, "emberkeep: -seed must fit in 32 bits")
		os.Exit(2)
	}
	if math.IsNaN(*startX) || math.IsNaN(*startZ) {
		fmt.Fprintln(os.Stderr, "emberkeep: -x and -z must be numbers")
		os.Exit(2)
	}
	if *design < 1 {
		fmt.Fprintln(os.Stderr, "emberkeep: -model must be 1 or more")
		os.Exit(2)
	}
	if !(*closeUp >= 1 && *closeUp <= 40) {
		fmt.Fprintln(os.Stderr, "emberkeep: -boom must be from 1 to 40")
		os.Exit(2)
	}
	boomLength = *closeUp
	if *windowFlag != "" {
		w, h, ok := parseWindow(*windowFlag)
		if !ok || (*screenshot == "" && *bench == 0) {
			fmt.Fprintln(os.Stderr, "emberkeep: -window needs -screenshot or -bench, and is WxH from 1024x600 to 5120x2880")
			os.Exit(2)
		}
		windowWidth, windowHeight = w, h
	}
	if *uiSizeFlag != "" {
		if _, ok := parseUISize(*uiSizeFlag); !ok || *screenshot == "" {
			fmt.Fprintln(os.Stderr, "emberkeep: -ui-size needs -screenshot, and is small, auto, large or extra_large")
			os.Exit(2)
		}
		pictureUISize = *uiSizeFlag
	}
	if *mapZonesFlag != "" {
		if err := readPictureZones(*mapZonesFlag); err != nil || *screenshot == "" {
			fmt.Fprintln(os.Stderr, "emberkeep: -map-zones needs -screenshot, and is a data folder with world/zones.json in it:", err)
			os.Exit(2)
		}
	}
	if *bogFlag != "" {
		if err := previewBog(*bogFlag, *screenshot != "" || *bench > 0, *join, *players); err != nil {
			fmt.Fprintln(os.Stderr, "emberkeep: -bog:", err)
			os.Exit(2)
		}
	}
	if *meadowFlag != "" { // after -bog: neither may lie on the other
		if err := previewMeadow(*meadowFlag, *screenshot != "" || *bench > 0, *join, *players); err != nil {
			fmt.Fprintln(os.Stderr, "emberkeep: -meadow:", err)
			os.Exit(2)
		}
	}
	if *cragsFlag != "" { // each after the last: none may lie on another
		if err := previewCrags(*cragsFlag, *screenshot != "" || *bench > 0, *join, *players); err != nil {
			fmt.Fprintln(os.Stderr, "emberkeep: -crags:", err)
			os.Exit(2)
		}
	}
	if *amberwoodFlag != "" {
		if err := previewAmberwood(*amberwoodFlag, *screenshot != "" || *bench > 0, *join, *players); err != nil {
			fmt.Fprintln(os.Stderr, "emberkeep: -amberwood:", err)
			os.Exit(2)
		}
	}
	if *mountainFlag != "" { // after them all
		if err := previewMountain(*mountainFlag, *screenshot != "" || *bench > 0, *join, *players); err != nil {
			fmt.Fprintln(os.Stderr, "emberkeep: -mountain:", err)
			os.Exit(2)
		}
	}
	if *oldLandFlag {
		if *join != "" {
			fmt.Fprintln(os.Stderr, "emberkeep: -old-land needs no -join: the server has its own land")
			os.Exit(2)
		}
		worldgen.PreviewOld(true)
	}
	if *homeStageFlag != 0 {
		if (*screenshot == "" && *bench <= 0) || *join != "" || *oldLandFlag || *bogFlag+*meadowFlag+*cragsFlag+*amberwoodFlag+*mountainFlag != "" {
			fmt.Fprintln(os.Stderr, "emberkeep: -home-stage needs -screenshot or -bench, and no -join, -old-land or flag of one zone: those have the Old layout")
			os.Exit(2)
		}
		if *homeStageFlag > worldgen.MaxKeepStage {
			fmt.Fprintln(os.Stderr, "emberkeep: -home-stage must be 0 to 4")
			os.Exit(2)
		}
		worldgen.PreviewKeepStage(uint8(*homeStageFlag))
	}
	startBesideHearth(flag.CommandLine, startX, startZ)
	chipDemo = *chips
	if b, ok := build.ParseBrush(*brushFlag); ok {
		demoBrush = b
	} else {
		fmt.Fprintln(os.Stderr, "emberkeep: -brush must be 1/8, 1/4, 1/2, 1, 2, 3, 4, 6 or 8")
		os.Exit(2)
	}
	if _, err := fmt.Sscanf(*aimFlag, "%g,%g", &demoAim[0], &demoAim[1]); err != nil || !(math.Abs(demoAim[0]) <= 1 && math.Abs(demoAim[1]) <= 1) {
		fmt.Fprintln(os.Stderr, "emberkeep: -point must be x,y, each from -1 to 1")
		os.Exit(2)
	}
	if *pointerFlag != "" {
		var at [2]float32
		if _, err := fmt.Sscanf(*pointerFlag, "%g,%g", &at[0], &at[1]); err != nil || !(at[0] >= 0 && at[1] >= 0) {
			fmt.Fprintln(os.Stderr, "emberkeep: -pointer must be x,y, in pixels")
			os.Exit(2)
		}
		freePointer = &at
	}
	showPlot = *plotFlag
	if *players < 1 || *players > worldgen.MaxPlayers {
		fmt.Fprintf(os.Stderr, "emberkeep: -players must be from 1 to %d\n", worldgen.MaxPlayers)
		os.Exit(2)
	}
	startPlayers = *players
	startArmed = *screenshot != "" || *bench != 0 || *fight
	if !math.IsNaN(startY) && !(startY >= 0 && startY < world.WorldSizeY) {
		fmt.Fprintf(os.Stderr, "emberkeep: -y must be from 0 to %d\n", world.WorldSizeY-1)
		os.Exit(2)
	}
	if *faceFlag != "" {
		var fx, fz float64
		if n, err := fmt.Sscanf(*faceFlag, "%g,%g", &fx, &fz); n != 2 || err != nil || math.IsNaN(fx) || math.IsNaN(fz) {
			fmt.Fprintln(os.Stderr, "emberkeep: -face must be x,z in blocks")
			os.Exit(2)
		}
		startFace = &[2]float64{fx, fz}
	}
	if (digDemo || springDemo) && (*screenshot == "" || joinAddr != "") || springDemo && *faceFlag == "" {
		fmt.Fprintln(os.Stderr, "emberkeep: -dig and -spring need -screenshot, on the game's own server, and -spring needs -face")
		os.Exit(2)
	}
	digFrom, digTo = [2]float64{*startX, *startZ}, [2]float64{*startX, *startZ}
	if startFace != nil {
		digFrom = *startFace
	}
	if !(*bench >= 0 && *bench <= 600) || (*bench > 0 && *screenshot != "") {
		fmt.Fprintln(os.Stderr, "emberkeep: -bench must be from 0 to 600 seconds, and not used with -screenshot")
		os.Exit(2)
	}
	benchSeconds = *bench
	var castErr error
	if castAsked, castErr = parseCast(*castFlag); castErr == nil && *castFlag != "" && *screenshot == "" && *bench == 0 {
		castErr = errors.New("-cast needs -screenshot or -bench")
	}
	if castErr != nil {
		fmt.Fprintln(os.Stderr, "emberkeep:", castErr)
		os.Exit(2)
	}
	if err := parseLootDemo(*lootDemoFlag, joinAddr); err != nil {
		fmt.Fprintln(os.Stderr, "emberkeep:", err)
		os.Exit(2)
	}
	if err := herdAsked.parse(*benchHerdFlag, *bench > 0 || *screenshot != "", joinAddr); err != nil {
		fmt.Fprintln(os.Stderr, "emberkeep:", err)
		os.Exit(2)
	}
	if err := parseStandDemo(*standDemoFlag, joinAddr); err != nil {
		fmt.Fprintln(os.Stderr, "emberkeep:", err)
		os.Exit(2)
	}
	if err := checkWildMode(wildMode); err != nil {
		fmt.Fprintln(os.Stderr, "emberkeep:", err)
		os.Exit(2)
	}
	if err := checkJoke(*jokeFlag); err != nil {
		fmt.Fprintln(os.Stderr, "emberkeep:", err)
		os.Exit(2)
	}
	if !validFixedHour(fixedHour) {
		fmt.Fprintln(os.Stderr, "emberkeep: -hour must be from 0 to 24")
		os.Exit(2)
	}
	if !(benchLow == 0 || benchLow >= 2 && benchLow <= 100) {
		fmt.Fprintln(os.Stderr, "emberkeep: -bench-low must be from 2 to 100 blocks")
		os.Exit(2)
	}
	if benchStill && (*bench == 0 || benchLow != 0 || benchSkills) {
		fmt.Fprintln(os.Stderr, "emberkeep: -bench-still needs -bench, and not -bench-low or -bench-skills")
		os.Exit(2)
	}
	if err := effectFlagsOK(*bench > 0 || *screenshot != "", *fight); err != nil {
		fmt.Fprintln(os.Stderr, "emberkeep:", err)
		os.Exit(2)
	}
	if err := partFlagsOK(*bench > 0); err != nil {
		fmt.Fprintln(os.Stderr, "emberkeep:", err)
		os.Exit(2)
	}
	if benchSkills && (*bench == 0 || benchLow != 0) {
		fmt.Fprintln(os.Stderr, "emberkeep: -bench-skills needs -bench, and not -bench-low")
		os.Exit(2)
	}
	if *shotSize != "" {
		w, h, ok := parseSize(*shotSize)
		if !ok || *screenshot == "" {
			fmt.Fprintf(os.Stderr, "emberkeep: -size needs -screenshot, and is a width and a height from %dx%d to 3840x2160, as 1920x1080\n", ui.MinWidth, ui.MinHeight)
			os.Exit(2)
		}
		windowWidth, windowHeight = int32(w), int32(h)
	}
	if _, known := pose.Motions[*strike]; (!known && *strike != "") || math.IsNaN(*orbit) || math.IsInf(*orbit, 0) {
		fmt.Fprintln(os.Stderr, "emberkeep: -pose must be a pose that -help lists, and -orbit a number")
		os.Exit(2)
	}
	// A run that only makes a picture or a measurement keeps no log,
	// unless it is told where.
	if *logTo != "" || (*screenshot == "" && *bench == 0) {
		startLog(logPath(*logTo))
	}
	held := progress.SwordShield
	if *weapon != "" {
		f, ok := familyNamed(*weapon)
		if !*fight || !ok {
			fmt.Fprintln(os.Stderr, "emberkeep: -weapon needs -fight, and is one of", weaponIDs)
			os.Exit(2)
		}
		held = f
	}
	if skillFX != "" {
		f, err := skillFXFamily(skillFX)
		if err != nil || !*fight || *screenshot == "" {
			fmt.Fprintf(os.Stderr, "emberkeep: -skill-fx needs -screenshot -fight, and is one of %s\n", skillFXHelp)
			os.Exit(2)
		}
		held = f
	}
	if allWeapons < 0 || allWeapons > progress.MaxLevel || allWeapons > 0 && joinAddr != "" {
		fmt.Fprintf(os.Stderr, "emberkeep: -all-weapons is a level from 1 to %d, playing alone\n", progress.MaxLevel)
		os.Exit(2)
	}
	if held >= progress.Basics && allWeapons == 0 {
		allWeapons = progress.MaxLevel // no quest gives it yet (#469)
	}
	if *aim != 0 && (!*fight || *aim < 1 || *aim > len(combat.SwordAndShield.Skills)) {
		fmt.Fprintf(os.Stderr, "emberkeep: -aim needs -fight, and is from 1 to %d\n", len(combat.SwordAndShield.Skills))
		os.Exit(2)
	}
	if f, ok := sceneWeapon(); ok {
		*fight, held = true, f
	}
	err := run(uint32(*seed), *screenshot, *startX, *startZ, *third, *demo, *strike, *orbit, *design-1, *fight, *aim, held)
	if err != nil {
		glog.Printf("stopped with an error: %v", err)
		glog.Close()
		fmt.Fprintln(os.Stderr, "emberkeep:", err)
		os.Exit(exitCode(err))
	}
	glog.Printf("stopped")
	glog.Close()
}

// outside is an error that is not the game's own: a server that could not
// be joined, or was lost. The game worked.
type outside struct{ error }

func (o outside) Unwrap() error { return o.error }

// exitCode gives the code the game ends with for an error. A launcher
// tells a game that cannot start from one that a server turned away.
func exitCode(err error) int {
	if errors.As(err, new(outside)) {
		return client.ExitOutside
	}
	return 1
}

// game is the player and the camera that shows what they see.
type game struct {
	valley *world.World
	land   worldgen.Land // which hexagons exist, and whose they are
	player physics.Player
	vitals vitals         // the player's own health, as the HUD shows it
	impact impact.Felt    // the hit-stop and shake of the player's own hits
	laid   shapeGrounds   // the ground under each shape that shows (#506, onground.go)
	thrown impact.Effects // the debris, dust and flashes the player's hits throw up
	regrow carving.Regrow // the carved ground growing back (#203)
	drawn  look           // the look the world is drawn in
	loot   lootSeen       // the loot on the ground (loot_drops.go, #604)
	charms charmsSeen     // what keepsakes do (charms.go, #466)
	echoes echoesSeen     // the Echoes (echoes.go, #486)
	pings  pingsSeen      // the party's signs (pings.go, #609)
	glows  impact.Glows   // the flashes of light of big hits, shining on the land and the figures
	found  codex.Found    // the Codex entries the player has found
	kept   codexKept      // what the server keeps of the Codex (#483)
	stats  stats          // what the player has done, this game
	menu   gameMenu       // the game menu Esc opens
	panel  playPanel      // the playtest panel (playpanel.go, #624)
	folk   []castSpot     // those who talk whom this keeper sees (cast.go): the quests fill it
	// crossFolk are those of them who are a creature now (quest_foe.go).
	crossFolk []castSpot
	blow      int // the skill of the player's last blow: 0 the swing
	// step is the combo step of the last basic attack (#235, #243): 0
	// slash down, 1 slash up, 2 the shield finisher. chain is the press of
	// the attack button kept for the next blow, and moveWas the movement
	// keys of the last frame, for the late-recovery move cancel.
	step    int
	chain   combat.Chain
	moveWas [2]float64
	// blowHit is when the blow going hits, in seconds on its clip's clock,
	// stepAt where that clock was as it began (a later step of the combo
	// begins on the combo's clock, #243), and blowShape the ground it
	// hits: the skill's, the slash's, or the finisher's.
	blowHit, stepAt float64
	// blowSpent is when the blow going has done something, on the same
	// clock: given up from then on, it has cost its wait.
	blowSpent float64
	blowShape *pose.Action
	// stepping is the forward step of the blow going, made in the ticks
	// (#235), and blowYaw the way that blow faces: the yaw sent with it,
	// the way it steps and the way what it lands is shown.
	stepping combat.Step
	blowYaw  float64
	// strikes counts the blows the player has started, and blowSeed is
	// the seed of the last: it scatters what the blow throws up, and is
	// sent with it so other games throw the same (#204). dodges counts
	// the dodge rolls, for the seeds of their puffs.
	strikes, blowSeed, dodges uint32
	// trail is the trail of the player's own swing.
	trail  impact.Trail
	cam    flycam.Camera // the view; when walking it sits at the player's eye
	flying bool          // the free camera instead of the player's body

	// settings are the player's choices, kept in the file keepAt between
	// games. keepAt is "" for a picture or a measurement: nothing is saved.
	settings settings
	keepAt   string

	third bool // on foot: look from behind the player, not through their eyes

	clock    physics.Clock
	from, to [3]float64 // the eye before and after the latest tick
	eye      [3]float64 // the eye as drawn this frame, between those two
	facing   float32    // the heading: the way the W key goes
	// bodyAim is the way the body should look. In third person that is the
	// way it is running, which need not be the heading: the character turns
	// and runs, it does not step backwards or sideways.
	bodyAim float64
	// turned is the way the body is drawn facing. It follows bodyAim over a
	// moment, so the character turns and does not snap round.
	turned float64
	// aiml is the aim of fighting mode in third person (aim.go, #235).
	aiml aimState
	// accel is the body's strongest change of speed over the ground in a
	// tick of the last frame that had any, in blocks a second per second,
	// along the world's x and z: the grounded leans follow it (#235).
	accel [2]float64
	anim  pose.Animator
	sun   float32 // how much of the sun reaches the character, smoothed
	model int     // which of the character designs is shown

	// hand is first person's empty hand in Build Mode (#280): an animator
	// of its own that stands still, so only the swing moves it. pops are
	// the placed blocks popping in, and builds counts the breaks, for the
	// seeds of their bits.
	hand   pose.Animator
	pops   buildfx.Pops
	builds uint32

	mode    mode           // what the hands are for: building or fighting
	fight   combat.Fighter // the weapon, the skill that is aimed, and the waits
	said    string         // a line for the player, and how long it still shows
	saidFor float64
	things  map[int]*seen // what the server has said is in the world besides players
	// dungeon is the dungeon run the player is in, or nil; props are the
	// dungeon's panes, lanterns, mushrooms, chests and flowers; deeds the
	// dungeons the keeper has cleared and the challenges done (#324).
	dungeon *delving
	// ward is the Keep's ward the keeper stands in, or nil, and
	// wardBanners its banners showing (wards.go, #443).
	ward        *wardShown
	wardBanners []dungeonBanner
	// keepRose says that the Home Keep has a new stage nobody told the
	// player of yet (tellKeepRose, #549).
	keepRose bool
	props    map[int]proto.Prop
	deeds    dungeon.Deeds
	// secrets are the Keep's secrets and the keeper's own finds (#444).
	secrets secretsTold
	// keepLoot is the Keep's chests and the keeper's bounties (#451).
	keepLoot  keepLootTold
	quests    questTold     // the quests and their screens (#464, quest_*.go)
	waypoint  waypoint      // the keeper's own pin on the Map (waypoint.go, #633)
	rack      rackTold      // the first weapon, asked for (rack.go, #609)
	waystones waystonesTold // which are lit, and the swirls (waystones.go, #633)
	warp      partyWarp     // the way to a party far away (partywarp.go, #609)
	heroic    heroicTold    // which banners are on, and the best times (heroic.go, #635)
	jokes     pipJokes      // Pip's jokes (pip_jokes.go)
	marks     marks         // the moments the player marked (marks.go, #622)
	slow      slowWatch     // the moments the game was slow (slow.go)
	// wardWaitFrom is when a -ward-wait picture started waiting for a
	// ward (wardWaitOver).
	wardWaitFrom float64
	// questPictureFrom is the same for a picture of -quest (questSceneComes).
	questPictureFrom float64
	questViewFrom    float64 // and since when one stands at its -quest-view (quest_view.go)
	// party is the keeper's party, as the server last said; partyNote
	// the party page's last word from it; friends the friends' health in
	// the run (party.go, #326).
	party     proto.Party
	partyNote partyNote
	friends   map[int]friendHealth
	// sclock is the one offset from the server's clock (protocol 4), for
	// the creatures and the Sparring screens alike (#185), fed by every
	// stamped event; warnings the ground telegraphs of creatures' attacks;
	// and wall this game's clock in seconds: nil for wallClock, set by a
	// test or held still by -spar-screen.
	sclock serverClock
	// ownServer says the server runs in this program, and heardAt when the
	// game last took what it said. It counts at most server.MaxTick of a
	// wait between the two (hear).
	ownServer bool
	heardAt   float64
	day       daytime.Clock // the time of day on the land, as the server said (daylight.go, #400)
	warnings  []warning
	// What the Acorn Slingers have out, and the bits of it (slinger_tricks.go).
	weak         []glow.Halo // the light on the weak spots of staggered creatures (stagger.go)
	trickThings  []trickThing
	trickBits    []trickBit
	trickFlashes []trickFlash
	wall         func() float64
	at           travel  // which world the player is in, and the way to another
	coming       arrival // the fade from black on coming into a world
	// entered counts the worlds the player has come into, so the small
	// map starts again in each.
	entered int

	slot int // the chosen hotbar slot
	// onSlot is 1 + the slot of the bar in use the free pointer was on when
	// the last press began, or 0 for none. A click there picks the slot (or
	// aims its skill) and does nothing in the world. See issue #81.
	onSlot int
	// refused is a press of a waiting skill being shown. See issue #83.
	refused refusal
	// spar is the Sparring run the player is in, as the server tells of
	// it, or nil outside one. sparUI is what outlives a run: the clock and
	// the Sparring screen that is open.
	spar   *sparring
	duel   duelSeen // the duel in the ring (#635, duel.go)
	sparUI sparUI
	brush  int // the brush: its size in small cubes on each side (build.Brushes)
	// bar is the build bar's 8 slots, as the server keeps them (#311,
	// buildbar.go), and barSeq the Seq of the last SetBar sent.
	bar    [proto.BarSlots]proto.BarSlot
	barSeq int
	// progress is the keeper's Season 1 progress as the server last told
	// it (#322, protocol 12): levels, XP and picks.
	progress proto.Progress
	// blowPoint is where the player's placed skill under way lands
	// (#321), as told to the server.
	blowPoint [3]float64
	// draw is the Bow's draw under way (#341, draw.go), and drawnMS how
	// long it was drawn, as the Strike that looses it is told.
	draw    drawing
	fulls   int           // full draws so far: each glints once (bow_draw, #355)
	cast    *combat.Skill // the skill whose cast bar shows (#342)
	drawnMS int
	// turns is a Spinning Top under way, and bowReady until when the next
	// arrow needs no draw (steeltwists.go, #481).
	turns    turning
	bowReady float64
	slammed  float64 // the server time second slams were looked for last (twistlight.go)
	// levels is the +XP ticks and level-up banners (levels.go, #322).
	levels levels
	// The level-up moment (#367 part 4, grind.go): the bursts of gold
	// light showing, how many have started, and the last sound cue.
	bursts  []burst
	burstN  int
	lastCue soundCue
	snd     *director // what is heard; nil in a picture, a bench and a test (audio_director.go)
	// gear is the keeper's gear as the server last told it, the answer
	// to the last gear request, and the loot toasts (gear.go, #323).
	gear gearTold
	// flights and spots are the arrows, bolts and placed shapes the
	// server told of (spots.go, #321). blowSpots are the short-lived
	// previews belonging to a blow: Meteor's target through its cast and
	// an around hit's flash (#371).
	flights   map[int]*flight
	spots     []proto.Spot
	blowSpots []blowSpot
	parts     partsSeen // the shared skill parts (parts.go, #480)
	giant     giantSeen // the party's lantern and the Old Keeper (giant.go, #485)
	// guards and wards are each keeper's raised shield and ward, by
	// their number, as the server told them (states.go, #371 S3).
	guards   map[int]guardSeen
	pins     map[int]pinSeen // the enemies Snare Arrows hold, by thing (#371 S5)
	wards    map[int]wardSeen
	hitBurns map[int]burnFeel // a shot's later burn, by the thing it hit (#356)
	// blueprints are the player's saved builds, by slot, as the server
	// said; chosenPlan is the slot the workshop's toolbar saves to and
	// loads, and turn the quarter turns of a copy being placed.
	blueprints     [build.Slots]*build.Shape
	blueprintNames [build.Slots]string
	// myBlocks are every player's own painted blocks (#297), and
	// changedBlocks those whose tiles the scene paints again
	// (myblocks.go).
	myBlocks         map[world.BlockID]myblock.Block
	myPage           myPage // the Guide's My Blocks page (painter.go)
	changedBlocks    []world.BlockID
	chosenPlan, turn int
	mirror           bool // the copy in hand is flipped (build.Copy)
	left             leftHold
	// Small things and paint (smallthings.go, paint.go): how the thing in
	// hand is turned and moved, the pop of the last one placed, whether N
	// is held, the world as last aimed at (aimWorld), and how many small
	// things the plot has, counted again when the world changed.
	small       smallHold
	smallPop    smallPop
	paint       bool
	aimed       *world.World
	counted     bool
	smallOnPlot int
	shop        shop     // the workshop menu's blueprints
	library     library  // the Build Library (library.go, #311)
	offer       barOffer // "Put on bar" after a toolbar save (pick.go)
	tools       toolbar  // the workshop's toolbar (toolbar.go)
	// The toolbar's box tools (boxtools.go): the box being chosen, whether
	// clicks choose it, the player's copy of a box and whether it is being
	// pasted, and how many of the room's layers are shown (0 for all).
	sel                selection
	selecting, pasting bool
	clipboard          *build.Shape
	slice              int
	// Placing copies (placing.go): how far the nudge keys have moved the
	// copy.
	nudge [3]int
	guide guide // the Game Guide's state (guide.go)
	// rpg is the Character, Inventory or Talents & Abilities menu open
	// (rpg.go, #337), and gearNew says gear was found and Inventory has
	// not been opened since: its button has a gold dot.
	rpg rpgView
	// lootPane is the keeper's ten slots, making and salvage (lootpane.go,
	// #604).
	lootPane lootPane
	stands   gameStands // the gear on armour stands (stands.go, #604)
	gearNew  bool
	// hearthNext: Visit Hearth on Dungeon Clear opens the Hearth once the
	// keeper is home (#338).
	hearthNext bool
	// hudPress keeps a menu show-only until the release of a click
	// that started before it opened has passed.
	hudPress bool
	target   target // what the player is aiming at
	// skillKey is the skill key held since it aimed its skill: letting it
	// go after a hold fires the skill (fight.go, #284).
	skillKey skillKey
	// The shapes the later weapons share (#469, weaponplay.go): the skill
	// held, whether the blow is a skill's second press and where its first
	// began, and when the last blow of a weapon's own combo ends.
	held1     holding
	second    bool
	pressFrom [3]float64
	comboEnds float64
	// hold repeats a held button's edits in build mode, for the left and
	// right buttons (buildinput.go).
	hold [2]holdRepeat
	// clicks says which of the left and right buttons went down since the
	// last frame, also when one came up again before the frame was drawn.
	clicks [2]bool
	// changingMode is set until both mouse buttons have been released after
	// a mode change, so one press cannot act in both modes.
	changingMode bool
	chip         bool // C is held: the left button knocks pieces off and does not break whole blocks

	// The line of the last aim: from the camera, through the reticule or
	// the cursor.
	rayFrom, rayDir [3]float64

	link   client.Link    // the line to the server; nil in a test
	others map[int]*other // the other players, by number

	// tips is where each keeper's weapon ends, for their gathers (#479).
	tips map[int][3]float64

	// What the server was last told of this player, and how long ago.
	reported     [3]float64
	reportedYaw  float64
	reportedAim  float64
	reportedRise float64 // how far up the reticle is (#505)
	sinceReport  float64
}

// target is the block being aimed at, and the empty cell in front of it.
type target struct {
	hit, before [3]int
	ok          bool // the block is within reach
	// far: a block is aimed at, a little out of reach. Its preview shows the
	// edit would be refused, and nothing is edited.
	far  bool
	face build.Face // the face of the block aimed at, and where on it
	// With the Tiny brush, the small cube aimed at and the one just before
	// it, where a place puts a new one. hit and before are their blocks.
	tiny         bool
	piece, ahead build.Piece
	// With a small thing in hand, the world's voxel just outside the side
	// aimed at (lookSmall).
	voxel [3]int
}

// aimed reports whether a block is aimed at, in reach or a little out of it.
func (t target) aimed() bool { return t.ok || t.far }

// newGame stands the player on the ground at the column (x, z), or the
// nearest one inside the world, facing the lake and the peak beyond it.
// home returns where the first player of a land starts: on the road at
// their own hearth, on the side towards the heart.
func home(l worldgen.Land) (x, z float64) {
	g := l.Grid()
	x, z = g.Centre(l.Layout.Place(1))
	hx, hz := g.Centre(hexgrid.Hex{})
	d := math.Hypot(hx-x, hz-z)
	return x + (hx-x)/d*9, z + (hz-z)/d*9
}

// startBesideHearth puts what was not given of -x and -z beside the hearth of
// the land the game makes. Their defaults are of a new world's land, read
// before -old-land or the preview of a zone chose another.
func startBesideHearth(flags *flag.FlagSet, x, z *float64) {
	given := map[string]bool{}
	flags.Visit(func(f *flag.Flag) { given[f.Name] = true })
	hx, hz := home(worldgen.Fresh(0, 1))
	if !given["x"] {
		*x = hx
	}
	if !given["z"] {
		*z = hz
	}
}

// me is the number of the player at this computer, as the server's welcome
// gave it.
var me = 1

// startInGrounds is the -grounds flag: go to the training grounds as soon
// as the land is drawn.
var startInGrounds bool

// startInDungeon is the -dungeon flag: start a run of this dungeon as soon
// as the land is drawn (#324).
var startInDungeon string

// startInArena is the -arena flag: a dungeon run starts in its last room
// (#325). The game's own server opens the end dungeon for -dungeon
// elementals_garden.
var startInArena bool

// startInWorkshop is the -workshop flag: go to the player's workshop as
// soon as the land is drawn.
var startInWorkshop bool

// may says which blocks this player may change: on the land, their own;
// in their workshop, the room to build.
func (g *game) may(x, y, z int) bool {
	if g.at.realm == proto.Workshop {
		return workshop.Inside(x, y, z)
	}
	return g.at.realm == proto.Land && g.land.MayEdit(me, x, y, z)
}

// open says whether the whole player's footprint fits on open land.
// Only the land has land that is closed.
func (g *game) open(x, z float64) bool {
	return g.at.realm != proto.Land || g.land.FitsOpen(x, z, physics.HalfWidth)
}

func newGame(land worldgen.Land, valley *world.World, x, z float64) *game {
	g := &game{valley: valley, land: land, brush: build.DefaultBrush, sun: 1, bar: proto.DefaultBar()}
	g.vitals = vitals{health: playerMost, most: playerMost}
	g.fight.Hold(combat.SwordAndShield)
	g.meet(codex.HoldWeapon, weaponCodex[combat.SwordAndShield])
	g.meet(codex.EnterPlace, placeCodex[proto.Land]) // every game starts on the land
	g.player = physics.Spawn(valley, x, z)
	if !math.IsNaN(startY) {
		g.player.Pos[1] = startY
		g.player.Free(valley)
	}
	g.from = eye(&g.player)
	g.to, g.eye = g.from, g.from
	g.cam = flycam.Camera{X: float32(g.to[0]), Y: float32(g.to[1]), Z: float32(g.to[2])}
	// Look along the road, towards the heart.
	g.cam.LookAt(world.WorldSizeX/2, float32(g.to[1])-4, world.WorldSizeZ/2)
	if startFace != nil {
		g.cam.LookAt(float32(startFace[0]), float32(g.to[1])-2, float32(startFace[1]))
	}
	if startPitch != 0 {
		g.cam.Pitch = 0
		g.cam.Look(0, float32(startPitch*math.Pi/180))
	}
	g.facing, g.turned, g.bodyAim = g.cam.Yaw, float64(g.cam.Yaw), float64(g.cam.Yaw)
	g.thrown.Lay = g.layRound
	g.thrown.Surface = g.surface // a slam's crack ring lies in its crater
	return g
}

func eye(p *physics.Player) [3]float64 {
	x, y, z := p.Eye()
	return [3]float64{x, y, z}
}

// toggleFlying switches between the player's body and the free camera. The
// camera starts at the eye. The body comes back at the camera, or at the
// nearest place to it where a body fits.
func (g *game) toggleFlying() {
	if g.at.realm == proto.Dungeon && !g.flying {
		return // a dungeon is walked through, room by room
	}
	if g.flying && !g.open(float64(g.cam.X), float64(g.cam.Z)) {
		return // the body may not come down on land that is closed
	}
	g.flying = !g.flying
	if g.flying {
		return
	}
	g.player = physics.Player{Pos: [3]float64{float64(g.cam.X), float64(g.cam.Y) - physics.EyeHeight, float64(g.cam.Z)}}
	g.player.Free(g.valley)
	g.from = eye(&g.player)
	g.to, g.eye = g.from, g.from
	g.clock = physics.Clock{}
	g.facing, g.turned, g.bodyAim = g.cam.Yaw, float64(g.cam.Yaw), float64(g.cam.Yaw)
}

// changeLand adopts a new layout after it has rewritten the world. Ground
// raised by a new road may otherwise be left inside the player's body.
func (g *game) changeLand(next worldgen.Land) {
	g.land = next
	if g.flying {
		return
	}
	g.player.Free(g.valley)
	g.from = eye(&g.player)
	g.to, g.eye = g.from, g.from
	g.clock = physics.Clock{}
}

// keepRises takes up the Home Keep's next stage (#549). Its chunks came first,
// so on the land a player whose place a new wall took is made free at once,
// also when the server saw them a step beside it.
func (g *game) keepRises(stage int) {
	if g.land.Layout != hexgrid.Home || stage > worldgen.MaxKeepStage {
		return
	}
	next := g.land
	g.keepRose = g.keepRose || stage > int(next.KeepStage)
	next.KeepStage = uint8(stage)
	if g.at.realm != proto.Land {
		g.land = next
		return
	}
	g.changeLand(next)
}

// toggleThird switches between first person and third person. The character
// turns to face the way the camera looks.
func (g *game) toggleThird() {
	g.third = !g.third
	g.facing, g.turned, g.bodyAim = g.cam.Yaw, float64(g.cam.Yaw), float64(g.cam.Yaw)
}

// aim puts the camera where this frame is seen from. On foot that is the
// eye, or in third person a point above and behind it on the line of sight,
// as far as the boom reaches before something solid is in the way.
func (g *game) aim() {
	if g.flying {
		return
	}
	at := g.eye
	if g.third {
		fx, fy, fz := g.cam.Forward()
		back := [3]float64{-float64(fx), -float64(fy), -float64(fz)}
		at[1] += view.Reach(g.valley, at, [3]float64{0, 1, 0}, boomLift)
		reach := view.Reach(g.valley, at, back, boomLength)
		at = [3]float64{at[0] + back[0]*reach, at[1] + back[1]*reach, at[2] + back[2]*reach}
	}
	if !g.third {
		at[1] -= g.downDrop() // the view sits down with the body
	}
	g.cam.X, g.cam.Y, g.cam.Z = float32(at[0]), float32(at[1]), float32(at[2])
}

// viewmodel returns the player's own arms to draw in first person, seen
// from a camera, or nil. In fighting mode they are both arms with the
// weapon and the shield (#124); in Build Mode the empty right hand alone,
// which swings on each place and break (#280).
func (g *game) viewmodel(cam flycam.Camera) *figure.FirstPerson {
	if g.flying || g.third {
		return nil
	}
	if !g.weaponOut() {
		return g.buildHand(cam) // the empty hand (#280)
	}
	own := g.ownModel()
	main, off := arms(own, g.inHand())
	// Reduced motion: a smaller travel, no sway, a smaller bob (#124, 3.5).
	reduced := g.settings.ReducedMotion
	view := viewmodel.Tuned()
	p, moved := g.anim.FirstPerson()
	if reduced {
		p, moved = g.anim.FirstPersonTravel(view.Motion.ReducedTravel)
	}
	made, later := carried(g.inHand(), g.ownLevel(g.inHand()), &g.anim) // #469
	if later {
		main, off = made.main, made.off
	}
	main, off = inHands(own, main, off)
	return &figure.FirstPerson{
		Worn:  made.worn,
		Prop:  made.prop,
		Model: own,
		Pose:  p,
		Sun:   g.sun,
		Main:  main,
		Off:   off,
		Eye:   [3]float64{float64(cam.X), float64(cam.Y), float64(cam.Z)},
		Yaw:   float64(cam.Yaw),
		Pitch: float64(cam.Pitch),
		View:  view.Placed(moved, g.anim.Gait(), reduced),
	}
}

// figure returns the character to draw, or nil when the view is through the
// character's own eyes.
func (g *game) figure() *figure.Figure {
	if !g.flying && !g.third {
		return nil
	}
	return g.ownBody()
}

// ownBody returns the character's body as it is now, seen or not: the
// swing's blade tip is read from it. nil with no characters loaded.
func (g *game) ownBody() *figure.Figure {
	if g.model < 0 || g.model >= len(models) {
		return nil
	}
	feet := g.eye[1] - physics.EyeHeight
	model := g.ownModel()
	main, off := held(model, g.weaponOut() && !g.echoing(me), g.inHand())
	var made weaponMade
	if m, own := carried(g.inHand(), g.ownLevel(g.inHand()), &g.anim); own && (main != nil || off != nil) {
		made, main, off = m, m.main, m.off // #469
	}
	main, off = inHands(model, main, off)
	cape, lift := g.capeOf(me, math.Hypot(g.player.Vel[0], g.player.Vel[2])) // quest_cape.go
	return &figure.Figure{
		Cape: cape, CapeLift: lift,
		Worn:  made.worn,
		Prop:  made.prop,
		Model: model,
		X:     float32(g.eye[0]),
		Y:     float32(feet),
		Z:     float32(g.eye[2]),
		Yaw:   float32(g.turned),
		Pose:  g.ownPose(g.anim.Pose()),
		Sun:   g.sun,
		Main:  main,
		Off:   off,
	}
}

// sunFollow is how fast the light on the character follows it into and out
// of shadow, as a share of the difference each second.
const sunFollow = 6

// lightFigure works out how much of the sun reaches the character: the
// share of three points up the body that the land does not shade. It
// changes smoothly, so that walking under a tree does not flick the light.
func (g *game) lightFigure(dt float32) {
	feet := g.eye[1] - physics.EyeHeight
	var share float32
	for _, up := range [3]float64{0.5, 1.5, 2.6} {
		share += mesh.SunAt(g.valley, g.eye[0], feet+up, g.eye[2]) / 3
	}
	g.sun += (share - g.sun) * min(1, sunFollow*dt)
}

// wantsMouse reports whether the cursor should be hidden and the mouse turn
// the view: not while Left Alt is held (freeing the pointer, to click the
// bar), not when -pointer started the game with it free (toggled false),
// and never with a menu open. Build mode (#280) and fighting mode (#284)
// aim from the middle of the screen in third person too, so the mouse is
// captured there as in first person.
func (g *game) wantsMouse(toggled, altHeld bool) bool {
	if g.inMenu() {
		return false // a menu is used with the pointer
	}
	return toggled && !altHeld
}

// controlHelp is the first line of the debug help for the current view.
func (g *game) controlHelp() string {
	if g.questModal() {
		return "Space go on   M tell me more   1-6 answer   Esc skip"
	}
	if g.flying {
		return "WASD fly   Space/Shift up/down   Ctrl fast   Z walk   Hold Alt free the mouse   Tab guide   F9 mark   Esc menu"
	}
	if g.third {
		if g.mode == building {
			return "Mouse turn   Left break   Right place   Hold C chip   WASD walk   Space jump   Ctrl sprint   Shift roll   V first person   F use   Z fly   Hold Alt free the mouse   Tab guide   F9 mark   Esc menu"
		}
		return "Mouse turn   Left attack   1-4 aim a skill   Right or Esc cancel it   WASD walk   Space jump   Ctrl sprint   Shift roll   V first person   F use   Z fly   Hold Alt free the mouse   Tab guide   F9 mark   Esc menu"
	}
	return "WASD walk   Space jump or swim up   Ctrl sprint   Shift roll   V third person   F use   Z fly   Hold Alt free the mouse   Tab guide   M map   F9 mark   Esc menu"
}

// controls reads the third-person steering for this frame. captured says
// the mouse turns the view.
func (g *game) controls(captured bool) view.Steering {
	c := view.Controls{
		Forward: float64(axis(rl.KeyW, rl.KeyS)),
		Turn:    float64(axis(rl.KeyD, rl.KeyA)),
		Strafe:  float64(axis(rl.KeyE, rl.KeyQ)),
	}
	return view.Steer(lockedSteering(c, captured))
}

// lockedSteering gives the controls as third person reads them in both
// modes: build mode since #280, fighting mode since #284. The buttons
// break and place, or attack and cancel, so they steer nothing. While the
// mouse is captured it turns the character and the camera together: the
// character faces where the player aims, and A and D step to the side.
// With the mouse free, A and D turn.
func lockedSteering(c view.Controls, captured bool) view.Controls {
	c.LeftButton, c.RightButton = false, captured
	return c
}

// axis is 1 while the positive key is held, -1 for the negative key, and 0
// for both or neither.
func axis(positive, negative int32) float32 {
	var v float32
	if rl.IsKeyDown(positive) {
		v++
	}
	if rl.IsKeyDown(negative) {
		v--
	}
	return v
}

// update applies one frame of keyboard and mouse input. captured says the
// cursor is hidden and the mouse turns the view; wasCaptured says it was
// already hidden last frame, before any cursor lock recentered it.
func (g *game) update(captured, wasCaptured bool, dt float32) {
	// Refusal feedback is UI time: it keeps going even when flying returns
	// before the body's animation below.
	g.refused.pass(float64(dt))
	g.sparPass(float64(dt))
	// Work is paused while the land loads, but a button released during that
	// pause must still end the hold-off created by a mode change.
	g.modeButtons(rl.IsMouseButtonDown(rl.MouseButtonLeft), rl.IsMouseButtonDown(rl.MouseButtonRight))
	if captured {
		d := rl.GetMouseDelta()
		d.X, d.Y = view.MouseDelta(wasCaptured, d.X, d.Y)
		g.cam.Look(d.X*mouseSpeed, -d.Y*mouseSpeed)
	}
	forward, right := axis(rl.KeyW, rl.KeyS), axis(rl.KeyD, rl.KeyA)
	fast := rl.IsKeyDown(rl.KeyLeftControl)

	if g.flying {
		g.anim.Advance(pose.Input{Ground: true, Facing: g.turned}, float64(dt)) // the body stands where it was left
		g.thrown.Pass(float64(dt))
		step := flySpeed * dt
		if fast {
			step *= fastMultiplier
		}
		up := axis(rl.KeySpace, rl.KeyLeftShift)
		if g.quests.spaceKept {
			up = min(up, 0) // it is still down from a talk
		}
		g.cam.Move(forward*step, right*step, up*step)
		return
	}

	if g.third {
		st := g.controls(captured)
		forward, right = float32(st.Forward), float32(st.Right)
		// The mouse, while it is captured, and the turn keys, while it is
		// free, turn the character and the camera together (#280, #284):
		// the camera stays straight behind the character.
		g.cam.Look(float32(st.KeyTurn)*keyTurnSpeed*dt, 0)
		g.aimFromCamera() // the aim is the camera's way (#284)
	}
	g.moveCancel([2]float64{float64(forward), float64(right)})
	turnedBy := g.cam.Yaw - g.facing
	g.facing = g.cam.Yaw

	// The body moves in fixed ticks. The view is drawn part of the way
	// between the last two, so it is smooth at any frame rate.
	in := physics.Input{
		Forward: float64(forward),
		Right:   float64(right),
		Yaw:     float64(g.facing),
		Jump:    g.spaceDown() && !g.quietStep(), // quest_table.go
		Sprint:  fast,
		Roll:    rl.IsKeyDown(rl.KeyLeftShift),
	}
	if g.third {
		was := g.bodyAim
		in.Forward, in.Right, in.Yaw, g.bodyAim = view.Travel(in.Forward, in.Right, in.Yaw, g.bodyAim, turnedBy != 0)
		// In fighting mode the aim steers the standing body (#235).
		g.steer(was, in.Forward != 0, float64(dt))
		if in.Forward == 0 {
			in.Yaw = g.bodyAim // a standing dodge roll goes the way the body looks
		}
	} else {
		g.bodyAim = float64(g.facing)
	}
	in.AttackShare = g.walkShare()
	in.Haste = g.haste() // a friend's skill makes the walk faster (#480)
	in = g.weaponMoves(g.sureFeet(in))
	in = g.held(in)
	g.move(in, float64(dt))
	g.animate(float64(dt))
}

// move runs the body's fixed ticks for a frame of dt seconds, places the
// eye between the last two, and keeps the change of speed over them for
// the grounded leans (#235).
func (g *game) move(in physics.Input, dt float64) {
	ticks, into := g.clock.Advance(dt)
	for i := 0; i < ticks; i++ {
		vel := g.player.Vel
		g.tick(in)
		// The strongest change of a tick: the leans do not depend on how
		// many ticks a frame holds.
		a := [2]float64{(g.player.Vel[0] - vel[0]) / physics.Tick, (g.player.Vel[2] - vel[2]) / physics.Tick}
		if i == 0 || math.Hypot(a[0], a[1]) > math.Hypot(g.accel[0], g.accel[1]) {
			g.accel = a
		}
	}
	for a := range g.eye {
		g.eye[a] = g.from[a] + (g.to[a]-g.from[a])*into
	}
}

// tick moves the body one tick, and counts the rolls and the walking.
func (g *game) tick(in physics.Input) {
	g.from = g.to
	before, rolling := g.player.Pos, g.player.Rolling() > 0
	blowHops := false
	if g.stepping.On() {
		in.Hop = g.stepping.Hop() // a move that goes up (#480)
		blowHops = in.Hop > 0
		in.Push[0], in.Push[1] = g.stepping.Advance(physics.Tick)
		in.PushDrop = fluidity.Tuned().Step.MaxDropBlocks
	}
	in.Solids = g.solids() // the raised things a skill put up (#480)
	in = g.overWay(in)     // washing that bounces, and a roof to slide (quest_roofs.go)
	// A landing between reports may last only one tick before the next jump or roll.
	rollReady := in.Roll && g.player.RollWait()*physics.RollGap <= physics.Tick
	if g.player.OnGround && !rolling && (in.Jump || rollReady) && before != g.reported {
		g.report(reportEvery)
	}
	jumps := g.player.OnGround && (in.Jump || in.Hop > 0) && !blowHops
	g.player.Step(g.valley, in)
	g.player.Confine(g.valley, before, g.open)
	g.to = eye(&g.player)
	if jumps && !g.player.OnGround && g.player.Vel[1] > 0 {
		g.tell(proto.Motion{What: proto.MotionJump}) // a quest counts them (#473)
	}
	if !rolling && g.player.Rolling() > 0 {
		g.stats.rolls++
		g.dodged(true)
		g.tell(proto.Motion{What: proto.MotionRoll}) // its middle is untouchable (#635)
		g.rollCancels()
	} else if rolling && g.player.Rolling() == 0 {
		g.dodged(false)
	}
	if g.player.OnGround && !g.player.Swimming {
		g.stats.walk(before, g.player.Pos)
	}
}

// settleTime is how long settleBody lets the body stand: past the
// stance's crossfade (Ready's blend_ms, 150 ms).
const settleTime = 0.5

// settleBody lets the body stand for settleTime before a screenshot, so
// it shows the stance of its mode as it does in play: the first-person
// Ready hold of the weapon in hand and the third-person carry. The game
// moves the body only in play, so a picture taken as the land finishes
// loading showed it as it was at the start: not yet on the ground, with
// no stance, its first-person arms hanging and only the weapon's tip in
// view (#356).
func (g *game) settleBody() {
	for t := 0.0; t < settleTime; t += physics.Tick {
		g.tick(physics.Input{}) // it stands on the ground, not in the air
		g.animate(physics.Tick)
	}
	g.eye = g.to
}

// strike puts the character in a named pose and turns the camera round it,
// for a screenshot.
func (g *game) strike(name string, orbit float64) {
	if name == "" {
		name = "stand"
	}
	g.anim.Strike(pose.Motions[name])
	g.cam.Look(float32(orbit*math.Pi/180), 0)
}

// gearSetKey puts on the next of the built-in sets, for looking at them.
const gearSetKey = rl.KeyF6

// wear changes the character's gear to one of the sets, for looking at them.
// There are no items yet.
func (g *game) wear(set int) {
	if len(models) == 0 {
		return
	}
	g.model = ((set % len(models)) + len(models)) % len(models)
	g.anim.Body = models[g.model].Body
}

// turnRate is how fast the drawn body turns to the way it walks, per second.
const turnRate = 20.0

// animate moves the character's animation on by dt seconds from what the
// body is doing now.
func (g *game) animate(dt float64) {
	g.fight.Advance(dt)
	if playtestScene.NoCooldown {
		g.fight.Ready()
	}
	g.ageThings(dt)
	g.vitals.pass(dt)
	g.levels.wait = len(g.quests.rewards) > 0 // the end of a quest first
	g.levels.pass(dt)
	g.passBursts(dt)
	if t := progress.Built(); g.levels.seen {
		share, _ := levelShare(g.progress.Character.Level, g.progress.Character.XP, t.KeeperXP)
		g.levels.fill.pass(dt, g.progress.Character.Level, share, g.settings.ReducedMotion)
	}
	g.gear.pass(dt)
	if !g.busy() && g.atHearth() {
		g.meet(codex.EnterPlace, "hearth") // walking up to it is enough
	}
	if g.third {
		g.turnBody(dt)
	} else {
		g.turned = g.bodyAim
	}
	// The body's speed, split into forwards and to its right.
	sin, cos := math.Sincos(g.turned)
	v := g.player.Vel
	in := pose.Input{
		Forward: v[0]*cos + v[2]*sin,
		Right:   -v[0]*sin + v[2]*cos,
		Up:      v[1],
		Ground:  g.player.OnGround,
		Swim:    g.player.Swimming,
		Roll:    g.player.Rolling(),
		Ready:   g.weaponOut(), // the weapon is out: the body takes the Ready stance
		Rest:    g.rest(),
		Facing:  g.turned, // a turn where it stands keeps the feet planted
		// The leans follow the body's own change of speed (#235).
		Accel:      [2]float64{g.accel[0]*cos + g.accel[1]*sin, -g.accel[0]*sin + g.accel[1]*cos},
		AccelKnown: true,
	}
	if g.third {
		// The head looks where the camera looks.
		in.LookYaw = view.Wrap(float64(g.cam.Yaw) - g.turned)
		in.LookUp = float64(g.cam.Pitch)
		g.aimInput(&in)
	}
	// The body holds while a hit lands. A slam that lands is felt in the
	// ground, whether or not it hits anything. A swing's blade tip chips
	// the ground, unfelt. A blow a dodge roll took over before its hit
	// lands nothing: no hold, no shake, no pieces, no light (#202). The
	// server cancels it too (Roll).
	if g.downed() {
		g.chain.Clear() // a player who is down keeps no press
		g.stepping.Stop()
	}
	act, _, _, was := g.anim.Acting()
	g.anim.Advance(in, g.impact.Pass(dt))
	g.holdGuard(me, &g.anim, g.mode == fighting && !g.player.Swimming)
	g.turns.pass(&g.anim)     // #481
	g.held1.pass(&g.anim, dt) // #469
	g.advanceHand(dt)
	if now, _, _, at := g.anim.Acting(); act != nil && now != nil && strikesGround(g.inHand(), act, g.blowShape) && was < g.blowHit && at >= g.blowHit &&
		g.mode == fighting && !g.flying && !g.anim.Tucked() {
		switch {
		case g.blow > 0:
			g.feel(impact.Ground)
			shape := g.cover()
			g.slamLands(false, g.blowSeed, shape, g.player.Pos, g.blowYaw)
			if shape != nil && len(shape.Squares) > 0 {
				g.glow(impact.Ground, middle(shape))
			}
		case g.step == combat.StepFinisher:
			// The shield finisher throws nothing up from the ground yet
			// (#243).
		case g.player.OnGround:
			g.swingLands(false, g.blowSeed, g.player.Pos, g.blowYaw, g.ownBody())
		}
	}
	g.followTrack()
	g.releaseKept()
	impact.SetReducedMotion(g.settings.ReducedMotion) // the ability effects calm (#353)
	g.thrown.Pass(dt)
}

// underwater reports whether the camera is in water.
func (g *game) underwater() bool {
	x, y, z := math.Floor(float64(g.cam.X)), math.Floor(float64(g.cam.Y)), math.Floor(float64(g.cam.Z))
	return float64(g.cam.Y)-y < g.valley.WaterHeight(int(x), int(y), int(z))
}

// origin is the point reach is measured from: the eye, or the camera when
// flying.
func (g *game) origin() [3]float64 {
	if g.flying {
		return [3]float64{float64(g.cam.X), float64(g.cam.Y), float64(g.cam.Z)}
	}
	return g.eye
}

// look finds what a point on the screen aims at. x and y are as for
// view.ScreenRay: 0, 0 is the middle of the screen. The camera must already
// be in place for this frame.
func (g *game) look(x, y float64) target {
	return g.lookAt(x, y, float64(rl.GetScreenWidth())/float64(rl.GetScreenHeight()))
}

// lookAt is look for a screen of a given shape: its width over its height.
func (g *game) lookAt(x, y, aspect float64) target {
	fx, fy, fz := g.cam.Forward()
	dir := view.ScreenRay([3]float64{float64(fx), float64(fy), float64(fz)}, fieldOfView*math.Pi/180, aspect, x, y)
	from := [3]float64{float64(g.cam.X), float64(g.cam.Y), float64(g.cam.Z)}
	// The third-person camera is behind the player, so the line is longer
	// than the arm. Reach is checked from the eye below.
	g.rayFrom, g.rayDir = from, dir
	var t target
	var at [3]float64
	var found bool
	// The line begins at the camera. In third person that can be a boom
	// behind and above the eye, and the orange preview extends farShown past
	// the arm's reach from the eye.
	length := aimLength()
	w := g.aimWorld()
	g.aimed = w
	if g.mode != fighting && !g.chip && g.smallInHand() != nil {
		return g.lookSmall(w, from, dir)
	}
	// A torch or a lantern (#400) is put as a whole block whatever the
	// brush: it has its own shape.
	if size := g.brush; build.PieceSize(size) && !g.planning() && g.mode != fighting && !g.chip && g.block().Shape() == nil {
		// A brush under a block aims at small cubes, not blocks: a block
		// with a few pieces is aimed through where it is empty. The cube
		// aimed at lines up on the grid of the brush's size, and the cube
		// a place adds is the next one out from the face aimed at.
		hit, before, ok := build.PickPiece(w, from, dir, length)
		if !ok {
			return target{}
		}
		var step [3]int
		for a := range step {
			step[a] = (before.Cell[a]*world.Parts + before.Sub[a]) - (hit.Cell[a]*world.Parts + hit.Sub[a])
		}
		t.piece = hit.Align(size)
		t.ahead = t.piece.Step(step, size)
		t.tiny, t.hit, t.before = true, t.piece.Cell, t.ahead.Cell
		t.ok = view.Near(g.origin(), t.hit, armReach)
		t.far = !t.ok && view.Near(g.origin(), t.hit, armReach+farShown)
		return t
	}
	t.hit, t.before, at, found = view.PickPoint(w, from, dir, length)
	if !found {
		return target{}
	}
	t.face = build.Face{Hit: t.hit, At: at}
	for a := range t.face.Normal {
		t.face.Normal[a] = t.before[a] - t.hit[a]
	}
	t.ok = view.Near(g.origin(), t.hit, armReach)
	t.far = !t.ok && view.Near(g.origin(), t.hit, armReach+farShown)
	return t
}

// farShown is how far past reach an aimed block still shows its preview,
// in danger orange, in blocks: 2 m.
const farShown = 4.0

// body is the space the player's body fills, which nothing may be built in.
func (g *game) body() build.Box {
	p := g.player.Pos
	return build.Box{
		Min: [3]float64{p[0] - physics.HalfWidth, p[1], p[2] - physics.HalfWidth},
		Max: [3]float64{p[0] + physics.HalfWidth, p[1] + physics.Height, p[2] + physics.HalfWidth},
	}
}

// chipRadius is the size of the piece one chip knocks out, in blocks.
const chipRadius = 0.45

// chipAway knocks a piece out of what is aimed at, along the line of the
// last aim. Unlike dig it can take part of a block.
func (g *game) chipAway() build.Edit {
	if !g.reachable() {
		return build.Edit{}
	}
	return build.ChipIf(g.valley, g.rayFrom, g.rayDir, g.chipReach(), chipRadius, g.may)
}

// chipReach is how long the line of a chip is.
func (g *game) chipReach() float64 {
	if g.third && !g.flying {
		// The third-person ray starts behind and above the eye, so it needs
		// enough line to reach the same blocks as the player's arm.
		return armReach + boom + boomLift
	}
	return armReach
}

// reachable reports whether there is a target and it is still within reach.
// In third person the target is the one aimed at when the button went down,
// and the player may have run on since.
func (g *game) reachable() bool {
	return g.target.ok && view.Near(g.origin(), g.target.hit, armReach)
}

// work is one frame of building: the hotbar keys, then the mouse. It must
// run after the camera is in place, and only once every chunk has loaded,
// because the loading workers read the world.
//
// In build mode the middle of the screen aims, in every view, while the
// mouse is captured (#280). A press acts at once, and a held button acts
// again every buildRepeat. With the mouse free nothing in the world is
// aimed at; in third person a left press on a slot of the build bar picks
// that block.
func (g *game) work(sc *scene, captured bool, dt float32) {
	if g.quests.tiptoe.on {
		return // nobody fights here (quest_table.go)
	}
	if g.mode == fighting {
		g.fightWork(sc, captured, dt)
		return
	}
	// 1 to 8 and the wheel choose a slot of the bar (#311): a block, an
	// own block or a blueprint.
	for i := range barSlots {
		if rl.IsKeyPressed(int32(rl.KeyOne + i)) {
			g.pickBar(i)
		}
	}
	if wheel := rl.GetMouseWheelMove(); wheel > 0 {
		g.turnBar(-1)
	} else if wheel < 0 {
		g.turnBar(1)
	}
	// R makes the brush bigger and T smaller (B changes the mode). Either
	// ends pasting a box copy. With a small thing in hand R turns it.
	if rl.IsKeyPressed(rl.KeyR) {
		g.brushOrTurn()
	}
	if rl.IsKeyPressed(rl.KeyT) {
		g.brush, g.pasting = build.SmallerBrush(g.brush), false
	}
	// G turns the copy or the small thing in hand, and J flips it.
	g.holdSmall()
	if rl.IsKeyPressed(rl.KeyG) {
		g.turnHand()
	}
	if rl.IsKeyPressed(rl.KeyJ) {
		g.mirrorHand()
	}
	g.chip = chipHeld(rl.IsKeyDown) // chipping lasts while C is held (#280)
	g.paint = !g.chip && rl.IsKeyDown(rl.KeyN)
	g.smallPop.left = max(0, g.smallPop.left-float64(dt))
	ctrl := rl.IsKeyDown(rl.KeyLeftControl) || rl.IsKeyDown(rl.KeyRightControl)
	shift := rl.IsKeyDown(rl.KeyLeftShift) || rl.IsKeyDown(rl.KeyRightShift)
	g.undoKeys(ctrl, shift, rl.IsKeyPressed(rl.KeyZ), rl.IsKeyPressed(rl.KeyY))
	if !g.planning() {
		g.nudge = [3]int{}
	}
	// A small thing goes on moving while an arrow is held: 3 cm is little.
	nudged := func(key int32) bool {
		return rl.IsKeyPressed(key) || g.smallInHand() != nil && rl.IsKeyPressedRepeat(key)
	}
	g.nudgeKeys(nudged(rl.KeyUp), nudged(rl.KeyDown), nudged(rl.KeyLeft), nudged(rl.KeyRight), nudged(rl.KeyPageUp), nudged(rl.KeyPageDown))

	down := [2]bool{rl.IsMouseButtonDown(rl.MouseButtonLeft), rl.IsMouseButtonDown(rl.MouseButtonRight)}
	dig, place := g.buildButtons(captured, g.clicks, down, float64(dt))
	g.markStep(captured, g.clicks)
	if g.clicks[0] {
		at := rl.GetMousePosition()
		x, y := at.X/sc.hud.Scale(), at.Y/sc.hud.Scale()
		measure := func(text string) float32 { return sc.hud.Measure(text, ui.Heading, ui.Strong) }
		usedToolbar := g.toolbarPointerFree(captured) && g.useOfferAt(sc.hud.W(), sc.hud.H(), x, y, sc.hud.Measure) ||
			g.toolbarPointerFree(captured) && g.at.realm == proto.Workshop && !g.at.menu && !g.busy() &&
				g.useToolbarAt(toolbarBoxes(g, sc.hud.W(), measure), x, y)
		if !usedToolbar && g.pointerFree(captured) {
			if under := sc.slotUnder(at, building, 0); under == libraryCell {
				g.openLibraryButton(down[0] || rl.IsMouseButtonReleased(rl.MouseButtonLeft))
			} else if under >= 0 {
				g.pickBar(under)
			}
		}
	}
	g.target, g.rayDir = target{}, [3]float64{} // nothing is pointed at with the mouse free
	if captured {
		g.target = g.look(0, 0)
		// The middle button picks the block aimed at (#311).
		if rl.IsMouseButtonPressed(rl.MouseButtonMiddle) {
			g.pickBlock()
		}
	}

	// The game's own copy of the world is changed at once. If that changed
	// anything, the server is asked for the same. Chunks being meshed in
	// the background read the world: they are finished first.
	if g.selecting {
		// A click chooses a corner of the box, and changes nothing.
		if captured && (g.clicks[0] || g.clicks[1]) && g.target.aimed() {
			g.markCorner(g.target.hit)
		}
		return
	}
	if dig || place {
		sc.settle()
	}
	var e build.Edit
	switch {
	case place && g.paint:
		e = g.paintSpot()
	case place && g.smallInHand() != nil:
		if g.clicks[1] { // one for each click: it does not repeat
			e = g.placeSmall()
		}
	case place && g.planning() && !g.chip:
		e = g.stamp()
	case dig:
		e = g.leftClick(g.clicks[0])
	case place && g.target.tiny:
		e = g.pieceEdit(buildPlace)
	case place:
		e = g.edit(buildPlace)
	}
	// edit calls buildFeedback before this remesh: a place's pop holds the
	// chunks back. Chunks where only the light may have changed are drawn
	// again in the background: near a lamp there are up to 8, and all of
	// them in this frame would be a stop (docs/fine-building.md, "One
	// click").
	sc.remesh(g.valley, e.Now())
	sc.queue(e.Later)
	if e.Changed > 0 {
		g.counted = false
		g.target = g.look(0, 0) // what was aimed at has changed
	}
}

// leftClick is one edit of the left button: a press, or a repeat while it
// is held. What it does is docs/fine-building.md, "The left button":
// leftHold has the rule.
func (g *game) leftClick(pressed bool) (e build.Edit) {
	if g.paint {
		g.left = leftHold{} // N paints: nothing is broken or taken by mistake
		return e
	}
	_, first := g.smallFirst()
	switch g.left.next(pressed, g.smallInHand() != nil, g.chip, first) {
	case leftTakes:
		return g.takeSmall()
	case leftNothing:
		return e
	}
	switch {
	case g.chip:
		if e = g.chipAway(); e.Changed > 0 {
			g.tell(proto.Chip{From: g.rayFrom, Dir: g.rayDir, Reach: g.chipReach(), Radius: chipRadius})
			g.stats.chipped++
		}
		return e
	case g.planning():
		return e // a copy in hand breaks nothing
	case g.target.tiny:
		return g.pieceEdit(buildBreak)
	}
	return g.edit(buildBreak)
}

// buildButtons turns a frame of the mouse buttons into edits: whether to
// break (or chip) and whether to place. press says which buttons went down
// since the last frame, down which are down now. A press acts at once,
// also one released again within the frame; a held button acts again
// every buildRepeat. While both are held neither repeats. Nothing acts
// with the mouse free, and a press held across a mode change or a menu
// never acts (modeButtons).
func (g *game) buildButtons(captured bool, press, down [2]bool, dt float64) (dig, place bool) {
	changing := g.changingMode
	down[0], down[1] = g.modeButtons(down[0], down[1])
	if changing || !captured {
		g.hold = [2]holdRepeat{}
		return false, false
	}
	both := down[0] && down[1]
	if both {
		// A chord pauses repeats without forgetting either held button. A
		// button newly pressed into the chord still acts at once; when one is
		// released, the other can carry on repeating without another press.
		return g.hold[0].step(press[0], true, 0), g.hold[1].step(press[1], true, 0)
	}
	dig = g.hold[0].step(press[0], down[0], dt)
	place = g.hold[1].step(press[1], down[1], dt)
	return dig, place
}

// plan works out the edit of a kind at the target with the brush in use:
// the cells it will change, and the lowest corner of its cube. The preview
// and the edit both use it, so what is shown is what changes. ok is false
// when no block is aimed at.
func (g *game) plan(kind buildEdit) (p build.Plan, lo [3]int, ok bool) {
	if !g.target.aimed() {
		return p, lo, false
	}
	if kind == buildPlace {
		if lo, ok = build.PlaceCorner(g.target.face, g.blocks()); !ok {
			return p, lo, false
		}
		return build.PlanPlace(g.valley, lo, g.blocks(), g.block(), g.may, g.bodies()...), lo, true
	}
	if lo, ok = build.BreakCorner(g.target.face, g.blocks()); !ok {
		return p, lo, false
	}
	return build.PlanBreak(g.valley, lo, g.blocks(), g.may), lo, true
}

// stamp places a copy of the chosen blueprint where the aim is, turned as
// chosen, in the game's own copy of the world, and asks the server for the
// same.
func (g *game) stamp() build.Edit {
	shape, slot := g.planShape()
	if shape == nil {
		g.say(fmt.Sprintf("Blueprint %d is empty: save one in your workshop", slot+1))
		return build.Edit{}
	}
	if !g.target.aimed() || !g.reachable() {
		return build.Edit{}
	}
	c := g.planCopy()
	plan := build.StampPlan(g.valley, shape, c, g.rules(shape.Fittings > 0))
	e := plan.Do(g.valley)
	if plan.Full {
		g.say("Your land is full of small things")
	}
	if e.Changed > 0 {
		g.tell(proto.Stamp{Slot: slot, At: c.At, Turn: c.Turn, Mirror: c.Mirror})
		if !g.pasting {
			g.placedItem(g.bar[g.slot])
		}
		g.nudge = [3]int{}
		g.counted = false
		g.stats.placed++
		g.buildSwing()
	}
	return e
}

// blocks gives the brush's size in blocks, for the whole-block edits: 1
// for a brush under a block, which those do not use.
func (g *game) blocks() int { return max(build.BrushBlocks(g.brush), 1) }

// pieceEdit adds or takes one small cube with the Tiny brush, in the game's
// own copy of the world, and asks the server for the same.
func (g *game) pieceEdit(kind buildEdit) build.Edit {
	if !g.target.tiny || !g.reachable() {
		return build.Edit{}
	}
	var e build.Edit
	if kind == buildPlace {
		block, p := g.block(), g.target.ahead
		if e = build.PlacePiecesIf(g.valley, p, g.brush, block, g.may, g.bodies()...); e.Changed > 0 {
			g.tell(proto.PlacePiece{Cell: p.Cell, Sub: p.Sub, Size: g.brush, Block: block})
			g.stats.placed++
			g.placedItem(g.bar[g.slot])
			g.meet(codex.PlaceBlock, block.String())
			if g.valley.PartAt(p.Cell[0], p.Cell[1], p.Cell[2]).Mixed() {
				g.meet(codex.PlaceBlock, codexMixed)
			}
		}
	} else {
		p := g.target.piece
		if e = build.BreakPiecesIf(g.valley, p, g.brush, g.may); e.Changed > 0 {
			g.tell(proto.BreakPiece{Cell: p.Cell, Sub: p.Sub, Size: g.brush})
			g.stats.broken++
		}
	}
	if e.Changed > 0 {
		g.buildSwing() // no pop and no bits: a piece is too small to show them
	}
	return e
}

// edit breaks or places at the target with the brush in use, if it is in
// reach, in the game's own copy of the world, and asks the server for the
// same. The server edits only cubes on the grid of their size, so the
// brush is asked for as those cubes (build.Cubes), each that holds a cell
// that changed. It reports the chunks to draw again.
func (g *game) edit(kind buildEdit) build.Edit {
	p, lo, ok := g.plan(kind)
	if !ok || !g.reachable() || !p.Changes() {
		return build.Edit{}
	}
	block, put := g.block(), g.block()
	if kind == buildBreak {
		block, put = g.valley.At(g.target.hit[0], g.target.hit[1], g.target.hit[2]), world.Air
	}
	e := p.Do(g.valley, put)
	if e.Changed == 0 {
		return e
	}
	changed := make(map[[3]int]bool, len(p.Cells))
	for _, c := range p.Cells {
		changed[c] = true
	}
	for _, c := range build.Cubes(lo, g.blocks()) {
		if !holdsAny(c, changed) {
			continue
		}
		if kind == buildPlace {
			g.tell(proto.Place{Cell: c.Cell, Size: c.Size, Block: block})
		} else {
			g.tell(proto.Break{Cell: c.Cell, Size: c.Size})
		}
	}
	if kind == buildPlace {
		g.stats.placed++
		g.placedItem(g.bar[g.slot])
		g.meet(codex.PlaceBlock, block.String())
	} else {
		g.stats.broken++
	}
	g.buildFeedback(kind, p.Cells, block)
	return e
}

// holdsAny reports whether a cube holds any of a set of cells.
func holdsAny(c build.Cube, cells map[[3]int]bool) bool {
	for y := c.Cell[1]; y < c.Cell[1]+c.Size; y++ {
		for z := c.Cell[2]; z < c.Cell[2]+c.Size; z++ {
			for x := c.Cell[0]; x < c.Cell[0]+c.Size; x++ {
				if cells[[3]int{x, y, z}] {
					return true
				}
			}
		}
	}
	return false
}

// showcase builds a small wall with a window in front of the player. It is
// for checking building in a screenshot.
//
// In a world of the player's own the wall is put in the game's copy of the
// world and the server is not asked: the wall stands across the road, where
// no player may build, so that the picture shows the same wall whatever the
// rules of the land become. On a server across a network the server is
// asked, and the part it allows is what stays: that checks building for
// real.
func (g *game) showcase(sc *scene) {
	sc.settle() // chunks being meshed read the world
	tell := func(r proto.Request) {
		if joinAddr != "" {
			g.tell(r)
		}
	}
	fx, _, fz := g.cam.Forward()
	n := math.Hypot(float64(fx), float64(fz))
	if n == 0 {
		return
	}
	ax, az := float64(fx)/n, float64(fz)/n
	feet := g.player.Pos
	var chunks [][3]int
	for row := 0; row < 4; row++ {
		for col := -3; col <= 3; col++ {
			block := world.Brick
			if row == 3 {
				block = world.Planks
			}
			if demoWall == "house" {
				// What a player builds a house of: a timber frame, plaster
				// between its posts, and a course of roof tile on top, to
				// check their fine detail away from the Keep (#459).
				switch {
				case row == 3:
					block = world.RoofTile
				case col%3 == 0:
					block = world.Timber
				default:
					block = world.Plaster
				}
			}
			cell := [3]int{
				int(math.Floor(feet[0] + ax*10 - az*float64(col)*2)),
				int(math.Floor(feet[1])) + row*2,
				int(math.Floor(feet[2] + az*10 + ax*float64(col)*2)),
			}
			chunks = append(chunks, build.Place(g.valley, cell, 2, block, g.body()).Chunks...)
			tell(proto.Place{Cell: cell, Size: 2, Block: block})
			if demoWall == "" && row == 2 && (col == -1 || col == 1) {
				chunks = append(chunks, build.Break(g.valley, cell, 2).Chunks...)
				tell(proto.Break{Cell: cell, Size: 2})
			}
		}
	}
	if build.BrushBlocks(demoBrush) == 0 {
		// A heart of small cubes floats in front of the wall, a block up,
		// 2 blocks across, facing the player: it checks the Tiny brush.
		for v := 0; v < 2*world.Parts; v++ {
			for u := 0; u < 2*world.Parts; u++ {
				hx := (float64(u)+0.5)/world.Parts - 1
				hy := 1.2 * ((float64(v)+0.5)/world.Parts - 0.9)
				if q := hx*hx + hy*hy - 1; q*q*q-hx*hx*hy*hy*hy > 0 {
					continue
				}
				off := (float64(u) + 0.5 - world.Parts) / world.Parts
				at := [3]float64{feet[0] + ax*5 - az*off, feet[1] + 1 + (float64(v)+0.5)/world.Parts, feet[2] + az*5 + ax*off}
				var p build.Piece
				for a := range at {
					s := int(math.Floor(at[a] * world.Parts))
					p.Cell[a] = int(math.Floor(float64(s) / world.Parts))
					p.Sub[a] = s - p.Cell[a]*world.Parts
				}
				chunks = append(chunks, build.PlacePieceIf(g.valley, p, world.Planks, nil).Chunks...)
				tell(proto.PlacePiece{Cell: p.Cell, Sub: p.Sub, Size: 1, Block: world.Planks})
			}
		}
	}
	if chipDemo {
		// Knock pieces out of the wall and the ground, along lines from
		// the eye through places on the screen.
		cx, cy, cz := g.cam.Forward()
		fwd := [3]float64{float64(cx), float64(cy), float64(cz)}
		for _, at := range [][3]float64{{-0.55, 0.05, 4}, {-0.2, -0.25, 3}, {0.3, 0.1, 5}, {0.62, -0.1, 2}, {0.05, -0.62, 4}, {-0.5, -0.7, 3}, {0.45, -0.75, 2}, {0, 0.3, 1}} {
			dir := view.ScreenRay(fwd, fieldOfView*math.Pi/180, float64(rl.GetScreenWidth())/float64(rl.GetScreenHeight()), at[0], at[1])
			for n := 0; n < int(at[2]); n++ {
				chunks = append(chunks, build.Chip(g.valley, g.origin(), dir, 40, chipRadius).Chunks...)
				tell(proto.Chip{From: g.origin(), Dir: dir, Reach: 40, Radius: chipRadius})
			}
		}
	}
	sc.remesh(g.valley, chunks)
	g.brush = demoBrush
	g.target = g.look(demoAim[0], demoAim[1])
}

// showDebug is whether the debug text shows: the keys, the frame rate,
// the gear set and whose land this is. F3 turns it on and off; it starts
// hidden.
var showDebug bool

// hitsDemo is the -hits flag: the picture shows blows landing.
var hitsDemo bool

// slamDemo is the -slam flag: the picture shows a slam just landed.
var slamDemo bool

// sparDemo is the -sparring flag: the picture shows the Sparring HUD.
var sparDemo bool

// pictureUISize is the -ui-size flag: the UI size a picture is drawn at.
var pictureUISize string

// parseWindow reads a window size for -window: WxH, from the least window
// the game allows up to 5120x2880.
func parseWindow(s string) (w, h int32, ok bool) {
	var x, y int
	if n, err := fmt.Sscanf(s, "%dx%d", &x, &y); err != nil || n != 2 || fmt.Sprintf("%dx%d", x, y) != s {
		return 0, 0, false
	}
	if x < ui.MinWidth || y < ui.MinHeight || x > 5120 || y > 2880 {
		return 0, 0, false
	}
	return int32(x), int32(y), true
}

// menuDemo is the -menu flag: the picture shows the game menu (hub) or
// its question (ask).
var menuDemo string

// showSlam uses the shield slam and lets time run until just after it
// lands, so that what it throws up is in the air.
func showSlam(g *game) {
	if !g.fight.Aim(1) || !g.attack() {
		return
	}
	for t := 0.0; t < g.blowHit+0.05; t += 1.0 / 60 {
		g.animate(1.0 / 60)
	}
}

// showHits lands blows on every thing in view, as a server would tell of
// them: one by another player a little while ago, then one by this player
// that has just landed, so the picture shows both kinds of number, the
// flash and the health bar's trail.
func showHits(g *game) {
	for id, t := range g.things {
		g.hurts(proto.Hurt{ID: id, By: me + 1, Harm: 10, Health: max(0, t.health-10)})
		g.ageThings(0.35)
		g.hurts(proto.Hurt{ID: id, By: me, Harm: 25, Health: max(0, t.health-25)})
		g.ageThings(0.02)
	}
}

// demoWall is the -demo-wall flag: what the -demo wall is built of. Empty
// is brick under planks with two blocks broken out; "house" is timber,
// plaster and roof tile, whole.
var demoWall string

// chipDemo makes -demo also chip the wall and the ground.
var chipDemo bool

// freePointer is the -pointer flag: where a screenshot puts the free
// pointer, or nil.
var freePointer *[2]float32

// demoBrush and demoAim are the brush and the point of the screen a -demo
// picture's build preview shows (#280).
var (
	demoBrush = build.DefaultBrush
	demoAim   [2]float64
	// startPitch is the -pitch flag: how many degrees the start view is
	// tilted up, or 0 for the view along the road.
	startPitch float64
)

// showPlot shows the border of the player's hexagon from the start.
var showPlot bool

// startPlayers is how many players' hexagons are placed at the start.
var startPlayers = 1

// startArmed gives the keeper of the game's own server the four basic weapons,
// without Pip's Lessons: for a picture, a measurement and -fight.
var startArmed bool

// startY, unless it is NaN, is the height the player starts at, in the
// first free place at or above it: inside a cavern (#368). startFace, if
// set, is the column the view looks towards at the start.
var (
	startY    = math.NaN()
	startFace *[2]float64
)

// startLook is how the world is lit at the start. L changes it.
var startLook look

// loadProgress is the current whole-world meshing pass. Its done result must
// be read at the point of use: joining restarts the pass partway through a
// frame, after input handling has begun.
type loadProgress struct {
	loaded, total int
	far           bool // the Keep's far piece is still being made (far.go)
}

func (p loadProgress) done() bool { return p.loaded == p.total && !p.far }
func (p *loadProgress) add(n int) { p.loaded += n }
func (p *loadProgress) restart()  { p.loaded = 0 }

// clearWorld drops the old Keep job too. A remote join can already
// include Entered but only some scene chunks. We must keep taking events
// once the initial meshes finish, even if the Keep was still being made.
func (p *loadProgress) clearWorld(sc *scene) {
	sc.clear()
	p.far = false
}

// changeLook allows L to start another meshing pass during play.
func (p loadProgress) changeLook(a arrival, pressed bool) bool {
	return pressed && p.done() && !a.covered()
}

func run(seed uint32, screenshot string, x, z float64, third, demo bool, strike string, orbit float64, design int, fight bool, aim int, held progress.Type) error {
	began := time.Now()
	closed := errors.New("the starting place must leave the whole player on the heart or a player's land")
	if joinAddr == "" && !startAtWelcome && !worldgen.Fresh(seed, startPlayers).FitsOpen(x, z, physics.HalfWidth) {
		return closed // known before any land is made
	}
	readPiecesEarly() // while the land is made or comes
	// The window opens before anything slow, so the player sees the game
	// from the start (#545, loadscreen.go).
	rl.SetTraceLogLevel(rl.LogWarning)
	logGraphics(true)
	// A picture and a measurement are made in the window as it opens, the
	// same every time. A player's window can be resized.
	resizable := screenshot == "" && benchSeconds == 0
	rl.SetConfigFlags(windowFlags(resizable, benchSeconds > 0, os.Getenv(showWindowEnv) != ""))
	rl.InitWindow(windowWidth, windowHeight, "Emberkeep")
	defer rl.CloseWindow()
	if !rl.IsWindowReady() {
		return errors.New("could not open a window")
	}
	ring := batchring.Use() // no flush writes a buffer still being drawn from
	defer ring.Close()
	rl.SetExitKey(0) // Esc opens the game menu; the menu or the close button ends the game
	logGraphics(false)
	if benchSeconds == 0 {
		rl.SetTargetFPS(120)
	}
	hud := ui.Load(1)
	hud.ShowOnly(true)
	defer hud.Unload()
	var win winkeep.Watch
	var kept settings
	var screen *loadScreen // a player's only: a picture and a measurement show none
	come := func() (client.Link, proto.Welcome, *world.World, []proto.Event, error) { return enter(seed, nil) }
	if resizable {
		rl.SetWindowMinSize(ui.MinWidth, ui.MinHeight)
		kept = loadSettings(settingsPath())
		if kept.playtestKept() {
			ownJournal = playtestFile(journal.WorldFile) // #622
		}
		win.Restore(winkeep.GamePath(), !kept.Windowed)
		defer func() {
			if err := winkeep.Save(winkeep.GamePath(), win.Kept()); err != nil {
				glog.Printf("could not keep the window: %v", err)
			}
		}()
		screen = newLoadScreen(hud, kept)
		defer screen.unload()
		come = func() (client.Link, proto.Welcome, *world.World, []proto.Event, error) {
			return enterBehind(screen, seed)
		}
	}
	// stillLoading draws the loading screen between two slow parts of the start.
	// Each frame forgets that the window was closed in the one before, so
	// it is kept here: the game then ends as soon as it would begin.
	closing := false
	stillLoading := func() {
		if screen != nil {
			closing = closing || rl.WindowShouldClose()
			screen.frame(stepDraw, 0)
			closing = closing || rl.WindowShouldClose()
		}
	}
	link, welcome, valley, early, err := come()
	if errors.Is(err, errClosed) {
		return nil
	}
	stillLoading()
	if err != nil {
		if joinAddr != "" {
			return outside{err} // the server, the address or the player's key: not this game
		}
		return err
	}
	defer func() { ownJournalEnd() }() // after the link is closed
	defer link.Close()
	me = welcome.You
	land, err := worldgen.Make(welcome.Seed, welcome.Players, hexgrid.Layout(welcome.Layout), welcome.KeepStage, welcome.Zones)
	if err != nil {
		return outside{fmt.Errorf("the server's welcome makes no sense: %w", err)}
	}
	if startAtWelcome {
		x, z = welcome.At[0], welcome.At[2]
	}
	if !land.FitsOpen(x, z, physics.HalfWidth) {
		return closed
	}
	g := newGame(land, valley, x, z)
	g.link, g.ownServer = link, joinAddr == ""
	g.settings.UISize = pictureUISize // a picture's -ui-size; a player's comes from the file below
	useEffectFlags(g)                 // -effects, -calm: a picture's or a measurement's
	g.hear(early)
	g.third = third
	if resizable {
		g.keepAt = settingsPath()
		g.settings = kept
		g.marks.path, g.slow.path = playtestFile(journal.MarksFile), playtestFile(journal.MomentsFile)
		defer g.endMarks()
		defer g.endSlow()
		g.snd = startSound() // before the land is ready, for the theme
		defer g.snd.stop()
		impact.SetQuality(g.settings.quality())
		g.third = g.third || g.settings.ThirdPerson // -third starts in third person whatever the setting
		g.coming.start()
	}
	if sparScreen != "" {
		if _, ok := sparScreens[sparScreen]; !ok {
			return fmt.Errorf("-spar-screen must be one of %s", sparScreenNames)
		}
		fight = true
	}
	if startInDungeon != "" && dungeonTier().Any(startInDungeon) == nil {
		return fmt.Errorf("-dungeon must be one of root_cellar, glasshouse, old_tree_hollow or elementals_garden")
	}
	if dungeonScreen != "" && !slices.Contains(dungeonScreenList, dungeonScreen) {
		return fmt.Errorf("-dungeon-screen must be one of %s", dungeonScreenNames)
	}
	if fight {
		if held != progress.SwordShield {
			// The server's Progress keeps it in hand.
			g.tell(proto.SetWeapon{Family: held})
			g.wield(held)
		}
		g.changeMode()
		g.changingMode = false // no button was held: the game has just started
		g.fight.Aim(aim)
		if sparDemo && screenshot != "" {
			g.spar = &sparring{waves: waveTrack{total: 3, cleared: 1}, dodges: dodgeTally{n: 3}}
		}
	}
	if strike != "" || orbit != 0 {
		g.strike(strike, orbit)
	}

	// Mesh on every core but one, which is left for drawing. The chunks near
	// the player go first, so the view fills in from the middle outwards.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	chunks := world.ChunksNearestFirst(g.to[0], g.to[1], g.to[2])
	// The fine detail of the world (#459, detail.go). Its recipes say
	// which faces the first meshing puts in the chunks' Dressed parts, so
	// it is made before the window is: the graphics card comes later.
	fine, err := newDetail(valley, land, startDetail(screenshot == "" && benchSeconds == 0))
	if err != nil {
		warnDetail(err)
	}
	meshes := startInitialMeshing(ctx, valley, chunks, runtime.NumCPU()-1, chunkBuilder(startLook, 0, fine.dresser(startLook)), func() {
		if lightsDemo {
			prepareLightsDemo(valley, g.to)
		}
	})
	watch := newLoadWatch(chunks, time.Now())
	glog.Printf("drawing the land: %d chunks on %d workers, player %d of %d at %.1f %.1f", len(chunks), max(1, runtime.NumCPU()-1), me, land.Players, x, z)

	var (
		loadTime     float64   // seconds until the whole world was drawn
		flightAt     time.Time // when the measuring flight began
		frameTimes   []float32
		volleyed     float64 // -bench-skills: the bench's seconds up to the last volley (#415)
		shownTotal   int
		drawnTotal   int
		animalsTotal int // animals drawn, summed over the measured frames
		fineTotal    detailBench
		worked       workLog
	)

	stillLoading()
	sc, err := newScene()
	if err != nil {
		return err
	}
	defer sc.unload()
	sc.playing = playingWhere(joinAddr)
	sc.whole.atOnce = screenshot != ""
	sc.pops = &g.pops // the placed blocks popping in hold their chunks back (#280)
	if sc.frames, err = impact.LoadFrames(); err != nil {
		return err
	}
	sc.hud = hud
	sc.icons = loadIcons()
	defer sc.icons.unload()
	sc.sparArt = loadSparArt()
	defer sc.sparArt.unload()
	sc.look = startLook
	sc.detail = fine
	if err := fine.attach(sc.material.Shader); err != nil {
		return err
	}
	stillLoading()
	models = figure.Load(modelsDir, modelsDirAsked, os.Stderr)
	starters, withGPU = figure.StarterItems(true), true
	creatureModels = figure.LoadCreatures()
	defer figure.Unload(creatureModels)
	if err := herdAsked.load(); err != nil {
		return err
	}
	defer herdAsked.unload()
	stillLoading()
	propMaterial = loadPropMaterial()
	sc.setLand(g.land)
	sc.alive = newKeepAlive(g.land, valley)
	sc.props = newProps(valley)
	sc.props.hearth, sc.props.grows, sc.props.tended = g.onHearth, g.grows, sc.tended
	if pieces, err := detail.ShippedPieces(); err == nil {
		sc.props.cover = newCover(valley, pieces, g.detailQuality, sc.props.grows)
		sc.props.cover.tended = sc.tended
		sc.dpieces, sc.hpieces = &setPieces{w: valley, lib: pieces}, &setPieces{w: valley, lib: pieces}
		sc.quest.pieces = &setPieces{w: valley, lib: pieces, least: thingLight} // #467
	}
	sc.plot = newPlot()
	if showPlot {
		sc.plot.show(valley, g.land.Grid(), g.land.Layout.Place(me))
	}
	defer sc.props.unload()
	defer func() { sc.dpieces.unload(); sc.hpieces.unload() }()
	if fine != nil {
		fine.work = &sc.work
		sc.props.forest = newForest(valley, fine.in.Pieces, g.detailQuality, sc.props.grows)
	}
	sc.wild = newWild(g.land.Seed, wildMode)
	if screenshot != "" {
		sc.wild.herd.SpawnPerFrame = 0 // a picture shows every animal at once
	}
	defer sc.wild.unload()
	sc.cast = newCastView(valley)
	defer sc.cast.unload()
	defer sc.quest.unload()
	sc.life = newLife(valley, g.land, sc.props.grows)
	defer sc.life.unload()
	if sc.life != nil {
		sc.life.work = &sc.work
	}
	sc.props.budget(&sc.work)
	if design >= len(models) {
		return fmt.Errorf("-model must be from 1 to %d", len(models))
	}
	g.wear(design)

	// toggled is the player's choice to let the mouse turn the view, where
	// that is a choice. captured is what the cursor is doing now.
	toggled, captured := true, false
	// pointer is where the cursor was when it was last hidden. The library
	// puts the cursor in the middle of the window when it comes back.
	var pointer rl.Vector2
	shown := false // the -demo wall has been built

	loading, settled := loadProgress{total: len(chunks)}, 0
	loading.far = sc.startKeepFar(valley, g.land) // the Keep seen from far away (K4)
	sc.took = func(c [3]int) { watch.took(c) }
	var alive pulse
	stalled := false
	wantGrounds := false    // -grounds was given: a screenshot waits for the grounds
	wantWorkshop := false   // -workshop was given: a screenshot waits for the workshop
	wantDungeon := false    // -dungeon was given: a screenshot waits for the dungeon
	var pieceLoad sceneLoad // of a -bench in a quest's set piece
	for !closing && !rl.WindowShouldClose() && !g.menu.quit {
		pollDevData(float64(rl.GetFrameTime()))
		// The Detail setting, or -detail. Between Off and any other the
		// land is meshed again, as for the look: the faces of dressed
		// blocks move between the chunks' Opaque and Dressed meshes.
		sc.detail.setQuality(g.detailQuality())
		lookKey := screenshot == "" && loading.changeLook(g.coming, g.lookPressed(rl.IsKeyPressed(rl.KeyL) && !g.noteOpen()))
		if again := loading.done() && sc.detail.takeAgain(); lookKey || again {
			// Change the look: mesh the whole valley again in the next
			// one. Building waits until that is done, as at the start.
			sc.settle() // a chunk being meshed in the old look must not come after
			if lookKey {
				sc.look = (sc.look + 1) % looks
			}
			sc.detail.reset() // the plain look draws no detail, and the lit look makes it again
			meshes = mesh.BuildAsyncWith(ctx, valley, chunks, runtime.NumCPU()-1, sc.builder())
			loading.restart()
			watch = newLoadWatch(chunks, time.Now())
			glog.Printf("the look is now %s, detail %s: drawing the land again", sc.look, g.detailQuality())
		}
		got := sc.receive(meshes)
		loading.add(got.taken)
		watch.sent(got, len(meshes))
		if sc.collectFar() {
			loading.far = false
		}
		stalled = watch.look(loading.loaded, sc.faces, time.Now())
		alive.beat(g, sc, time.Now())

		// Every frame, so a press seen while building waits is not kept for later.
		g.clicks = takeClicks()
		g.pings.used = false
		if screenshot == "" {
			alt := rl.IsKeyDown(rl.KeyLeftAlt) || rl.IsKeyDown(rl.KeyRightAlt)
			wasCaptured := captured
			g.keepSpace(rl.IsKeyDown(rl.KeySpace)) // #500: before a talk reads it
			hidden := g.coming.covered()           // #545: nothing is pressed in a world not seen yet
			if hidden {
				g.clicks = [2]bool{}
			} else if rl.IsKeyPressed(rl.KeyEscape) {
				g.escape()
			} else if g.dungeonModal() && !g.menu.open && g.rpg.open == rpgNone {
				if !sc.hud.Keys() && enterChooses(alt, rl.IsKeyPressed(rl.KeyEnter), rl.IsKeyPressed(rl.KeyKpEnter)) {
					if g.choosing() {
						g.keepGoing()
					} else {
						g.dungeonAgain()
					}
				}
			} else if g.questModal() {
				g.pressQuest(questKeys(alt, sc.hud.Keys()))
			} else if g.sparUI.open() && !g.menu.open {
				// Enter is the screen's main button, unless Tab has put the
				// keyboard on another.
				if !sc.hud.Keys() && enterChooses(alt, rl.IsKeyPressed(rl.KeyEnter), rl.IsKeyPressed(rl.KeyKpEnter)) {
					g.sparPrimary()
				}
			} else if g.menu.open {
				shift := rl.IsKeyDown(rl.KeyLeftShift) || rl.IsKeyDown(rl.KeyRightShift)
				tab := rl.IsKeyPressed(rl.KeyTab)
				g.press(menuKeys{
					up:     rl.IsKeyPressed(rl.KeyUp),
					down:   rl.IsKeyPressed(rl.KeyDown),
					left:   rl.IsKeyPressed(rl.KeyLeft) || (g.onSlider() && rl.IsKeyPressedRepeat(rl.KeyLeft)),
					right:  rl.IsKeyPressed(rl.KeyRight) || (g.onSlider() && rl.IsKeyPressedRepeat(rl.KeyRight)),
					next:   tab && !shift,
					back:   tab && shift,
					choose: enterChooses(alt, rl.IsKeyPressed(rl.KeyEnter), rl.IsKeyPressed(rl.KeyKpEnter)),
					space:  rl.IsKeyPressed(rl.KeySpace),
				})
			}
			// While the game menu is open, the keys are the menu's.
			// So are they while a name is typed in the workshop's menu.
			// The painter's keys are its own (painter.go).
			if !hidden && rl.IsKeyPressed(markKey) {
				g.pressMark() // #622: in a menu and in a talk too
			}
			// The pane of the ten slots has the keys too (its own Tab), but for
			// the keeper's menus' keys.
			pane := g.lootPane.view != nil && !hidden && !g.menu.open && !g.noteOpen() && !g.questModal()
			free := !hidden && !g.menu.open && g.lootPane.view == nil && !g.stands.pane.open && !g.noteOpen() && !g.questModal() && !g.typing()
			if free && loading.done() {
				g.echoKeys() // #486: before the other keys, which its wheel keeps
				if !g.echoes.wheel {
					g.pingKeys(rl.IsKeyPressed) // #609: and so does its wheel
				}
			}
			free = g.playKeysFree(free)
			if g.at.menu && g.guide.painting != nil && !g.guide.painting.name.Typing() {
				g.guide.painting.keys(rl.IsKeyDown(rl.KeyLeftControl) || rl.IsKeyDown(rl.KeyRightControl), rl.IsKeyPressed(rl.KeyZ), rl.IsKeyPressed(rl.KeyY))
			}
			if !hidden {
				g.questBookKeys()
			}
			// X opens the Build Library in build mode, and closes it
			// (#311); while it is open, 1 to 8 put an item on the bar.
			if free && rl.IsKeyPressed(rl.KeyX) && loading.done() && !g.sparUI.open() && !g.dungeonModal() && (g.library.open || !g.at.menu) {
				g.toggleLibrary()
			}
			// Tab opens the Game Guide and closes it (guide.go), and F uses
			// what is near (usekey.go, #507).
			if free && !g.sparUI.open() && !g.dungeonModal() && loading.done() {
				if rl.IsKeyPressed(rl.KeyN) && !g.at.menu {
					g.duelNo() // #635
				}
				if rl.IsKeyPressed(rl.KeyTab) {
					g.toggleGuide()
				} else if rl.IsKeyPressed(rl.KeyF) {
					g.pressUseKey(rl.IsMouseButtonDown(rl.MouseButtonLeft) || rl.IsMouseButtonReleased(rl.MouseButtonLeft))
				}
			}
			g.passPartyWarp()
			if free && loading.done() && !g.inMenu() && rl.IsKeyPressed(partyWarpKey) {
				g.pressPartyWarp() // #609
			}
			g.holdQuestKey(free && loading.done() && rl.IsKeyDown(rl.KeyF), float64(rl.GetFrameTime())) // #467
			// P, U, I, K and M open Character, Weapons, Inventory, Talents &
			// Abilities and the Map, and close them (#337, #542). They do nothing while a name is typed,
			// with the game menu open, or on a Sparring or dungeon screen.
			if (free || pane) && loading.done() {
				for _, rk := range rpgKeys {
					if rl.IsKeyPressed(rk.key) {
						g.pressRPGKey(rk.pane, rl.IsMouseButtonDown(rl.MouseButtonLeft) || rl.IsMouseButtonReleased(rl.MouseButtonLeft))
					}
				}
			}
			if !hidden && loading.done() {
				g.playtestKeys(rl.IsKeyPressed) // #624
			}
			if free && rl.IsKeyPressed(charmKey) && !g.inMenu() {
				g.useCharm() // #466
			}
			g.giantKeyWork(free && g.giantKeyFree() && !g.inMenu() && !g.busy() && rl.IsKeyDown(giantKey)) // #485
			if free && rl.IsKeyPressed(trailKey) && !g.inMenu() {
				g.pressTrail() // #502
			}
			if free && rl.IsKeyPressed(rl.KeyZ) {
				g.pressFly(rl.IsKeyDown(rl.KeyLeftControl) || rl.IsKeyDown(rl.KeyRightControl), showDebug)
			}
			if free && rl.IsKeyPressed(rl.KeyV) && !g.flying {
				g.pressV()
			}
			if free && rl.IsKeyPressed(rl.KeyH) && loading.done() && g.at.realm == proto.Land {
				sc.plot.toggle(valley, g.land.Grid(), g.land.Layout.Place(me))
			}
			if free && rl.IsKeyPressed(gearSetKey) {
				g.wear(g.model + 1)
			}
			if rl.IsKeyPressed(rl.KeyF3) {
				showDebug = !showDebug
			}
			if free && loading.done() && rl.IsKeyPressed(sceneKey) {
				g.sceneAgain() // #624
			}
			win.FollowFrame(resizable, rl.IsKeyPressed(rl.KeyF11) || (alt && (rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeyKpEnter))))
			if resizable {
				g.setWindowed(!win.Full())
			}
			if !hidden && rl.IsKeyPressed(rl.KeyB) && !g.inMenu() && !g.busy() {
				was := g.mode
				if g.changeMode(); g.mode == building || (g.mode != was && g.third) {
					// Build mode (#280), and fighting mode in third person
					// (#284), aim with the captured mouse.
					toggled = true
				}
			}
			if want := g.wantsMouse(toggled, rl.IsKeyDown(rl.KeyLeftAlt)) && !hidden; want != captured {
				captured = want
				if captured {
					pointer = rl.GetMousePosition()
					g.onSlot = 0
					if g.third && !g.flying {
						// Both modes aim from the middle of the screen: the
						// cursor comes back there when it is freed (#280, #284).
						pointer = rl.NewVector2(float32(rl.GetScreenWidth())/2, float32(rl.GetScreenHeight())/2)
					}
					rl.DisableCursor()
				} else {
					rl.EnableCursor()
					if g.third && !g.flying {
						rl.SetMousePosition(int(pointer.X), int(pointer.Y))
					}
				}
			}
			// Between two worlds, and with a menu open, the body stays.
			if !g.busy() && !g.inMenu() && !g.pings.used && !hidden {
				g.update(captured, wasCaptured, rl.GetFrameTime())
			} else {
				// The world still moves behind the menu and while travel is
				// pending; short-lived effects must not be paused with the body.
				g.thrown.Pass(float64(rl.GetFrameTime()))
				g.refused.pass(float64(rl.GetFrameTime()))
				g.sparPass(float64(rl.GetFrameTime()))
			}
			g.passLines(float64(rl.GetFrameTime()))
			g.passHeroic() // #635
			g.passMarks(float64(rl.GetFrameTime()), letterDown())
		}
		g.wait(float64(rl.GetFrameTime()))
		g.passQuests(float64(rl.GetFrameTime()))
		g.menu.pass(float64(rl.GetFrameTime()), g.at.menu || g.sparUI.open())
		if loading.done() && screenshot == "" && !g.coming.covered() {
			g.pipWakes() // #467
			g.passJokes(sc.wild.seen)
			g.stats.played += float64(rl.GetFrameTime())
		}
		if screenshot == "" {
			g.passSlow(float64(rl.GetFrameTime()), loading.done() && !g.coming.covered() && !g.busy() && rl.IsWindowFocused())
		}
		g.aim()
		// A click on the bar of buttons, or on the level or the weapon,
		// opens its menu, and is not also a place, a break or a blow (#337).
		if loading.done() && screenshot == "" && !g.coming.covered() && !g.busy() && !g.inMenu() && g.clicks[0] && g.pointerFree(captured) {
			at := rl.GetMousePosition()
			if g.hudClick(at.X/sc.hud.Scale(), at.Y/sc.hud.Scale(), sc.hud.W(), sc.hud.H()) {
				g.clicks = [2]bool{}
				// The release of this click must not use what the menu has
				// under the pointer.
				g.hudPress = rl.IsMouseButtonDown(rl.MouseButtonLeft) || rl.IsMouseButtonReleased(rl.MouseButtonLeft)
			}
		}
		if loading.done() && screenshot == "" && !g.coming.covered() && !g.busy() && !g.inMenu() && !g.pings.used {
			g.work(sc, captured, rl.GetFrameTime())
			g.weaponsCue()
		}
		g.visitHearth(loading.done() && !g.coming.covered()) // #338
		if loading.done() {
			g.releasePops(sc)
		}
		if loading.done() && demo && !shown {
			g.showcase(sc)
			shown = true
		}
		// What the server says is taken only when no chunk is being meshed
		// in the background: the meshing reads the world. The chunks it
		// changes are meshed in the background in turn (remesh.go).
		if loading.done() {
			sc.regrow, g.drawn = &g.regrow, sc.look
			sc.collect()
			if !sc.meshing() {
				// The jobs of fine detail read the world, and do not
				// count as meshing: they are called off before a block
				// is written (docs/detail.md, "Off the frame thread").
				sc.queue(g.regrownAfter(g.now(), sc.detail.callOff))
				events := link.Events()
				if changesBlocks(events) {
					sc.detail.callOff()
				}
				sc.queue(g.hear(events))
				sc.start(valley, remeshPerFrame())
			}
		}
		remeshLast, remeshMost := sc.remeshTime(time.Now())
		if g.at.cleared {
			// The player is in another world: forget how the old one looked.
			g.at.cleared = false
			loading.clearWorld(sc)
			sc.detail.leave()  // its recipes with it: the new world's come when it is whole
			sc.life.enter(nil) // the old Keep's life goes; the new world's comes with its recipes
			if g.at.realm == proto.Land {
				sc.setLand(g.land)
			} else {
				sc.noLand()
			}
		}
		if g.at.arrived {
			// The new world has come whole: draw it, from the player outwards.
			g.at.arrived = false
			// A chunk may already be meshing with no recipes (a carve or a
			// regrowth in the frame the last chunk came): take it now, so
			// it does not come after the mesh with them.
			sc.settle()
			sc.detail.enter(g.at.realm, g.land, g.at.copy) // a set piece is dressed as what it is a copy of
			if g.at.realm == proto.Land {
				sc.life.enter(keepSiteOf(g.land))
			} else {
				sc.setKeepLight(g.at.copy.light(g.land))
				sc.life.enter(g.at.copy.site(g.land))
			}
			chunks = world.ChunksNearestFirst(g.to[0], g.to[1], g.to[2])
			meshes = mesh.BuildAsyncWith(ctx, valley, chunks, runtime.NumCPU()-1, sc.builder())
			loading.restart()
			if g.at.realm == proto.Land {
				sc.alive = newKeepAlive(g.land, valley)
				loading.far = sc.startKeepFar(valley, g.land)
			}
			watch = newLoadWatch(chunks, time.Now())
			glog.Printf("the player is in world %d: drawing %d chunks of it", g.at.realm, valley.Chunks())
		}
		g.looseForMenu() // menus pause animate and fightWork; a draw or hold still lets go (#341, #469)
		g.report(float64(rl.GetFrameTime()))
		if err := link.Err(); err != nil {
			lost := fmt.Errorf("the game lost its server: %w", err)
			if joinAddr != "" {
				return outside{lost}
			}
			return lost
		}

		pieceLoad.look(g, loading.done(), sc.detail.settled() && (sc.props == nil || sc.props.settled()))
		if benchSeconds > 0 && loading.done() && !g.questSceneWaits() && (!herdAsked.on() || settled > 0 || sc.detail.settled()) { // the herd's frames are measured with the land done
			if loadTime == 0 {
				loadTime = time.Since(began).Seconds()
			}
			// The first frames are not counted, and the clock starts after
			// them, so the flight is measured for its whole length.
			flown := 0.0
			if settled++; settled > benchWarmUp {
				if flightAt.IsZero() {
					flightAt = time.Now()
					ring.Flushes() // those before are not counted
					herdAsked.begin()
					if err := parts.begin(); err != nil {
						return fmt.Errorf("-bench-cpu: %w", err)
					}
				} else {
					frameTimes = append(frameTimes, rl.GetFrameTime())
					fineTotal.add(sc.detail)
					if sc.detail != nil {
						worked.add(&sc.work, sc.detail.stats.last, time.Duration(float64(rl.GetFrameTime())*float64(time.Second)))
					}
					shownTotal += sc.shown
					drawnTotal += sc.drawn
					animalsTotal += sc.wild.drawn
				}
				flown = time.Since(flightAt).Seconds()
				parts.flushed(ring.Flushes())
			}
			if flown >= benchSeconds && len(frameTimes) > 0 {
				st := measure(frameTimes)
				var mem runtime.MemStats
				runtime.ReadMemStats(&mem)
				fmt.Print(st.report(sc.look.String(), loadTime, float64(shownTotal)/float64(len(frameTimes)), float64(drawnTotal)/float64(len(frameTimes)), sc.held(), sc.faces, valley.Chunks(), float64(mem.Sys)/(1<<20)))
				fmt.Print(parts.report(len(frameTimes)))
				fmt.Print(herdAsked.report(len(frameTimes)))
				fmt.Printf("window %dx%d\n", rl.GetScreenWidth(), rl.GetScreenHeight())
				fmt.Printf("animals drawn a frame %.1f (-wildlife %s, -bench-low %g)\n", float64(animalsTotal)/float64(len(frameTimes)), wildMode, benchLow)
				fmt.Print(pieceLoad.report())
				fmt.Print(sc.quest.dragon.report()) // #473
				fmt.Print(fineTotal.report(sc.detail))
				fmt.Print(sc.life.report())
				fmt.Print(worked.report())
				if *castersFlag > 0 {
					fmt.Printf("casters %d, a cast each every %g s, effects %s (-casters)\n", *castersFlag, castRound, impact.CurrentQuality())
				}
				if benchSkills {
					fmt.Printf("skill volleys %d, one every %g s (-bench-skills)\n", int(volleyed/benchVolley), benchVolley)
				}
				return nil
			}
			if benchSkills {
				volleyed = benchSkillsAt(g, flown, volleyed) // the camera stays with the player
			} else if *castersFlag > 0 {
				volleyed = castersAt(g, *castersFlag, flown, volleyed) // so does this one
			} else if benchStill || herdAsked.on() {
				// The camera stays where it started, looking where it looked.
			} else {
				benchPath(&g.cam, flown, benchLow, g.land.Ground)
			}
		}

		if screenshot != "" && freePointer != nil {
			rl.SetMousePosition(int(freePointer[0]), int(freePointer[1]))
		}
		rl.BeginDrawing()
		// The reticule marks the middle of the screen. A plain first-person
		// screenshot leaves it out, so the picture is of the valley alone.
		reticule := screenshot == "" || demo || (g.third && !g.flying)
		g.lightFigure(rl.GetFrameTime())
		parts.run("crowd", func() { sc.others = g.crowd(float64(rl.GetFrameTime())) })
		now := g.now()
		sc.beasts, sc.cues = g.herd(now, float64(rl.GetFrameTime()))
		sc.beasts = append(sc.beasts, g.parade(float64(rl.GetFrameTime()))...)                            // quest_march.go
		sc.beasts = append(sc.beasts, g.wearers(float64(rl.GetFrameTime()))...)                           // quest_newts.go
		sc.beasts = append(sc.beasts, sc.ducks.update(g, loading.done())...)                              // ducks.go
		sc.beasts = append(sc.beasts, herdAsked.update(g, loading.done(), float64(rl.GetFrameTime()))...) // benchherd.go
		sc.wild.update(g, [3]float64{float64(g.cam.X), float64(g.cam.Y), float64(g.cam.Z)}, loading.done(), float64(rl.GetFrameTime()))
		sc.life.update(g, loading.done(), float64(rl.GetFrameTime()))
		sc.cast.tend(g, loading.done(), float64(rl.GetFrameTime()))
		sc.telegraphs, sc.telegraphNow = g.warned(append(g.telegraphs(now), g.questDangers()...)), now
		sc.garden, sc.still = g.gardenNow(now), g.settings.ReducedMotion
		sc.weak = g.weak
		sc.trickThings, sc.trickBits, sc.trickFlashes = g.trickThings, g.trickBits, g.trickFlashes
		sc.hearth = g.hearthPropsNow()
		sc.regrowNow = now
		sc.popsNow = now
		sc.ground = g.cover()
		sc.thrown = &g.thrown
		sc.things = g.things
		sc.dprops = g.props
		sc.keepChests, sc.keepChestT = g.keepChestsNow(), now
		sc.quest.world = g.questWorldNow()
		sc.rack, sc.waystones = g.rackNow(), g.waystonesNow()
		sc.heroic = g.heroicNow()
		sc.sparRing = g.at.realm == proto.Grounds && !g.busy()
		seen := g.cam
		if g.shakes() {
			seen = g.impact.Shaken(g.cam, fieldOfView)
		}
		seen = g.questCamera(g.giantCamera(seen)) // it looks up as the Old Keeper comes (#485), and where a step looks (#470)
		sc.giant = g.giantLook(sc.cast)
		g.glows.Pass(float64(rl.GetFrameTime()))
		parts.run("lights", func() {
			glow.Shine(sc.heroic.lamps(sc.waystones.lamps(g.charmLamps(g.glows.Shown(), sc.day.tint), sc.day.tint), sc.day.tint))
		})
		sc.charms = g.passCharms(float64(rl.GetFrameTime())) // #466
		sc.echoes = g.passEchoes(&sc.charms)                 // #486
		sc.bubbles = g.bubblesNow()                          // #609
		sc.arms = g.viewmodel(seen)
		who := g.figure()
		g.followTrails(float64(rl.GetFrameTime()), sc.arms, who)
		parts.run("follow", func() {
			sc.volley = g.volleyNow(append(append(gardenRuns(sc.garden), g.drawRuns(sc.arms, who)...), g.burstRuns()...))
		})
		g.lootDemo(now, loading.done(), screenshot != "", benchSeconds > 0) // loot_demo.go
		g.snd.frame(g, sc, sc.volley, loading.done(), float64(rl.GetFrameTime()))
		sc.loot = g.lootNow(now) // #604
		sc.showStands(g, now, loading.done(), screenshot != "")
		sc.trails, sc.armsTrail = g.trails(sc.arms != nil || who == nil), nil
		if sc.arms != nil {
			sc.armsTrail = &g.trail
		}
		sc.room = g.at.realm == proto.Workshop
		if !sc.room {
			g.leaveBoxTools()
		}
		if shown := g.shownLayers(); sc.slice != shown {
			sc.slice = shown // the room is meshed again with the layers shown
			// While a slice is shown the room's cells of detail are not
			// made or drawn, and changing it forgets them (#459).
			room := detail.CellsOf(workshop.Chunk)
			sc.detail.forget(room[:])
			sc.remesh(g.valley, [][3]int{workshop.Chunk})
		}
		lo, hi, picked := g.sel.shown()
		sc.picked, sc.pickedShow = [2][3]int{lo, hi}, picked
		sc.paintBlocks(g)
		sc.preparePreview(g, float64(rl.GetFrameTime()))
		sc.askSmall(g)
		pictures := thumbsPerFrame
		if screenshot != "" {
			pictures = math.MaxInt // the picture is of one frame: all are in it
		}
		sc.prepareThumbs(append(append(g.blueprints[:len(g.blueprints):len(g.blueprints)], ideaShapes()...), freeShapes()...), pictures)
		sc.prepareHints(g, pictures) // #483: before the daylight is set
		sc.prepareLoot(g)            // #604: before it too
		sc.prepareStand(g)
		sc.setDaylight(g.hour(), g.daySeconds())
		sc.loaded = loading.done()
		mark := g.preview()
		sc.placing = mark.placing()
		sc.draw(&seen, g.underwater(), mesh.Darkness(g.valley, float64(seen.X), float64(seen.Y), float64(seen.Z)), who, reticule, mark)
		near := sc.detail.settled() && (sc.props == nil || sc.props.settled())
		if g.coming.pass(float64(rl.GetFrameTime()), loading.done() && !g.busy(), near) {
			g.comesIn()
			if screen != nil {
				glog.Printf("the player comes in: all the land is drawn, and what is near is there: %v", near)
			}
		}
		if screen != nil {
			g.coming.draw()
			if g.coming.cover() == 1 && rl.IsMouseButtonDown(rl.MouseButtonLeft) {
				g.hudPress = true // its release must not choose a button after loading
			}
		}
		if screen != nil && g.coming.screen() {
			// The world is drawn under it, because that is what makes the
			// plants and the detail.
			step, part := stepDraw, float32(loading.loaded)/float32(max(1, loading.total))
			if g.busy() {
				step, part = stepTravel, unknown
			} else if loading.done() {
				step, part = stepNear, unknown
			}
			if screen.draw(step, part, stalled) {
				glog.Printf("the player closed the game: the land had stopped loading")
				g.menu.quit = true
			}
			rl.EndDrawing()
			continue
		}
		if screen != nil {
			screen.again()
		}
		if drawsGameUI(screenshot, demo || lootAsked.what != "", g) {
			sc.hud.SetScale(ui.AutoScale(rl.GetScreenWidth(), rl.GetScreenHeight(), g.settings.uiOffset()))
			// The click that opened a menu from the HUD is let go over the
			// menu: until then the menu only shows.
			sc.hud.ShowOnly(!g.inMenu() || g.hudPress)
			if !rl.IsMouseButtonDown(rl.MouseButtonLeft) && !rl.IsMouseButtonReleased(rl.MouseButtonLeft) {
				g.hudPress = false
			}
			// A menu fading out is not lit by the pointer: it is going.
			sc.hud.Hovers((g.pointerFree(captured) || g.at.realm == proto.Workshop && g.toolbarPointerFree(captured)) && !g.menu.closing)
			sc.hud.Begin()
			// In build mode only what is about building shows. With the
			// game menu open, nothing else does.
			drewMenu := g.menu.open // a click on Resume closes it as it is drawn
			if g.menu.open {
				// The menu fades in over menuFade when Esc opens it.
				sc.menuLayer.faded(g.menu.shown(), func() { sc.drawGameMenu(g, playerName, playingWhere(joinAddr)) })
			} else if g.questModal() {
				sc.drawTracker(g) // a talk stands where the bar is
			} else if g.quests.tiptoe.on {
				sc.drawTracker(g) // nobody fights here, and nobody is hurt (quest_table.go)
			} else if g.mode == fighting {
				sc.drawTracker(g) // #503, at the top right
				sc.drawHealth(&seen, g.things, g.overhead(), g.progress.Character.Level)
				if c, ok := g.castNow(); ok {
					sc.drawCharge(c) // a cast (#342)
				}
				if c, ok := g.ringNow(); ok {
					x, y := sc.ringAt(&seen, who)
					sc.drawRing(c, x, y, g.settings.ReducedMotion) // a power shot (#606)
				}
				sc.drawFightBar(g)
				sc.drawStrip(g) // #337: Keeper Level and the weapon in hand
				sc.drawPlayerHealth(g.shownVitals(), rl.GetTime(), g.vitalsAt(sc.hud.W(), sc.hud.H()))
				sc.drawPartyHUD(g, true) // #326
				sc.drawSparring(g.spar, g.now(), g.settings.ReducedMotion)
				sc.drawMicroBar(g) // #337: Character, Inventory, Talents & Abilities, Guide
				if g.at.realm == proto.Land && !g.busy() {
					sc.drawBountyTracker(g, float64(rl.GetFrameTime())) // #451
				}
			} else if drawsBuildHUD(screenshot, demo) {
				sc.drawTracker(g)
				if g.at.realm == proto.Land && !g.busy() {
					sc.drawBountyTracker(g, float64(rl.GetFrameTime())) // #451
				}
				sc.drawBuildBar(g.barItems(), g.slot, g.barKeys(), g.at.realm != proto.Workshop, g.library.open)
				sc.drawPartyHUD(g, false) // #326
				sc.drawStrip(g)           // #337
				sc.drawMicroBar(g)        // #337
				if g.library.open {
					sc.drawLibrary(g)
				}
				if g.at.realm == proto.Workshop && !g.at.menu && g.rpg.open == rpgNone && !g.library.open && !g.busy() {
					sc.drawToolbar(g, g.toolbarPointerFree(captured))
				}
			}
			if offer, line := g.lineShown(mark); offer {
				sc.drawOffer(g.offer)
			} else if line != "" {
				sc.drawSaid(line, g.promptTop(sc.hud.H()))
			} else if line := sceneLine(); line != "" && !g.inMenu() {
				sc.drawSaid(line, g.promptTop(sc.hud.H())) // #624
			}
			if !g.menu.open {
				sc.drawBurstEdge(g)                                        // #367 part 4
				sc.drawXPFloats(g.levels, &seen, g.settings.ReducedMotion) // #367 part 4
				sc.drawLevels(g.levels, g.settings.ReducedMotion)          // #322
				sc.drawToasts(g, g.settings.ReducedMotion)                 // #323
				sc.drawLootCard(g, &seen)                                  // #604
				sc.drawSparOver(g, &seen)
				if g.sparUI.open() {
					sc.sparLayer.faded(g.sparShown(), func() { sc.drawSparModal(g) })
				}
				if g.dungeonModal() {
					sc.drawDungeonModal(g)
				} else {
					sc.drawDungeonOver(g, &seen)
					sc.drawWardOver(g, &seen) // the Keep's wards (#443)
					sc.drawLantern(g, &seen)  // the party's lantern and the Old Keeper's words (#485)
				}
				if g.at.realm == proto.Land && !g.inMenu() && !g.busy() {
					sc.drawHearthWord(g, &seen) // #337: the Hearth's signpost
				}
				sc.drawQuests(g, &seen)
				sc.drawTravel(g)
				sc.drawBestTimes(g)      // #635
				sc.drawEchoHUD(g, &seen) // #486
				sc.drawPings(g, &seen)   // #609
				if g.pings.wheel {
					sc.drawPingWheel(g)
				}
				if g.rpgDraws() {
					sc.drawRPG(g) // #337: Character, Inventory or Talents & Abilities
				}
				if g.stands.pane.open {
					sc.drawStandPane(g) // #604
				}
				sc.drawBorderLabel(sc.plot.shown, float64(rl.GetFrameTime()))
				if !showDebug {
					sc.drawDebugHint()
				}
			}
			sc.drawMapGoing(g) // #546: another menu ends the fade
			if g.menu.closing && !drewMenu {
				// The menu fades out over play. The kit only shows, so
				// nothing in it takes a key or a click.
				sc.menuLayer.faded(g.menu.shown(), func() { sc.drawGameMenu(g, playerName, playingWhere(joinAddr)) })
			}
			sc.drawMarks(g) // over everything: a mark waits for no menu (#622)
			sc.hud.End()
			drawDevData()
		}
		g.snapMark()

		if sceneWaits && loading.done() {
			sceneWaits = false
			if err := g.applyScene(playtestScene); err != nil {
				return err
			}
			wantGrounds = playtestScene.Place.Spot == playtest.TrainingGrounds
			wantDungeon = !wantGrounds
		}
		if startInGrounds && loading.done() && g.at.realm == proto.Land && !g.busy() {
			startInGrounds = false
			g.travel(proto.Grounds)
			wantGrounds = true
		}
		if startInWorkshop && loading.done() && g.at.realm == proto.Land && !g.busy() {
			startInWorkshop = false
			g.travel(proto.Workshop)
			wantWorkshop = true
		}
		if startInDungeon != "" && loading.done() && g.at.realm == proto.Land && !g.busy() {
			g.goDungeon(startInDungeon)
			startInDungeon = ""
			wantDungeon = true
		}
		if err := g.wardWaitOver(screenshot != "" && loading.done()); err != nil {
			return err // -ward-wait from a start that is not in a ward (#451)
		}
		sceneComes, err := g.questSceneComes((screenshot != "" || benchSeconds > 0) && loading.done())
		if err == nil && screenshot != "" {
			sceneComes, err = g.questViewed(sceneComes, loading.done() && !g.busy()) // quest_view.go
		}
		if err != nil {
			return err
		}
		if screenshot != "" && !sceneComes && loading.done() && !g.busy() && (!wantGrounds || g.at.realm == proto.Grounds) &&
			(!wantWorkshop || g.at.realm == proto.Workshop) && (!wantDungeon || g.at.realm == proto.Dungeon && g.dungeon != nil && (!screenWaitsForFoes(dungeonScreen) || g.dungeon.phase == proto.DungeonFight && len(g.things) > 0)) &&
			(wardWait <= 0 || g.ward != nil && g.now()-g.ward.since >= wardWait) && sc.detail.settled() && (sc.look != lit || sc.props.settled() && !(sc.life != nil && sc.life.waiting)) {
			if settled == 0 && wantWorkshop && demo {
				g.demoBlueprints()
				if menuDemo == "myblocks" || menuDemo == "myblockspage" || menuDemo == "painter" || strings.HasPrefix(menuDemo, "library") {
					g.demoMyBlocks()
				}
			}
			if settled == 0 && strike == "" {
				// The body has stood still while the land loaded: let it
				// take its stance, as it has in play by then (#356: the
				// first-person arms showed only the weapon's tip).
				g.settleBody()
			}
			if settled == 0 && wantGrounds && (strike != "" || orbit != 0) {
				g.strike(strike, orbit) // arriving in the grounds turned the camera back
			}
			if settled == screenshotFrames-1 && slamDemo {
				showSlam(g)
			}
			if settled == screenshotFrames-1 && skillFX != "" {
				showSkillFX(g, skillFX)
			}
			if settled == screenshotFrames-1 && *castersFlag > 0 {
				showCasters(g, *castersFlag)
			}
			if settled == screenshotFrames-1 && wantWorkshop && demo {
				g.toggleGuide() // -workshop -demo shows the Guide at the workshop
			}
			if settled == menuFrame(menuDemo) {
				showMenu(g, menuDemo)
				if menuDemo == "smalldone" {
					sc.settle()
					e := g.placeSmall()
					sc.remesh(g.valley, e.Chunks) // the light too: the next frame is the picture
					g.target = g.look(demoAim[0], demoAim[1])
				}
			}
			if settled == screenshotFrames-1 && *questScreen != "" {
				if err := showQuestScreen(g, *questScreen); err != nil {
					return err
				}
			}
			if settled == screenshotFrames-1 && *jokeFlag != "" {
				showJoke(g, *jokeFlag)
			}
			if settled == screenshotFrames-1 && sparScreen != "" {
				showSpar(g, sparScreen, sparAt)
			}
			if settled == screenshotFrames-1 && dungeonScreen != "" {
				showDungeon(g, dungeonScreen)
			}
			if settled++; hitsDemo && settled == screenshotFrames {
				showHits(g) // drawn in the last frame, the one captured
			}
			if settled > screenshotFrames && !digging() {
				// Capture before the frame is presented, without the overlay.
				// Flat shapes (the reticule, the underwater tint) are queued
				// until the frame ends. Send them now so they are in the image.
				rl.DrawRenderBatchActive()
				drawLoadingDemo(sc.hud, g.settings)
				shot := rl.LoadImageFromScreen()
				saved := rl.ExportImage(*shot, screenshot)
				rl.UnloadImage(shot)
				rl.EndDrawing()
				if !saved {
					return fmt.Errorf("could not save the screenshot to %s", screenshot)
				}
				return nil
			}
		}

		help := g.controlHelp()
		tools := g.buildToolHelp()
		if g.mode == fighting {
			tools = "Left click attack   1-4 aim a skill (hold it and let go to use it): left click uses it, right click or Esc cancels   B build mode"
		}
		if !loading.done() {
			tools = "Building and fighting start when the land has loaded"
		}
		if stalled {
			tools = "The land has stopped loading. Close the game and start it again; the log says what happened"
		}
		debugY := int32(debugTop)
		// The debug text shows only when F3 has asked for it. A message
		// about loading is not debug, so it always shows.
		if !showDebug {
			if !loading.done() || stalled {
				rl.DrawText(tools, 12, debugY, 18, rl.RayWhite)
				if !loading.done() {
					rl.DrawText(fmt.Sprintf("loading chunks %d/%d", loading.loaded, loading.total), 12, debugY+24, 18, rl.RayWhite)
				}
			}
			rl.EndDrawing()
			continue
		}
		rl.DrawText(help, 12, debugY, 18, rl.RayWhite)
		rl.DrawText(tools, 12, debugY+48, 18, rl.RayWhite)
		if g.third || g.flying {
			m := &models[g.model]
			rl.DrawText(fmt.Sprintf("F6 next gear set   %d of %d: %s, %s", g.model+1, len(models), m.Name, m.Note), 12, debugY+72, 18, rl.RayWhite)
		}
		status := fmt.Sprintf("%d faces, %d drawn   %d fps   L look: %s   remesh %.1f ms (most %.1f), %d waiting",
			sc.faces, sc.drawn, rl.GetFPS(), sc.look, ms(remeshLast), ms(remeshMost), sc.waiting())
		if !loading.done() {
			status = fmt.Sprintf("loading chunks %d/%d   %s", loading.loaded, loading.total, status)
		}
		rl.DrawText(status, 12, debugY+24, 18, rl.RayWhite)
		rl.DrawText(fmt.Sprintf("You are on %s   H your border   %s   %s", whose(g.land, me, g.player.Pos[0], g.player.Pos[2]), g.here(), placeLine(g.land, g.at.realm, g.player.Pos)), 12, debugY+96, 18, rl.RayWhite)
		rl.DrawText(sc.detail.line(), 12, debugY+120, 18, rl.RayWhite)
		rl.EndDrawing()
	}
	if screenshot != "" {
		return errors.New("the window closed before the screenshot was taken")
	}
	return nil
}

// buildToolHelp gives the F3 controls for the item in hand.
func (g *game) buildToolHelp() string {
	if g.smallInHand() != nil {
		return "Left click take   Right click place   1-8 or wheel pick a slot   R/G turn   J flip   Arrows nudge   B fighting mode"
	}
	tools := "Left mouse break   Right mouse place   1-8 or wheel pick a slot   R/T brush size   C chip pieces off   B fighting mode"
	if g.third {
		tools = "Left click break   Right click place   1-8 or wheel pick a slot   R/T brush size   C chip pieces off   B fighting mode"
	}
	return tools
}

// startInitialMeshing finishes changes made only to the client's initial
// world before background workers begin reading it.
func startInitialMeshing(ctx context.Context, w *world.World, chunks [][3]int, workers int, build mesh.Builder, prepare func()) <-chan mesh.Result {
	prepare()
	return mesh.BuildAsyncWith(ctx, w, chunks, workers, build)
}

// drawsGameUI says whether this frame draws the HUD and menus. A normal
// screenshot leaves the build HUD out, but an explicitly requested Guide
// is itself part of the picture even without -demo or -fight.
func drawsGameUI(screenshot string, demo bool, g *game) bool {
	// A server event can open a talk during travel. Even before the
	// loading picture shows, its buttons must wait for a visible frame.
	if screenshot == "" && g.coming.cover() == 1 {
		return false
	}
	return screenshot == "" || demo || g.mode == fighting || g.menu.open || g.at.menu || g.rpg.open != rpgNone || g.stands.pane.open || g.questModal() || g.marks.asking || g.marks.sign > 0
}

// drawsBuildHUD says whether the build bar belongs behind the picture. Menus
// can make the UI frame necessary without asking for the demo HUD itself.
func drawsBuildHUD(screenshot string, demo bool) bool {
	return screenshot == "" || demo
}

// familyNamed gives the weapon family a data file id names.
func familyNamed(id string) (progress.Type, bool) {
	for _, f := range progress.AllBuilt() {
		if f.ID() == id {
			return f, true
		}
	}
	return 0, false
}
