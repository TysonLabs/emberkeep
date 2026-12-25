package main

import (
	"cmp"
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/fitting"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/view"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Armour stands (#604, "Armour stands" in docs/loot_and_gear.md). The wood is a
// fitting, drawn with all the others. What keepers have put on it comes from
// the server (proto.Stand) and is drawn over it here.

const (
	// standReach is how far from the middle of a stand of their own a keeper
	// uses it, in blocks.
	standReach = 2.0
	// standsFar is how far away the gear on a stand is still drawn, and
	// standsDrawn how many stands have it drawn at once, the nearest ones.
	// placeholders: until the hall of 20 is measured.
	standsFar, standsDrawn = 64.0, 24
	// standModels is how many different sets of gear stay on the graphics
	// card, and standKeep how long one stays there unseen, in seconds.
	standModels, standKeep = 32, 30.0
	// standRadius is a ball's round a dressed stand, from standMiddle above
	// its foot.
	standRadius, standMiddle = 2.4, 1.5
)

// standKey is one keeper's stand.
type standKey struct {
	who int
	at  gear.Place
}

// standWears is what the gear on a stand looks like: a look, and the type of a
// weapon that the look has no model for, else NoWeapon.
type standWears struct {
	look   figure.Look
	weapon progress.Type
}

// bare says whether none of the gear can be seen.
func (l standWears) bare() bool { return l == standWears{weapon: progress.NoWeapon} }

// standLookOf gives the look of what is on a stand.
func standLookOf(seen [loot.Slots]gear.Shown, w progress.Type) standWears {
	l := standWears{look: gearLook(seen, w), weapon: w}
	if l.look.MainHand != "" || !w.Built() {
		l.weapon = progress.NoWeapon
	}
	return l
}

// gameStands is what the game knows of stands.
type gameStands struct {
	seen map[standKey]standWears // those that show something
	pane standPane               // standpane.go
	demo bool                    // -stand-demo has put its stands up
	kit  gear.Kit                // the demo's own
}

// learnStand takes what a stand shows now.
func (g *game) learnStand(e proto.Stand) {
	k, l := standKey{e.Who, e.At}, standLookOf(e.Gear, e.Weapon)
	if l.bare() {
		delete(g.stands.seen, k)
		return
	}
	if g.stands.seen == nil {
		g.stands.seen = map[standKey]standWears{}
	}
	g.stands.seen[k] = l
}

// standSpot gives where a stand is: the middle of its foot, and which way the
// gear on it looks. A keeper's model looks along +x and a fitting of turn 0
// towards +z. A mirrored stand looks the same.
func standSpot(at gear.Place) (foot [3]float64, yaw float64) {
	const v = world.Voxels
	f := at.Fitting
	return [3]float64{
		float64(at.Home[0]) + (float64(f.At[0])+0.5)/v,
		float64(at.Home[1]) + float64(f.At[1])/v,
		float64(at.Home[2]) + (float64(f.At[2])+0.5)/v,
	}, float64(f.Turn+1) * math.Pi / 2
}

// isStand says whether the land has a stand at a place.
func (g *game) isStand(at gear.Place) bool {
	return g.at.realm == proto.Land && at.Fitting.ID == fitting.ArmourStand &&
		slices.Contains(g.valley.Fittings(at.Home[0], at.Home[1], at.Home[2]), at.Fitting)
}

// standHere gives the player's own stand that they are at, the nearest.
func (g *game) standHere() (at gear.Place, ok bool) {
	if g.at.realm != proto.Land || g.flying || g.busy() || g.spar != nil {
		return at, false
	}
	p, best := g.player.Pos, standReach
	x, y, z := int(math.Floor(p[0])), int(math.Floor(p[1])), int(math.Floor(p[2]))
	const r = int(standReach) + 1
	for bx := x - r; bx <= x+r; bx++ {
		for bz := z - r; bz <= z+r; bz++ {
			for by := y - 1; by <= y+1; by++ {
				if !world.InWorld(bx, by, bz) {
					continue
				}
				for _, f := range g.valley.Fittings(bx, by, bz) {
					if f.ID != fitting.ArmourStand || !g.may(bx, by, bz) {
						continue
					}
					here := gear.Place{Home: [3]int{bx, by, bz}, Fitting: f}
					foot, _ := standSpot(here)
					if d := math.Hypot(foot[0]-p[0], foot[2]-p[2]); d <= best {
						at, best, ok = here, d, true
					}
				}
			}
		}
	}
	return at, ok
}

// useStand opens the stand the player is at, and says whether there was one.
func (g *game) useStand() bool {
	at, ok := g.standHere()
	if ok {
		g.openStand(at)
	}
	return ok
}

// pressUseKey is pressUse from the keyboard. As with pressRPGKey, a mouse press
// from before the key must not press a button of the stand it opened.
func (g *game) pressUseKey(mouseActive bool) {
	g.pressUse()
	if mouseActive && g.stands.pane.open {
		g.hudPress = true
	}
}

// ownStands gives every stand on the player's land, the nearest first. It goes
// through all fittings of the land: for a click, not for every frame.
func (g *game) ownStands() (out []gear.Place) {
	if g.at.realm != proto.Land {
		return nil
	}
	g.valley.EachFitting([3]int{}, [3]int{world.WorldSizeX, world.WorldSizeY, world.WorldSizeZ}, func(x, y, z int, f world.Fitting) {
		if f.ID == fitting.ArmourStand && g.may(x, y, z) {
			out = append(out, gear.Place{Home: [3]int{x, y, z}, Fitting: f})
		}
	})
	far := func(at gear.Place) float64 { foot, _ := standSpot(at); return dist(g.player.Pos, foot) }
	slices.SortStableFunc(out, func(a, b gear.Place) int { return cmp.Compare(far(a), far(b)) })
	return out
}

// toStand shows a piece of the pack on a stand: the one call for whoever has a
// piece and no stand at hand, such as the pane's Stand. It takes the nearest
// stand of the player's on which it takes nothing off. The server answers as to
// every gear request; where there is no stand to ask for, the words are here.
func (g *game) toStand(piece uint32) {
	kit := g.kit()
	g.gear.said = "" // the words of the request before are done
	if kit.IsWorn(piece) {
		g.gear.said, g.gear.saidAge = "Take it off first. Then you can show it.", 0
		return
	}
	all := g.ownStands()
	i := slices.IndexFunc(all, func(at gear.Place) bool { return roomOn(kit, at, piece) })
	if i < 0 { // none: the server says why a bare one can not have it
		i = slices.IndexFunc(all, func(at gear.Place) bool { _, err := kit.Show(at, piece); return err != nil })
	}
	if i >= 0 {
		g.tell(proto.StandAct{Do: proto.StandShow, At: all[i], Piece: piece})
		return
	}
	words := "Your stands have one of those already."
	switch {
	case g.at.realm != proto.Land:
		words = "Go home first. Your stands are there."
	case len(all) == 0:
		words = "Put an armour stand on your land first."
	}
	g.gear.said, g.gear.saidAge = words, 0
}

// roomOn says whether a piece can go on a stand and take nothing off.
func roomOn(kit gear.Kit, at gear.Place, piece uint32) bool {
	n, err := kit.Show(at, piece)
	return err == nil && standPieces(n.StandAt(at)) > standPieces(kit.StandAt(at))
}

// standPieces counts what is on a stand.
func standPieces(s gear.Stand) (n int) {
	for _, id := range s.On {
		if id != 0 {
			n++
		}
	}
	return n
}

// standSaid gives the words that answer a StandAct that was kept. Most need
// none: the stand shows it.
func standSaid(old, now gear.Kit) string {
	if len(now.Pack()) > len(old.Pack()) {
		return "Back in your backpack!"
	}
	return "On the stand!"
}

// standDrawn is a stand whose gear is drawn this frame.
type standDrawn struct {
	of   standWears
	foot [3]float64
	yaw  float64
	far  float64
}

// standsNow gives the stands whose gear is to be drawn as seen from eye, the
// nearest first. One whose wood is gone has none, at once: the server says so a
// moment later.
func (g *game) standsNow(eye [3]float64) (out []standDrawn) {
	if g.at.realm != proto.Land || g.busy() {
		return nil
	}
	for k, l := range g.stands.seen {
		foot, yaw := standSpot(k.at)
		if d := dist(eye, foot); d <= standsFar && g.isStand(k.at) {
			out = append(out, standDrawn{l, foot, yaw, d})
		}
	}
	slices.SortFunc(out, func(a, b standDrawn) int {
		return cmp.Or(cmp.Compare(a.far, b.far), slices.Compare(a.foot[:], b.foot[:]))
	})
	return out[:min(len(out), standsDrawn)]
}

// standModel is the gear of a look on the graphics card. gear is nil when it
// cannot be made: then it is not tried again.
type standModel struct {
	gear *figure.Stand
	used float64 // when it was last wanted
}

// standMade are the looks on the graphics card. Stands with the same look share
// one, and one that no stand near by has goes after a while (tend): so walking
// from land to land does not fill the card.
type standMade struct {
	made  map[standWears]*standModel
	build func(standWears) *figure.Stand // makes one; buildStand but in tests
	drop  func(*figure.Stand)
}

func buildStand(l standWears) *figure.Stand {
	var weapon *figure.Item
	if l.weapon != progress.NoWeapon && len(models) > 0 {
		main, off := arms(&models[0], l.weapon)
		if weapon = main; weapon == nil {
			weapon = off // a bow
		}
	}
	s, err := figure.NewStandGear(l.look, weapon, withGPU)
	if err != nil {
		glog.Printf("the gear on a stand: %v", err)
		return nil
	}
	return s
}

// tend makes what the stands to draw need, at most most of them in a frame and
// the nearest first, and frees what has not been wanted for a while.
func (m *standMade) tend(want []standDrawn, now float64, most int) {
	if m.made == nil {
		m.made = map[standWears]*standModel{}
	}
	if m.build == nil {
		m.build, m.drop = buildStand, (*figure.Stand).Unload
	}
	for _, d := range want {
		if have := m.made[d.of]; have != nil {
			have.used = now
		}
	}
	for l, have := range m.made {
		if now-have.used > standKeep {
			m.free(l)
		}
	}
	for _, d := range want {
		if m.made[d.of] != nil {
			continue
		}
		if most--; most < 0 {
			break
		}
		if len(m.made) >= standModels {
			m.freeOldest()
		}
		m.made[d.of] = &standModel{gear: m.build(d.of), used: now}
	}
}

func (m *standMade) freeOldest() {
	var oldest standWears
	at := math.Inf(1)
	for l, have := range m.made {
		if have.used < at {
			oldest, at = l, have.used
		}
	}
	m.free(oldest)
}

func (m *standMade) free(l standWears) {
	if have := m.made[l]; have != nil && have.gear != nil {
		m.drop(have.gear)
	}
	delete(m.made, l)
}

// unload frees them all.
func (m *standMade) unload() {
	for l := range m.made {
		m.free(l)
	}
}

// showStands takes up what the frame draws of the stands. A picture is of one
// frame: all that it shows is made in it.
func (s *scene) showStands(g *game, now float64, ready, picture bool) {
	s.standDemo(g, ready)
	s.stands = g.standsNow([3]float64{float64(g.cam.X), float64(g.cam.Y), float64(g.cam.Z)})
	most := 1
	if picture {
		most = standsDrawn
	}
	s.standMade.tend(s.stands, now, most)
}

// drawStands draws the gear on the stands in view.
func (s *scene) drawStands(eye, ahead [3]float64, aspect float64) {
	for _, d := range s.stands {
		have := s.standMade.made[d.of]
		middle := [3]float64{d.foot[0], d.foot[1] + standMiddle, d.foot[2]}
		if have == nil || have.gear == nil || !view.InView(eye, ahead, fieldOfView*math.Pi/180, aspect, middle, standRadius) {
			continue
		}
		on := have.gear
		on.X, on.Y, on.Z, on.Yaw, on.Sun = float32(d.foot[0]), float32(d.foot[1]), float32(d.foot[2]), float32(d.yaw), 1
		on.Draw()
	}
}
