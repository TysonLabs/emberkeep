package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/server"
)

// The mixes (#484, docs/skills.md "Mixes") in the game: what the server
// tells of them, how the first ones look, and the straw keepers of the
// training grounds. A Spot or a Shot says which mix it is of; one of a mix
// with no look here is drawn as its shape. Everything is gold, cream,
// violet or sky: orange and red are the enemies'.

// smokeViolet is the smoke's colour.
var smokeViolet = rl.NewColor(0xB4, 0x9A, 0xE0, 255)

// mixesFull is how many mixes of friends are drawn with all they have at
// once; the rest are their plain shapes, so that a busy fight stays
// readable. The player's own always show whole.
const mixesFull = 2

// mixesHear takes an event of the mixes, and says whether it was one that
// nothing else needs.
func (g *game) mixesHear(e proto.Event) bool {
	switch e := e.(type) {
	case proto.Mixed:
		g.ringUsed(e)
		if finite3(e.Pos) && finite(e.At) && len(g.parts.puffs) < maxPuffs {
			at := e.Pos
			at[1]++
			g.parts.puffs = append(g.parts.puffs, puff{pos: at, at: e.At, back: true, faint: e.Who != me && e.With != me})
		}
		if e.With == me && finite(e.At) {
			g.parts.shared, g.parts.sharedAt = e.Mix, e.At
		}
		return true
	case proto.Laid:
		if e.What != proto.LaidStandIn || e.Who != 0 {
			return false
		}
		if finite3(e.Pos) && finite(e.Yaw) && len(g.parts.straws) < maxLaid && e.Type.Built() && e.Skill >= 1 && e.Skill <= len(combat.Of(e.Type).Skills) {
			if g.parts.straws == nil {
				g.parts.straws = map[int]proto.Laid{}
			}
			g.parts.straws[e.ID] = e
		}
		return true
	}
	return false
}

// strawAt gives the straw keeper the player stands by, the nearest, and
// the words of the Tab prompt there.
func (g *game) strawAt() (id int, word string, ok bool) {
	if g.at.realm != proto.Grounds || g.flying || g.busy() || g.spar != nil {
		return 0, "", false
	}
	best := server.StrawReach - 0.5
	for i, l := range g.parts.straws {
		if d := dist(g.player.Pos, l.Pos); d <= best {
			best, id, word, ok = d, i, "Ask for "+combat.Of(l.Type).Skills[l.Skill-1].Name, true
		}
	}
	return id, word, ok
}

// askStraw asks the straw keeper the player stands by for its skill, and
// says whether there was one.
func (g *game) askStraw() bool {
	id, _, ok := g.strawAt()
	if ok {
		g.tell(proto.Touch{ID: id})
	}
	return ok
}

// strawsAt gives the straw keepers to draw: none in a Sparring run.
func (g *game) strawsAt() (out []proto.Laid) {
	if g.spar != nil {
		return nil
	}
	for _, l := range g.parts.straws {
		out = append(out, l)
	}
	return out
}

// drawStraws draws the straw keepers: a post, a straw body with a gold
// scarf, two arms and a wide hat. No mark to aim at: they are friends.
func drawStraws(ls []proto.Laid) {
	wood, straw, hat := rl.NewColor(0x6E, 0x4C, 0x2A, 255), rl.NewColor(0xD8, 0xB4, 0x5C, 255), rl.NewColor(0xA8, 0x84, 0x3A, 255)
	for _, l := range ls {
		rl.PushMatrix()
		rl.Translatef(float32(l.Pos[0]), float32(l.Pos[1]), float32(l.Pos[2]))
		rl.Rotatef(float32(-l.Yaw*180/math.Pi), 0, 1, 0)
		box := func(x, y, z, w, h, d float32, c rl.Color) {
			rl.DrawCubeV(rl.NewVector3(x, y+h/2, z), rl.NewVector3(w, h, d), c)
			rl.DrawCubeWiresV(rl.NewVector3(x, y+h/2, z), rl.NewVector3(w, h, d), shaded(c, 0.7))
		}
		box(0, 0, 0, 0.18, 0.8, 0.18, wood)
		box(0, 0.6, 0, 0.45, 0.85, 0.6, straw)
		box(0, 1.25, 0, 0.16, 0.16, 1.5, wood)
		for _, z := range []float32{-0.75, 0.75} {
			box(0, 1.18, z, 0.24, 0.3, 0.2, straw)
		}
		box(0, 1.4, 0, 0.54, 0.14, 0.66, friendGold)
		box(0.27, 1.05, 0.18, 0.06, 0.38, 0.16, friendGold)
		box(0, 1.54, 0, 0.44, 0.44, 0.44, partCream)
		for _, z := range []float32{-0.1, 0.1} {
			box(0.22, 1.76, z, 0.03, 0.07, 0.07, wood) // its eyes
		}
		box(0.22, 1.63, 0, 0.03, 0.04, 0.2, wood) // its smile
		box(0, 1.96, 0, 0.95, 0.06, 0.95, hat)
		box(0, 2.02, 0, 0.46, 0.24, 0.46, hat)
		rl.PopMatrix()
	}
}

// mixFaint says whether what is of a mix, which who put there at a server
// time, is as faint as a friend's (#479): not when this keeper had the
// other half of it.
func (g *game) mixFaint(mix string, who int, at float64) bool {
	return friend(who) && !(mix != "" && mix == g.parts.shared && math.Abs(at-g.parts.sharedAt) < sharedSoon)
}

// sharedSoon is how near in time a mix and what came of it are, in seconds.
const sharedSoon = 0.5

// drawMixSpot draws what a mix's Spot has over its plain shape: in the
// strength of the shapes drawn now (asWhose), with half of the small pieces
// for a friend's and on Low, and held where it is full in reduced motion.
func drawMixSpot(s spotLook) {
	age := s.age
	if s.still {
		age = 0.45
	}
	up := min(1, age/0.4) // it climbs from the ground up
	fade := uint8(255 * max(0, min(1, (s.life-s.age)/0.2)))
	ball := func(x, y, z, r float64, col rl.Color, a float64) {
		orb(v3([3]float64{s.at[0] + x, s.at[1] + y, s.at[2] + z}), float32(r), 6, 8, faint(col, uint8(a*float64(fade))))
	}
	switch s.mix {
	case "fire_whirl":
		// Three ribbons that wind up into a tall whirl, wider at the top.
		const tall = 4.2
		n := s.some(48)
		for arm := range 3 {
			for i := range n {
				u := float64(i) / float64(n)
				if u > up {
					break
				}
				sin, cos := math.Sincos(float64(arm)*2*math.Pi/3 + u*2.2*math.Pi + age*9)
				r := s.radius * (0.16 + 0.44*u)
				col := friendGold
				if i%8 < 2 {
					col = partCream
				}
				ball(r*cos, 0.15+tall*u, r*sin, 0.4-0.12*u, col, 0.85)
			}
		}
	case "puddle_jump":
		// A crown of drops that leaps out to the edge.
		n := s.some(22)
		for i := range n {
			sin, cos := math.Sincos(float64(i) * 2 * math.Pi / float64(n))
			u := min(1, age/0.45)
			far := s.radius * (0.25 + 0.75*u) * (1 - 0.12*float64(i%2))
			high := (1.6 + 0.9*float64(i%2)) * 4 * u * (1 - u)
			col := []rl.Color{friendGold, partCream}[i%2]
			ball(far*cos, 0.2+high, far*sin, 0.26, col, 0.9)
			ball(far*0.86*cos, 0.15+high*0.8, far*0.86*sin, 0.16, col, 0.6)
		}
	case "pop_goes_the_cloud":
		// Popcorn, in three bursts: one, two, three.
		n := s.some(18)
		for i := range n {
			burst := []int{0, 1, 1, 2, 2, 2}[i%6]
			u := (age - 0.13*float64(burst)) / 0.4
			if u < 0 {
				continue
			}
			u = min(1, u)
			sin, cos := math.Sincos(float64(i) * 2.4)
			r := s.radius * math.Sqrt((float64(i)+0.5)/float64(n)) * (0.7 + 0.3*u)
			y, size := 0.4+2.2*math.Sin(u*math.Pi*0.75), 0.2+0.16*u
			ball(r*cos, y, r*sin, size, partCream, 0.95)
			ball(r*cos+size*0.8, y+0.1, r*sin, size*0.8, partCream, 0.9)
			ball(r*cos, y-0.12, r*sin+size*0.7, size*0.7, friendGold, 0.9)
		}
	case "smoke_ring":
		_, front := waveFront(s)
		n := s.some(30)
		for i := range n {
			sin, cos := math.Sincos(float64(i) * 2 * math.Pi / float64(n))
			ball(front*cos, 0.45+0.12*math.Sin(float64(i)*2.1), front*sin, 0.42+0.08*float64(i%3), smokeViolet, 0.6)
		}
	case "rolling_fire":
		// The line curls up into a wave that rolls.
		_, front := waveFront(s)
		sin, cos := math.Sincos(s.yaw)
		across := s.some(max(4, int(s.width/0.5)))
		for i := range across + 1 {
			side := s.width * (float64(i)/float64(across) - 0.5)
			for j := range 7 {
				a := float64(j)*0.75 - front*1.2
				along, y := front-0.5+0.55*math.Cos(a), 0.65+0.55*math.Sin(a)
				col := friendGold
				if j == 0 {
					col = partCream
				}
				ball(along*cos-side*sin, y, along*sin+side*cos, 0.2, col, 0.75)
			}
		}
	case "one_keeper_band":
		// Two bands of light along the dash's sides, and notes of gold.
		sin, cos := math.Sincos(s.yaw)
		n := s.some(12)
		for i := range n {
			u := (float64(i) + 0.5) / float64(n)
			for _, side := range []float64{-1, 1} {
				along := s.length * u
				z := side * s.width / 2
				y := 0.3 + 1.1*up*math.Abs(math.Sin(u*3*math.Pi))
				ball(along*cos-z*sin, y, along*sin+z*cos, 0.2, []rl.Color{friendGold, partCream}[i%2], 0.9)
			}
		}
	default:
		drawMixLater(s, age, float64(fade)/255) // #469
	}
}

// drawMixShot draws what a mix's shot has besides itself: an arrow that
// went through fire is a gold comet, and a big arrow has its flock. Its
// strength and its small pieces are as drawMixSpot's.
func drawMixShot(s shotLook) {
	if s.stopped >= 0 {
		return
	}
	if dangerShows { // an enemy's warning shows over it (#479)
		rl.DrawRenderBatchActive()
		rl.DisableDepthMask()
		defer func() {
			rl.DrawRenderBatchActive()
			rl.EnableDepthMask()
		}()
	}
	at := v3(s.at)
	switch s.mix {
	case "golden_arrow":
		rod(alongV(at, s.dir, -1.15), at, 0.075, 0.075, 6, friendGold)
		n := s.some(7)
		for i := range n {
			orb(alongV(at, s.dir, -0.32*float64(i)), 0.26-0.03*float32(i), 6, 8, faint([]rl.Color{partCream, friendGold}[min(1, i)], uint8(210-26*i)))
		}
	case "flock_of_arrows":
		for i := range s.some(9) {
			sin, cos := math.Sincos(float64(i) * 2.4)
			r := 0.45 + 0.07*float64(i)
			p := s.at
			p[0] -= s.dir[2]*r*cos + s.dir[0]*0.45*float64(i)
			p[2] += s.dir[0]*r*cos - s.dir[2]*0.45*float64(i)
			p[1] += r * sin * 0.7
			tip := v3(p)
			rod(alongV(tip, s.dir, -0.7), tip, 0.035, 0.035, 5, friendGold)
			orb(tip, 0.07, 5, 6, partCream)
		}
	}
}
