package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/castmodel"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Quests of what a keeper builds (#472), as they are seen: the pictures of
// what is still missing, a scene that plays in the world, those of the cast who
// grow, shrink and lean back, and the keepsakes on their stand. The quest file
// says all of it.

// worldFilm is a scene that plays in the world (proto.SceneState there).
type worldFilm struct {
	quest, scene string
	from, until  float64 // by the server's clock
}

// hearFilm takes the word of one: that it begins, or with Phase 2 that the
// keeper walked away from it.
func (g *game) hearFilm(e proto.SceneState) {
	g.quests.film = worldFilm{}
	if e.Phase == 0 && finite(e.From, e.Until) && e.Until > e.From {
		g.quests.film = worldFilm{e.Quest, e.Scene, e.From, e.Until}
	}
}

// filmNow gives how much of the scene that plays is over, 0 to 1.
func (g *game) filmNow() (share float64, on bool) {
	f := &g.quests.film
	o, is := g.objective()
	if f.until <= f.from || !is || o.quest.ID != f.quest || o.step.Scene == nil || o.step.Scene.ID != f.scene || g.at.realm != proto.Land {
		return 0, false
	}
	share = (g.sclock.server(g.now()) - f.from) / (f.until - f.from)
	return max(0, share), share < 1
}

const (
	filmWide, filmTall = 260, 34
	filmFoot           = 150 // over the foot of the screen: clear of the bars
)

// drawFilm draws the bar of a scene in the world: an eye, and how long it
// still is.
func (s *scene) drawFilm(g *game) {
	share, on := g.filmNow()
	if !on || g.busy() || g.menu.open || g.questModal() {
		return
	}
	k := s.hud
	r := ui.Rect{X: (k.W() - filmWide) / 2, Y: k.H() - filmFoot - filmTall, W: filmWide, H: filmTall}
	k.Box(r, ui.Panel, ui.Gold, ui.BorderWidth)
	s.drawQuestArt(g, "eye_open", "eyes", r.X+6, r.Y+4, filmTall-8, 1)
	bar := ui.Rect{X: r.X + filmTall + 4, Y: r.Y + filmTall/2 - 4, W: r.W - filmTall - 16, H: 8}
	k.Box(bar, ui.PanelRaised, ui.PanelRaised, 1)
	bar.W *= float32(share)
	if bar.W >= 1 {
		k.Box(bar, ui.Gold, ui.Gold, 1)
	}
}

// --- What is still missing ---

// buildPicture is one picture of a build step: of a check, or of a thing that
// is counted.
type buildPicture struct {
	what   string
	n      int // which of the things that are counted, from 0
	filled bool
}

const (
	buildPic = 54
	buildGap = 6
)

// buildPictures gives the pictures of the step the keeper is on, and which of
// them are filled. Other builds than those of the whole land have none.
func (g *game) buildPictures(o objective) (out []buildPicture) {
	b := o.step.Build
	if b == nil || !b.Whole() || o.soft {
		return nil
	}
	if b.Counts {
		for i := range o.of {
			out = append(out, buildPicture{b.Checks[0].What, i, i < o.count})
		}
		return out
	}
	e, _ := g.quests.journal.Quest(o.quest.ID)
	for i, ok := range b.Passes(e) {
		out = append(out, buildPicture{b.Checks[i].What, 0, ok})
	}
	return out
}

// buildRoom is how much of the top left they take.
func (g *game) buildRoom(o objective) float32 {
	if len(g.buildPictures(o)) == 0 {
		return 0
	}
	return buildPic + buildGap + 2
}

// buildFlowers are the colours of the six flowers.
var buildFlowers = [...]rl.Color{
	rl.NewColor(0xE4, 0x4B, 0x4B, 255), rl.NewColor(0xF4, 0xC4, 0x3C, 255), rl.NewColor(0x5B, 0x8F, 0xE8, 255),
	rl.NewColor(0xF2, 0x8F, 0xB8, 255), rl.NewColor(0xA0, 0x6B, 0xD8, 255), rl.NewColor(0xF6, 0xF1, 0xE4, 255),
}

// drawBuildPictures draws them under the objective in r: what is there is
// bright and has a tick, what is not is a grey shape.
func (s *scene) drawBuildPictures(g *game, o objective, r ui.Rect) {
	k := s.hud
	for i, p := range g.buildPictures(o) {
		b := ui.Rect{X: r.X + float32(i)*(buildPic+buildGap), Y: r.Y + r.H + buildGap, W: buildPic, H: buildPic}
		edge, much := ui.Border, float32(0.35)
		if p.filled {
			edge, much = ui.Gold, 1
		}
		k.Box(b, ui.Panel, edge, ui.BorderWidth)
		in := ui.Rect{X: b.X + 5, Y: b.Y + 5, W: b.W - 10, H: b.H - 10}
		switch p.what {
		case quest.CheckWayIn, "room", "door":
			drawDoorway(k, in, much)
		case "light":
			s.drawQuestArt(g, "lantern_full", "lantern", in.X, in.Y, in.W, much)
		case quest.CheckBed:
			drawBed(k, in, much)
		case quest.CheckFlowers:
			drawFlower(k, in, buildFlowers[p.n%len(buildFlowers)], p.filled)
		case quest.CheckSeat, quest.CheckBack:
			drawBigChair(k, in, p.what == quest.CheckBack, much)
		default:
			s.drawQuestArt(g, o.step.Icon, o.step.Kind, in.X, in.Y, in.W, much)
		}
		if p.filled {
			drawTick(k, b.X+b.W-19, b.Y+b.H-19, 17, 1)
		}
	}
}

// block fills a part of a picture, in shares of it.
func block(k *ui.Kit, r ui.Rect, x, y, w, h float32, c rl.Color) {
	sc := k.Scale()
	rl.DrawRectangleRec(rl.NewRectangle((r.X+r.W*x)*sc, (r.Y+r.H*y)*sc, r.W*w*sc, r.H*h*sc), c)
}

// drawDoorway is a little house with a way in.
func drawDoorway(k *ui.Kit, r ui.Rect, much float32) {
	wall, roof, in := fadedBy(rl.NewColor(0xE6, 0xCF, 0x9F, 255), much), fadedBy(rl.NewColor(0xC2, 0x5B, 0x3A, 255), much), rl.NewColor(0x2E, 0x22, 0x1C, 255)
	for i := range 4 {
		n := float32(i)
		block(k, r, 0.36-n*0.12, 0.04+n*0.1, 0.28+n*0.24, 0.1, roof)
	}
	block(k, r, 0.1, 0.44, 0.8, 0.5, wall)
	block(k, r, 0.38, 0.54, 0.24, 0.4, in)
}

// drawBed is a bed from the side.
func drawBed(k *ui.Kit, r ui.Rect, much float32) {
	wood, red, white := fadedBy(rl.NewColor(0x8A, 0x5A, 0x34, 255), much), fadedBy(rl.NewColor(0xC9, 0x47, 0x42, 255), much), fadedBy(rl.NewColor(0xF4, 0xEC, 0xDA, 255), much)
	block(k, r, 0.02, 0.22, 0.09, 0.66, wood)
	block(k, r, 0.89, 0.42, 0.09, 0.46, wood)
	block(k, r, 0.11, 0.64, 0.78, 0.12, wood)
	block(k, r, 0.13, 0.4, 0.24, 0.24, white)
	block(k, r, 0.37, 0.44, 0.52, 0.2, red)
}

// drawFlower is one flower: the shape of one while it is not there.
func drawFlower(k *ui.Kit, r ui.Rect, c rl.Color, there bool) {
	sc := k.Scale()
	x, y, wide := r.X+r.W/2, r.Y+r.H*0.38, r.W*0.17
	stem, heart := rl.NewColor(0x5E, 0x9A, 0x48, 255), rl.NewColor(0xFB, 0xD8, 0x5A, 255)
	if !there {
		c = fadedBy(ui.TextDim, 0.4)
		stem, heart = c, fadedBy(ui.TextDim, 0.6)
	}
	block(k, r, 0.47, 0.55, 0.06, 0.42, stem)
	block(k, r, 0.53, 0.76, 0.16, 0.08, stem)
	for i := range 5 {
		sin, cos := math.Sincos(float64(i)*2*math.Pi/5 - math.Pi/2)
		rl.DrawCircleV(rl.NewVector2((x+float32(cos)*wide*1.15)*sc, (y+float32(sin)*wide*1.15)*sc), wide*sc, c)
	}
	rl.DrawCircleV(rl.NewVector2(x*sc, y*sc), wide*0.75*sc, heart)
}

// drawBigChair is the seat of a giant, beside a keeper, or the back of one.
func drawBigChair(k *ui.Kit, r ui.Rect, back bool, much float32) {
	on, off := fadedBy(rl.NewColor(0xC9, 0x8A, 0x46, 255), much), fadedBy(ui.TextDim, 0.35)
	seat, lean := on, off
	if back {
		seat, lean = off, on
	}
	block(k, r, 0.3, 0.5, 0.66, 0.44, seat)
	block(k, r, 0.78, 0.04, 0.18, 0.44, lean)
	// A keeper before it, for the size.
	block(k, r, 0.08, 0.72, 0.09, 0.22, fadedBy(ui.Text, 0.9))
	block(k, r, 0.07, 0.62, 0.11, 0.09, fadedBy(ui.Text, 0.9))
}

// --- The Show hint of a build ---

// lineBox is the edges of a box, in blocks.
type lineBox struct{ lo, hi [3]float64 }

// outlines are the shapes the Show hint draws beside the hearth for each kind
// of build: something plain, as large as it takes and no larger.
var outlines = map[string][]lineBox{
	quest.CheckWayIn: {
		{[3]float64{0, 0, 0}, [3]float64{8, 6, 8}},
		{[3]float64{3, 0, 7.6}, [3]float64{5, 4, 8.4}},     // the gap
		{[3]float64{1, 0, 1}, [3]float64{3, 1.4, 5}},       // a bed
		{[3]float64{6, 0, 1}, [3]float64{6.6, 1.6, 1.6}},   // a light
		{[3]float64{-0.5, 6, -0.5}, [3]float64{8.5, 7, 8}}, // a roof
	},
	quest.CheckFlowers: {
		{[3]float64{0, 0, 0}, [3]float64{8, 6, 1}},
		{[3]float64{2.5, 2, -0.1}, [3]float64{5.5, 4.5, 1.1}},
		{[3]float64{2.5, 1.1, 1}, [3]float64{5.5, 1.9, 2}},
	},
	quest.CheckSeat: {
		{[3]float64{0, 0, 0}, [3]float64{9, 8, 9}},
		{[3]float64{0, 8, 0}, [3]float64{9, 13, 1}},
	},
}

// outlineAt is where they are, from the middle of the hearth.
var outlineAt = [2]float64{14, -14}

// buildOutline gives them while the answer is shown.
func (g *game) buildOutline() (out []lineBox) {
	o, on := g.objective()
	if !on || !g.quests.shown || o.step.Build == nil || !o.step.Build.Whole() {
		return nil
	}
	at, ok := g.hearthSpot(outlineAt)
	if !ok {
		return nil
	}
	for _, b := range outlines[o.step.Build.Checks[0].What] {
		for a := range at {
			b.lo[a] += at[a]
			b.hi[a] += at[a]
		}
		out = append(out, b)
	}
	return out
}

// drawOutline draws the edges as bars of light, for a line is too thin to see.
func drawOutline(boxes []lineBox, t float64, still bool) {
	if len(boxes) == 0 {
		return
	}
	glow := 0.9
	if !still {
		glow = 0.7 + 0.25*math.Sin(t*2.4)
	}
	c := rl.NewColor(0x9F, 0xE8, 0xFF, uint8(255*glow))
	const thick = 0.09
	for _, b := range boxes {
		for a := range 3 {
			u, v := (a+1)%3, (a+2)%3
			for i := range 4 {
				var mid, size [3]float64
				mid[a], size[a] = (b.lo[a]+b.hi[a])/2, b.hi[a]-b.lo[a]+thick
				mid[u], mid[v] = [2]float64{b.lo[u], b.hi[u]}[i&1], [2]float64{b.lo[v], b.hi[v]}[i>>1]
				size[u], size[v] = thick, thick
				rl.DrawCubeV(rl.NewVector3(float32(mid[0]), float32(mid[1]), float32(mid[2])), rl.NewVector3(float32(size[0]), float32(size[1]), float32(size[2])), c)
			}
		}
	}
}

// --- Those who grow, shrink and lean back ---

const (
	growEach = 0.7 // seconds in which half of the way to a new size is gone
	// helmetOff is how long after somebody began to sit down slowly what is on
	// their head comes off, in seconds.
	helmetOff = 9.5
	hatBone   = "hat"
)

// castGrows moves the cast to the size they are to have, and takes the helmet
// off one who has leaned back for a while.
func (g *game) castGrows(dt float64) {
	for i := range g.folk {
		s := &g.folk[i]
		if to := s.grown; s.Scale != to {
			from, end := s.scale(), to
			if end == 0 {
				end = 1
			}
			if from += (end - from) * (1 - math.Pow(0.5, dt/growEach)); math.Abs(from-end) < 0.004 {
				from = to
			}
			s.Scale = from
		}
		if s.Rest != castmodel.Ease {
			if s.eased > 0 {
				s.eased = 0
				delete(s.Faint, hatBone)
			}
			continue
		}
		s.eased += dt
		if s.eased >= helmetOff && s.Faint[hatBone] == 0 {
			if s.Faint == nil {
				s.Faint = map[string]float32{}
			}
			s.Faint[hatBone] = 0
		}
	}
}

// --- The stand for keepsakes ---

// standID is the Trophy Stand in data/fittings/fittings.json.
const standID = 94

type standShow struct {
	keepsake, piece string
	times           float64
}

// standShows is what stands on it for each keepsake the keeper has.
var standShows = []standShow{
	{"gardeners_boots", "quest_boot_hop", 0.36},
	{"borrowed_boo", "quest_sleeping_cap", 0.46},
	{"night_light", "quest_star_warm", 1.1},
	{"lullaby", "quest_music_box_open", 0.8},
	{"egg_warmer", "quest_mitten_spare", 0.5},
	{"captains_whistle", "quest_captains_bird_sit", 0.8},
}

// The three steps of the stand, from the middle of its foot, in blocks: how far
// to the side, and how high.
var standSteps = [3][2]float64{{0, 29.0 / world.Voxels}, {-1.2, 19.0 / world.Voxels}, {1.2, 19.0 / world.Voxels}}

const (
	standSeek = 20  // blocks round the keeper in which stands are looked for
	standHigh = 10  // and up and down
	standLook = 2.0 // every so many seconds
)

// foundStand is a stand by the keeper.
type foundStand struct {
	at   [3]float64
	turn int
}

// seekStands looks for the stands on the keeper's own land that are near.
func (g *game) seekStands() []foundStand {
	q := &g.quests
	if q.age < q.standsAt && q.age > q.standsAt-2*standLook {
		return q.stands
	}
	q.standsAt, q.stands = q.age+standLook, nil
	p := g.player.Pos
	x, y, z := int(math.Floor(p[0])), int(math.Floor(p[1])), int(math.Floor(p[2]))
	for i := x - standSeek; i <= x+standSeek; i++ {
		for k := z - standSeek; k <= z+standSeek; k++ {
			for j := y - standHigh; j <= y+standHigh; j++ {
				for _, f := range g.valley.Fittings(i, j, k) {
					if f.ID == standID && g.land.Owner(g.land.HexAt(i, k)) == me {
						at := [3]float64{float64(i), float64(j), float64(k)}
						for a := range at {
							at[a] += float64(f.At[a]) / world.Voxels
						}
						q.stands = append(q.stands, foundStand{at, int(f.Turn)})
					}
				}
			}
		}
	}
	return q.stands
}

// addKeepsakes puts the keeper's keepsakes on their stands.
func (g *game) addKeepsakes(out *questShown) {
	if !g.opened("trophy_stand") || g.valley == nil {
		return
	}
	var have []int
	kit := g.kit()
	for i, k := range standShows {
		if _, ok := kit.Keepsake(k.keepsake); ok {
			have = append(have, i)
		}
	}
	if len(have) == 0 {
		return
	}
	for _, s := range g.seekStands() {
		sin, cos := math.Sincos(float64(s.turn) * math.Pi / 2)
		for n, i := range have {
			step := standSteps[n%len(standSteps)]
			dx, dz := step[0], 0.0
			if len(have) > len(standSteps) {
				dz = [2]float64{0.4, -0.4}[n/len(standSteps)]
			}
			out.bodies = append(out.bodies, questBody{name: standShows[i].piece, times: standShows[i].times, turn: float64(s.turn) * math.Pi / 2,
				at: [3]float64{s.at[0] + dx*cos - dz*sin, s.at[1] + step[1], s.at[2] + dx*sin + dz*cos}})
		}
	}
}
