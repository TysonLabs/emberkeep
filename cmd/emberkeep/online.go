package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"math"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/carve"
	"github.com/TysonLabs/emberkeep/internal/client"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/host"
	playerkey "github.com/TysonLabs/emberkeep/internal/identity"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/server"
	"github.com/TysonLabs/emberkeep/internal/workshop"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The game always plays on a server. With -join it is one across a network.
// Without, it is one inside this program, with this player alone on it.
//
// The game keeps its own copy of the world, made from what the server
// sends. When the player builds, the game changes its copy at once, so the
// block is there without a wait, and asks the server for the same. The
// server sends every chunk it changes, whole, which puts the copy right if
// the two ever differ.

// How to join, as the command line gave it.
var (
	joinAddr     string // the server's address; empty for a server in this program
	playerName   string
	joinPassword string
	keyFile      string // the player's key file; empty for the default place
	// startAtWelcome stands the player where the server says, and not at
	// -x and -z.
	startAtWelcome bool
)

// PasswordEnv is the environment variable a server's password may be given
// in, so that it is not in the command line.
const PasswordEnv = host.PasswordEnv

// localKey is the key of the one player of a server inside this program.
var localKey = [32]byte{'a', 'l', 'o', 'n', 'e'}

// worldTime is how long the whole world may take to come from a server.
const worldTime = 3 * time.Minute

// localServerConfig gives the in-process server's configuration. Picture
// flags only alter dungeon runs when a starting dungeon was requested.
func localServerConfig(seed uint32) server.Config {
	cfg := server.Config{Seed: seed, Capacity: startPlayers, Armed: startArmed && startQuest == "" && !sceneAsked(), AllWeapons: allWeapons, Quests: startBook(), Playtest: sceneAsked()}
	if startInArena && startInDungeon != "" {
		cfg.SkipTo = dungeon.MaxRooms // the last room (#325)
	}
	if isEnd(startInDungeon) {
		cfg.OpenEnd = true // the picture's run of the end dungeon (#325)
	}
	return cfg
}

// enter joins the server and takes the whole world from it. It returns
// the link, the welcome, the world, and whatever else the server said
// meanwhile.
func enter(seed uint32, c *coming) (client.Link, proto.Welcome, *world.World, []proto.Event, error) {
	var link client.Link
	var none proto.Welcome
	if joinAddr == "" {
		s, err := server.New(localServerConfig(seed))
		if err != nil {
			return nil, none, nil, nil, err
		}
		if digDemo && !digBesidePond(s.World(), s.Land(), digFrom[0], digFrom[1]) {
			return nil, none, nil, nil, errors.New("-dig found no pond with a bank near the start")
		}
		if secretsDemo {
			s.OpenEverySecret()
		}
		if springDemo {
			springOnPillar(s.World(), s.Land(), int(math.Floor(digFrom[0])), int(math.Floor(digFrom[1])))
		}
		name := playerName
		if name == "" {
			name = "Player"
		}
		hello := proto.Hello{Version: proto.Version, Name: name, Key: localKey}
		if err := skipToQuest(s, hello, startBook()); err != nil { // -quest (queststart.go)
			return nil, none, nil, nil, err
		}
		if err := startScene(s, hello); err != nil { // -scene (scenestart.go)
			return nil, none, nil, nil, err
		}
		if link, err = client.Local(s, hello); err != nil {
			return nil, none, nil, nil, err
		}
		keepOwnJournal(s)
	} else {
		addr, err := client.Address(joinAddr)
		if err != nil {
			return nil, none, nil, nil, err
		}
		path := keyFile
		if path == "" {
			if path, err = playerkey.DefaultPath(); err != nil {
				return nil, none, nil, nil, err
			}
		}
		id, err := playerkey.LoadOrCreate(path)
		if err != nil {
			return nil, none, nil, nil, err
		}
		if link, err = client.Dial(context.Background(), addr, id, playerName, joinPassword); err != nil {
			return nil, none, nil, nil, err
		}
		fmt.Fprintln(os.Stderr, client.JoinedLine(addr))
		glog.Printf("joined the server at %s as %q; the world is coming", addr, playerName)
	}
	if joinAddr == "" {
		glog.Printf("playing alone: a server in this program, seed %d, %d places", seed, startPlayers)
	}
	began := time.Now()
	var (
		welcome proto.Welcome
		rest    []proto.Event
		got     int
		valley  = new(world.World)
	)
	for welcome.You == 0 || got < welcome.Chunks {
		events := link.Events()
		for _, e := range events {
			switch e := e.(type) {
			case proto.Welcome:
				welcome = e
			case proto.Chunk:
				if welcome.You != 0 && got == welcome.Chunks {
					// Of the next world: who comes on at a quest's way in is
					// taken in at once (#468).
					rest = append(rest, e)
					continue
				}
				if err := valley.LoadChunk(e.At[0], e.At[1], e.At[2], e.Data); err != nil {
					link.Close()
					return nil, none, nil, nil, fmt.Errorf("the server sent a chunk that does not load: %w", err)
				}
				got++
				c.set(got, welcome.Chunks)
			default:
				rest = append(rest, e)
			}
		}
		if len(events) > 0 {
			continue
		}
		if err := link.Err(); err != nil {
			return nil, none, nil, nil, err
		}
		if time.Since(began) > worldTime {
			link.Close()
			return nil, none, nil, nil, errors.New("the world did not come from the server")
		}
		time.Sleep(5 * time.Millisecond)
	}
	if welcome.You < 1 || welcome.Players < welcome.You {
		link.Close()
		return nil, none, nil, nil, errors.New("the server's welcome makes no sense")
	}
	glog.Printf("the world has come: player %d of %d, seed %d, %d chunks (the welcome said %d), %d other events, %.1f s",
		welcome.You, welcome.Players, welcome.Seed, got, welcome.Chunks, len(rest), time.Since(began).Seconds())
	return link, welcome, valley, rest, nil
}

// other is another player on the server, as this game shows them.
type other struct {
	fighting bool            // their weapon is out
	weapon   progress.Type   // the family of what they hold (#321)
	twists   progress.Twists // on their weapon, from Outfit (#477)
	// gear is what they are seen in, from Outfit (#604).
	gear [loot.Slots]gear.Shown

	name   string
	pos    [3]float64 // where the server last said their feet are
	shown  [3]float64 // where they are drawn: it follows pos
	yaw    float64    // the way the server last said they face
	aim    float64    // the way the server last said they aim (protocol 6)
	turned float64    // the way they are drawn facing
	anim   pose.Animator
	// skill and seed are those of their last blow, from Blow: what it
	// throws up when it lands is scattered by the striker's seed. step is
	// its combo step, hit when it hits on its clip's clock (#243), and
	// shape the ground it hits.
	skill int
	seed  uint32
	step  int
	hit   float64
	shape *pose.Action
	turns turning // a Spinning Top's (#481)
	held1 holding // a held skill's (#469)
	// trail is the trail of their swing.
	trail impact.Trail
}

// startBlow starts another player's blow, as Blow tells of it: s is the
// blow's skill. A skill's blow and slash down start their clip from its
// start, a drawn arrow from its full draw (#341); a blow of theirs still going here gives way to it (their game
// starts a kept blow at the old one's end, but this game's animation may
// be behind when the event arrives). A later step of the combo (#243)
// goes on on the same clock: the body blends from where it is into the
// combo at the moment their game is at (Blow.At), over
// combo.crossfade_ms, and the hit lands at the step's moment.
func (o *other) startBlow(e proto.Blow, s *combat.Skill) {
	f := fluidity.Tuned()
	o.skill, o.seed, o.step, o.shape = e.Skill, e.Seed, combat.StepSlash, shapeOf(s)
	o.hit = s.Act.HitTime()
	if e.Skill == 0 && e.Combo > combat.StepSlash && combat.Of(e.Family).Back.Act != nil { // the sword's one clip
		o.step, o.hit = e.Combo, f.StepHitMS(e.Combo)/1000
		at := math.Max(0, math.Min(float64(e.At)/1000, o.hit))
		if going, _, _, _ := o.anim.Acting(); going != nil && !combat.OnTrack(going) {
			o.anim.Stop()
		}
		o.anim.Continue(pose.Combo, at, f.Combo.CrossfadeMS/1000)
		return
	}
	if going, _, _, _ := o.anim.Acting(); going != nil {
		o.anim.Stop()
	}
	if s.Draw != nil {
		// A drawn arrow (#341) is told of as its draw is let go: the
		// body plays it from the full draw into the release.
		o.anim.Continue(s.Act, s.Act.WindUp, 0)
		return
	}
	o.anim.Start(s.Act)
	o.turns = startTurns(s)         // Spinning Top (#481)
	o.held1 = startHold(s, e.Skill) // #469
}

// followTrack keeps another player's combo on its clock (#243), as the
// player's own does: this game is told of a step only as it starts, so a
// step of theirs plays as one no press has continued yet, the slash or
// the combo broken after hit 2, changing at the same moment with no seam.
func (o *other) followTrack() {
	act, _, _, since := o.anim.Acting()
	f := fluidity.Tuned()
	if o.skill != 0 || !combat.OnTrack(act) {
		return
	}
	if want := combat.TrackClip(o.step, false); want != act {
		fade := 0.0
		if since*1000 > f.SplitAtMS(o.step)+1e-3 {
			fade = f.Combo.CrossfadeMS / 1000
		}
		o.anim.Continue(want, since, fade)
	}
}

// tell asks the server for something.
func (g *game) tell(r proto.Request) {
	g.snd.told(g, r)
	if g.link != nil {
		g.link.Send(r)
	}
}

// hear takes what the server has said. It returns the chunks to draw
// again, which is none if the game's copy of the world already agreed.
// learnBlueprint keeps what the server says a blueprint slot now holds.
// Its bytes are read at once: they may be part of a message.
func (g *game) learnBlueprint(e proto.Blueprint) {
	if e.Slot < 0 || e.Slot >= build.Slots {
		return
	}
	if g.shop.saving == e.Slot+1 {
		g.shop.saving = 0 // the answer to the save
	}
	if len(e.Data) == 0 {
		g.blueprints[e.Slot], g.blueprintNames[e.Slot] = nil, ""
		return
	}
	shape, err := build.ReadBlueprint(e.Data)
	if err != nil {
		glog.Printf("the server sent blueprint %d that does not read: %v", e.Slot, err)
		return
	}
	g.blueprints[e.Slot], g.blueprintNames[e.Slot] = shape, e.Name
}

func (g *game) hear(events []proto.Event) [][3]int {
	var (
		named   [][3]int
		differs bool
		buf     []byte
	)
	if now := g.now(); g.ownServer {
		// It ticks as it is asked, and lost what it did not count: the
		// clock is learnt again from the next stamp.
		if now-g.heardAt > server.MaxTick {
			g.sclock.known = false
		}
		g.heardAt = now
	}
	for _, e := range events {
		if t, ok := stampOf(e); ok {
			g.sclock.hear(g.now(), t)
		}
		g.snd.hears(g, e) // before the game takes it
		g.codexHears(e)   // #483
		g.jokesHear(e)    // pip_jokes.go
		if g.typesHear(e) {
			continue // charms, and the offer of a first weapon (#466)
		}
		g.echoesHear(e) // #486
		g.pingsHear(e)  // #609
		switch e.(type) {
		case proto.Chunk, proto.Cell, proto.Entered:
			g.counted = false // the small things on the plot
		}
		switch e := e.(type) {
		case proto.Clock:
			g.hearClock(e)
		case proto.Blueprint:
			g.learnBlueprint(e)
		case proto.MyBlock:
			g.learnMyBlock(e)
		case proto.Bar:
			g.learnBar(e)
		case proto.Progress:
			g.learnProgress(e)
		case proto.Gear:
			g.learnGear(e)
		case proto.Found:
			g.learnFound(e)
		case proto.LootDropped:
			g.learnLoot(e) // #604
		case proto.Potions:
			g.learnPotions(e) // #670
		case proto.Orb:
			g.learnOrb(e)
		case proto.OrbGone:
			g.orbGone(e)
		case proto.LootNote:
			g.lootNote(e)
		case proto.Secrets:
			g.learnSecrets(e) // #444
		case proto.Waystones:
			g.learnWaystones(e) // #633
		case proto.Arena:
			g.arenaHears(e) // #670
		case proto.Heroic:
			g.learnHeroic(e) // #635
		case proto.BestTimes:
			g.learnBests(e)
		case proto.WarpNote:
			g.warpNote(e)
		case proto.SecretNote:
			g.secretNote(e)
		case proto.KeepChests:
			g.learnKeepChests(e) // #451
		case proto.KeepLedger:
			g.learnKeepLedger(e)
		case proto.KeepNote:
			g.keepNote(e)
		case proto.Chunk:
			if g.arrives(e) {
				continue // a chunk of a world that is still coming
			}
			c := e.At
			if !world.InWorld(c[0]*world.ChunkSize, c[1]*world.ChunkSize, c[2]*world.ChunkSize) {
				continue
			}
			if buf = g.valley.AppendChunk(buf[:0], c[0], c[1], c[2]); !bytes.Equal(buf, e.Data) {
				if g.valley.LoadChunk(c[0], c[1], c[2], e.Data) != nil {
					continue
				}
				differs = true
			}
			named = append(named, c)
			// Loading a blueprint replaces the workshop's whole room chunk,
			// including blocks on its faces. The server sends that one changed
			// chunk; rebuild its neighbours too, because their faces were made
			// against the old room.
			if g.at.realm == proto.Workshop && c == workshop.Chunk {
				for axis := range c {
					for _, step := range [2]int{-1, 1} {
						n := c
						n[axis] += step
						if world.InWorld(n[0]*world.ChunkSize, n[1]*world.ChunkSize, n[2]*world.ChunkSize) {
							named = append(named, n)
						}
					}
				}
			}
		case proto.Cell:
			// One block, as the server has it. While a world is still
			// arriving, its chunks bring every block.
			x, y, z := e.At[0], e.At[1], e.At[2]
			if g.at.arriving > 0 || !world.InWorld(x, y, z) {
				continue
			}
			if ed := build.PutCell(g.valley, e.At, e.Data); ed.Changed > 0 {
				named, differs = append(named, ed.Chunks...), true
			}
		case proto.KeepStage:
			g.keepRises(int(e.Stage))
		case proto.StepAside:
			g.say("Step out of the way first")
		case proto.Player:
			if e.Who == me || !finite(e.Pos[0], e.Pos[1], e.Pos[2], e.Yaw) {
				continue
			}
			o := g.others[e.Who]
			if o == nil {
				o = &other{shown: e.Pos, turned: e.Yaw}
				if g.others == nil {
					g.others = map[int]*other{}
				}
				g.others[e.Who] = o
			}
			o.name, o.pos, o.yaw, o.aim, o.weapon = e.Name, e.Pos, e.Yaw, e.Aim, e.Weapon
		case proto.Shot:
			g.learnShot(e)
		case proto.ShotEnded:
			g.learnShotEnded(e)
		case proto.Spot:
			g.learnSpot(e)
			g.weaponHears(e) // a Ski Jump throws its keeper (#469)
		case proto.Mended:
			g.duelHears(e)
			g.learnMended(e)
			g.healFelt(e)
		case proto.Guarded:
			g.learnGuarded(e) // #371 S3
		case proto.Parried:
			g.learnParried(e) // #635
		case proto.Warded:
			g.learnWarded(e)
		case proto.Pinned:
			g.learnPinned(e) // #371 S5
		case proto.Wielded:
			if o := g.others[e.Who]; o != nil {
				o.weapon = e.Family
			}
		case proto.Outfit:
			if o := g.others[e.Who]; o != nil {
				o.twists, o.gear = e.Twists, e.Gear
			}
		case proto.Stand:
			g.learnStand(e) // #604
		case proto.Gone:
			if w := g.ward; w != nil {
				delete(w.body.fallen, e.Who)
				delete(w.revives, e.Who)
			}
			delete(g.others, e.Who)
			delete(g.parts.keepers, e.Who)
		case proto.Stanced:
			if o := g.others[e.Who]; o != nil {
				o.fighting = e.Fighting
			}
		case proto.Blow:
			// The other player's body does the blow. What it lands on is
			// the server's to say.
			o := g.others[e.Who]
			if o == nil {
				break
			}
			if s := combat.Of(e.Family).Twisted(o.twists).Blow(e.Skill, e.Combo, fluidity.Tuned()); s != nil {
				s = pressOf(s, e) // #469
				o.fighting, o.weapon = true, e.Family
				o.startBlow(e, s)
				g.previewCast(e.Who, e.Seed, e.Point, s)
				g.flashAround(e.Who, e.Seed, o.pos, s)
				g.dashLook(e.Who, e.Seed, o.shown, o.turned, s) // #371 S5
				g.gatherLook(e.Who, e.Seed, o.shown, o.turned, e.Skill, e.Family, s)
				g.sipLook(e.Who, e.Seed, o.pos, s) // #468
			}
		case proto.BlowCancelled:
			// The other player's blow was given up before its hit: a dodge
			// roll, putting the weapon away or going down (#202, #246). It
			// ends here, and lands nothing in this game either.
			if o := g.others[e.Who]; o != nil && o.seed == e.Seed {
				g.cancelBlowSpots(e.Who, e.Seed)
				o.turns = turning{}
				o.held1.let(&o.anim)
				if act, _, _, since := o.anim.Acting(); act != nil && since < o.hit {
					o.anim.Stop()
				}
			}
		case proto.Entered:
			if g.enters(e) {
				g.quests.enterWorld(g.entered)
				// What was to be drawn again was of the old world.
				named, differs = nil, false
				g.sparReset()
				g.flights, g.spots, g.blowSpots, g.hitBurns = nil, nil, nil, nil // of the old world
				g.guards, g.wards, g.parts, g.giant = nil, nil, partsSeen{}, giantSeen{}
				g.loot = lootSeen{}
				g.potions.orbs = nil
			}
		case proto.Carved:
			// The server carved the ground of the world the game is in:
			// put the blocks as it says, and draw their chunks again. A
			// block growing back stops: it is as the server says now.
			if e.World == g.at.realm {
				blocks := make([][3]int, len(e.Cells))
				for i, c := range e.Cells {
					blocks[i] = c.Block
				}
				g.regrow.Cancel(blocks)
				landChanges.Add(1) // the shapes lie in the crater again
				if changed := carve.Apply(g.valley, e.Cells); len(changed) > 0 {
					named, differs = append(named, carve.Chunks(changed)...), true
				}
			}
		case proto.Healed:
			// The blocks grow back over a moment (cmd/internal/carving);
			// they are made whole in the world when they have grown.
			if e.World == g.at.realm {
				g.regrow.Start(g.valley, e.Blocks, g.now(), g.regrowLight(g.drawn))
				landChanges.Add(1) // the shapes lie over what grows
			}
		case proto.Thing:
			g.sees(e)
		case proto.WardState:
			g.wardState(e) // #443
		case proto.CastAt:
			g.castAt(e) // #463
		case proto.Hurt:
			g.hurts(e)
			g.weaponHears(e) // the cross of the Twin Daggers (#469)
		case proto.ThingMoved, proto.Vanished, proto.WindUp, proto.Landed, proto.Opened, proto.Closed, proto.Cancelled:
			g.creatureEvent(e)
		default:
			if !g.weaponHears(e) && !g.questHears(e) && !g.mixesHear(e) && !g.partsHear(e) && !g.giantHears(e) && !g.partyHears(e) && !g.dungeonHears(e) {
				g.duelHears(e) // #635
				g.sparHears(e)
			}
		}
	}
	if g.pings.wheel && (g.dungeonModal() || g.sparUI.open() || g.questModal()) {
		g.pings.wheel = false // the incoming screen now owns Enter and clicks
	}
	if !differs {
		return nil
	}
	return named
}

func finite(v ...float64) bool {
	for _, f := range v {
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return false
		}
	}
	return true
}

// reportEvery is how often the server is told where the player is.
const reportEvery = 0.05

// report tells the server where the player is, if they have moved.
func (g *game) report(dt float64) {
	if g.busy() || g.coming.covered() {
		return // the server would take it as said in the world being left, or as word that the player has come in
	}
	if g.sinceReport += dt; g.sinceReport < reportEvery {
		return
	}
	if pos, yaw, aim, rise := g.player.Pos, g.shownYaw(), g.aimYaw(), g.riseNow(); pos != g.reported || yaw != g.reportedYaw || aim != g.reportedAim || rise != g.reportedRise {
		g.tell(proto.Moved{Pos: pos, Yaw: yaw, Aim: aim, Rise: rise}) // the aim: the camera's in fighting mode (#235)
		g.reported, g.reportedYaw, g.reportedAim, g.reportedRise, g.sinceReport = pos, yaw, aim, rise, 0
	}
}

// bodies lists the boxes of every player the game knows of, this one
// first: nobody places a block into one.
func (g *game) bodies() []build.Box {
	out := []build.Box{g.body()}
	for _, o := range g.others {
		out = append(out, build.Box{
			Min: [3]float64{o.pos[0] - physics.HalfWidth, o.pos[1], o.pos[2] - physics.HalfWidth},
			Max: [3]float64{o.pos[0] + physics.HalfWidth, o.pos[1] + physics.Height, o.pos[2] + physics.HalfWidth},
		})
	}
	return out
}

// otherActs moves another player's body on by dt seconds. When their blow
// lands it throws up what it throws, from where they are drawn, with the
// seed of their Blow: the same pieces their own game throws.
func (g *game) otherActs(o *other, in pose.Input, dt float64, body func() *figure.Figure) {
	act, _, _, was := o.anim.Acting()
	o.anim.Advance(in, dt)
	o.turns.pass(&o.anim)
	o.held1.pass(&o.anim, dt)
	now, _, _, at := o.anim.Acting()
	o.followTrack()
	if act == nil || now == nil || !strikesGround(o.weapon, act, o.shape) || !(was < o.hit && at >= o.hit) {
		return
	}
	switch {
	case o.skill > 0:
		long := 0.0
		if w := combat.Of(o.weapon); w != nil {
			long = w.Length // their weapon, not the player's (#356)
		}
		shape := o.shape
		if shape == nil {
			shape = act
		}
		g.slamLands(true, o.seed, g.coverAt(o.shown, o.turned, shape, long), o.shown, o.turned)
	case o.step == combat.StepFinisher:
		// The shield finisher throws nothing up from the ground yet (#243).
	default:
		g.swingLands(true, o.seed, o.shown, o.turned, body())
	}
}

// follow is how fast another player is drawn moving to where the server
// says they are, as a share of the way each second.
const follow = 14

// crowd moves the other players on by dt seconds and returns them to draw.
func (g *game) crowd(dt float64) []*figure.Figure {
	if len(g.others) == 0 || dt <= 0 || len(models) == 0 {
		return nil
	}
	out := make([]*figure.Figure, 0, len(g.others))
	for who, o := range g.others {
		share := min(1, follow*dt)
		var step [3]float64
		for i := range step {
			step[i] = (o.pos[i] - o.shown[i]) * share
			o.shown[i] += step[i]
		}
		o.turned = pose.Turn(o.turned, o.yaw, turnRate, dt)
		sin, cos := math.Sincos(o.turned)
		vx, vz := step[0]/dt, step[2]/dt
		m := dressed(&models[0], gearLook(o.gear, o.weapon))
		main, off := held(m, o.fighting && !g.echoing(who), o.weapon)
		var made weaponMade
		if c, own := carried(o.weapon, 1, &o.anim); own && (main != nil || off != nil) {
			made, main, off = c, c.main, c.off // #469
		}
		main, off = inHands(m, main, off)
		cape, lift := g.capeOf(who, math.Hypot(vx, vz)) // quest_cape.go
		body := func() *figure.Figure {
			return &figure.Figure{
				Cape: cape, CapeLift: lift,
				Worn:  made.worn,
				Prop:  made.prop,
				Model: m,
				X:     float32(o.shown[0]), Y: float32(o.shown[1]), Z: float32(o.shown[2]),
				Yaw:  float32(o.turned),
				Pose: g.otherPose(who, o.anim.Pose()),
				Sun:  1,
				Main: main,
				Off:  off,
			}
		}
		// Their upper body turns toward their aim in fighting mode (#235).
		g.otherActs(o, pose.Input{Forward: vx*cos + vz*sin, Right: -vx*sin + vz*cos, Ground: true, Ready: o.fighting, Rest: restOf(m, o.fighting, o.weapon), Facing: o.turned,
			Aim: math.Remainder(o.aim-o.turned, 2*math.Pi), Aiming: o.fighting}, dt, body)
		g.holdGuard(who, &o.anim, o.fighting)
		f := body()
		low, tip, ok := f.BladeLine()
		o.trail.Follow(dt, ok && g.swinging(&o.anim, o.weapon), low, tip)
		if !ok {
			tip, ok = f.BowNock()
		}
		g.tipAt(who, tip, ok)
		out = append(out, f)
	}
	return out
}

// here names the other players, for the words on the screen.
func (g *game) here() string {
	if len(g.others) == 0 {
		return "nobody else is here"
	}
	names := make([]string, 0, len(g.others))
	for _, o := range g.others {
		names = append(names, o.name)
	}
	sort.Strings(names)
	return "here: " + strings.Join(names, ", ")
}
