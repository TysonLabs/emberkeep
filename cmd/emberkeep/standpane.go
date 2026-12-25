package main

import (
	"strconv"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The screen of an armour stand (#604, "Armour stands" in docs/ui.md): the ten
// slots of the stand, and what the pack has for the one chosen. It has the look
// and the parts of the keeper's own pane (lootpane.go).

// standPane is the screen as it is open.
type standPane struct {
	open  bool
	at    gear.Place
	slot  loot.Slot
	piece uint32 // the pack's piece chosen, 0 for the one on the stand
	page  int
}

func (g *game) openStand(at gear.Place) {
	g.stands.pane = standPane{open: true, at: at}
	g.gear.said = "" // an older answer is not about this
}

func (g *game) closeStand() {
	g.stands.pane = standPane{}
	g.settle()
}

// onStandPane gives a piece as the pane shows it.
func onStandPane(p gear.Piece) lootPiece {
	t := gear.Built()
	out := lootPiece{ID: strconv.FormatUint(uint64(p.ID), 10), Item: t.Item(p), Name: t.Plain(p)}
	if k, ok := gear.KeepsakeOf(p.Keepsake); ok {
		out.Keepsake, out.Does = true, k.Words
	}
	return out
}

// standView gives what the screen shows: what is on the stand in place of what
// is worn, and the pack.
func (g *game) standView() (v keeperLoot, ids map[string]uint32) {
	kit := g.kit()
	ids = map[string]uint32{}
	own := func(p gear.Piece) lootPiece {
		l := onStandPane(p)
		ids[l.ID] = p.ID
		return l
	}
	for slot, id := range kit.StandAt(g.stands.pane.at).On {
		if p, ok := kit.Piece(id); ok {
			l := own(p)
			v.Worn[slot] = &l
		}
	}
	for _, p := range kit.Pack() {
		v.Pack = append(v.Pack, own(p))
	}
	v.Why = g.gearWhy()
	if g.gear.saidAge < gearSaidTime {
		v.Said = g.gear.said
	}
	return v, ids
}

// showsOnStand says whether a piece can be seen on a stand.
func showsOnStand(p gear.Piece) bool {
	var seen [loot.Slots]gear.Shown
	seen[p.Slot] = gear.Shown{Tier: p.Tier, Unique: p.Unique}
	w, _ := p.WeaponType()
	if p.Slot != loot.MainHand {
		w = progress.NoWeapon
	}
	return !standLookOf(seen, w).bare()
}

// standCard puts a piece in words. Its numbers have no arrows: on a stand they
// do nothing.
func standCard(p gear.Piece, on bool) lootCard {
	v := keeperLoot{}
	l := onStandPane(p)
	c := v.card(&l)
	for i := range c.rows {
		c.rows[i].by = 0
	}
	c.instead = "In your pack"
	if on {
		c.instead = "On this stand"
	}
	if !showsOnStand(p) {
		c.perk, c.does = "Good to know", "It is safe on the stand, but you can not see it there."
	}
	return c
}

// dressStand asks the server for a change of the stand.
func (g *game) dressStand(do proto.StandDo, piece uint32) {
	g.stands.pane.piece = 0
	g.tell(proto.StandAct{Do: do, At: g.stands.pane.at, Piece: piece})
}

// drawStandPane draws the screen. It closes when its stand is gone.
func (s *scene) drawStandPane(g *game) {
	k, p := s.hud, &g.stands.pane
	if !g.isStand(p.at) {
		g.closeStand()
		return
	}
	room, closed := s.rpgFrame("ARMOUR STAND", "", "TAB Next  ·  ENTER Choose  ·  ESC Close", nil)
	if closed {
		g.closeStand()
		return
	}
	kit := g.kit()
	v, ids := g.standView()
	l := layLootWear(room)
	can := v.Why == ""

	k.Box(l.doll, fadedBy(ui.PanelRaised, 0.6), ui.Border, ui.BorderWidth)
	if t := s.standPicture.t; t.ID != 0 {
		s.picture(t, lootStanding(l.figure, float32(t.Width), float32(t.Height)), ui.White)
	}
	k.Lines(l.totals.X+4, l.totals.Y, l.totals.W-8, "Gear on a stand is for show. It gives you no strength.", ui.Small, ui.Plain, ui.TextDim)
	bare := keeperLoot{Worn: v.Worn} // no pack: no arrows for what is better
	for _, side := range lootSides {
		for _, slot := range side {
			if s.drawLootSlot(&bare, slot, l.tiles[slot], slot == p.slot) {
				p.slot, p.piece, p.page = slot, 0, 0
			}
		}
	}

	shown := uint32(0)
	if on := v.Worn[p.slot]; on != nil {
		shown = ids[on.ID]
	}
	if own, ok := kit.Piece(p.piece); ok && own.Slot == p.slot && v.packed(strconv.FormatUint(uint64(p.piece), 10)) != nil {
		shown = p.piece
	}
	if over := s.drawStandPack(g, &v, ids, l.pack); over != 0 {
		shown = over
	}

	piece, ok := kit.Piece(shown)
	on := ok && kit.OnStand(shown)
	switch {
	case ok:
		s.lootCardTop(standCard(piece, on), l.card)
	default:
		head, body := standEmpty(&v, p.slot)
		tall := 2*lootCardPad + 28 + linesTall(k, body, lootCardIn, ui.Body)
		k.Box(ui.Rect{X: l.card.X, Y: l.card.Y, W: l.card.W, H: tall}, ui.Panel, ui.Border, ui.BorderWidth)
		k.Label(l.card.X+lootCardPad, l.card.Y+lootCardPad, head, ui.Heading, ui.Strong, ui.Text)
		k.Lines(l.card.X+lootCardPad, l.card.Y+lootCardPad+28, lootCardIn, body, ui.Body, ui.Plain, ui.TextDim)
	}
	switch {
	case ok && on:
		if k.ButtonArt(l.acts[0], "Take it off", ui.Body, ui.Primary, can, 0, nil) {
			g.dressStand(proto.StandTake, shown)
		}
	case ok:
		if k.ButtonArt(l.acts[0], "Show it", ui.Body, ui.Primary, can, 0, nil) {
			g.dressStand(proto.StandShow, shown)
		}
	}
	if k.ButtonArt(l.acts[1], "Take all off", ui.Body, ui.Quiet, can && standPieces(kit.StandAt(p.at)) > 0, 0, nil) {
		g.dressStand(proto.StandClear, 0)
	}
}

// standEmpty says why a slot of the stand is empty, and what to do.
func standEmpty(v *keeperLoot, slot loot.Slot) (head, body string) {
	if m := v.handsFull(); slot == loot.OffHand && m != nil {
		return "Both hands are busy", "The " + m.name() + " needs both hands. Show a shield, and it goes back in your pack."
	}
	if len(v.packIn(slot)) > 0 {
		return "Nothing here yet", "Pick one from your pack to show it here."
	}
	return "Nothing here yet", "Your pack has nothing for here. What you wear stays on you."
}

// drawStandPack draws the pack's pieces of the slot chosen, each with Show. It
// gives the piece the pointer or the keyboard is on, or 0.
func (s *scene) drawStandPack(g *game, v *keeperLoot, ids map[string]uint32, r ui.Rect) (over uint32) {
	k, p := s.hud, &g.stands.pane
	in := s.section(r, "PACK", loot.Built().SlotList[p.slot].Name, "")
	none := keeperLoot{Pack: v.Pack} // the best first, whatever is on the stand
	all := none.packIn(p.slot)
	if len(all) == 0 {
		k.Lines(in.X, in.Y+8, in.W, "Nothing in your pack goes here yet.", ui.Body, ui.Plain, ui.TextDim)
	}
	rows, pages := lootRows(in, 1, len(all))
	p.page = min(p.page, pages-1)
	for i, it := range all[p.page*rows : min(len(all), (p.page+1)*rows)] {
		id := ids[it.ID]
		row := lootRowAt(in, 1, i)
		show := ui.Rect{X: row.X + row.W - lootWearWide - 6, Y: row.Y + (row.H-ui.MinTarget)/2, W: lootWearWide, H: ui.MinTarget}
		body := ui.Rect{X: row.X, Y: row.Y, W: show.X - 6 - row.X, H: row.H}
		used, on, ringed := k.Part(body, true)
		edge, width := ui.Border, float32(ui.BorderWidth)
		if on || p.piece == id {
			edge = ui.Gold
		}
		if p.piece == id {
			width = ui.SelectWidth
		}
		k.Box(row, ui.PanelRaised, edge, width)
		s.lootRowWords(it, body, lootNotBetter)
		if ringed {
			k.Ring(body)
		}
		if used {
			p.piece = id
		}
		pressed := k.ButtonArt(show, "Show", ui.Body, ui.Quiet, v.Why == "", 0, nil)
		showOver, showRing := k.Marked()
		if lootPreview(k.Keys(), on || showOver, ringed || showRing) {
			over = id
		}
		if pressed {
			g.dressStand(proto.StandShow, id)
		}
	}
	s.lootPager(&p.page, pages, in)
	s.lootSays(v, in)
	return over
}

// standPicture is the picture of the stand on its screen, and what it is of.
type standPicture struct {
	t  rl.Texture2D
	of standWears
}

func (a *standPicture) unload() {
	if a.t.ID != 0 {
		rl.UnloadTexture(a.t)
	}
	*a = standPicture{}
}

// prepareStand makes the picture before the frame, as prepareLoot does.
func (s *scene) prepareStand(g *game) {
	a := &s.standPicture
	if !g.stands.pane.open {
		a.unload()
		return
	}
	kit := g.kit()
	st := kit.StandAt(g.stands.pane.at)
	w := progress.NoWeapon
	if p, ok := kit.Piece(st.On[loot.MainHand]); ok {
		w, _ = p.WeaponType()
	}
	want := standLookOf(kit.Seen(st), w)
	if a.t.ID != 0 && a.of == want {
		return
	}
	a.unload()
	a.t, a.of = drawnStand(want), want
}

// drawnStand draws a stand with gear on, on nothing, cut to its shape.
func drawnStand(of standWears) rl.Texture2D {
	wood, err := figure.NewStand(figure.Look{}, true)
	if err != nil {
		glog.Printf("the stand's picture: %v", err)
		return rl.Texture2D{}
	}
	defer wood.Unload()
	wood.Sun = 1
	on := buildStand(of)
	if on != nil {
		defer on.Unload()
		on.Sun = 1
	}
	view := rl.LoadRenderTexture(lootShotW, lootShotH)
	defer rl.UnloadRenderTexture(view)
	figure.Daylight([3]float32{1, 1, 1}, [3]float32{1, 1, 1})
	rl.BeginTextureMode(view)
	rl.ClearBackground(rl.Blank)
	rl.BeginMode3D(rl.Camera3D{
		Position: rl.NewVector3(5, 2.42, 1.8), Target: rl.NewVector3(0, 1.5, 0),
		Up: rl.NewVector3(0, 1, 0), Fovy: lootShotTall, Projection: rl.CameraOrthographic,
	})
	wood.Draw()
	if on != nil {
		on.Draw()
	}
	rl.EndMode3D()
	rl.EndTextureMode()
	img := rl.LoadImageFromTexture(view.Texture)
	defer rl.UnloadImage(img)
	rl.ImageFlipVertical(img)
	rl.ImageAlphaCrop(img, 0.1)
	t := rl.LoadTextureFromImage(img)
	rl.GenTextureMipmaps(&t)
	rl.SetTextureFilter(t, rl.FilterTrilinear)
	rl.SetTextureWrap(t, rl.WrapClamp)
	return t
}
