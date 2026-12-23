package main

import (
	"flag"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/castmodel"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// The -cast flag (#463): with -screenshot or -bench, some of the cast stand
// in the land, to look at them or to measure them. See docs/cast.md.
var castFlag = flag.String("cast", "", `with -screenshot or -bench: some of those who talk, with ; between: WHO[,rest[,clip[,seconds[,light]]]][@PLACE], for example "gardener,kneel,talk,1.2;pip@hearth". `+
	`light is how far the light has run up one that wakes, 0 to 1. PLACE is hearth (Pip's, in the Heart's fire), fireplace (the Old Keeper's, in the Great Hall) or x,z[,degrees]; none is before the camera`)

// castAsk is one figure of the flag.
type castAsk struct {
	who, rest, clip string
	seconds, light  float64
	place           string
	at              [2]float64
	yaw             float64
	turned          bool // yaw is given
}

func parseCast(s string) (out []castAsk, err error) {
	if s == "" {
		return nil, nil
	}
	c, err := castmodel.Shipped()
	if err != nil {
		return nil, err
	}
	for _, one := range strings.Split(s, ";") {
		what, place, placed := strings.Cut(strings.TrimSpace(one), "@")
		w := strings.Split(what, ",")
		a := castAsk{who: w[0], rest: castmodel.Stand, light: 1}
		f := c.Figure(a.who)
		if f == nil || len(w) > 5 {
			return nil, fmt.Errorf("-cast %q: no figure %q, or too much after it", one, a.who)
		}
		m := c.Movements[f.Skeleton]
		if len(w) > 1 && w[1] != "" {
			a.rest = w[1]
		}
		if len(w) > 2 {
			a.clip = w[2]
		}
		if m.Posture(a.rest) == nil || a.clip != "" && m.Clip(a.clip) == nil {
			return nil, fmt.Errorf("-cast %q: %s has no posture %q or no clip %q", one, a.who, a.rest, a.clip)
		}
		for i, to := range []*float64{&a.seconds, &a.light} {
			if len(w) > 3+i {
				if *to, err = strconv.ParseFloat(w[3+i], 64); err != nil || !(*to >= 0 && *to <= 60) {
					return nil, fmt.Errorf("-cast %q: %q is not a number from 0 to 60", one, w[3+i])
				}
			}
		}
		if placed {
			switch place {
			case "hearth", "fireplace":
				a.place = place
			default:
				p := strings.Split(place, ",")
				var v [3]float64
				if len(p) < 2 || len(p) > 3 {
					return nil, fmt.Errorf("-cast %q: a place is hearth, fireplace or x,z[,degrees]", one)
				}
				for i := range p {
					if v[i], err = strconv.ParseFloat(p[i], 64); err != nil || math.IsNaN(v[i]) || math.IsInf(v[i], 0) {
						return nil, fmt.Errorf("-cast %q: %q is not a number", one, p[i])
					}
				}
				a.place, a.at, a.yaw, a.turned = "at", [2]float64{v[0], v[1]}, v[2]*math.Pi/180, len(p) == 3
			}
		}
		out = append(out, a)
	}
	return out, nil
}

// castAsked are the flag's figures, read at the start.
var castAsked []castAsk

// castDemo puts the flag's figures in the land, once it is drawn, and holds
// them at their moment. It asks nothing of the quests.
func (v *castView) castDemo(g *game) {
	if v == nil || len(castAsked) == 0 || len(v.actors) > 0 {
		return
	}
	g.folk = nil
	fx, _, fz := g.cam.Forward()
	long := math.Hypot(float64(fx), float64(fz))
	x, y, z := float64(g.cam.X), float64(g.cam.Y), float64(g.cam.Z)
	for i, a := range castAsked {
		body := v.cast.New(a.who, uint32(i*31))
		s := castSpot{Key: fmt.Sprint("demo ", i), Who: a.who, Rest: a.rest, Clip: a.clip}
		if a.clip == "" {
			s.Clip = castmodel.Idle
		}
		switch a.place {
		case "hearth":
			s.At, s.Yaw = pipsHearth(g.valley, g.land, [3]float64{x, y, z})
		case "fireplace":
			s.At, s.Yaw, _ = oldKeepersPlace(g.valley, g.land)
		case "at":
			s.At = [3]float64{a.at[0], floorUnder(g.valley, a.at[0], y, a.at[1]), a.at[1]}
			s.Yaw = a.yaw
			if !a.turned {
				s.Yaw = math.Atan2(z-a.at[1], x-a.at[0])
			}
		default:
			far := body.Figure.Top*1.15 + 2
			px, pz := x+float64(fx)/long*far, z+float64(fz)/long*far
			s.At, s.Yaw = [3]float64{px, floorUnder(g.valley, px, y, pz), pz}, math.Atan2(-float64(fz), -float64(fx))
		}
		body.Rest(a.rest, true)
		body.Play(s.Clip)
		c := &castActor{spot: s, body: body, rise: a.light, held: benchSeconds == 0}
		c.look([3]float64{x, y, z})
		const step = 1.0 / 60
		for t := 0.0; t < a.seconds; t += step {
			body.Update(step)
		}
		body.Settle()
		v.actors = append(v.actors, c)
		if !c.held {
			g.folk = append(g.folk, s)
		}
	}
}

// floorUnder gives the top of the first block under a place: the floor of a
// hall, not its roof.
func floorUnder(w *world.World, x, y, z float64) float64 {
	bx, bz := int(math.Floor(x)), int(math.Floor(z))
	for by := int(math.Floor(y)); by > 0; by-- {
		if w.At(bx, by, bz).Solid() {
			return float64(by + 1)
		}
	}
	return 0
}

// pipsHearth is where Pip lives in the hearth nearest to a place: on the
// fire's ring of stones, on the side the place is, looking that way.
func pipsHearth(w *world.World, l worldgen.Land, from [3]float64) (at [3]float64, yaw float64) {
	best := math.Inf(1)
	for _, h := range l.Hearths() {
		if d := math.Hypot(h[0]-from[0], h[1]-from[2]); d < best {
			best, at[0], at[2] = d, h[0], h[1]
		}
	}
	yaw = math.Atan2(from[2]-at[2], from[0]-at[0])
	at[0] += pipStands * math.Cos(yaw)
	at[2] += pipStands * math.Sin(yaw)
	at[1] = floorUnder(w, at[0], from[1]+2, at[2])
	return at, yaw
}

// pipStands is how far from the middle of the fire Pip stands, in blocks.
const pipStands = 2.45

// oldKeepersPlace is where the Old Keeper sits between the great moments:
// on the floor of the Great Hall, his back to the wall beside its east
// fireplace, at the head of the tables, looking along the hall before the
// giants' thrones. ok is false with no Keep in the land.
func oldKeepersPlace(w *world.World, l worldgen.Land) (at [3]float64, yaw float64, ok bool) {
	x, z, _, _, ok := l.KeepFar()
	h, there := keep.MustShipped().HallNamed("great hall")
	if !ok || !there {
		return at, 0, false
	}
	p := keep.MustShipped()
	at = [3]float64{x + float64(h.Max[0]) - 9, 0, z + float64(h.Min[1]) + 16}
	at[1] = floorUnder(w, at[0], float64(p.Base()+h.Base)+1, at[2])
	return at, math.Pi * 220 / 180, true
}
