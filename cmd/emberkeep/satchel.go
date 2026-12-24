package main

import (
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// What only the Herb Satchel has in the game (#468): the bag that grows
// with its level, what the hand takes out of it for a skill, the cups that
// stand round a teapot, and the hedge a keeper walks through.

// The satchel's outfits, one for each look, and what a hand takes out of
// it, each made the first time it is drawn.
var (
	satchels     = map[figure.Grown]*figure.Outfit{}
	satchelProps = map[figure.PropKind]*figure.Prop{}
)

// satchelOf gives the satchel as a weapon of a level looks.
func satchelOf(level int) *figure.Outfit {
	n := figure.GrownAt(level)
	if satchels[n] == nil {
		satchels[n] = figure.HerbSatchel(n, figure.SpringHerbs, rl.IsWindowReady())
	}
	return satchels[n]
}

// satchelTakes says what the hand has for a part of a clip, in seconds from
// its start (docs/storyboards/herb-satchel.md).
var satchelTakes = map[*pose.Action]struct {
	what     figure.PropKind
	from, to float64
}{
	pose.SatchelTea:   {figure.TeapotProp, 0.33, 0.56},
	pose.SatchelSip:   {figure.TeacupProp, 0, 0.85},
	pose.SatchelStink: {figure.StinkJarProp, 0.13, 0.40},
}

// satchelProp gives what the hand has out of the bag at a moment of a body's
// clip, or nil.
func satchelProp(a *pose.Animator) *figure.Prop {
	act, _, _, at := a.Acting()
	t, ok := satchelTakes[act]
	if !ok || at < t.from || at >= t.to {
		return nil
	}
	if satchelProps[t.what] == nil {
		satchelProps[t.what] = figure.NewProp(t.what, rl.IsWindowReady())
	}
	return satchelProps[t.what]
}

// satchelHand gives what the right hand holds now: for the Herb Satchel the
// trowel, or the thing out of the bag, with the bag of its level. Any other
// weapon's is main.
func satchelHand(main *figure.Item, f progress.Type, a *pose.Animator, level int) *figure.Item {
	if f != progress.HerbSatchel || main == nil {
		return main
	}
	return satchelOf(level).Held(satchelProp(a))
}

// handLevel gives the level of the weapon in the player's hand, or 1.
func (g *game) handLevel() int {
	if f := g.inHand(); f.Built() {
		return g.progress.Character.Weapons[f].Level
	}
	return 1
}

// friendsPass says whether keepers walk through a raised thing: the hedge
// of After You. A game knows it from the Twist it was told.
func friendsPass(e proto.Laid) bool {
	r := laidSkill(e)
	return r != nil && r.Raise != nil && r.Raise.Friends
}

// laidSkill gives the skill that laid a thing, with its keeper's Twist, or
// nil for none.
func laidSkill(e proto.Laid) *combat.Skill {
	if !e.Type.Built() {
		return nil
	}
	var tw progress.Twists
	switch at, choice := e.Twist/16, e.Twist%16; {
	case choice == 0:
	case at == progress.TwistMastery:
		tw.Mastery = uint8(choice)
	case at >= 0 && at < len(tw.Picks):
		tw.Picks[at] = uint8(choice)
	}
	return combat.Of(e.Type).Twisted(tw).Pick(e.Skill)
}

// sipLook shows the steam of a Quick Sip round its keeper for as long as it
// mends, in every game, from the clip's hit.
func (g *game) sipLook(who int, seed uint32, at [3]float64, s *combat.Skill) {
	if s == nil || s.Sip == nil {
		return
	}
	from := g.sclock.server(g.now()) + s.Act.HitTime()
	g.blowSpots = append(g.blowSpots, blowSpot{look: spotLook{at: at, radius: 0.9, id: int(seed), ability: skillLooks[s.ID].around, fxOnly: true,
		friend: friend(who), faint: friend(who), level: g.weaponLevel(who, progress.HerbSatchel)},
		who: who, seed: seed, from: from, until: from + s.Sip.Seconds, follow: true, ride: true})
}

// learnCup keeps a cup of One for the Road: it stands until a keeper walks
// up to it (LaidGone) or it is cold (Until).
func (g *game) learnCup(e proto.Laid) {
	if !finite3(e.Pos) || !finite(e.From, e.Until) || !(e.Until > e.From) || len(g.parts.laid) >= maxLaid {
		return
	}
	if g.parts.laid == nil {
		g.parts.laid = map[int]*laidSeen{}
	}
	e.Size = [3]float64{0.6, 0.6, 0.6}
	g.parts.laid[e.ID] = &laidSeen{Laid: e, heard: max(e.From, g.sclock.server(g.now())), pass: true}
}

// drawCup draws a cup where it stands, its steam, and over it the plus of
// what mends (never colour alone). At a now of 0 it holds still.
func drawCup(at [3]float64, now float64) {
	const steams, rise = 3, 0.6
	x, y, z := float32(at[0]), float32(at[1]), float32(at[2])
	china, leaf, tea := rl.NewColor(247, 238, 220, 255), rl.NewColor(111, 184, 74, 255), rl.NewColor(185, 143, 82, 255)
	rl.DrawCylinder(rl.NewVector3(x, y+0.02, z), 0.3, 0.3, 0.05, 12, china)
	rl.DrawCylinder(rl.NewVector3(x, y+0.07, z), 0.2, 0.13, 0.26, 12, china)
	rl.DrawCylinder(rl.NewVector3(x, y+0.2, z), 0.205, 0.19, 0.05, 12, leaf)
	rl.DrawCylinder(rl.NewVector3(x, y+0.325, z), 0.17, 0.17, 0.015, 12, tea)
	mid := rl.NewVector3(x, y+0.75+float32(0.06*math.Sin(now*2.4)), z)
	rl.DrawCubeV(mid, rl.NewVector3(0.3, 0.09, 0.09), healSky)
	rl.DrawCubeV(mid, rl.NewVector3(0.09, 0.3, 0.09), healSky)
	rl.DrawCubeV(mid, rl.NewVector3(0.09, 0.09, 0.3), healSky)
	for i := range steams {
		u := math.Mod(now*0.6+float64(i)/steams, 1)
		rl.DrawSphereEx(rl.NewVector3(x+float32(0.06*math.Sin(6*u+float64(i))), y+0.35+float32(rise*u), z),
			float32(0.04+0.05*u), 5, 6, faint(partCream, uint8(150*(1-u))))
	}
}

// drawSeed draws one seed of Seed Toss, big enough to see, tumbling.
func drawSeed(s shotLook) {
	at := v3(s.at)
	rl.DrawSphereEx(at, 0.13, 6, 8, friendGold)
	rl.DrawSphereEx(alongV(at, s.dir, 0.09), 0.09, 6, 8, partCream)
	turn := s.gone * 4
	up := rl.NewVector3(at.X-float32(0.16*math.Sin(turn)*s.dir[2]), at.Y+float32(0.16*math.Cos(turn)), at.Z+float32(0.16*math.Sin(turn)*s.dir[0]))
	rl.DrawSphereEx(up, 0.07, 5, 6, rl.NewColor(0x6F, 0xB0, 0x4A, 255))
}

// The hedge's greens, and its gate's wood.
var (
	hedgeGreens = [3]rl.Color{rl.NewColor(76, 138, 56, 255), rl.NewColor(94, 160, 66, 255), rl.NewColor(120, 186, 82, 255)}
	gateWoods   = [2]rl.Color{rl.NewColor(138, 96, 58, 255), rl.NewColor(118, 80, 46, 255)}
)

// gateWide is how wide the hedge's gate is, in blocks. It is a look: a
// friend passes anywhere, and an enemy nowhere.
const gateWide = 1.5

// drawHedge draws the hedge of After You: two leafy sides, a gate that
// stands open between them under an arch, and the weed that holds it. Its
// edge is gold, as every friend's wall is, and it blinks before it goes.
func drawHedge(l laidLook, now float64) {
	const leafy = 0.5
	base := l.at[1] + l.up - l.size[1]
	half := l.size[0] / 2
	for i := 0; float64(i)*leafy < l.size[1]-1e-9; i++ {
		lo, hi := math.Max(l.at[1], base+float64(i)*leafy), base+math.Min(l.size[1], float64(i+1)*leafy)
		if hi <= l.at[1] {
			continue
		}
		for k := 0; float64(k)*leafy < l.size[0]-1e-9; k++ {
			a := -half + float64(k)*leafy
			b := math.Min(half, a+leafy)
			arch := float64(i+1)*leafy > l.size[1]-1e-9
			if a > -gateWide/2-1e-9 && b < gateWide/2+1e-9 && !arch {
				continue // the gate
			}
			mix := (i*7 + k*5 + i*k*3) % 6
			drawSlab(l, a, b, 0.06*float64(mix%3), lo, hi, hedgeGreens[mix%3])
		}
	}
	// The gate's two leaves, open: planks along the way through.
	sin, cos := math.Sincos(l.yaw)
	for _, side := range []float64{-1, 1} {
		for i := range 3 {
			c := l
			along := 0.55 + 0.3*float64(i)
			c.at[0] -= along * cos
			c.at[2] -= along * sin
			c.size[2] = 0.26
			a := side * gateWide / 2
			drawSlab(c, a-0.06, a+0.06, 0, math.Max(l.at[1], base), math.Max(l.at[1], base+1.3), gateWoods[i&1])
		}
	}
	rim := friendGold
	if l.ending && (now == 0 || math.Mod(now, 0.25) < 0.125) {
		rim = partCream
	}
	top := l.at[1] + l.up
	drawSlab(l, -half-0.05, half+0.05, 0.05, math.Max(l.at[1], top-0.1), top+0.01, rim)
	if l.up >= l.size[1]-1e-9 {
		at := [3]float64{l.at[0] + sin*(gateWide/2+0.45) - cos*0.75, l.at[1], l.at[2] - cos*(gateWide/2+0.45) - sin*0.75}
		_, below := garden(figure.SorryWeed).Tall()
		at[1] += below * 1.6
		garden(figure.SorryWeed).Draw(at, l.yaw+math.Pi, 1.6, 1)
	}
}

// gardens are the things the satchel's skills stand on the ground, each made
// the first time it is drawn.
var gardens = map[figure.GrowsKind]*figure.Grows{}

func garden(kind figure.GrowsKind) *figure.Grows {
	if gardens[kind] == nil {
		gardens[kind] = figure.NewGrows(kind, rl.IsWindowReady())
	}
	return gardens[kind]
}

// grownShare gives how far up a thing is that grows out of the ground in
// some seconds and goes back into it as its time ends: a little too far
// first, as a thing that is pleased to be there.
func grownShare(age, life, grow float64) float64 {
	if age <= 0 || age >= life {
		return 0
	}
	u := math.Min(1, age/grow)
	up := 1 - (1-u)*(1-u) + 0.12*math.Sin(math.Pi*u)
	return up * math.Min(1, (life-age)/0.35)
}

// drawSatchelGround draws what stands in the satchel's circles: the teapot of Tea
// Time, the weed and its vines of Vine Hug, and the flower of Big Bloom. It
// is drawn before what is see-through. now is 0 to hold still.
func drawSatchelGround(spots []spotLook, now float64) {
	for _, s := range spots {
		if s.family != progress.HerbSatchel || s.aimed || s.patch || s.fxOnly {
			continue
		}
		sk := combat.Of(progress.HerbSatchel).Pick(s.skill)
		if sk == nil {
			continue
		}
		switch sk.ID {
		case "tea_time":
			drawTeapot(s, now, s.radius < sk.Spot.Radius-0.01)
		case "vine_hug":
			drawHug(s, now)
		case "big_bloom":
			drawBigFlower(s, s.radius > sk.Spot.Radius+0.01)
		}
	}
}

// teapotSize is how big the pot stands against the one in the hands.
const teapotSize = 1.7

// drawTeapot draws the pot of Tea Time. The Walking Teapot has two legs, and
// trots on the spot while it is out.
func drawTeapot(s spotLook, now float64, walks bool) {
	pot := garden(figure.TeapotStands)
	size := teapotSize * grownShare(s.age, s.life, 0.3)
	_, below := pot.Tall()
	at := s.at
	at[1] += below * size
	yaw := s.yaw
	if walks {
		foot := garden(figure.TeapotFoot)
		_, legs := foot.Tall()
		step := math.Sin(now * 11)
		at[1] += legs*size + 0.05*math.Abs(step)
		sin, cos := math.Sincos(yaw)
		for _, side := range []float64{-1, 1} {
			f := [3]float64{s.at[0] - sin*0.16*side*size, s.at[1] + legs*size + 0.1*math.Max(0, side*step), s.at[2] + cos*0.16*side*size}
			foot.Draw(f, yaw, size, 1)
		}
	}
	pot.Draw(at, yaw, size, 1)
}

// drawHug draws the vines of Vine Hug, three rings that turn round whoever
// is in the circle, and the weed that is so sorry, with its bow.
func drawHug(s spotLook, now float64) {
	up := grownShare(s.age, s.life, 0.25)
	if up <= 0 {
		return
	}
	vine, light := hedgeGreens[0], hedgeGreens[2]
	const pieces = 30
	for ring := range 3 {
		r := s.radius * (0.92 - 0.16*float64(ring))
		way := 1.0
		if ring == 1 {
			way = -1
		}
		p := func(i int) rl.Vector3 {
			a := way*2*math.Pi*float64(i)/pieces + now*0.7*way + float64(ring)*2
			y := (0.2 + 0.45*float64(ring) + 0.16*math.Sin(3*a)) * up
			return v3([3]float64{s.at[0] + r*math.Cos(a), s.at[1] + y, s.at[2] + r*math.Sin(a)})
		}
		for i := range pieces - 5 { // it does not quite meet: it is a vine
			thick := float32(0.13 * up * math.Min(1, float64(pieces-5-i)/6))
			rl.DrawCylinderEx(p(i), p(i+1), thick, thick, 6, vine)
			if i%4 == 1 {
				leaf := p(i)
				leaf.Y += 0.16
				rl.DrawSphereEx(leaf, 0.15*float32(up), 4, 6, light)
			}
		}
	}
	weed := garden(figure.SorryWeed)
	size := 3.2 * up
	_, below := weed.Tall()
	sin, cos := math.Sincos(s.yaw)
	// It comes up at the far side and looks back over the hug.
	at := [3]float64{s.at[0] + cos*s.radius*0.9, s.at[1] + below*size, s.at[2] + sin*s.radius*0.9}
	weed.Draw(at, s.yaw+math.Pi, size, 1)
}

// drawBigFlower draws the flower of Big Bloom. The Whole Garden's is taller, and
// four small ones stand round it.
func drawBigFlower(s spotLook, whole bool) {
	up := grownShare(s.age, s.life, 0.45)
	open := math.Max(0, math.Min(1, (s.age-0.25)/0.35)) * math.Min(1, up)
	stands := func(at [3]float64, tall int, size, yaw float64) {
		stalk, head := garden(figure.Stalk), garden(figure.Blossom)
		above, _ := stalk.Tall()
		high := above * size * 1.6
		for i := range tall {
			p := at
			p[1] += (float64(tall)*up - float64(tall-i)) * high
			if p[1]+high <= at[1] {
				continue
			}
			p[1] = math.Max(p[1], at[1]-high/2)
			stalk.Draw(p, yaw+float64(i)*2.2, size*1.6, 1)
		}
		p := at
		p[1] += float64(tall) * up * high
		head.Draw(p, yaw, size*(0.35+0.65*open)*2.4*math.Min(1, up), 1)
	}
	if !whole {
		stands(s.at, 4, 1.25, s.yaw+math.Pi)
		return
	}
	stands(s.at, 6, 1.7, s.yaw+math.Pi)
	for i := range 4 {
		a := s.yaw + math.Pi/4 + float64(i)*math.Pi/2
		sin, cos := math.Sincos(a)
		stands([3]float64{s.at[0] + cos*s.radius*0.62, s.at[1], s.at[2] + sin*s.radius*0.62}, 2+i%2, 0.8, a)
	}
}

// facesFrom turns a circle of the satchel's to look back at the keeper who
// put it there: the server tells no way for a circle.
func (g *game) facesFrom(e *proto.Spot) {
	if e.Family != progress.HerbSatchel || e.Length > 0 || e.Yaw != 0 {
		return
	}
	at, yaw, ok := g.standsAt(e.Who)
	if !ok {
		return
	}
	if dx, dz := e.At[0]-at[0], e.At[2]-at[2]; math.Hypot(dx, dz) > 0.5 {
		yaw = math.Atan2(dz, dx)
	}
	e.Yaw = yaw
}

// satchelFXNames are the Herb Satchel's pictures for -skill-fx besides its
// skills of levels 2 to 8: its attack, its signature and what its Twists and
// its mastery add to see.
var satchelFXNames = []string{"seeds", "tea-time", "tea-cups", "teapot-walks", "sip-steam", "hedge", "whole-garden"}

// showSatchel stages one of satchelFXNames as a server would tell of it, and
// says whether the name is one.
func showSatchel(g *game, name string, now float64, ahead func(float64) [3]float64) bool {
	if !slices.Contains(satchelFXNames, name) {
		return false
	}
	const id = 1<<30 + 300
	g.progress.Character.Weapons[progress.HerbSatchel].Unlocked = true
	g.wield(progress.HerbSatchel)
	ground := func(d float64) [3]float64 {
		at := ahead(d)
		if top, ok := floorNear(g.valley, int(math.Floor(at[0])), int(math.Floor(at[2])), at[1]); ok && math.Abs(float64(top)-at[1]) < 1.5 {
			at[1] = float64(top)
		}
		return at
	}
	spot := func(skill int, at [3]float64, r, age, life float64) {
		g.learnSpot(proto.Spot{ID: id, Who: me, Family: progress.HerbSatchel, Skill: skill, At: at, Radius: r, From: now - age, Until: now - age + life, Heal: true})
		g.warmAbilities(math.Min(age, 1.5))
	}
	switch name {
	case "seeds":
		for i, off := range []float64{-0.12, 0, 0.12} {
			sin, cos := math.Sincos(g.turned + off)
			from := ahead(1)
			from[1] += 1.4
			g.learnShot(proto.Shot{ID: id + i, Who: me, Family: progress.HerbSatchel, From: from, Dir: [3]float64{cos, 0, sin}, Speed: 26, Range: 10, At: now - 0.12})
		}
		g.warmAbilities(0.2)
	case "tea-time":
		spot(1, ground(5), 3, 1.2, 6)
	case "tea-cups":
		at := ground(5)
		spot(1, at, 3, 1.2, 6)
		for i := range 4 {
			sin, cos := math.Sincos(g.turned + math.Pi/4 + float64(i)*math.Pi/2)
			g.learnLaid(proto.Laid{ID: id + 10 + i, Who: me, What: proto.LaidPickup, Type: progress.HerbSatchel, Skill: 1, Twist: 1,
				Pos: [3]float64{at[0] + 1.2*cos, at[1], at[2] + 1.2*sin}, Count: 1, From: now, Until: now + 20})
		}
	case "teapot-walks":
		spot(1, ground(4), 2.5, 1.2, 6)
	case "sip-steam":
		c := &g.progress.Character
		c.Weapons[progress.HerbSatchel].Level = progress.MaxLevel
		c.Loadout[progress.HerbSatchel] = [progress.BarSlots]uint8{2}
		g.tryAim(2)
		for range 40 {
			g.animate(1.0 / 60)
		}
		g.passShapes(2.0 / 3)
	case "hedge":
		g.learnLaid(proto.Laid{ID: id, Who: me, What: proto.LaidWall, Type: progress.HerbSatchel, Skill: 4, Twist: 3*16 + 2,
			Pos: ground(6), Yaw: g.turned, Size: [3]float64{6, 2.5, 1}, From: now, Until: now + 5})
		for _, l := range g.parts.laid {
			l.heard = now - 1
		}
	case "whole-garden":
		spot(5, ground(8), 7, 1.5, 5)
	}
	return true
}
