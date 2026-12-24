package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/flycam"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/questprop"
)

// What a keeper sees of a step that needs more than one press (#467): the
// ring that closes on a thing and is gold when a press counts, the circle
// that fills while the key is held, and the ray of the mirrors. None needs
// the sound. No light here is orange: that is danger.

const (
	ringWide  = 34.0 // the small ring, in design units
	ringFar   = 60.0 // how much wider the one that closes begins
	pictureOf = 116  // the picture to look at (Step.Picture), across
	rayHigh   = 1.9  // the middle of a mirror over its foot
	rayLong   = 40.0 // of a ray that reaches nothing
)

// questRing is what is drawn round a thing.
type questRing struct {
	at    [3]float64
	share float64 // how far it has closed, or was held, 0 to 1
	ready bool    // a press counts now
	hold  bool
}

// questRings gives the rings of the step's things.
func (g *game) questRings() (out []questRing) {
	o, on := g.objective()
	if !on || o.step.Use == nil || g.busy() {
		return nil
	}
	u, now := o.step.Use, g.sclock.server(g.now())
	for _, p := range g.quests.props {
		if p.Quest != o.quest.ID || p.Prop != u.Prop || p.State != proto.PropHere || p.Until <= p.From || now < p.From || now > p.Until+0.2 {
			continue
		}
		at := g.ringOn(p)
		share := math.Min(1, (now-p.From)/(p.Until-p.From))
		out = append(out, questRing{at: at, share: share, hold: u.Hold > 0, ready: u.Beat > 0 && ringReady(u, p, now)})
	}
	return out
}

// ringOn gives where on a thing a ring is: a little over the foot of what is
// seen of it, which may lie on something high.
func (g *game) ringOn(p proto.QuestProp) [3]float64 {
	at := p.Pos
	still, bodies, _ := g.questParts(p)
	switch {
	case len(still) > 0:
		at[1] = still[0].at[1]
	case len(bodies) > 0:
		at[1] = bodies[0].at[1]
	}
	at[1] += 0.5
	return at
}

func (s *scene) drawQuestRings(g *game, cam *flycam.Camera) {
	if cam == nil || g.inMenu() {
		return
	}
	k := s.hud
	sc := k.Scale()
	for _, r := range g.questRings() {
		p := s.pinOf(cam, r.at)
		if p.edge {
			continue
		}
		mid := rl.NewVector2(p.x*sc, p.y*sc)
		ring := func(radius, thick float32, from, to float32, ink rl.Color) {
			rl.DrawRing(mid, (radius-thick/2)*sc, (radius+thick/2)*sc, from, to, 48, ink)
		}
		if r.hold {
			ring(ringWide, 14, 0, 360, ui.Ground)
			ring(ringWide, 9, 0, 360, ui.PanelRaised)
			ring(ringWide, 9, -90, -90+360*float32(r.share), ui.WarmGold)
			continue
		}
		ink, thick := ui.Cream, float32(5)
		if r.ready {
			ink, thick = ui.WarmGold, 9
			rl.DrawCircleV(mid, ringWide*sc, fadedBy(ui.WarmGold, 0.45))
		}
		ring(ringWide, 9, 0, 360, ui.Ground)
		ring(ringWide, 5, 0, 360, ink)
		wide := float32(ringWide + ringFar*(1-r.share))
		ring(wide, thick+4, 0, 360, ui.Ground)
		ring(wide, thick, 0, 360, ink)
	}
}

// stepPictureAt gives where the picture a step says to look at is, under the
// objective, and whether there is one.
func (g *game) stepPictureAt(k *ui.Kit) (r ui.Rect, art string, ok bool) {
	o, on := g.lineNow()
	if !on || o.soft || o.step.Picture == "" || !g.questLineShown() {
		return r, "", false
	}
	line := g.questLineAt(k, o)
	return ui.Rect{X: line.X, Y: line.Y + line.H + g.alsoRoom(o) + 8, W: pictureOf, H: pictureOf}, o.step.Picture, true
}

func (s *scene) drawStepPicture(g *game) {
	r, art, ok := g.stepPictureAt(s.hud)
	if !ok {
		return
	}
	s.hud.Box(r, ui.Panel, ui.Gold, ui.SelectWidth)
	s.drawQuestArt(g, art, "eyes", r.X+10, r.Y+10, r.W-20, 1)
}

// questRay is one stretch of the mirrors' light.
type questRay struct{ from, to [3]float64 }

// questRays gives the ray: from its lamp to the first mirror, on from each
// that passes it, and out of the last one it reaches.
func (g *game) questRays() (out []questRay) {
	o, on := g.objective()
	if !on || o.step.Use == nil || o.step.Use.Aim == "" {
		return nil
	}
	up := func(p [3]float64) [3]float64 { p[1] += rayHigh; return p }
	last := g.toTurn(o)
	for n := 1; n <= last; n++ {
		key := questThing{o.quest.ID, o.step.Use.Aim, n}
		p, ok := g.quests.props[key]
		if !ok {
			return out
		}
		if n == 1 {
			pr, _ := o.quest.Prop(p.Prop)
			parts, _ := questprop.Built().Looks(o.quest, pr.Model, questprop.Now{Spot: 1})
			for _, t := range parts {
				if t.Ray {
					at := up(p.Pos)
					at[0] += float64(t.At[0]) * propVoxel
					at[2] += float64(t.At[2]) * propVoxel
					out = append(out, questRay{at, up(p.Pos)})
				}
			}
		}
		yaw := p.Yaw
		if w := g.quests.moved.things[key]; w != nil {
			yaw = w.yaw
		}
		goals := g.rayGoals(o, n)
		if n < last {
			if len(goals) > 0 {
				out = append(out, questRay{up(p.Pos), up(goals[0].at)})
			}
			continue
		}
		// It rises as high as what it is nearest to.
		best, rise, long := math.Inf(1), 0.0, rayLong
		for _, to := range goals {
			if a := math.Abs(math.Remainder(to.yaw-yaw, 2*math.Pi)); a < best {
				flat := math.Hypot(to.at[0]-p.Pos[0], to.at[2]-p.Pos[2])
				best, rise, long = a, (to.at[1]+rayHigh/2-p.Pos[1]-rayHigh)/math.Max(1, flat), flat
			}
		}
		sin, cos := math.Sincos(yaw)
		from := up(p.Pos)
		out = append(out, questRay{from, [3]float64{from[0] + cos*long, from[1] + rise*long, from[2] + sin*long}})
	}
	return out
}

// drawQuestRays draws the ray as light. Call it inside the 3D view.
func (s *scene) drawQuestRays(rays []questRay) {
	if len(rays) == 0 {
		return
	}
	at := func(p [3]float64) rl.Vector3 { return rl.NewVector3(float32(p[0]), float32(p[1]), float32(p[2])) }
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	rl.BeginBlendMode(rl.BlendAdditive)
	for _, r := range rays {
		far := float32(math.Min(4, 1+dist(r.from, r.to)/40)) // to be seen at its far end too
		rl.DrawCylinderEx(at(r.from), at(r.to), 0.16, 0.16*far, 8, rl.NewColor(0x60, 0x50, 0x28, 0xFF))
		rl.DrawCylinderEx(at(r.from), at(r.to), 0.05, 0.05*far, 6, rl.NewColor(0xFF, 0xF0, 0xC0, 0xFF))
	}
	rl.DrawRenderBatchActive()
	rl.EndBlendMode()
	rl.EnableDepthMask()
}
