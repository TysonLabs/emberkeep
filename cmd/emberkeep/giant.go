package main

import (
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/telegraph"
	"github.com/TysonLabs/emberkeep/internal/castmodel"
	"github.com/TysonLabs/emberkeep/internal/flycam"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The party's lantern and the Old Keeper (#485, docs/skills.md). The server
// says how full the lantern is, who holds its key, and what the Old Keeper
// does (proto.Lantern, KeyHeld, OldKeeper); his ground shapes and his shield
// come as Spots and a Laid. Here is what this game knows of it, the key, and
// where he and his parts stand each frame. He is the one of data/castmodel,
// drawn by cast.go: there is no other model of him. giantdraw.go draws the
// lantern and the light round him.

const (
	// giantKey is the lantern's key, held.
	giantKey = rl.KeyG
	// giantPartTime is how long each part of him takes to come, as the
	// server has it.
	giantPartTime = 0.6
	// giantKneels is how long into the goodbye the light starts to run down
	// him, so that it is gone (castGo) as the goodbye ends.
	giantKneels = 2.4
	// giantFaint is how much is there of a part nobody brought: like glass.
	giantFaint = 0.32
	// giantVeil is how much of him is there while he stands before
	// something the keeper must see. His cubes lie over each other, so
	// what shows of him is more than this.
	giantVeil = 0.16
	// giantSoft is the same while only an enemy that does nothing yet is
	// behind his body: he is everyone's, and stays plain to see.
	giantSoft = 0.45
	// giantSlab is that for his shield, which stands right before the fight.
	giantSlab = 0.3
	// giantSkill is the Skill of his Laid (server/giant.go).
	giantSkill = 99
	// giantHush is how long the first words about the lantern show.
	giantHush = 6.0
)

// giantGroups are his bones in the order the parts come: the shield arm, the
// bow arm, the heart and the body, the lantern and the face. They are in
// progress.Family order. A name after a colon is an extra.
var giantGroups = [progress.Families][]string{
	{"arm_l", "fore_l", "hand_l", ":shield"},
	{"arm_r", "fore_r", "hand_r", ":bow"},
	{"hips", "belly", "chest", "heart", "back", "thigh_l", "shin_l", "foot_l", "thigh_r", "shin_r", "foot_r", ":heart"},
	{"head", "hat", "beard", ":crook"},
}

// giantHolds is all he can hold.
var giantHolds = []string{"crook", "shield", "bow", "heart"}

// giantSeen is what this game knows of the lantern and the Old Keeper. The
// zero value is an empty lantern.
type giantSeen struct {
	full  float64
	since float64    // when anything first filled it, on this game's clock
	lit   [4]float64 // when each pane lit
	held  map[int]float64
	// joined remembers whose part is in him after the visible keys go away,
	// so somebody late is still invited while he is here.
	joined map[int]bool
	// waits is until when the friends may come in, on the server's clock,
	// and called whether anybody holds the key now.
	waits   float64
	pressed bool // the server was told that the key is held
	said    *proto.OldKeeper
	came    float64            // when he came, on the server's clock
	hit     float64            // when his move hit, on the server's clock
	veil    map[string]float64 // how far each part of him is seen through now, 0 to 1
	demo    float64            // for a picture: how long his movement has gone on
}

// giantHears takes an event about the lantern or the Old Keeper, and says
// whether it was one.
func (g *game) giantHears(e proto.Event) bool {
	s := &g.giant
	switch e := e.(type) {
	case proto.Lantern:
		if !finite(e.Full) {
			return true
		}
		full := max(0, min(1, e.Full))
		for i := range s.lit {
			at := float64(i+1) / float64(len(s.lit))
			switch {
			case full < at-1e-9:
				s.lit[i] = 0
			case s.full < at-1e-9:
				s.lit[i] = g.now()
			}
		}
		if s.since == 0 && full > 0 {
			s.since = g.now()
		}
		s.full = full
	case proto.KeyHeld:
		if !finite(e.From, e.Until, e.At) {
			return true
		}
		if s.held == nil {
			s.held = map[int]float64{}
		}
		if !e.On {
			delete(s.held, e.Who)
			delete(s.joined, e.Who)
			return true
		}
		if _, ok := s.held[e.Who]; !ok && len(s.held) < 16 {
			s.held[e.Who] = g.now()
		}
		if s.joined == nil {
			s.joined = map[int]bool{}
		}
		s.joined[e.Who] = true
		s.waits = e.Until
	case proto.OldKeeper:
		if !finite3(e.Pos) || !finite3(e.Aim) || !finite(e.Yaw, e.Radius, e.From, e.Until) || e.Phase < 0 || e.Phase > proto.OldKeeperGone {
			return true
		}
		s.waits = 0
		if e.Phase == proto.OldKeeperGone {
			s.said, s.held, s.joined = nil, nil, nil
			return true
		}
		if s.said == nil || e.Phase == proto.OldKeeperComes {
			s.came = e.From
			s.hit = 0
		}
		if e.Phase == proto.OldKeeperStays {
			s.hit = e.From
		}
		if e.Phase >= proto.OldKeeperMove {
			s.held = nil
		}
		s.said = &e
	default:
		return false
	}
	return true
}

// giantWaits says whether the friends' keys are waited for now.
func (g *game) giantWaits() bool { return g.sclock.server(g.now()) < g.giant.waits }

// giantAsks says whether holding the key does something now: the lantern is
// full, a friend holds it, or he is here and this keeper's part is not.
func (g *game) giantAsks() bool {
	s := &g.giant
	if s.joined[me] {
		return false
	}
	if g.at.realm == proto.Scene && s.said != nil {
		return false // he is there for everybody, and asks nothing
	}
	return s.full >= 1 && s.said == nil || g.giantWaits() || s.said != nil && s.said.Phase < proto.OldKeeperLeaves && len(s.joined) > 0
}

// giantKeyFree says whether the lantern's key works as the keeper is now: with
// a weapon out, and in a lesson whatever is in hand (#467).
func (g *game) giantKeyFree() bool { return g.mode == fighting || g.at.realm == proto.Scene }

// giantKeyWork tells the server that the lantern's key is held, and that it
// is let go.
func (g *game) giantKeyWork(down bool) {
	on := down && (g.giant.pressed || g.giantAsks())
	if on == g.giant.pressed {
		return
	}
	g.giant.pressed = on
	g.tell(proto.HoldKey{On: on})
}

// giantShield gives his shield where it stands before the party now, or nil.
func (g *game) giantShield(now float64) *laidSeen {
	for _, l := range g.parts.laid {
		if l.Who == 0 && l.Skill == giantSkill && now < l.Until {
			return l
		}
	}
	return nil
}

func eased(x float64) float64 { x = max(0, min(1, x)); return x * x * (3 - 2*x) }

// giantPin gives a figure of him of which only one part is there, with a
// place on one of its bones at a place in the world.
func giantPin(key, show, bone string, from, to [3]float64, yaw float64, limbs ...string) castSpot {
	s := castSpot{Key: key, Who: "old_keeper", At: to, Yaw: yaw, Rest: castmodel.Stand, Show: giantHolds, Bare: true,
		Faint: map[string]float32{}, Pin: &castPin{bone: bone, from: from, to: to}}
	for _, g := range giantGroups {
		for _, b := range g {
			s.Faint[b] = 0
		}
	}
	s.Faint[":"+show] = 1
	for _, b := range limbs {
		s.Faint[b] = 1
	}
	return s
}

// The places on his bones that a part of him is put down by, in cubes from
// the bone's joint (data/castmodel/figures/old_keeper.json).
var (
	shieldFoot  = [3]float64{1, -20, 7.5}
	bowGrip     = [3]float64{0, 0, 3}
	lampFoot    = [3]float64{-9, 31, 2}
	heartMiddle = [3]float64{0, 0, 3}
	giantCubes  = 4.25
)

func inBlocks(p [3]float64) [3]float64 {
	return [3]float64{p[0] / giantCubes, p[1] / giantCubes, p[2] / giantCubes}
}

var (
	shieldArm = []string{"arm_l", "fore_l", "hand_l"}
	bowArm    = []string{"arm_r", "fore_r", "hand_r"}
)

// giantFolk gives the Old Keeper and his parts as they stand at a moment on
// the server's clock.
func (g *game) giantFolk(now float64) []castSpot {
	var out []castSpot
	e := g.giant.said
	if l := g.giantShield(now); l != nil && now >= l.From {
		// It comes down like a door, and goes back up into the light.
		up := 9 * (1 - eased((now-l.From)/0.35))
		if e != nil && e.Alone {
			up = 0
		}
		to := [3]float64{l.Pos[0], l.Pos[1] + up, l.Pos[2]}
		limbs := shieldArm
		if e == nil || !e.Alone {
			limbs = nil
		}
		out = append(out, giantPin("giant-shield", "shield", "held_l", inBlocks(shieldFoot), to, l.Yaw, limbs...))
	}
	if e == nil || e.Phase == proto.OldKeeperLeaves && now >= e.From+g.giantByeTime() {
		return out
	}
	sin, cos := math.Sincos(e.Yaw)
	by := func(ahead, aside, up float64) [3]float64 {
		return [3]float64{e.Pos[0] + cos*ahead - sin*aside, e.Pos[1] + up, e.Pos[2] + sin*ahead + cos*aside}
	}
	came := now - g.giant.came
	switch {
	case e.Alone:
		out = append(out, g.giantPart(e, now, by)...)
	case e.Low:
		// Under a ceiling only his arms and his lantern come: they reach in
		// from above.
		low := func(f progress.Family, s castSpot) {
			share := g.giantShare(e, int(f), came)
			for k, v := range s.Faint {
				s.Faint[k] = v * float32(share)
			}
			if share > 0 {
				out = append(out, s)
			}
		}
		if g.giantShield(now) == nil {
			low(progress.Melee, giantPin("giant-shield", "shield", "held_l", inBlocks(shieldFoot), by(0, -3.5, -0.4), e.Yaw, shieldArm...))
		}
		low(progress.Ranged, giantPin("giant-bow", "bow", "held_r", inBlocks(bowGrip), by(1.5, 2.5, 3.6), e.Yaw, bowArm...))
		low(progress.Support, giantPin("giant-lamp", "crook", "held_r", inBlocks(lampFoot), by(-1, 0, 0.8), e.Yaw))
	default:
		s := castSpot{Key: "giant", Who: "old_keeper", At: e.Pos, Yaw: e.Yaw, Rest: castmodel.Stand, Show: giantHolds, Faint: map[string]float32{}}
		for f, bones := range giantGroups {
			share := float32(g.giantShare(e, f, came))
			for _, b := range bones {
				s.Faint[b] = share
			}
		}
		if g.giantShield(now) != nil {
			s.Faint[":shield"] = 0 // it stands before the party
		}
		switch e.Phase {
		case proto.OldKeeperMove, proto.OldKeeperStays:
			s.Clip = "loose"
		case proto.OldKeeperStands:
			s.Clip = "wave"
			if now > e.From+1.8 {
				s.Clip = "talk"
				if g.at.realm == proto.Scene { // in a lesson he kneels to listen
					s.Rest, s.Clip = castmodel.Kneel, ""
				}
			}
		case proto.OldKeeperLeaves:
			s.Rest = castmodel.Kneel
			if now > e.From+0.9 {
				s.Clip = "nod"
			}
		}
		out = append(out, s)
	}
	return out
}

// giantByeTime is how long into the goodbye the light starts to run down
// him, or one part of him.
func (g *game) giantByeTime() float64 {
	if g.giant.said.Alone {
		return 0
	}
	return giantKneels
}

// giantShare gives how much is there of the part a family builds, so long
// after he came: the parts come one after the other, and one that nobody
// brought stays faint.
func (g *game) giantShare(e *proto.OldKeeper, f int, came float64) float64 {
	share := eased((came - float64(f)*giantPartTime) / giantPartTime)
	if e.Parts[f] == 0 {
		share *= giantFaint
	}
	return share
}

// giantPart gives the one part that a keeper alone called, in its own move.
func (g *game) giantPart(e *proto.OldKeeper, now float64, by func(ahead, aside, up float64) [3]float64) []castSpot {
	in := eased((now - g.giant.came) / giantPartTime)
	hits := e.Until // when it hits: at the end of the move, or it did
	if e.Phase != proto.OldKeeperMove {
		hits = g.giant.hit
	}
	show := func(s castSpot) []castSpot {
		for k, v := range s.Faint {
			s.Faint[k] = v * float32(in)
		}
		return []castSpot{s}
	}
	switch {
	case e.Parts[progress.Melee] > 0:
		if g.giantShield(now) != nil || e.Phase > proto.OldKeeperMove {
			return nil // giantFolk has put it down
		}
		// It lifts, hangs, and comes down all at once.
		up := 2 + 5*in
		if e.Phase == proto.OldKeeperMove {
			up *= 1 - math.Pow(max(0, min(1, (now-hits+0.18)/0.18)), 2)
		}
		return show(giantPin("giant-shield", "shield", "held_l", inBlocks(shieldFoot), by(2, 0, up), e.Yaw, shieldArm...))
	case e.Parts[progress.Ranged] > 0:
		back := 0.0
		if e.Phase == proto.OldKeeperMove {
			back = -0.8 * eased((now-e.From)/(e.Until-e.From))
		}
		return show(giantPin("giant-bow", "bow", "held_r", inBlocks(bowGrip), by(2.5+back, 2.2, 5), e.Yaw, bowArm...))
	case e.Parts[progress.Magic] > 0:
		up := 6.0
		if e.Low {
			up = 4.6
		}
		return show(giantPin("giant-heart", "heart", "heart", inBlocks(heartMiddle), by(0, 0, up+0.25*math.Sin(now*2)), e.Yaw))
	}
	up := 9 - 4.4*in // a long crook dips down and hangs a light over them
	if e.Low {
		up = 6 - 2.6*in
	}
	return show(giantPin("giant-lamp", "crook", "held_r", inBlocks(lampFoot), by(0, 0, up), e.Yaw))
}

// folkNow gives who is here for the view of the cast: those who talk, on
// the land and in the quests' scenes, and the Old Keeper with the party. He is one person: while he is
// with the party he is not at home.
func (g *game) folkNow(dt float64) []castSpot {
	var out []castSpot
	giant := g.giantFolk(g.sclock.server(g.now()))
	if g.at.realm == proto.Land || g.at.realm == proto.Scene {
		out = g.withHall()
		if len(giant) > 0 || g.giant.said != nil {
			out = slices.DeleteFunc(slices.Clone(out), func(s castSpot) bool { return s.Who == "old_keeper" })
		}
	}
	if len(giant) == 0 {
		g.giant.veil = nil
		return out
	}
	danger, foes := g.giantMustShow()
	was := g.giant.veil
	g.giant.veil = map[string]float64{}
	for i := range giant {
		s := &giant[i]
		to := g.giantVeils(s, danger, foes)
		veil := max(to, was[s.Key]-dt*2)
		if was[s.Key] < to {
			veil = min(to, was[s.Key]+dt*5)
		}
		g.giant.veil[s.Key] = veil
		if s.Veiled = veil > 0; s.Veiled {
			for b, v := range s.Faint {
				s.Faint[b] = v * float32(1-(1-giantVeil)*veil)
			}
		}
	}
	return append(out[:len(out):len(out)], giant...)
}

// giantMustShow gives what he must not hide from the keeper: themself and
// the ground where an enemy will hit, and then the enemies.
func (g *game) giantMustShow() (danger, foes [][3]float64) {
	danger = append(danger, g.player.Pos)
	for _, t := range g.things {
		if t.beast != nil {
			foes = append(foes, t.beast.shown)
		} else {
			foes = append(foes, t.pos)
		}
	}
	now := g.sclock.server(g.now())
	for i := range g.warnings {
		if !g.warnings[i].quiet && !g.warnings[i].t.Done(now) {
			danger = append(danger, shapePoints(g.warnings[i].t.Shape)...)
		}
	}
	return danger, foes
}

// giantVeils gives how far he, or a part of him, is to be seen through: 1 at
// the most, before danger, and less before an enemy that does nothing yet.
func (g *game) giantVeils(p *castSpot, danger, foes [][3]float64) float64 {
	switch {
	case g.giantHides(p, danger):
		return 1
	case p.Pin != nil && g.giantHides(p, foes):
		return (1 - giantSlab) / (1 - giantVeil)
	case g.giantHides(p, foes):
		return (1 - giantSoft) / (1 - giantVeil)
	}
	return 0
}

// giantHides says whether he, or a part of him, stands between the keeper's
// eye and something they must see, or the eye is almost in him. Then he is
// seen through, and writes no depth, so that what is drawn after him, the
// danger last, lies over him whole.
func (g *game) giantHides(p *castSpot, see [][3]float64) bool {
	eye := [3]float64{float64(g.cam.X), float64(g.cam.Y), float64(g.cam.Z)}
	at, wide, tall := p.At, 5.0, 25.0
	if p.Pin != nil {
		at, wide, tall = p.Pin.to, 3.8, 9
	}
	if math.Hypot(eye[0]-at[0], eye[2]-at[2]) < wide+1.5 && eye[1] < at[1]+tall {
		return true
	}
	return slices.ContainsFunc(see, func(q [3]float64) bool { return crosses(eye, q, at, wide, tall) })
}

// shapePoints gives places on a danger shape: its middle and its edge.
func shapePoints(t telegraph.Shape) [][3]float64 {
	at := [3]float64{float64(t.At[0]), float64(t.At[1]), float64(t.At[2])}
	out := [][3]float64{at}
	if t.Length > 0 {
		sin, cos := math.Sincos(float64(t.Facing))
		for _, k := range []float64{0.5, 1} {
			out = append(out, [3]float64{at[0] + cos*float64(t.Length)*k, at[1], at[2] + sin*float64(t.Length)*k})
		}
		return out
	}
	for i := range 8 {
		sin, cos := math.Sincos(float64(i) * math.Pi / 4)
		out = append(out, [3]float64{at[0] + cos*float64(t.Radius), at[1], at[2] + sin*float64(t.Radius)})
	}
	return out
}

// crosses says whether the line from an eye to a place passes through a
// round pillar, before it gets there.
func crosses(eye, to, at [3]float64, wide, tall float64) bool {
	dx, dz := to[0]-eye[0], to[2]-eye[2]
	d := dx*dx + dz*dz
	if d < 1e-9 {
		return false
	}
	k := ((at[0]-eye[0])*dx + (at[2]-eye[2])*dz) / d
	if k <= 0 || k >= 1 {
		return false
	}
	if math.Hypot(eye[0]+dx*k-at[0], eye[2]+dz*k-at[2]) > wide {
		return false
	}
	y := eye[1] + (to[1]-eye[1])*k
	return y >= at[1]-1 && y <= at[1]+tall
}

const (
	giantTip  = 15 * math.Pi / 180 // the camera tips up as he comes
	giantBack = 6.0                // and goes back so many blocks
	giantNear = 40.0
)

// giantCamera gives the view as he comes: it looks up and goes back a
// little, by itself, until all of him is there. What the keeper aims at does
// not change, and with Reduced motion nothing moves.
func (g *game) giantCamera(cam flycam.Camera) flycam.Camera {
	e := g.giant.said
	if e == nil || e.Alone || e.Low || g.settings.ReducedMotion || !g.third || g.flying {
		return cam
	}
	now := g.sclock.server(g.now())
	if math.Hypot(e.Pos[0]-g.player.Pos[0], e.Pos[2]-g.player.Pos[2]) > giantNear {
		return cam
	}
	whole := g.giant.came + giantPartTime*4
	k := eased((now-g.giant.came)/0.9) * (1 - eased((now-whole)/0.9))
	if k <= 0 {
		return cam
	}
	back := 0.0
	fx, fy, fz := cam.Forward()
	for back < giantBack*k {
		next := min(back+0.25, giantBack*k)
		x, y, z := float64(cam.X)-float64(fx)*(next+0.4), float64(cam.Y)-float64(fy)*(next+0.4), float64(cam.Z)-float64(fz)*(next+0.4)
		if g.valley.At(int(math.Floor(x)), int(math.Floor(y)), int(math.Floor(z))).Solid() {
			break
		}
		back = next
	}
	cam.X -= fx * float32(back)
	cam.Y -= fy * float32(back)
	cam.Z -= fz * float32(back)
	cam.Look(0, float32(giantTip*k))
	return cam
}
