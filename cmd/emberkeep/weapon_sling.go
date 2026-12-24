package main

import (
	"math"
	"os"
	"strings"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// How the Sling looks (docs/storyboards/sling.md): what it throws is made of
// little blocks, goes round as it flies, and lands with a mess of the ground
// its keeper stood on. weapon_sling_things.go has the things themselves.
var _ = lookAs(weaponLook{
	of:    progress.Sling,
	tag:   "Scoop & Throw · Far Away",
	about: "A giant's sock on a rope. Scoop up the ground and throw it, then pots, balls and jam!",
	make:  makeSling,
	holds: holdSling,
	skills: map[string]skillLook{
		"splat_pot":    {spot: "sling_splat"},
		"smoke_pot":    {spot: "sling_smoke", move: "sling_hop"},
		"bouncy_ball":  {burst: "sling_boing", move: "sling_hop"},
		"sticky_jam":   {spot: "sling_jam"},
		"giant_marble": {spot: "sling_marble"},
	},
	shot:     "sling_clod",
	drawShot: drawSlingShot,
	drawSpot: drawSlingSpot,
	hears:    slingHears,
	show:     showSling,
	sounds: weaponSounds{
		shot: scoopHeard,
		spot: slingHeard,
	},
})

// scoopHeard: what is thrown lands as the ground it was scooped from.
func scoopHeard(stem string, s shotLook, m moments) moments {
	if s.skill < 1 {
		m.ends = stem + [slingGrounds]string{"_grass_hit", "_snow_hit", "_mud_hit", "_stone_hit", "_snow_hit", "_stone_hit"}[slingOf(s.id).ground]
	}
	return m
}

// slingHeard: a pot whistles while it is up, and lands after.
func slingHeard(stem string, s spotLook, m moments) moments {
	if s.thrown() {
		return moments{goes: stem + "_travel"}
	}
	return m
}

// The Sling's skills by their place.
const (
	slingPot = iota + 1
	slingSmoke
	slingBall
	slingJam
	slingMarble
)

// slingGround is the ground something was scooped from.
type slingGround int

const (
	slingGrass slingGround = iota
	slingSnow
	slingMud
	slingStone
	slingSand
	slingWood
	slingGrounds
)

// clod is what lies in the sock of a ground. The sock has four; the other two
// look nearest to these.
func (k slingGround) clod() figure.Clod {
	return [slingGrounds]figure.Clod{figure.ClodGrass, figure.ClodSnow, figure.ClodMud, figure.ClodStone, figure.ClodMud, figure.ClodStone}[k]
}

// slingGroundOf gives the ground a block is.
func slingGroundOf(b world.BlockID) slingGround {
	switch b {
	case world.Grass, world.Leaves, world.Ivy, world.MossStone:
		return slingGrass
	case world.Dirt:
		return slingMud
	case world.Sand:
		return slingSand
	case world.Log, world.Planks, world.Timber, world.Crate, world.Barrel:
		return slingWood
	case world.Air:
		return slingGrass
	}
	return slingStone
}

// slingSaw is what the game keeps to draw the Sling's things, by the server's
// number of a shot or a spot: it is told where one is, not what it is made of.
type slingSaw struct {
	ground slingGround
	yaw    float64
	nth    int        // which bounce of a ball it is, from 1
	at     [3]float64 // where it was last, for the way ants walk
	rise   [2]float64 // how much higher the ground is there, and at the next bounce
}

var (
	slingSeen  = map[int]*slingSaw{}
	slingUnder slingGround          // what the player stands on
	slingLast  = map[int]slingLeg{} // the last bounce of each keeper's ball
)

// slingLeg is a bounce: which, when and where.
type slingLeg struct {
	nth  int
	from float64
	at   [3]float64
	yaw  float64
}

// slingKeeps is how many things it remembers: the oldest are long gone.
const slingKeeps = 256

// slingOf gives what is known of a thing, never nil.
func slingOf(id int) *slingSaw {
	if s := slingSeen[id]; s != nil {
		return s
	}
	return &slingSaw{nth: 1}
}

func slingKeep(id int, s *slingSaw) {
	if len(slingSeen) >= slingKeeps {
		slingSeen = map[int]*slingSaw{}
	}
	slingSeen[id] = s
}

// slingHears notes what the ground is where a Sling throws and lands. It keeps
// no event from anyone.
func slingHears(g *game, e proto.Event) bool {
	if g.inHand() == progress.Sling {
		slingUnder = g.slingGroundAt(g.player.Pos)
	}
	switch e := e.(type) {
	case proto.Shot:
		if e.Family == progress.Sling && finite3(e.From) {
			from := e.From
			from[1] -= 1.2
			slingKeep(e.ID, &slingSaw{ground: g.slingGroundAt(from)})
		}
	case proto.Spot:
		if e.Family == progress.Sling && finite3(e.At) && finite(e.From) {
			g.slingSpotCame(e)
		}
	}
	return false
}

func (g *game) slingSpotCame(e proto.Spot) {
	saw := &slingSaw{ground: g.slingGroundAt(e.At), nth: 1, at: e.At}
	if e.Skill == slingBall && e.Patch {
		at, yaw, ok := g.standsAt(e.Who)
		if e.Who == me {
			yaw = g.blowYaw
		}
		if ok && dist(at, e.At) > 0.5 && e.Twist == 0 {
			yaw = math.Atan2(e.At[2]-at[2], e.At[0]-at[0])
		}
		// The next bounce of the same ball goes on the way of the last.
		if l, ok := slingLast[e.Who]; ok && e.From > l.from && e.From-l.from < 0.45 {
			saw.nth = l.nth + 1
			yaw = math.Atan2(e.At[2]-l.at[2], e.At[0]-l.at[0])
		}
		saw.yaw = yaw
		saw.rise = [2]float64{g.slingRise(e.At), g.slingRise(round(e.At, yaw, 3))}
		if len(slingLast) >= slingKeeps {
			slingLast = map[int]slingLeg{}
		}
		slingLast[e.Who] = slingLeg{nth: saw.nth, from: e.From, at: e.At, yaw: yaw}
	}
	slingKeep(e.ID, saw)
}

// slingRise gives how much higher than a place the ground there is.
func (g *game) slingRise(at [3]float64) float64 {
	if g.valley == nil {
		return 0
	}
	if top, ok := floorNear(g.valley, int(math.Floor(at[0])), int(math.Floor(at[2])), at[1]); ok {
		return float64(top) - at[1]
	}
	return 0
}

// slingGroundAt gives the ground under a place.
func (g *game) slingGroundAt(at [3]float64) slingGround {
	if g.valley == nil {
		return slingGrass
	}
	x, z := int(math.Floor(at[0])), int(math.Floor(at[2]))
	top, ok := floorNear(g.valley, x, z, at[1])
	if !ok {
		return slingGrass
	}
	return slingGroundOf(g.valley.At(x, int(top)-1, z))
}

// slingFull are the socks with something in them, by the empty one.
var slingFull = map[*figure.Item][slingGrounds]*figure.Item{}

func makeSling(n figure.Grown, upload bool) weaponMade {
	stage := figure.StagePlain + figure.Stage(n)
	empty := figure.SlingItems(stage, figure.ClodNone, upload)[0]
	made := map[figure.Clod]*figure.Item{}
	var full [slingGrounds]*figure.Item
	for k := range slingGrounds {
		c := k.clod()
		if made[c] == nil {
			made[c] = figure.SlingItems(stage, c, upload)[0]
		}
		full[k] = made[c]
	}
	slingFull[empty] = full
	return weaponMade{main: empty}
}

// scoopFrom is when the ground is in the sock in the clip of Scoop, in seconds.
const scoopFrom = 0.12

// holdSling fills the sock from the scoop until it lets go.
func holdSling(m weaponMade, act *pose.Action, since float64) weaponMade {
	if act != nil && act == combat.Of(progress.Sling).Basic.Act && since >= scoopFrom && since < act.HitTime() {
		if full, ok := slingFull[m.main]; ok {
			m.main = full[slingUnder]
		}
	}
	return m
}

// slingPicks is what -skill-fx shows the Sling's skills with, for pictures:
// EMBERKEEP_SLING_PICKS=1,0,2,0,1 are the picks of its four places and its
// mastery, and =scoop is the basic attack in place of any skill: a clod of each
// ground on its way, and one that hit.
const slingPicks = "EMBERKEEP_SLING_PICKS"

// showSling stages a skill for a picture, with the shapes a server tells of its
// own parts too.
func showSling(g *game, s *combat.Skill, place int) bool {
	c := &g.progress.Character
	for i, pick := range strings.Split(os.Getenv(slingPicks), ",") {
		switch {
		case pick != "1" && pick != "2":
		case i == progress.TwistMastery:
			c.Weapons[progress.Sling].Twists.Mastery = pick[0] - '0'
		case i < len(c.Weapons[progress.Sling].Twists.Picks):
			c.Weapons[progress.Sling].Twists.Picks[i] = pick[0] - '0'
		}
	}
	g.wield(progress.Sling)
	s = g.fight.Weapon().Pick(place)
	now := g.sclock.server(g.now())
	after := 0.12
	if s.Self && s.Move == nil {
		after = 0.3
	}
	scoop := os.Getenv(slingPicks) == "scoop"
	if scoop {
		g.attack()
		for t := 0.0; t < g.blowHit-0.1; t += 1.0 / 60 {
			g.animate(1.0 / 60)
		}
	} else {
		g.showClip(s, place, s.Act.HitTime()+after)
	}
	yaw := g.turned
	sin, cos := math.Sincos(yaw)
	ahead := func(d, side float64) [3]float64 {
		at := [3]float64{g.player.Pos[0] + cos*d - sin*side, g.player.Pos[1], g.player.Pos[2] + sin*d + cos*side}
		if y, ok := floorNear(g.valley, int(math.Floor(at[0])), int(math.Floor(at[2])), at[1]); ok {
			at[1] = float64(y)
		}
		return at
	}
	look := 0
	if s.Twist.Choice > 0 {
		look = proto.TwistLook(s.Twist.At, s.Twist.Choice)
	}
	id := 1<<30 + 40
	spot := func(at [3]float64, r, ago, life float64, patch bool) *proto.Spot {
		id++
		return &proto.Spot{ID: id, Who: me, Family: progress.Sling, Skill: place, At: at, Radius: r, From: now - ago, Until: now - ago + life, Patch: patch, Twist: look}
	}
	tell := func(e *proto.Spot) {
		if !slingHears(g, *e) {
			g.learnSpot(*e)
		}
	}
	g.blowYaw = yaw
	if scoop {
		for k := range 2 * slingGrounds {
			id++
			from := ahead(1, 1.3*float64(k%slingGrounds)-3.2)
			from[1] = g.player.Pos[1] + 1.4
			ago := 0.2 + 0.03*float64(k%slingGrounds)
			slingKeep(id, &slingSaw{ground: k % slingGrounds})
			e := proto.Shot{ID: id, Who: me, Family: progress.Sling, From: from, Dir: [3]float64{cos, 0, sin}, Speed: 30, Range: 16, At: now - ago}
			g.learnShot(e)
			if k >= slingGrounds { // it hit something 2 blocks on, a moment ago
				e.At = now - 2.0/30 - 0.12
				g.flights[id].shot = e
				g.learnShotEnded(proto.ShotEnded{ID: id, Pos: [3]float64{from[0] + 2*cos, from[1], from[2] + 2*sin}})
			}
		}
		g.warmAbilities(0.4)
		return true
	}
	switch place {
	case slingPot:
		at := ahead(7, 0)
		if a := s.Spot.After; a != nil {
			for i := range a.Count {
				p, in := a.Place(i, at, yaw)
				if i == 0 {
					tell(spot(p, a.Radius, 0.15, 0.35, true))
				} else {
					tell(spot(p, a.Radius, in*0.55, in, true))
				}
			}
			break
		}
		tell(spot(at, s.Spot.Radius, 0.28, 1.5, true))
		up := spot(ahead(7, 5), s.Spot.Radius, 0.25, 0.45, true)
		up.Points[0] = g.player.Pos
		tell(up)
	case slingSmoke:
		at, r, life := g.player.Pos, 0.0, 3.0
		if s.Spot != nil {
			r, life = s.Spot.Radius, s.Spot.Seconds
		}
		e := spot(at, r, 0.8, life, false)
		if own, ok := combat.Own[combat.SlingCloud](s); ok {
			e = spot(ahead(-3, 0), own.Radius, 0.8, own.Seconds, false)
		} else if s.Spot.Follow != nil {
			e.Follow = me
		}
		tell(e)
	case slingBall:
		for i := range s.Skips.Count - 1 { // on its way from the second bounce to the third
			ago := 0.15 + float64(s.Skips.Count-2-i)*s.Skips.Every
			tell(spot(ahead(s.Skips.Apart*float64(i+1), 0), s.Skips.Radius, ago, 0.6, true))
		}
		if _, ok := combat.Own[combat.SlingPuppies](s); ok {
			for i := range 3 {
				id++
				from := ahead(3*float64(i+1), 0)
				from[1] += 1
				a := yaw + 1 - float64(i)
				e := proto.Shot{ID: id, Who: me, Family: progress.Sling, Skill: place, From: from, Dir: [3]float64{math.Cos(a), 0, math.Sin(a)}, Speed: 8, Range: 6, At: now - 0.3, Twist: look}
				slingHears(g, e)
				g.learnShot(e)
			}
		}
	case slingJam:
		ago := 1.6
		if s.Spot.End != nil {
			ago = 0.72
			tell(spot(ahead(7, 7), s.Spot.Radius, 0.1, 0.35, true))
		}
		tell(spot(ahead(7, 0), s.Spot.Radius, ago, s.Spot.Seconds, false))
		if _, ok := combat.Own[combat.SlingAnts](s); ok {
			tell(spot(ahead(8, -0.5), 1, 0.9, 2.1, true))
		}
	case slingMarble:
		ago := 0.55
		e := spot(ahead(0, 0), 0, ago, s.Wave.Length/s.Wave.Speed, true)
		e.Length, e.Width, e.Yaw, e.Thick = s.Wave.Length, s.Wave.Width, yaw, s.Wave.Thick
		tell(e)
	default:
		return false
	}
	g.warmAbilities(0.4)
	return true
}
