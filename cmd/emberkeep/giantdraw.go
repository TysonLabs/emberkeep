package main

import (
	"image/color"
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/flycam"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// How the party's lantern and the light round the Old Keeper look (#485,
// docs/storyboards/old-keeper.md): gold and cream, never the orange of
// danger, and drawn before the creatures' telegraphs. Nothing here says who
// filled how much of the lantern, or who was late: a friend's place that is
// not lit glows softly and says "Come in!".

// giantLook is what the scene draws round him in a frame.
type giantLook struct {
	keys   []keyLook
	beam   *[2][3]float64 // his lantern shines on the ground
	arrow  *[2][3]float64 // the great arrow, tail and head
	string [][3]float64   // the bow's string
	pillar *giantPillar
	beats  []giantPillar // the heart's rings: radius and age
	motes  [][3]float64
	halos  []giantHalo
	open   []giantHalo // enemies that glow and take twice the harm
}

type keyLook struct {
	at  [3]float64
	age float64
	lit bool
	up  float64 // how high the key has lifted, 0 to 1
}

type giantPillar struct {
	at          [3]float64
	radius, age float64
}

type giantHalo struct {
	at   [3]float64
	size float64
	much float32
}

const (
	pillarTime = 1.1
	beatTime   = 0.6
	keyRise    = 0.35
)

// giantLook gives the light round the Old Keeper now. v has the places of
// his hands.
func (g *game) giantLook(v *castView) giantLook {
	var out giantLook
	s := &g.giant
	now := g.sclock.server(g.now())
	local := g.now()
	// The keys: held up by who holds one, and a place that glows for each
	// friend who may still come in.
	if len(s.held) > 0 || g.giantWaits() {
		for _, who := range g.giantParty() {
			at, _, ok := g.standsAt(who)
			if !ok {
				continue
			}
			since, lit := s.held[who]
			if !lit && !g.giantWaits() {
				continue
			}
			out.keys = append(out.keys, keyLook{at: at, lit: lit, age: local - since, up: eased((local - since) / keyRise)})
		}
	}
	for id, st := range g.parts.things {
		t := g.things[id]
		if t == nil || now >= st.until[proto.StatusOpen] {
			continue
		}
		h := giantHalo{at: t.pos, size: 5, much: 0.5}
		if t.beast != nil {
			h.at, h.size = t.beast.shown, 2.5+t.beast.top
			h.at[1] += t.beast.top / 2
		}
		out.open = append(out.open, h)
	}
	e := s.said
	if e == nil {
		return out
	}
	// Two of one family: their part is brighter.
	for f, p := range [progress.Families]struct {
		bone, show string
		size       float64
	}{{"hand_l", "shield", 9}, {"hand_r", "bow", 9}, {"heart", "heart", 11}, {"held_r", "crook", 10}} {
		if e.Parts[f] < 2 || g.giantShare(e, f, now-s.came) < 0.9 {
			continue
		}
		for _, key := range []string{"giant", "giant-" + map[string]string{"shield": "shield", "bow": "bow", "heart": "heart", "crook": "lamp"}[p.show]} {
			from := [3]float64{}
			if p.show == "crook" {
				from = inBlocks([3]float64{-9, 40, 2})
			}
			if at, ok := v.where(key, p.bone, from); ok {
				out.halos = append(out.halos, giantHalo{at: at, size: p.size, much: 0.45})
			}
		}
	}
	bow := func() (grip, top, foot [3]float64, ok bool) {
		for _, key := range []string{"giant", "giant-bow"} {
			if grip, ok = v.where(key, "held_r", inBlocks([3]float64{0, 28, 6})); ok {
				top, _ = v.where(key, "held_r", inBlocks([3]float64{0, 60, -6}))
				foot, _ = v.where(key, "held_r", inBlocks([3]float64{0, -4, -6}))
				return grip, top, foot, true
			}
		}
		return grip, top, foot, false
	}
	sin, cos := math.Sincos(e.Yaw)
	hasBow := !e.Alone || e.Parts[progress.Ranged] > 0
	if grip, top, foot, ok := bow(); ok && hasBow && e.Phase >= proto.OldKeeperMove && e.Phase < proto.OldKeeperLeaves {
		// The string is drawn back while he takes aim.
		back := 0.0
		if e.Phase == proto.OldKeeperMove {
			back = eased((now - e.From - 0.4*(e.Until-e.From)) / (0.45 * (e.Until - e.From)))
		}
		mid := [3]float64{(top[0] + foot[0]) / 2, (top[1] + foot[1]) / 2, (top[2] + foot[2]) / 2}
		nock := [3]float64{mid[0] - cos*3.5*back, mid[1], mid[2] - sin*3.5*back}
		out.string = [][3]float64{top, nock, foot}
		if e.Phase == proto.OldKeeperMove && back > 0 {
			head := [3]float64{grip[0] + cos*2, grip[1], grip[2] + sin*2}
			// The last moment before the hit is its flight.
			if fly := (now - (e.Until - 0.25)) / 0.25; fly > 0 {
				to := e.Aim
				if e.Alone {
					to = [3]float64{e.Pos[0] + cos*24, e.Pos[1] + 1, e.Pos[2] + sin*24}
				}
				for i := range head {
					head[i] += (to[i] - head[i]) * min(1, fly)
					nock[i] = head[i] + (nock[i]-to[i])*0.25
				}
			}
			out.arrow = &[2][3]float64{nock, head}
		}
	}
	if e.Phase == proto.OldKeeperMove && !e.Alone {
		for _, key := range []string{"giant", "giant-lamp"} {
			if lamp, ok := v.where(key, "held_r", inBlocks([3]float64{-9, 40, 2})); ok && now < e.From+1.5 {
				out.beam = &[2][3]float64{lamp, e.Aim}
			}
		}
	}
	if s.hit > 0 && !e.Alone && now-s.hit < pillarTime {
		out.pillar = &giantPillar{at: e.Aim, radius: e.Radius, age: now - s.hit}
	}
	if s.hit > 0 && e.Alone && e.Parts[progress.Magic] > 0 {
		for _, at := range []float64{s.hit, s.hit + 0.6} {
			if age := now - at; age >= 0 && age < beatTime {
				out.beats = append(out.beats, giantPillar{at: e.Pos, radius: 6, age: age})
			}
		}
	}
	// He goes to motes: one of them comes down on each hat.
	if from := e.From + giantKneels; e.Phase == proto.OldKeeperLeaves && !e.Alone && now >= from {
		k := eased((now - from) / (e.Until - from))
		for i, who := range g.giantParty() {
			at, _, ok := g.standsAt(who)
			if !ok {
				continue
			}
			turn := float64(i)*1.7 + 3*k
			wide := 2.5 * (1 - k)
			if g.settings.ReducedMotion {
				wide = 0 // straight to the hat
			}
			out.motes = append(out.motes, [3]float64{
				e.Pos[0] + (at[0]-e.Pos[0])*k + wide*math.Cos(turn),
				e.Pos[1] + 14 + (at[1]+physics.Height+0.25-e.Pos[1]-14)*k,
				e.Pos[2] + (at[2]-e.Pos[2])*k + wide*math.Sin(turn)})
		}
	}
	return out
}

// giantParty gives the keepers of the party, this one first.
func (g *game) giantParty() []int {
	out := []int{me}
	for _, m := range g.party.Members {
		if m.Who != me {
			out = append(out, m.Who)
		}
	}
	for who := range g.giant.held { // who came from where this game does not know
		if !slices.Contains(out, who) {
			out = append(out, who)
		}
	}
	return out
}

// drawGiantLight draws the light round the Old Keeper: see-through, and
// writing no depth. It speaks the effects language (#479): reduced motion
// holds each ring where it reaches, and -effects low has half of the small
// flames. He is everyone's: none of it is ever as faint as a friend's.
func (s *scene) drawGiantLight(lens rl.Camera3D) {
	l := &s.giant
	if len(l.keys)+len(l.open)+len(l.halos)+len(l.motes)+len(l.beats)+len(l.string) == 0 && l.beam == nil && l.pillar == nil && l.arrow == nil {
		return
	}
	for i := 1; i < len(l.string); i++ {
		rl.DrawCylinderEx(v3(l.string[i-1]), v3(l.string[i]), 0.06, 0.06, 5, partCream)
	}
	if a := l.arrow; a != nil {
		rl.DrawCylinderEx(v3(a[0]), v3(a[1]), 0.16, 0.16, 6, partCream)
		d := [3]float64{a[1][0] - a[0][0], a[1][1] - a[0][1], a[1][2] - a[0][2]}
		if n := math.Sqrt(sq(d[0]) + sq(d[1]) + sq(d[2])); n > 1e-6 {
			rl.DrawCylinderEx(v3(a[1]), v3([3]float64{a[1][0] + d[0]/n*1.2, a[1][1] + d[1]/n*1.2, a[1][2] + d[2]/n*1.2}), 0.5, 0, 6, friendGold)
		}
		l.halos = append(l.halos, giantHalo{at: a[1], size: 5, much: 0.6})
	}
	for _, k := range l.keys {
		if k.lit {
			drawLightKey(k)
		}
	}
	for _, m := range l.motes {
		rl.DrawCube(v3(m), 0.22, 0.22, 0.22, partCream)
		l.halos = append(l.halos, giantHalo{at: m, size: 1.6, much: 0.7})
	}
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	lift := func(p [3]float64) rl.Vector3 { p[1] += spotLift + 0.03; return v3(p) }
	for _, k := range l.keys {
		edge, fill := friendGold, faint(friendGold, 70)
		if !k.lit {
			edge, fill = faint(friendGold, 130), faint(friendGold, 28)
		}
		disc(lift(k.at), 1.1, fill)
		for i := range 24 {
			drawBand(lift(k.at), 1.02, 1.14, float64(i)*math.Pi/12, float64(i+1)*math.Pi/12, edge)
		}
	}
	if b := l.beam; b != nil {
		rl.DrawCylinderEx(v3(b[0]), v3(b[1]), 0.6, 1.6, 12, faint(partCream, 46))
		rl.DrawCylinderEx(v3(b[0]), v3(b[1]), 0.3, 0.8, 12, faint(partCream, 60))
	}
	if p := l.pillar; p != nil {
		out := 1 - p.age/pillarTime
		top := p.at
		top[1] += 40
		rl.DrawCylinderEx(v3(p.at), v3(top), float32(2.6*out), float32(2.6*out), 14, faint(friendGold, uint8(90*out)))
		rl.DrawCylinderEx(v3(p.at), v3(top), float32(1.3*out), float32(1.3*out), 14, faint(partCream, uint8(200*out)))
		ringOut(lift(p.at), p.radius*spread(p.age/0.45, s.still), out)
	}
	for _, b := range l.beats {
		k := b.age / beatTime
		ringOut(lift(b.at), b.radius*spread(k*1.4, s.still), 1-k)
		// Small flames of gold stand along the ring.
		flames := fewer(18, false, impact.CurrentQuality() != impact.High)
		for i := range flames {
			sn, cs := math.Sincos(float64(i) * 2 * math.Pi / float64(flames))
			r := b.radius * spread(k*1.4, s.still)
			at := [3]float64{b.at[0] + cs*r, b.at[1], b.at[2] + sn*r}
			tip := at
			tip[1] += 1.3 * (1 - k)
			rl.DrawCylinderEx(v3(at), v3(tip), 0.28, 0, 6, faint(friendGold, uint8(200*(1-k))))
		}
	}
	rl.DrawRenderBatchActive()
	rl.BeginBlendMode(rl.BlendAdditive)
	for _, k := range l.keys {
		if k.lit {
			at := k.at
			at[1] += physics.Height + 0.5 + 0.9*k.up
			rl.DrawBillboard(lens, s.glow(), v3(at), 2.4, rl.Fade(rl.NewColor(255, 220, 140, 255), 0.55))
		}
	}
	for _, h := range append(l.halos, l.open...) {
		rl.DrawBillboard(lens, s.glow(), v3(h.at), float32(h.size), rl.Fade(rl.NewColor(255, 208, 120, 255), h.much))
	}
	rl.EndBlendMode()
	rl.DrawRenderBatchActive()
	rl.EnableDepthMask()
}

// spread gives how far a ring has run out, from 0 to 1: all the way at once
// in reduced motion, as it says where the harm is.
func spread(k float64, still bool) float64 {
	if still {
		return 1
	}
	return eased(k)
}

// ringOut draws a gold ring on the ground, at a strength from 0 to 1.
func ringOut(at rl.Vector3, r, much float64) {
	if r < 0.3 {
		return
	}
	const sides = 24
	for i := range sides {
		a0, a1 := float64(i)*2*math.Pi/sides, float64(i+1)*2*math.Pi/sides
		drawBand(at, float32(r-0.28), float32(r), a0, a1, faint(partCream, uint8(230*much)))
		drawBand(at, float32(max(0, r-1.1)), float32(r-0.28), a0, a1, faint(friendGold, uint8(120*much)))
	}
}

// disc draws a flat round fill.
func disc(at rl.Vector3, r float32, col rl.Color) {
	const sides = 24
	for i := range sides {
		s0, c0 := math.Sincos(float64(i) * 2 * math.Pi / sides)
		s1, c1 := math.Sincos(float64(i+1) * 2 * math.Pi / sides)
		a, b := rl.NewVector3(at.X+r*float32(c0), at.Y, at.Z+r*float32(s0)), rl.NewVector3(at.X+r*float32(c1), at.Y, at.Z+r*float32(s1))
		rl.DrawTriangle3D(at, b, a, col)
	}
}

// drawLightKey draws a key of light over a keeper: a ring, a stem and two teeth,
// of cubes.
func drawLightKey(k keyLook) {
	const c = 0.13
	base := [3]float64{k.at[0], k.at[1] + physics.Height + 0.15 + 0.5*k.up, k.at[2]}
	turn := k.age * 0.9
	sn, cs := math.Sincos(turn)
	cube := func(x, y int, col rl.Color) {
		o := float64(x) * c
		rl.DrawCubeV(v3([3]float64{base[0] + cs*o, base[1] + float64(y)*c, base[2] + sn*o}), rl.NewVector3(c, c, c), col)
	}
	for y := range 7 {
		cube(0, y, partCream)
	}
	cube(1, 0, friendGold)
	cube(2, 0, friendGold)
	cube(1, 2, friendGold)
	for _, p := range [][2]int{{-1, 7}, {0, 7}, {1, 7}, {-2, 8}, {2, 8}, {-2, 9}, {2, 9}, {-2, 10}, {2, 10}, {-1, 11}, {0, 11}, {1, 11}} {
		cube(p[0], p[1], friendGold)
	}
}

// --- Over the world ---

// giantPlaces is what the great move's banner calls each place.
var giantPlaces = map[string]string{dungeon.Cellar: "Cellar", dungeon.Glasshouse: "Glasshouse", dungeon.Garden: "Garden", dungeon.Hollow: "Hollow"}

// giantGoodnight gives the great move's name here.
func (g *game) giantGoodnight() string {
	place := "Keep"
	if g.dungeon != nil {
		if d := dungeonOf(g.dungeon.id); d != nil && giantPlaces[d.Look] != "" {
			place = giantPlaces[d.Look]
		}
	}
	return "Goodnight, " + place + "!"
}

// giantSays gives what the Old Keeper says now, and what the moment is
// called: "" for nothing.
func (g *game) giantSays() (says, called string) {
	s := &g.giant
	e := s.said
	if e == nil || g.at.realm == proto.Scene { // in a lesson he says it in the quest's talk
		return "", ""
	}
	now := g.sclock.server(g.now())
	if s.hit > 0 && now < s.hit+1.6 {
		switch {
		case !e.Alone:
			called = g.giantGoodnight()
		case e.Parts[progress.Melee] > 0:
			called = "Bang!"
		case e.Parts[progress.Ranged] > 0:
			called = "Twang!"
		case e.Parts[progress.Magic] > 0:
			called = "Thump-thump!"
		}
	}
	if e.Alone {
		return "", called
	}
	switch e.Phase {
	case proto.OldKeeperComes:
		if now > s.came+giantPartTime*3 {
			says = "Hello, little ones. Is something the matter?"
		}
	case proto.OldKeeperStands:
		says = "Hello, little ones. Is something the matter?"
	case proto.OldKeeperMove:
		says = "Shield down, lantern up, and… let go!"
	case proto.OldKeeperLeaves:
		says = "Off to bed, then. Well done."
	}
	return says, called
}

// lanternShown says whether the lantern is on the screen: in a dungeon and
// in the wards of the Keep, and anywhere there is something in it.
func (g *game) lanternShown() bool {
	return g.giantKeyFree() && (g.dungeon != nil || g.ward != nil || g.giant.full > 0 || g.giantWaits())
}

// lanternWords gives the line beside the lantern, and whether the key goes
// with it.
func (g *game) lanternWords() (line string, key bool) {
	s := &g.giant
	switch _, in := s.held[me]; {
	case in && g.giantWaits():
		return "He is coming!", false
	case g.giantWaits():
		return "Everyone, hold the key!", true
	case g.giantAsks() && s.said != nil:
		return "Come in!", true
	case s.said != nil:
		return "", false
	case s.full >= 1 && len(g.party.Members) > 1:
		return "Everyone, hold the key!", true
	case s.full >= 1:
		return "Hold the key!", true
	case s.since > 0 && g.now() < s.since+giantHush:
		return "Play well together and the lantern fills!", false
	}
	return "", false
}

const (
	lanternWide = 50
	lanternTall = 78
)

// drawLantern draws the party's lantern beside the keeper's health, the
// words over the places of friends who may come in, and what the Old Keeper
// says.
func (s *scene) drawLantern(g *game, cam *flycam.Camera) {
	k := s.hud
	if g.lanternShown() && !g.dungeonModal() {
		strip := g.stripAt(k, k.W(), k.H())
		r := ui.Rect{X: max(hudMargin, strip.X-lanternWide-14), Y: strip.Y + strip.H + 44 - lanternTall, W: lanternWide, H: lanternTall}
		s.drawLanternAt(g, r)
		if line, key := g.lanternWords(); line != "" {
			wide := k.Measure(line, ui.Body, ui.Strong) + 2*barPad
			if key {
				wide += k.CapWidth("G") + 10
			}
			box := ui.Rect{X: max(hudMargin, r.X-4), Y: r.Y - 36 - 14, W: wide, H: 36}
			k.PlainPanel(box)
			x := box.X + barPad
			if key {
				x += k.KeyCap(x, box.Y+(box.H-24)/2, "G") + 10
			}
			k.Label(x, box.Y+(box.H-float32(ui.Body))/2-1, line, ui.Body, ui.Strong, ui.Gold)
		}
	}
	if cam != nil && g.giantWaits() {
		lens := sparLens(cam)
		for _, key := range s.giant.keys {
			if key.lit || key.at == g.player.Pos {
				continue
			}
			top := [3]float64{key.at[0], key.at[1] + physics.Height + 0.9, key.at[2]}
			if !fallenMark(cam, top) {
				continue
			}
			p := rl.GetWorldToScreen(v3(top), lens)
			const words = "Come in!"
			k.Outline(p.X/k.Scale()-k.Measure(words, ui.Body, ui.Strong)/2, p.Y/k.Scale(), words, ui.Body, ui.Strong, ui.Gold, 2)
		}
	}
	says, called := g.giantSays()
	if called != "" {
		wide := k.Measure(called, ui.Title, ui.Display)
		k.Outlined((k.W()-wide)/2, k.H()*0.14, called, ui.Title, ui.Display, ui.Gold)
	}
	if says != "" {
		const name = "The Old Keeper"
		wide := max(k.Measure(says, ui.Heading, ui.Strong), k.Measure(name, ui.Small, ui.Strong)) + 4*barPad
		box := ui.Rect{X: (k.W() - wide) / 2, Y: k.H() * 0.12, W: wide, H: 62}
		k.PlainPanel(box)
		k.Label(box.X+2*barPad, box.Y+9, name, ui.Small, ui.Strong, ui.Gold)
		k.Label(box.X+2*barPad, box.Y+28, says, ui.Heading, ui.Strong, ui.Cream)
	}
}

// drawLanternAt draws the lantern in a box: a ring, a cap, four panes that
// light from the bottom up, and a foot. A pane that has just lit shines.
func (s *scene) drawLanternAt(g *game, r ui.Rect) {
	k := s.hud
	l := &g.giant
	brass, dark := ui.Gold, color.RGBA{R: 60, G: 42, B: 24, A: 255}
	x := r.X + r.W/2
	if l.full >= 1 {
		much := float32(0.30)
		if !g.settings.ReducedMotion {
			much += 0.08 * float32(math.Sin(g.now()*3))
		}
		for i := range 3 {
			more := float32(6 + 6*i)
			k.Box(ui.Rect{X: r.X - more, Y: r.Y + 10 - more, W: r.W + 2*more, H: r.H - 10 + 2*more}, fadedBy(brass, much/float32(1+i)), color.RGBA{}, 0)
		}
	}
	rl.DrawRing(rl.NewVector2(x*k.Scale(), (r.Y+8)*k.Scale()), 5*k.Scale(), 8*k.Scale(), 0, 360, 24, brass)
	k.Box(ui.Rect{X: x - 11, Y: r.Y + 14, W: 22, H: 6}, brass, dark, 1)
	k.Box(ui.Rect{X: r.X + 2, Y: r.Y + 19, W: r.W - 4, H: 6}, brass, dark, 1)
	body := ui.Rect{X: r.X + 5, Y: r.Y + 25, W: r.W - 10, H: r.H - 32}
	k.Box(body, dark, brass, 2)
	pane := (body.H - 6) / float32(len(l.lit))
	for i := range l.lit {
		from := float64(i) / float64(len(l.lit))
		share := float32(max(0, min(1, (l.full-from)*float64(len(l.lit)))))
		p := ui.Rect{X: body.X + 4, Y: body.Y + body.H - 3 - pane*float32(i+1) + 1, W: body.W - 8, H: pane - 2}
		k.Box(p, color.RGBA{R: 38, G: 32, B: 36, A: 255}, color.RGBA{}, 0)
		if share <= 0 {
			continue
		}
		light := color.RGBA{R: 232, G: 178, B: 84, A: 255}
		if share >= 1 {
			light = color.RGBA{R: 255, G: 226, B: 150, A: 255}
			if age := g.now() - l.lit[i]; l.lit[i] > 0 && age < 0.6 {
				k.Box(ui.Rect{X: p.X - 3, Y: p.Y - 3, W: p.W + 6, H: p.H + 6}, fadedBy(ui.Cream, float32(0.8*(1-age/0.6))), color.RGBA{}, 0)
			}
		}
		k.Box(ui.Rect{X: p.X, Y: p.Y + p.H*(1-share), W: p.W, H: p.H * share}, light, color.RGBA{}, 0)
	}
	k.Box(ui.Rect{X: r.X + 2, Y: r.Y + r.H - 7, W: r.W - 4, H: 7}, brass, dark, 1)
}
