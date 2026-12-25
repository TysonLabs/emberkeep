package main

import (
	"fmt"
	"image/color"
	"math"
	"strconv"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/cmd/internal/ui"

	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// lootArt is the pictures of the keeper's loot, each made when first wanted.
type lootArt struct {
	icons map[string]rl.Texture2D
	// keeper is the picture of the keeper in what of says.
	keeper rl.Texture2D
	of     lootKeeper
}

// lootKeeper is what a picture of the keeper depends on.
type lootKeeper struct {
	model  int
	look   figure.Look
	weapon progress.Type // the type in hand, or NoWeapon
	off    bool          // something is worn in the other hand
}

func (a *lootArt) unload() {
	for _, t := range a.icons {
		if t.ID != 0 {
			rl.UnloadTexture(t)
		}
	}
	if a.keeper.ID != 0 {
		rl.UnloadTexture(a.keeper)
	}
	*a = lootArt{}
}

// icon gives one of the kit's loot pictures by a name of the caller's.
func (a *lootArt) icon(name string, png func() []byte) rl.Texture2D {
	return a.make(name, func() rl.Texture2D {
		t := ui.LoadIcon(png())
		if t.ID != 0 {
			// They are drawn at many sizes: whole pixels at their own, and
			// even ones below it.
			rl.GenTextureMipmaps(&t)
			rl.SetTextureFilter(t, rl.FilterTrilinear)
		}
		return t
	})
}

// make gives the picture of a name, made when it is first wanted.
func (a *lootArt) make(name string, how func() rl.Texture2D) rl.Texture2D {
	t, ok := a.icons[name]
	if !ok {
		t = how()
		if a.icons == nil {
			a.icons = map[string]rl.Texture2D{}
		}
		a.icons[name] = t
	}
	return t
}

// itemIcon draws the picture of a piece the keeper has: its own, if it is one
// of a kind, or its kind's.
func (s *scene) itemIcon(p *lootPiece, r ui.Rect, tint color.RGBA) {
	it := &p.Item
	if p.Art != "" && drawQuestPainted(s.hud, p.Art, r.X, r.Y, r.W, 1, float32(tint.A)/255) {
		return
	}
	if t := s.lootArt.icons[uniqueIcon+it.Unique]; it.Unique != "" && t.ID != 0 {
		s.pictureIn(t, r, tint)
		return
	}
	if it.Tier == loot.NoTier {
		s.springIcon(it, r, tint.A)
		return
	}
	s.pieceIcon(it.Slot, it.Tier, it.Weapon, r, tint)
}

// uniqueIcon begins the name of a signature piece's picture (lootArt.icons).
const uniqueIcon = "unique/"

// prepareUniques makes the pictures of the keeper's signature weapons and
// shields from their own models, each once. A signature piece of another slot
// keeps its slot's picture.
func (s *scene) prepareUniques(m *figure.Model, v *keeperLoot) {
	do := func(p *lootPiece) {
		if p == nil || p.Item.Unique == "" || p.Item.Slot != loot.MainHand && p.Item.Slot != loot.OffHand {
			return
		}
		s.lootArt.make(uniqueIcon+p.Item.Unique, func() rl.Texture2D { return uniquePicture(m, &p.Item) })
	}
	for _, p := range v.Worn {
		do(p)
	}
	for i := range v.Pack {
		do(&v.Pack[i])
	}
}

// uniquePicture draws a signature weapon or shield alone, on nothing, cut to
// its shape: a weapon leans, so that a long one fills its square.
func uniquePicture(m *figure.Model, it *loot.Item) rl.Texture2D {
	var look figure.Look
	id := modelOfUnique(it.Unique)
	if id == "" || look.Put(it.Slot, id) != nil {
		return rl.Texture2D{}
	}
	dressed, err := figure.Dress(m, look, true)
	if err != nil {
		glog.Printf("the picture of %s: %v", it.Unique, err)
		return rl.Texture2D{}
	}
	defer figure.Unload([]figure.Model{dressed})
	item := dressed.Weapon
	up, turn := rl.NewVector3(0.7, 0.7, 0), float32(math.Pi/2)
	if it.Slot == loot.OffHand {
		item, up, turn = dressed.Shield, rl.NewVector3(0, 1, 0), 0
	}
	if item == nil {
		return rl.Texture2D{}
	}
	// Display stands an item on its foot, in the middle.
	size := [3]float64{item.Hi[0] - item.Lo[0], item.Hi[1] - item.Lo[1], item.Hi[2] - item.Lo[2]}
	across := float32(math.Sqrt(size[0]*size[0] + size[1]*size[1] + size[2]*size[2]))
	mid := rl.NewVector3(0, float32(size[1]/2), 0)
	return shot(512, 512, rl.Camera3D{
		Position: rl.NewVector3(0, mid.Y, across*2), Target: mid, Up: up, Fovy: across * 1.05, Projection: rl.CameraOrthographic,
	}, func() { (&figure.Display{Item: item, Yaw: turn, Sun: 1}).Draw() })
}

// pieceIcon draws the picture of a piece of a kind in a box.
func (s *scene) pieceIcon(slot loot.Slot, tier loot.Tier, weapon progress.Type, r ui.Rect, tint color.RGBA) {
	if slot == loot.MainHand && weapon != progress.SwordShield {
		// The game's own pictures of the weapon types.
		if t := s.icons.weapons[weapon]; t.ID != 0 {
			s.pictureIn(t, r, tint)
			return
		}
	}
	t := s.lootArt.icon(slot.ID()+"/"+tier.ID(), func() []byte { return ui.PieceIcon(slot, tier) })
	s.pictureIn(t, r, tint)
}

func (s *scene) materialIcon(id string, r ui.Rect, tint color.RGBA) {
	s.pictureIn(s.lootArt.icon("material/"+id, func() []byte { return ui.MaterialIcon(id) }), r, tint)
}

// prepareLoot makes the pictures of signature pieces, and of the keeper in what
// is worn, before the frame.
func (s *scene) prepareLoot(g *game) {
	p := &g.lootPane
	if p.view == nil || g.model < 0 || g.model >= len(models) {
		return
	}
	v := p.view()
	s.prepareUniques(&models[g.model], &v)
	if p.tab != lootWear {
		return
	}
	want := lootKeeper{model: g.model, look: v.lookOf(), weapon: progress.NoWeapon, off: v.Worn[loot.OffHand] != nil}
	if m := v.Worn[loot.MainHand]; m != nil {
		want.weapon = m.Item.Weapon
	}
	a := &s.lootArt
	if a.keeper.ID != 0 && a.of == want {
		return
	}
	if a.keeper.ID != 0 {
		rl.UnloadTexture(a.keeper)
	}
	a.keeper, a.of = keeperPicture(&models[g.model], want), want
}

// lootShot is the size of the keeper's picture, in pixels, and lootShotTall
// how many blocks of the world its height shows.
const (
	lootShotW, lootShotH = 768, 1024
	// The body is almost three blocks tall. The rest is for a high helm and
	// a long weapon: what is left over is cut off after.
	lootShotTall = 4.6
)

// keeperPicture draws a character in a look, on nothing, cut to its shape.
func keeperPicture(m *figure.Model, k lootKeeper) rl.Texture2D {
	dressed, err := figure.Dress(m, k.look, true)
	if err != nil {
		glog.Printf("the keeper's picture: %v", err)
		return rl.Texture2D{}
	}
	defer figure.Unload([]figure.Model{dressed})
	f := &figure.Figure{Model: &dressed, Sun: 1}
	switch {
	case !k.weapon.Built(): // bare hands
	case k.weapon == progress.SwordShield || dressed.Weapon != nil && dressed.Weapon.Alone:
		f.Main = dressed.Weapon
	default:
		// The tiers have a model of a sword only: another type is shown as
		// the keeper holds it in play.
		f.Main, f.Off = arms(m, k.weapon)
	}
	if k.off {
		f.Off = dressed.Shield
	}
	rest := ""
	if f.Main != nil || f.Off != nil && !k.off {
		rest = k.weapon.ID()
	}
	var still pose.Animator
	for range 30 {
		still.Advance(pose.Input{Ground: true, Ready: rest != "", Rest: pose.RestFor(rest)}, 1.0/30)
	}
	f.Pose = still.Pose()

	return shot(lootShotW, lootShotH, rl.Camera3D{
		Position: rl.NewVector3(5, 2.42, 1.8), Target: rl.NewVector3(0, 1.5, 0),
		Up: rl.NewVector3(0, 1, 0), Fovy: lootShotTall, Projection: rl.CameraOrthographic,
	}, f.Draw)
}

// shot takes a picture w by h pixels of what draw draws, on nothing, and cuts
// it to its shape.
func shot(w, h int32, from rl.Camera3D, draw func()) rl.Texture2D {
	view := rl.LoadRenderTexture(w, h)
	defer rl.UnloadRenderTexture(view)
	figure.Daylight([3]float32{1, 1, 1}, [3]float32{1, 1, 1})
	rl.BeginTextureMode(view)
	rl.ClearBackground(rl.Blank)
	rl.BeginMode3D(from)
	draw()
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

var lootTabNames = [lootTabs]string{"Gear", "Stats", "Pack", "Make", "Salvage"}

// drawLootPane draws the pane.
func (s *scene) drawLootPane(g *game) {
	k, p := s.hud, &g.lootPane
	v := p.view()
	title := [lootTabs]string{"CHARACTER", "STATS", "INVENTORY", "MAKE GEAR", "SALVAGE"}[p.tab]
	was, turned := p.tab, p.tab
	room, closed := s.rpgFrame(title, "", "TAB Next  ·  ENTER Choose  ·  ESC Close", func(x, y float32) {
		const w = 92
		for t := range lootTabs {
			r := ui.Rect{X: x - float32(lootTabs-t)*(w+8), Y: y - ui.MinTarget/2, W: w, H: ui.MinTarget}
			if s.lootChoice(r, t == p.tab, true, func(ink color.RGBA) { k.LabelIn(r, lootTabNames[t], ui.Body, ui.Strong, ink) }) {
				turned = t
			}
		}
	})
	if closed {
		g.closeRPG()
		return
	}
	switch p.tab {
	case lootWear:
		s.drawLootWear(p, &v, layLootWear(room))
	case lootStats:
		s.drawKeeperStats(g, room)
	case lootPack:
		s.drawKeeperPack(g, p, &v, room)
	case lootMake:
		s.drawLootMake(p, &v, layLootMake(room))
	case lootBreak:
		s.drawLootBreak(p, &v, layLootBreak(room))
	}
	if turned != was && p.view != nil && p.tab == was { // and nothing on the page went elsewhere
		p.turn(turned)
		g.followPane()
	}
}

// lootChoice draws a part to choose, gold when it is chosen, and reports
// whether it was used. what draws what is in it.
func (s *scene) lootChoice(r ui.Rect, chosen, can bool, what func(ink color.RGBA)) bool {
	k := s.hud
	used, over, ringed := k.Part(r, can)
	body, edge, width, ink := ui.PanelRaised, ui.Border, float32(ui.BorderWidth), ui.Text
	switch {
	case chosen:
		edge, width, ink = ui.Gold, ui.SelectWidth, ui.Gold
	case over:
		edge = ui.Gold
	}
	if !can {
		ink = ui.TextDim
	}
	k.Box(r, body, edge, width)
	what(ink)
	if ringed {
		k.Ring(r)
	}
	return used
}

// lootBadge draws a rarity's shape in its colour, on a dark ground of its own
// so that it stands out on a picture.
func lootBadge(k *ui.Kit, x, y, size float32, r loot.Rarity) {
	k.Shape(x, y, size+3, impact.LootBadge(r), ui.Panel)
	k.Shape(x, y, size, impact.LootBadge(r), impact.LootColour(r))
}

// lootTile draws a piece's picture in a square with its rarity's edge and
// shape.
func (s *scene) lootTile(p *lootPiece, r ui.Rect) {
	s.hud.Box(r, ui.Panel, impact.LootColour(p.Item.Rarity), ui.SelectWidth)
	s.itemIcon(p, r.Inset(r.W*0.1), ui.White)
	s.drawGild(r.X+4, r.Y+2, p.Gild)
	lootBadge(s.hud, r.X+r.W-9, r.Y+r.H-9, 6, p.Item.Rarity)
}

// upArrow is the arrow of the card's changes, at a middle.
func upArrow(k *ui.Kit, x, y, size float32) {
	arrow := [][2]float64{{0, 1}, {-1, -0.7}, {1, -0.7}}
	k.Shape(x, y, size+3, arrow, ui.Panel)
	k.Shape(x, y, size, arrow, ui.Better)
}

func (s *scene) drawLootWear(p *lootPane, v *keeperLoot, l lootWearLayout) {
	k := s.hud
	k.Box(l.doll, fadedBy(ui.PanelRaised, 0.6), ui.Border, ui.BorderWidth)
	if t := s.lootArt.keeper; t.ID != 0 {
		s.picture(t, lootStanding(l.figure, float32(t.Width), float32(t.Height)), ui.White)
	}
	n := v.worn().Numbers()
	k.Hair(l.totals.X+8, l.totals.Y-4, l.totals.W-16)
	for i, row := range []lootRow{{"Attack", n.Attack, 0}, {"Defense", n.Defense, 0}, {"Health", n.Health, 0}} {
		y := l.totals.Y + float32(i)*lootTotal
		k.Label(l.totals.X+8, y+(lootTotal-float32(ui.Body))/2, row.name, ui.Body, ui.Plain, ui.Text)
		words := strconv.Itoa(row.is)
		k.Label(l.totals.X+l.totals.W-8-k.Measure(words, ui.Dialog, ui.Strong), y+(lootTotal-float32(ui.Dialog))/2, words, ui.Dialog, ui.Strong, ui.Gold)
	}
	for _, side := range lootSides {
		for _, slot := range side {
			if s.drawLootSlot(v, slot, l.tiles[slot], slot == p.slot) {
				p.pick(slot)
			}
		}
	}

	shown := v.Worn[p.slot]
	if own := v.packed(p.piece); own != nil && own.Item.Slot == p.slot {
		shown = own
	}
	if over := s.drawLootPack(p, v, l.pack); over != nil {
		shown = over
	}
	s.drawLootPicked(p, v, shown, l)
}

// drawLootSlot draws one of the ten slots and its name, and says whether it
// was pressed.
func (s *scene) drawLootSlot(v *keeperLoot, slot loot.Slot, r ui.Rect, chosen bool) bool {
	k := s.hud
	whole := ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H + lootNameTall}
	used, over, ringed := k.Part(whole, true)
	piece := v.Worn[slot]
	switch full := v.handsFull(); {
	case piece != nil:
		s.lootTile(piece, r)
	case slot == loot.OffHand && full != nil:
		// The weapon for both hands is here too.
		dashed(k, r, ui.Border)
		s.itemIcon(full, r.Inset(r.W*0.1), fadedBy(ui.White, 0.25))
		k.LabelIn(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H/2 + 2}, "Both", ui.Small, ui.Strong, ui.Text)
		k.LabelIn(ui.Rect{X: r.X, Y: r.Y + r.H/2 - 4, W: r.W, H: r.H / 2}, "hands", ui.Small, ui.Strong, ui.Text)
	default:
		dashed(k, r, ui.Border)
		s.pieceIcon(slot, loot.AshenObsidian, progress.SwordShield, r.Inset(r.W*0.16), color.RGBA{0x90, 0x98, 0xA8, 0x40})
	}
	if v.betterIn(slot) {
		upArrow(k, r.X+r.W-10, r.Y+10, 7)
	}
	if chosen {
		k.Box(r.Inset(-3), color.RGBA{}, ui.Gold, ui.SelectWidth)
	}
	ink := ui.TextDim
	if chosen || over {
		ink = ui.Gold
	}
	name := loot.Built().SlotList[slot].Name
	k.Label(r.X+(r.W-k.Measure(name, ui.Small, ui.Strong))/2, r.Y+r.H+3, name, ui.Small, ui.Strong, ink)
	if ringed {
		k.Ring(whole)
	}
	return used
}

// drawLootPack draws the pack's pieces of the slot chosen, each with Wear. It
// gives the piece the pointer or the keyboard is on.
func (s *scene) drawLootPack(p *lootPane, v *keeperLoot, r ui.Rect) (over *lootPiece) {
	k := s.hud
	in := s.section(r, "PACK", loot.Built().SlotList[p.slot].Name, "")
	all := v.packIn(p.slot)
	if len(all) == 0 {
		k.Lines(in.X, in.Y+8, in.W, "Nothing in your pack goes here yet.", ui.Body, ui.Plain, ui.TextDim)
	}
	rows, pages := lootRows(in, 1, len(all))
	p.page = min(p.page, pages-1)
	for i, it := range all[p.page*rows : min(len(all), (p.page+1)*rows)] {
		used, on := s.lootPackLine(p, v, it, lootRowAt(in, 1, i))
		if used {
			p.piece = it.ID
		}
		if on {
			over = it
		}
	}
	s.lootPager(&p.page, pages, in)
	s.lootSays(v, in)
	return over
}

// lootPackLine draws a piece of the pack with Wear. It says whether the piece
// was pressed, and whether the pointer or the keyboard is on it.
func (s *scene) lootPackLine(p *lootPane, v *keeperLoot, it *lootPiece, row ui.Rect) (used, shown bool) {
	k, worn := s.hud, v.worn()
	wear := ui.Rect{X: row.X + row.W - lootWearWide - 6, Y: row.Y + (row.H-ui.MinTarget)/2, W: lootWearWide, H: ui.MinTarget}
	body := ui.Rect{X: row.X, Y: row.Y, W: wear.X - 6 - row.X, H: row.H}
	gain := gainOf(worn.Change(it.Item))
	used, on, ringed := k.Part(body, true)
	edge, width := ui.Border, float32(ui.BorderWidth)
	if on || p.piece == it.ID {
		edge = ui.Gold
	}
	if p.piece == it.ID {
		width = ui.SelectWidth
	}
	k.Box(row, ui.PanelRaised, edge, width)
	s.lootRowWords(it, body, gain)
	if ringed {
		k.Ring(body)
	}
	kind := ui.Quiet
	if gain == lootBetter {
		kind = ui.Primary
	}
	pressed := k.ButtonArt(wear, "Wear", ui.Body, kind, v.Why == "" && v.Equip != nil, 0, nil)
	wearOver, wearRing := k.Marked()
	shown = lootPreview(k.Keys(), on || wearOver, ringed || wearRing)
	if pressed {
		p.piece = ""
		v.Equip(it.ID)
	}
	return used, shown
}

// lootRowWords draws a piece in a list: its picture, its name, and an arrow
// and a word if it is better than what is worn.
func (s *scene) lootRowWords(it *lootPiece, r ui.Rect, gain lootGain) {
	k := s.hud
	tile := ui.Rect{X: r.X + 8, Y: r.Y + (r.H-44)/2, W: 44, H: 44}
	s.lootTile(it, tile)
	x := tile.X + tile.W + 8
	wide := r.X + r.W - x - 2
	lines := ui.Wrap(it.name(), wide, func(t string) float32 { return k.Measure(t, ui.Small, ui.Strong) })
	if len(lines) > 2 {
		lines = append(lines[:1], fitIn(k, lines[1]+" "+lines[2], ui.Small, ui.Strong, wide))
	}
	tall := float32(len(lines)) * 16
	if gain == lootBetter {
		tall += 17
	}
	y := r.Y + (r.H-tall)/2
	for _, line := range lines {
		k.Label(x, y, line, ui.Small, ui.Strong, ui.Text)
		y += 16
	}
	if gain == lootBetter {
		upArrow(k, x+5, y+9, 5)
		k.Label(x+16, y+2, "Better", ui.Small, ui.Strong, ui.Better)
	}
}

// lootPager draws a list's pages, if there is more than one.
func (s *scene) lootPager(page *int, pages int, in ui.Rect) {
	if pages < 2 {
		return
	}
	k, r := s.hud, lootPagerAt(in)
	words := fmt.Sprintf("%d of %d", *page+1, pages)
	k.LabelIn(r, words, ui.Small, ui.Strong, ui.Text)
	to := *page
	if k.ButtonArt(ui.Rect{X: r.X, Y: r.Y, W: 56, H: r.H}, "‹", ui.Heading, ui.Quiet, *page > 0, 0, nil) {
		to--
	}
	if k.ButtonArt(ui.Rect{X: r.X + r.W - 56, Y: r.Y, W: 56, H: r.H}, "›", ui.Heading, ui.Quiet, *page < pages-1, 0, nil) {
		to++
	}
	*page = to
}

// lootSays writes the words under a list: why nothing can be changed, or the
// last answer.
func (s *scene) lootSays(v *keeperLoot, in ui.Rect) {
	words, ink := v.Said, ui.Text
	if v.Why != "" {
		words, ink = v.Why, ui.Gold
	}
	if words != "" {
		s.hud.Label(in.X, in.Y+in.H-14, fitIn(s.hud, words, ui.Small, ui.Strong, in.W), ui.Small, ui.Strong, ink)
	}
}

// drawLootPicked draws the card of the piece shown, or what an empty slot is
// for, and what can be done with it.
func (s *scene) drawLootPicked(p *lootPane, v *keeperLoot, it *lootPiece, l lootWearLayout) {
	k := s.hud
	if it == nil {
		head, body := v.emptyWords(p.slot)
		const inner = lootCardIn
		tall := 2*lootCardPad + 28 + linesTall(k, body, inner, ui.Body)
		k.Box(ui.Rect{X: l.card.X, Y: l.card.Y, W: l.card.W, H: tall}, ui.Panel, ui.Border, ui.BorderWidth)
		k.Label(l.card.X+lootCardPad, l.card.Y+lootCardPad, head, ui.Heading, ui.Strong, ui.Text)
		k.Lines(l.card.X+lootCardPad, l.card.Y+lootCardPad+28, inner, body, ui.Body, ui.Plain, ui.TextDim)
		return
	}
	s.lootCardTop(v.card(it), l.card)
	worn := v.wears(it.ID)
	if worn && v.TakeOff != nil && k.ButtonArt(l.acts[0], "Take off", ui.Body, ui.Quiet, v.Why == "", 0, nil) {
		v.TakeOff(it.ID)
	}
	if !worn && k.ButtonArt(l.acts[0], "Wear", ui.Body, ui.Primary, v.Why == "" && v.Equip != nil, 0, nil) {
		p.piece = ""
		v.Equip(it.ID)
	}
	if v.Stand != nil && k.ButtonArt(l.acts[1], "Show it", ui.Body, ui.Quiet, v.Why == "", 24, func(box ui.Rect, ink color.RGBA) {
		s.pictureIn(s.lootArt.icon("stand", ui.StandIcon), box, ui.White)
	}) {
		v.Stand(it.ID)
	}
}

// lootCardTop draws a piece's card at the top of a column.
func (s *scene) lootCardTop(c lootCard, at ui.Rect) {
	at.H = c.tall(s.hud)
	c.draw(s.hud, at)
}

func (s *scene) drawLootMake(p *lootPane, v *keeperLoot, l lootMakeLayout) {
	k, all := s.hud, loot.Built()
	s.section(l.tiers, "1. CHOOSE A SET", "", "You have")
	for i, t := range all.TierList {
		r, tier := l.tier[i], loot.Tier(i+1)
		if s.lootChoice(r, tier == p.tier, true, func(ink color.RGBA) {
			s.materialIcon(t.Material.ID, ui.Rect{X: r.X + 8, Y: r.Y + (r.H-36)/2, W: 36, H: 36}, ui.White)
			have := strconv.Itoa(v.Materials[t.Material.ID])
			w := k.Measure(have, ui.Heading, ui.Strong)
			x := r.X + 52
			k.Label(x, r.Y+r.H/2-18, fitIn(k, t.Name, ui.Body, ui.Strong, r.X+r.W-w-20-x), ui.Body, ui.Strong, ink)
			k.Label(x, r.Y+r.H/2+3, fitIn(k, foundIn(t), ui.Small, ui.Plain, r.X+r.W-w-20-x), ui.Small, ui.Plain, ui.TextDim)
			k.Label(r.X+r.W-12-w, r.Y+(r.H-float32(ui.Heading))/2, have, ui.Heading, ui.Strong, ui.Text)
		}) {
			p.tier = tier
		}
	}
	s.section(l.slots, "2. CHOOSE A PIECE", "", "")
	weapons := v.weapons()
	for slot := range loot.Slots {
		r := l.slot[slot]
		if s.lootChoice(r, slot == p.makes, slot != loot.MainHand || len(weapons) > 0, func(ink color.RGBA) {
			tint := ui.White
			s.pieceIcon(slot, p.tier, progress.SwordShield, ui.Rect{X: r.X + 4, Y: r.Y + (r.H-32)/2, W: 32, H: 32}, tint)
			k.Label(r.X+40, r.Y+(r.H-float32(ui.Small))/2, fitIn(k, all.SlotList[slot].Name, ui.Small, ui.Strong, r.W-42), ui.Small, ui.Strong, ink)
		}) {
			p.makes = slot
			if slot == loot.MainHand {
				p.nextWeapon(v, 0) // one that can be made
			}
		}
	}
	if p.makes == loot.MainHand {
		s.drawLootWeapon(p, v, l.weapon)
	}
	m, known := v.making(p.makes, p.tier, p.madeWith())
	if !known {
		return
	}
	made := lootPiece{Item: m.item}
	s.lootCardTop(v.card(&made), l.card)
	s.drawLootCost(v, m, l.cost)
	if k.Button(l.button, "Make it", ui.Primary, m.ok) {
		p.make(v)
	}
}

// drawLootWeapon draws which weapon is to be made, with the ones before and
// after it.
func (s *scene) drawLootWeapon(p *lootPane, v *keeperLoot, r ui.Rect) {
	k := s.hud
	k.Label(r.X, r.Y-20, "Which weapon?", ui.Small, ui.Strong, ui.TextDim)
	if k.ButtonArt(ui.Rect{X: r.X, Y: r.Y, W: ui.MinTarget, H: r.H}, "‹", ui.Heading, ui.Quiet, true, 0, nil) {
		p.nextWeapon(v, -1)
	}
	if k.ButtonArt(ui.Rect{X: r.X + r.W - ui.MinTarget, Y: r.Y, W: ui.MinTarget, H: r.H}, "›", ui.Heading, ui.Quiet, true, 0, nil) {
		p.nextWeapon(v, 1)
	}
	mid := ui.Rect{X: r.X + ui.MinTarget, Y: r.Y, W: r.W - 2*ui.MinTarget, H: r.H}
	w := loot.Built().Weapons[p.weapon]
	if !w.TwoHanded {
		k.LabelIn(mid, w.Noun, ui.Body, ui.Strong, ui.Text)
		return
	}
	k.LabelIn(ui.Rect{X: mid.X, Y: mid.Y + 2, W: mid.W, H: 22}, w.Noun, ui.Body, ui.Strong, ui.Text)
	k.LabelIn(ui.Rect{X: mid.X, Y: mid.Y + 24, W: mid.W, H: 18}, "Two hands", ui.Small, ui.Plain, ui.TextDim)
}

// drawLootCost draws what a piece takes and what the keeper has of it.
func (s *scene) drawLootCost(v *keeperLoot, m lootMaking, r ui.Rect) {
	k := s.hud
	k.Box(r, ui.Panel, ui.Border, ui.BorderWidth)
	s.materialIcon(m.stuff.ID, ui.Rect{X: r.X + 12, Y: r.Y + 10, W: 40, H: 40}, ui.White)
	x := r.X + 64
	k.Label(x, r.Y+12, fitIn(k, fmt.Sprintf("Takes %d %s", m.take, m.stuff.Name), ui.Body, ui.Strong, r.W-76), ui.Body, ui.Strong, ui.Text)
	k.Label(x, r.Y+34, fmt.Sprintf("You have %d", m.have), ui.Small, ui.Plain, ui.TextDim)
	share := float32(1)
	if m.take > 0 {
		share = min(1, float32(m.have)/float32(m.take))
	}
	k.Bar(ui.Rect{X: r.X + 12, Y: r.Y + 58, W: r.W - 24, H: 8}, share, ui.Gold)
	words := v.Why
	switch {
	case words != "":
	case m.have < m.take:
		t, _ := loot.Built().Tier(m.item.Tier)
		words = fmt.Sprintf("Find %d more: %s", m.take-m.have, foundIn(t))
	case v.Said != "":
		words = v.Said
	default:
		words = "You have enough!"
	}
	k.Label(r.X+12, r.Y+74, fitIn(k, words, ui.Small, ui.Strong, r.W-24), ui.Small, ui.Strong, ui.Text)
}

func (s *scene) drawLootBreak(p *lootPane, v *keeperLoot, l lootBreakLayout) {
	k := s.hud
	in := s.section(l.list, "PACK", "Turn pieces you do not need into stuff to make new ones", "")
	all := v.breakable()
	if len(all) == 0 {
		k.Lines(in.X, in.Y+8, in.W, "Nothing to salvage. What you wear and your keepsakes stay safe.", ui.Body, ui.Plain, ui.TextDim)
	}
	rows, pages := lootRows(in, l.cols, len(all))
	per, worn := rows*l.cols, v.worn()
	p.breakAt = p.salvagePage(all, per, pages)
	for i, it := range all[p.breakAt*per : min(len(all), (p.breakAt+1)*per)] {
		r := lootRowAt(in, l.cols, i)
		if s.lootChoice(r, it.ID == p.broken, true, func(color.RGBA) { s.lootRowWords(it, r, gainOf(worn.Change(it.Item))) }) {
			p.broken, p.asking = it.ID, false
		}
	}
	page := p.breakAt
	s.lootPager(&page, pages, in)
	if page != p.breakAt {
		p.changeSalvagePage(page)
	}
	s.lootSays(v, in)
	it := v.packed(p.broken)
	got, ok := v.gives(it)
	if !ok {
		p.asking = false
		if len(all) > 0 {
			k.Box(ui.Rect{X: l.card.X, Y: l.card.Y, W: l.card.W, H: 92}, ui.Panel, ui.Border, ui.BorderWidth)
			k.Lines(l.card.X+lootCardPad, l.card.Y+lootCardPad, lootCardIn, "Choose a piece to see what it gives.", ui.Body, ui.Plain, ui.TextDim)
		}
		return
	}
	s.lootCardTop(v.card(it), l.card)
	f := l.foot
	act := ui.Rect{X: f.X, Y: f.Y + f.H - 48, W: f.W, H: 48}
	if p.asking {
		k.Lines(f.X, f.Y+2, f.W, fmt.Sprintf("Break this %s piece? You can not get it back.", it.Item.Rarity.Name()), ui.Small, ui.Strong, ui.Text)
		w := (f.W - 8) / 2
		if k.ButtonArt(ui.Rect{X: act.X, Y: act.Y, W: w, H: act.H}, "No, keep it", ui.Body, ui.Quiet, true, 0, nil) {
			p.asking = false
		}
		if k.ButtonArt(ui.Rect{X: act.X + w + 8, Y: act.Y, W: w, H: act.H}, "Yes, break it", ui.Body, ui.Destructive, v.Why == "", 0, nil) {
			p.salvage(v, true)
		}
		return
	}
	switch {
	case got.Fragments > 0:
		s.drawLootIcon(toastFragment, f.X+4, f.Y+6, 28, 1)
	case got.Essence > 0:
		s.drawLootIcon(toastEssence, f.X+4, f.Y+6, 28, 1)
	default:
		s.materialIcon(got.Material, ui.Rect{X: f.X, Y: f.Y + 2, W: 36, H: 36}, ui.White)
	}
	k.Label(f.X+46, f.Y+12, fitIn(k, "Gives "+got.words(), ui.Body, ui.Strong, f.W-46), ui.Body, ui.Strong, ui.Text)
	if k.ButtonArt(act, "Salvage", ui.Heading, ui.Destructive, v.Why == "", 24, func(box ui.Rect, _ color.RGBA) {
		s.pictureIn(s.lootArt.icon("salvage", ui.SalvageIcon), box, ui.White)
	}) {
		p.salvage(v, false)
	}
}
