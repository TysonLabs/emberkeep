package main

import (
	"fmt"
	"image/color"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Season 1 gear on screen (#323): what the server last told of the
// keeper's gear, the words that answer a gear request, and the loot
// toasts. The panes are keeperloot.go (Character and Inventory) and hearth.go
// (the Hearth). Words are HearthKeeper's copy on #323. See "Character,
// Inventory and Talents & Abilities", "Hearth" and "Loot toasts" in
// docs/ui.md.

const (
	toastTime     = 4.0  // seconds a loot toast shows: time to read its hint (#338)
	toastFade     = 0.4  // seconds it fades out at the end
	toastsShown   = 5    // the most toasts shown at once; the rest wait
	toastTall     = 40   // a toast's height
	toastHint     = 18   // more height for its hint line (#338)
	bigToastTime  = 3.5  // seconds the banner of an Epic piece shows
	gearSaidTime  = 2.5  // seconds a Hearth or Inventory answer shows
	fragmentsWide = 10.0 // fragment icons in the Forge tab's row
)

// gearTold is the keeper's gear as the server last told it, and the
// words of the last answer to a request, with how long they have shown.
type gearTold struct {
	last    proto.Gear
	said    string
	saidAge float64
	// toasts are the loot toasts waiting or showing: the first
	// toastsShown show. big is the banner of an Epic or Legendary piece, "" for none.
	toasts []toast
	fit    int     // how many had room when they were drawn last; 0 before that
	under  float32 // where they ended when they were drawn last
	big    string
	bigAge float64
}

// toastKind is what a toast shows: its icon.
type toastKind int

const (
	toastPiece toastKind = iota
	toastEssence
	toastMaterial
	toastFragment
	toastEmber
)

// toast is one line of loot found.
type toast struct {
	kind toastKind
	// words are the toast's words; a piece's are drawn with its quality
	// word in its colour (piece).
	words string
	piece gear.Piece
	// hint is the line under the words: where the loot went (#338).
	hint string
	age  float64
}

// The toasts' hints (#338).
const (
	gearHint     = "Press I for Inventory to wear it"
	materialHint = "Press I for Inventory · Craft at the Hearth"
	zoneHint     = "Press P for Character · Make gear with it" // a zone's material (#604)
)

// tall is the toast's height.
func (t toast) tall() float32 {
	if t.hint != "" {
		return toastTall + toastHint
	}
	return toastTall
}

// kit gives the keeper's gear as last told.
func (g *game) kit() gear.Kit { return g.gear.last.Kit }

// learnGear takes the server's Gear: the kit, and the words that answer
// the request it answers, if any.
func (g *game) learnGear(e proto.Gear) {
	old := g.gear.last.Kit
	g.gear.last = e
	if e.Act == proto.ActEquip && e.Refused == proto.Kept && g.lootPane.piece == fmt.Sprint(e.Piece) {
		g.lootPane.piece = ""
	}
	if e.Act == proto.ActNone {
		return
	}
	// Every request answer is terminal for the words of the request before
	// it. Some kept requests (Equip) deliberately have no success words.
	g.gear.said, g.gear.saidAge = gearSaid(gear.Built(), old, e), 0
	g.guide.hearth.ask = false
	if e.Act == proto.ActHearth && e.Refused == proto.Kept {
		g.guide.hearth.season = true // #325: Season 1 complete!
	}
}

// gearSaid gives the words that answer a gear request: what was made or
// gained, or why it was not kept. old is the kit before.
func gearSaid(t *gear.Tuning, old gear.Kit, e proto.Gear) string {
	switch e.Refused {
	case proto.NotFighting:
		return "Not while fighting!"
	case proto.NotDungeon:
		return "Not inside a dungeon!"
	case proto.PackFull:
		return "Your backpack is full!"
	case proto.StandsFull:
		return fmt.Sprintf("Only %d stands can hold gear.", gear.MaxStands)
	case proto.NotAgain:
		return "Your hearth already burns bright!"
	case proto.NotEnough:
		if e.Act == proto.ActHearth {
			return "Bring the Spring Ember home first!"
		}
		if e.Act == proto.ActForge {
			return needFragments(t, e.Kit.Fragments)
		}
		return "Not enough yet."
	case proto.NotThat:
		return "That piece can't be changed."
	}
	p, _ := e.Kit.Piece(e.Piece)
	switch e.Act {
	case proto.ActCraft, proto.ActUpgrade:
		return "Made! " + t.Name(p)
	case proto.ActForge:
		return "Forged! " + t.Name(p)
	case proto.ActGild:
		if p.Gild >= gear.MaxGild {
			return fmt.Sprintf("Fully gilded! +%d", p.Gild)
		}
		return fmt.Sprintf("Gilded! +%d", p.Gild)
	case proto.ActStand:
		return standSaid(old, e.Kit)
	case proto.ActHearth:
		return "Your hearth burns brighter!"
	case proto.ActTakeOff:
		return "It is in your backpack now."
	case proto.ActBreakDown:
		if n := e.Kit.Fragments - old.Fragments; n > 0 {
			return fragments(n)
		}
		for _, id := range materialIDs(t) {
			if n := e.Kit.Materials[id] - old.Materials[id]; n > 0 {
				return fmt.Sprintf("+%d %s", n, t.MaterialName(id))
			}
		}
		return fmt.Sprintf("+%d Ember Essence", e.Kit.Essence-old.Essence)
	}
	return ""
}

// needFragments gives "Need 4 more fragments", or "" when there are
// enough.
func needFragments(t *gear.Tuning, have int) string {
	switch n := t.ForgeFragments - have; {
	case n <= 0:
		return ""
	case n == 1:
		return "Need 1 more fragment"
	default:
		return fmt.Sprintf("Need %d more fragments", n)
	}
}

// fragments gives "+1 Fragment" or "+3 Fragments".
func fragments(n int) string {
	if n == 1 {
		return "+1 Fragment"
	}
	return fmt.Sprintf("+%d Fragments", n)
}

// learnFound takes the server's Found: a toast for each thing found, and
// the banner for an Epic or Legendary piece.
func (g *game) learnFound(e proto.Found) {
	ts, big := toastsFor(gear.Built(), e.Found)
	g.gear.toasts = append(g.gear.toasts, ts...)
	if len(e.Found.Pieces) > 0 && g.rpg.open != rpgInventory {
		g.gearNew = true // the Inventory button's gold dot (#337)
	}
	if big != "" {
		g.gear.big, g.gear.bigAge = big, 0
	}
}

// toastsFor gives the toasts of what a win gave, in the copy's words, and
// the banner's words for an Epic or Legendary piece.
func toastsFor(t *gear.Tuning, f gear.Found) (out []toast, big string) {
	for _, p := range f.Pieces {
		if p.Rarity >= loot.Epic {
			big = p.Rarity.Name() + "! " + t.Plain(p)
			continue
		}
		out = append(out, toast{kind: toastPiece, words: "Found! ", piece: p, hint: gearHint})
	}
	if f.Essence > 0 {
		out = append(out, toast{kind: toastEssence, words: fmt.Sprintf("+%d Ember Essence", f.Essence), hint: materialHint})
	}
	for _, id := range materialIDs(t) { // in the data's order, not the map's
		if n := f.Materials[id]; n > 0 {
			hint := materialHint
			if t.Material(id) < 0 {
				hint = zoneHint
			}
			out = append(out, toast{kind: toastMaterial, words: fmt.Sprintf("+%d %s", n, t.MaterialName(id)), hint: hint})
		}
	}
	if f.Fragments > 0 {
		out = append(out, toast{kind: toastFragment, words: fragments(f.Fragments), hint: materialHint})
	}
	if f.Embers > 0 {
		out = append(out, toast{kind: toastEmber, words: fmt.Sprintf("+%d Spring Ember", f.Embers)})
	}
	return out, big
}

// pass lets dt seconds pass for the toasts showing and the last answer.
func (gt *gearTold) pass(dt float64) {
	if gt.said != "" {
		if gt.saidAge += dt; gt.saidAge >= gearSaidTime {
			gt.said = ""
		}
	}
	n, most := 0, toastsShown
	if gt.fit > 0 {
		most = gt.fit
	}
	keep := gt.toasts[:0]
	for _, t := range gt.toasts {
		if n < most {
			t.age += dt
		}
		n++
		if t.age < toastTime {
			keep = append(keep, t)
		}
	}
	gt.toasts = keep
	if gt.big != "" {
		if gt.bigAge += dt; gt.bigAge >= bigToastTime {
			gt.big = ""
		}
	}
}

// qualityInk is the colour of a rarity (#604). It is never shown alone: the
// rarity's word is always beside it.
func qualityInk(r loot.Rarity) color.RGBA { return impact.LootColour(r) }

// drawNamed draws words, then a piece's rarity's word in its colour, then
// the rest of its name, from x, y; it gives the width.
func (s *scene) drawNamed(x, y float32, words string, t *gear.Tuning, p gear.Piece, size ui.Size, face ui.Face) float32 {
	k := s.hud
	q := p.Rarity.Name()
	rest := " " + t.Plain(p)
	k.Label(x, y, words, size, face, ui.Text)
	w := k.Measure(words, size, face)
	k.Label(x+w, y, q, size, face, qualityInk(p.Rarity))
	w += k.Measure(q, size, face)
	k.Label(x+w, y, rest, size, face, ui.Text)
	return w + k.Measure(rest, size, face)
}

// namedWidth gives the width drawNamed takes.
func (s *scene) namedWidth(words string, t *gear.Tuning, p gear.Piece, size ui.Size, face ui.Face) float32 {
	return s.hud.Measure(words+p.Rarity.Name()+" "+t.Plain(p), size, face)
}

// drawToasts draws the loot toasts at the right, under the quest tracker and
// the bounties, and
// the banner at the top middle.
func (s *scene) drawToasts(g *game, still bool) {
	k, gt := s.hud, &g.gear
	t := gear.Built()
	y := max(g.columnUnder(k), g.keepLoot.foot)
	g.keepLoot.foot = 0 // until they are drawn again
	gt.fit = 0
	for i, ts := range gt.toasts {
		if i >= toastsShown || i > 0 && y+ts.tall() > k.H()-questTrackFoot {
			break // the rest wait
		}
		gt.fit = i + 1
		alpha := 1.0
		if !still {
			alpha = math.Min(1, (toastTime-ts.age)/toastFade)
		}
		words := ts.words
		w := k.Measure(words, ui.Body, ui.Strong)
		if ts.kind == toastPiece {
			w = s.namedWidth(words, t, ts.piece, ui.Body, ui.Strong)
		}
		if ts.hint != "" {
			w = max(w, k.Measure(ts.hint, ui.Small, ui.Strong))
		}
		wide := 16 + 24 + 12 + w + 16
		r := ui.Rect{X: k.W() - hudMargin - wide, Y: y, W: wide, H: ts.tall()}
		y += ts.tall() + 8
		body, edge := ui.Panel, ui.Border
		if ts.kind == toastPiece {
			edge = qualityInk(ts.piece.Rarity)
		}
		body.A, edge.A = uint8(float64(body.A)*alpha), uint8(255*alpha)
		k.Box(r, body, edge, ui.BorderWidth)
		s.drawLootIcon(ts.kind, r.X+16, r.Y+8, 24, alpha)
		wy := r.Y + (toastTall-float32(ui.Body))/2 - 1
		if ts.kind == toastPiece {
			s.drawNamed(r.X+52, wy, words, t, ts.piece, ui.Body, ui.Strong)
		} else {
			ink := ui.Text
			ink.A = uint8(255 * alpha)
			k.Label(r.X+52, wy, words, ui.Body, ui.Strong, ink)
		}
		if ts.hint != "" {
			ink := ui.Cream
			ink.A = uint8(255 * alpha)
			k.Label(r.X+52, r.Y+toastTall-6, ts.hint, ui.Small, ui.Strong, ink)
		}
	}
	gt.under = y
	if gt.big == "" {
		return
	}
	alpha := 1.0
	if !still {
		alpha = math.Min(1, math.Min(gt.bigAge, bigToastTime-gt.bigAge)/levelBannerFade)
	}
	icon := float32(32)
	wide := 48 + icon + 12 + k.Measure(gt.big, ui.Title, ui.Strong)
	r := ui.Rect{X: (k.W() - wide) / 2, Y: levelBannerTop + levelBannerTall + 80, W: wide, H: levelBannerTall + 8}
	body, edge, ink := ui.PanelActive, ui.Gold, ui.Gold
	body.A, edge.A, ink.A = uint8(255*alpha), uint8(255*alpha), uint8(255*alpha)
	k.Box(r, body, edge, ui.BorderWidth)
	drawSparkle(k.Scale(), r.X+24, r.Y+(r.H-icon)/2, icon, ink)
	k.Label(r.X+24+icon+12, r.Y+(r.H-float32(ui.Title))/2, gt.big, ui.Title, ui.Strong, ink)
}

// drawLootIcon draws a toast's picture, side across, at x, y.
func (s *scene) drawLootIcon(kind toastKind, x, y, side float32, alpha float64) {
	k := s.hud
	gold, cream := ui.Gold, ui.Cream
	gold.A, cream.A = uint8(255*alpha), uint8(255*alpha)
	switch kind {
	case toastPiece:
		drawSparkle(k.Scale(), x, y, side, gold)
	case toastEssence:
		drawEssence(k.Scale(), x, y, side, gold)
	case toastMaterial:
		drawMaterial(k.Scale(), x, y, side, cream)
	case toastFragment:
		drawFragment(k.Scale(), x, y, side, gold)
	case toastEmber:
		drawSpringEmber(k.Scale(), x, y, side, alpha) // #325
	case toastSecret, toastKey:
		drawLootSecretIcon(kind, k.Scale(), x, y, side, alpha) // #444
	case toastChest, toastBounty:
		drawKeepLootIcon(kind, k.Scale(), x, y, side, alpha) // #451
	}
}

// drawEssence draws a drop of ember essence: a round flame, in design
// units.
func drawEssence(scale, x, y, d float32, c color.RGBA) {
	cx := (x + d/2) * scale
	rl.DrawCircleV(rl.NewVector2(cx, (y+d*0.64)*scale), d*0.3*scale, c)
	a, b, tip := rl.NewVector2((x+d*0.2)*scale, (y+d*0.6)*scale), rl.NewVector2((x+d*0.8)*scale, (y+d*0.6)*scale), rl.NewVector2(cx, (y+d*0.04)*scale)
	rl.DrawTriangle(tip, a, b, c)
	rl.DrawTriangle(tip, b, a, c)
	core := ui.Panel
	core.A = c.A
	rl.DrawCircleV(rl.NewVector2(cx, (y+d*0.68)*scale), d*0.11*scale, core)
}

// drawFragment draws a fragment: a shard, a tall diamond, in design
// units. Hollow, it is a fragment still to collect.
func drawFragment(scale, x, y, d float32, c color.RGBA) {
	p := func(fx, fy float32) rl.Vector2 { return rl.NewVector2((x+fx*d)*scale, (y+fy*d)*scale) }
	top, right, bottom, left := p(0.5, 0), p(0.82, 0.45), p(0.5, 1), p(0.18, 0.45)
	rl.DrawTriangle(top, left, right, c)
	rl.DrawTriangle(top, right, left, c)
	rl.DrawTriangle(bottom, right, left, c)
	rl.DrawTriangle(bottom, left, right, c)
}

// drawFragmentHole draws a fragment's outline: one still to collect.
func drawFragmentHole(scale, x, y, d float32, c color.RGBA) {
	p := func(fx, fy float32) rl.Vector2 { return rl.NewVector2((x+fx*d)*scale, (y+fy*d)*scale) }
	pts := []rl.Vector2{p(0.5, 0), p(0.82, 0.45), p(0.5, 1), p(0.18, 0.45), p(0.5, 0)}
	for i := 0; i+1 < len(pts); i++ {
		rl.DrawLineEx(pts[i], pts[i+1], 1.5*scale, c)
	}
}

// drawMaterial draws a material: a bundle of fibre, in design units.
func drawMaterial(scale, x, y, d float32, c color.RGBA) {
	for i := range 3 {
		fx := 0.3 + 0.2*float32(i)
		rl.DrawLineEx(rl.NewVector2((x+fx*d)*scale, (y+0.1*d)*scale), rl.NewVector2((x+(fx-0.1)*d)*scale, (y+0.9*d)*scale), d*0.12*scale, c)
	}
	band := ui.Gold
	band.A = c.A
	rl.DrawRectangleRec(rl.NewRectangle((x+0.15*d)*scale, (y+0.46*d)*scale, 0.7*d*scale, 0.12*d*scale), band)
}

// drawSlotIcon draws the picture of a slot inside r: a weapon, a hood, a
// vest, trousers, boots, gloves, a cape, an amulet, a ring and a shield.
func (s *scene) drawSlotIcon(slot loot.Slot, r ui.Rect, piece gear.Piece, c color.RGBA) {
	k := s.hud
	if piece.Keepsake != "" && drawQuestPainted(k, piece.Keepsake, r.X-2, r.Y-2, r.W+4, 1, 1) {
		return // a keepsake has a picture of its own (#466)
	}
	sc := k.Scale()
	p := func(fx, fy float32) rl.Vector2 { return rl.NewVector2((r.X+fx*r.W)*sc, (r.Y+fy*r.H)*sc) }
	box := func(fx, fy, fw, fh float32) {
		rl.DrawRectangleRounded(rl.NewRectangle((r.X+fx*r.W)*sc, (r.Y+fy*r.H)*sc, fw*r.W*sc, fh*r.H*sc), 0.35, 6, c)
	}
	switch slot {
	case loot.MainHand:
		f, _ := piece.WeaponType()
		drawWeaponIcon(k, r.X+r.W*0.15, r.Y+r.H*0.15, r.W*0.7, f, c)
	case loot.Helm:
		rl.DrawCircleV(p(0.5, 0.55), 0.3*r.W*sc, c)
		rl.DrawTriangle(p(0.5, 0.12), p(0.2, 0.5), p(0.8, 0.5), c)
		face := ui.PanelRaised
		rl.DrawCircleV(p(0.5, 0.62), 0.15*r.W*sc, face)
	case loot.Chest:
		rl.DrawTriangle(p(0.25, 0.2), p(0.2, 0.85), p(0.8, 0.85), c)
		rl.DrawTriangle(p(0.25, 0.2), p(0.8, 0.85), p(0.75, 0.2), c)
		rl.DrawTriangle(p(0.4, 0.2), p(0.5, 0.38), p(0.6, 0.2), ui.PanelRaised)
	case loot.Gloves:
		box(0.28, 0.35, 0.44, 0.45)
		box(0.12, 0.42, 0.18, 0.22)
		box(0.28, 0.18, 0.12, 0.25)
		box(0.43, 0.14, 0.12, 0.28)
		box(0.58, 0.18, 0.12, 0.25)
	case loot.Legs:
		box(0.2, 0.12, 0.6, 0.26)
		box(0.2, 0.2, 0.24, 0.66)
		box(0.56, 0.2, 0.24, 0.66)
	case loot.Boots:
		box(0.2, 0.15, 0.2, 0.6)
		box(0.2, 0.62, 0.32, 0.18)
		box(0.58, 0.15, 0.2, 0.6)
		box(0.58, 0.62, 0.32, 0.18)
	case loot.Cape:
		rl.DrawTriangle(p(0.36, 0.14), p(0.16, 0.86), p(0.84, 0.86), c)
		rl.DrawTriangle(p(0.36, 0.14), p(0.84, 0.86), p(0.64, 0.14), c)
		rl.DrawCircleV(p(0.5, 0.2), 0.08*r.W*sc, ui.PanelRaised)
	case loot.Ring:
		rl.DrawRing(p(0.5, 0.6), 0.2*r.W*sc, 0.3*r.W*sc, 0, 360, 24, c)
		box(0.4, 0.16, 0.2, 0.18)
	case loot.OffHand:
		box(0.18, 0.14, 0.64, 0.42)
		rl.DrawTriangle(p(0.18, 0.46), p(0.5, 0.9), p(0.82, 0.46), c)
		rl.DrawCircleV(p(0.5, 0.42), 0.1*r.W*sc, ui.PanelRaised)
	case loot.Amulet:
		rl.DrawRing(p(0.5, 0.58), 0.18*r.W*sc, 0.28*r.W*sc, 0, 360, 24, c)
		drawFragment(sc, r.X+r.W*0.38, r.Y+r.H*0.08, r.W*0.24, c)
	}
}

// drawGild draws a piece's gild steps, +1 to +5: a little more gold
// each, from x, y; it gives the width. Nothing for a piece not gilded.
func (s *scene) drawGild(x, y float32, gilded int) float32 {
	if gilded <= 0 {
		return 0
	}
	k := s.hud
	words := fmt.Sprintf("+%d", gilded)
	ink := ui.Gold
	for range gilded {
		ink = shinier(ink)
	}
	k.Label(x, y, words, ui.Small, ui.Strong, ink)
	return k.Measure(words, ui.Small, ui.Strong)
}

// shinier moves a colour a step toward cream: more gold shine.
func shinier(c color.RGBA) color.RGBA {
	mix := func(a, b uint8) uint8 { return uint8((int(a)*4 + int(b)) / 5) }
	return color.RGBA{mix(c.R, ui.Cream.R), mix(c.G, ui.Cream.G), mix(c.B, ui.Cream.B), c.A}
}

// sampleKit is a keeper's gear part way through Season 1, for pictures of
// Character, Inventory, the Hearth and the toasts: the starting kit and a few crafted
// and found pieces, materials, essence and 6 fragments.
func sampleKit() gear.Kit {
	t := gear.Built()
	k := gear.Start(t, sampleKeeper().Hand)
	add := func(p gear.Piece) uint32 {
		p.ID = k.Next
		k.Next++
		k.Pieces = append(k.Pieces, p)
		return p.ID
	}
	k.EndBossDry = 8 // Character's Epic card says "within 3" (#367 part 4)
	k.Worn[loot.Helm] = add(gear.Piece{Slot: loot.Helm, Rarity: loot.Uncommon, Line: gear.Ranged, Numbers: loot.Numbers{Defense: 5, Health: 3}})
	k.Worn[loot.Chest] = add(gear.Piece{Slot: loot.Chest, Rarity: loot.Common, Line: gear.Ranged, Numbers: loot.Numbers{Defense: 4, Health: 5}})
	add(gear.Piece{Slot: loot.Chest, Rarity: loot.Uncommon, Line: gear.Melee, Numbers: loot.Numbers{Defense: 11, Health: 9}})
	add(gear.Piece{Slot: loot.Legs, Rarity: loot.Common, Line: gear.Ranged, Numbers: loot.Numbers{Defense: 3, Health: 2}})
	for _, slot := range []loot.Slot{loot.Cape, loot.Ring} { // of a tier (#604)
		it, _ := loot.Built().Piece(slot, loot.MeadowCopper, loot.Rare, progress.NoWeapon)
		k.Worn[slot] = add(gear.PieceOf(it))
	}
	k.Worn[loot.Amulet] = add(gear.Piece{Slot: loot.Amulet, Rarity: loot.Common, Line: gear.Support, Numbers: loot.Numbers{Health: 5}})
	add(gear.Piece{Slot: loot.Gloves, Rarity: loot.Epic, Line: gear.Ranged, Numbers: loot.Numbers{Defense: 7, Health: 4}, Gild: 2})
	add(gear.Piece{Slot: loot.MainHand, Rarity: loot.Uncommon, Line: gear.Ranged, Numbers: loot.Numbers{Attack: 12}})
	k.Materials = map[string]int{"root_fibre": 7, "bright_sap": 3, "meadow_copper_ore": 12}
	k.Essence, k.Fragments, k.Embers = 46, 6, 0
	return k
}
