package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/castmodel"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// The faces beside the words (#464): each of the cast's own figure
// (docs/cast.md), looked at from before its face. A face is drawn once,
// with its mouth shut and open, and kept.

// questFaces are the faces drawn so far, by figure.
type questFaces map[string]*[2]figure.Canvas

// faceSide is a face's own size, in pixels: more than the largest shown.
const faceSide = 512

// facePicture gives the picture of a figure's face, drawn when it is first
// asked for. nil when there is no such figure.
func (s *scene) facePicture(model string, open bool) *figure.Canvas {
	v := s.cast
	if v == nil || v.cast.Figure(model) == nil {
		return nil
	}
	n := 0
	if open {
		n = 1
	}
	if f := s.quest.faces[model]; f != nil {
		return &f[n]
	}
	if !v.ready {
		v.make(s.glow())
	}
	f := new([2]figure.Canvas)
	if s.quest.faces == nil {
		s.quest.faces = questFaces{}
	}
	s.quest.faces[model] = f
	for i := range f {
		v.drawFaceIn(&f[i], model, i == 1)
	}
	return &f[n]
}

// drawFaceIn draws a figure's head and shoulders into a canvas.
func (v *castView) drawFaceIn(c *figure.Canvas, model string, open bool) {
	body := v.cast.New(model, 1)
	fig := body.Figure
	body.Rest(castmodel.Stand, true)
	body.Settle()
	pose := body.Pose()
	pose.Eyes, pose.Mouth = castmodel.EyesOpen, castmodel.MouthShut
	if open {
		pose.Mouth = castmodel.MouthOpen
	}
	a := &castActor{body: body, pose: pose}
	// How large the head is: from the eyes to the top of the figure, hat
	// and all, but no less than a share of the whole.
	eye := pose.Eye
	up := min(max(fig.Top-eye[1], fig.Top*0.12), fig.Top*0.24)
	mid := rl.NewVector3(float32(eye[0]*0.5), float32(eye[1]+up*0.02), float32(eye[2]*0.3))
	const lens = 24.0
	far := float32(up * 1.45 / math.Tan(lens/2*math.Pi/180))
	from := rl.NewVector3(mid.X-far*0.24, mid.Y+far*0.05, mid.Z+far)

	c.Begin(faceSide, faceSide)
	rl.ClearBackground(rl.NewColor(0x4A, 0x36, 0x22, 0xFF))
	rl.DrawCircleGradient(rl.NewVector2(faceSide/2, faceSide/2), faceSide*0.7, rl.NewColor(0x9A, 0x6E, 0x3A, 0xFF), rl.NewColor(0x4A, 0x36, 0x22, 0xFF))
	rl.BeginMode3D(rl.Camera3D{Position: from, Target: mid, Up: rl.NewVector3(0, 1, 0), Fovy: lens})
	rl.DrawRenderBatchActive()
	v.set("eye", from.X, from.Y, from.Z)
	v.set("fogCol", 0, 0, 0)
	v.set("fogRange", 1e5, 1e6, 0)
	v.set("light", 1, 1, 0.96)
	v.set("cubes", float32(fig.PerBlock))
	v.set("solid", b2f(fig.Solid))
	v.set("shine", 1)
	v.set("band", 1)
	v.set("edge", 1e4)
	v.set("through", 1)
	at := castMatrix([3][3]float64{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}, [3]float64{})
	parts := v.partsOf(fig)
	for i := range parts {
		if p := &parts[i]; a.shows(p.show) {
			b := pose.Bones[p.bone]
			rl.DrawMesh(p.mesh, v.mat, rl.MatrixMultiply(castMatrix(b.Turn, b.At), at))
		}
	}
	rl.EndMode3D()
	c.End()
	// It is shown much smaller than it is drawn: smoothly.
	tex := c.Texture()
	rl.GenTextureMipmaps(&tex)
	rl.SetTextureFilter(tex, rl.FilterTrilinear)
}

func b2f(b bool) float32 {
	if b {
		return 1
	}
	return 0
}

// drawQuestArt draws the picture an id names, side across: its own, the
// face of one of the cast, or the nearest there is (questPicture).
func (s *scene) drawQuestArt(g *game, id, or string, x, y, side, alpha float32) {
	_, own := questArt[id]
	if _, also := questAlso[id]; !own && !also {
		if m, ok := g.questBook().Cast.Member(id); ok {
			if c := s.facePicture(m.Model, false); c != nil {
				sc := s.hud.Scale()
				c.LayTint(rl.NewRectangle(x*sc, y*sc, side*sc, side*sc), fadedBy(rl.White, alpha))
				return
			}
		}
	}
	drawQuestPicture(s.hud, questPicture(id, or), x, y, side, alpha, 1)
}

// drawFace draws the face of one of the cast, or the keeper's own for You,
// in a gold frame. While they are talking on the screen the mouth moves.
func (s *scene) drawFace(g *game, who string, r ui.Rect) {
	k := s.hud
	model := who
	if m, ok := g.questBook().Cast.Member(who); ok {
		model = m.Model
	}
	var c *figure.Canvas
	if who != quest.You {
		c = s.facePicture(model, g.speaks(who))
	}
	k.Box(r, ui.PanelRaised, ui.Border, ui.BorderWidth)
	in := r.Inset(3)
	if c == nil {
		side := min(in.W, in.H)
		drawQuestPicture(k, questPicture(who, "keeper"), in.X, in.Y, side, 1, 1)
		return
	}
	sc := k.Scale()
	c.Lay(rl.NewRectangle(in.X*sc, in.Y*sc, in.W*sc, in.H*sc))
}

// speaks says whether the mouth of one who talks is open now: it moves for
// about as long as the words take to say, and not with reduced motion.
func (g *game) speaks(who string) bool {
	t := g.quests.talk
	if t == nil || !g.talkOpen() || t.line().Who != who || g.settings.ReducedMotion || t.waiting() || t.age-t.line().Wait > float64(len(t.line().Text))/16 {
		return false
	}
	return math.Mod(t.age, 0.3) < 0.15
}

// unload frees the faces.
func (f questFaces) unload() {
	for _, c := range f {
		c[0].Unload()
		c[1].Unload()
	}
}
