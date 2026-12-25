package main

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
	"github.com/TysonLabs/emberkeep/internal/zones"
)

// The Keep's loot and bounties (#451, docs/keep.md "Loot for each keeper"
// and "Daily bounties"; docs/ui.md "Bounties"). The server owns them: the
// game draws each of the Keep's chests shut or open for this keeper alone,
// offers "Open chest" on the prompt beside one, and asks with
// OpenChest; beside the quest board F opens the Guide's Bounties page,
// whose Take it! and Claim! ask with BountyAct. What the server says shows
// as toasts, and the bounties taken as a tracker at the top left.

// keepLootTold is what the game knows of the Keep's loot: where its chests
// are, and the keeper's ledger with the day's offers.
type keepLootTold struct {
	chests []proto.ChestSpot
	day    int64
	offers []string
	ledger keep.Ledger
	// pop is how long ago a bounty in the tracker last counted, for its
	// little pop; popID is which.
	pop   float64
	popID string
	foot  float32 // where the column at the right goes on under them, 0 for none
}

// keepLootRules gives the game's loot and board: the files built in.
func keepLootRules() (*keep.Loot, *keep.Bounties) {
	l, err := keep.ShippedLoot()
	if err != nil {
		panic(err) // checked by the files' tests
	}
	b, err := keep.ShippedBounties()
	if err != nil {
		panic(err)
	}
	return l, b
}

func (g *game) learnKeepChests(e proto.KeepChests) { g.keepLoot.chests = e.Chests }

func (g *game) learnKeepLedger(e proto.KeepLedger) {
	g.keepLoot.day, g.keepLoot.offers, g.keepLoot.ledger = e.Day, e.Offers, e.Ledger
}

// shut says whether a chest is still to open for this keeper: a ward's
// not opened today, a hidden room's never.
func (t keepLootTold) shut(c proto.ChestSpot) bool {
	day, ok := t.ledger.OpenedOn(c.ID)
	return !ok || !c.Secret && day != t.day
}

// keepReach is how near the game offers a chest or the board: a block
// inside what the server allows, as for the hearth.
const keepReach = 1

// chestAt gives the chest the player stands at, the nearest if more than
// one.
func (g *game) chestAt() (proto.ChestSpot, bool) {
	if g.at.realm != proto.Land || g.busy() || len(g.keepLoot.chests) == 0 {
		return proto.ChestSpot{}, false
	}
	l, _ := keepLootRules()
	reach := l.ChestReach - keepReach
	best, found := math.Inf(1), proto.ChestSpot{}
	p := g.player.Pos
	for _, c := range g.keepLoot.chests {
		d := math.Hypot(p[0]-c.Pos[0], p[2]-c.Pos[2])
		if d <= reach && math.Abs(p[1]-c.Pos[1]) <= reach && d < best {
			best, found = d, c
		}
	}
	return found, !math.IsInf(best, 1)
}

// chestWord is the prompt at a chest.
func (g *game) chestWord(c proto.ChestSpot) string {
	switch {
	case g.keepLoot.shut(c):
		return "Open chest"
	case c.Secret:
		return "Opened"
	}
	return "Opened today"
}

// atBoard says whether the player stands at the quest board.
func (g *game) atBoard() bool {
	if g.at.realm != proto.Land || g.busy() {
		return false
	}
	x, y, z, _, ok := g.land.KeepBoard()
	if !ok {
		return false
	}
	_, b := keepLootRules()
	reach := b.BoardReach - keepReach
	p := g.player.Pos
	return math.Hypot(p[0]-float64(x)-0.5, p[2]-float64(z)-0.5) <= reach && math.Abs(p[1]-float64(y)) <= reach
}

// pressKeep does what F does at a chest of the Keep, and says whether
// there was one: it asks the server to open it. At the quest board F
// opens the board in the Guide's frame (openPlace).
func (g *game) pressKeep() bool {
	c, ok := g.chestAt()
	if ok {
		g.tell(proto.OpenChest{ID: c.ID})
	}
	return ok
}

// Toast kinds of the Keep's loot.
const (
	toastChest  = toastKind(110 + iota) // a chest: a little chest
	toastBounty                         // a bounty: a scroll
)

// keepNote shows what the server says of a chest or a bounty.
func (g *game) keepNote(e proto.KeepNote) {
	_, b := keepLootRules()
	toast := func(kind toastKind, words, hint string) {
		g.gear.toasts = append(g.gear.toasts, toast{kind: kind, words: words, hint: hint})
	}
	bounty, _ := b.Bounty(e.ID)
	switch e.Note {
	case proto.NoteChestOpened:
		toast(toastChest, "Chest opened!", "")
	case proto.NoteChestEmpty:
		hint := fmt.Sprintf("It fills again at %d:00", b.DayStarts)
		if c := g.chestNamed(e.ID); c.Secret {
			hint = "A hidden room's chest opens once"
		}
		toast(toastChest, "You opened this chest already!", hint)
	case proto.NoteTook:
		toast(toastBounty, "Bounty taken!", bounty.Text)
	case proto.NoteCounted:
		g.keepLoot.pop, g.keepLoot.popID = 0, e.ID
	case proto.NoteDone:
		g.keepLoot.pop, g.keepLoot.popID = 0, e.ID
		g.gear.big, g.gear.bigAge = "Bounty done!", 0
		toast(toastBounty, bounty.Text, "Claim it at the quest board")
	case proto.NoteClaimed:
		g.gear.big, g.gear.bigAge = "Bounty claimed!", 0
	case proto.NoteNotOffered:
		toast(toastBounty, "The board has new bounties today", "")
	case proto.NoteNotDone:
		toast(toastBounty, "Not done yet: keep going!", bounty.Text)
	case proto.NoteFar:
		toast(toastBounty, "Come a little closer!", "")
	}
}

// chestNamed gives a chest the server told of by its id.
func (g *game) chestNamed(id string) proto.ChestSpot {
	for _, c := range g.keepLoot.chests {
		if c.ID == id {
			return c
		}
	}
	return proto.ChestSpot{}
}

// --- The chests in the world ---

// keepChestShown is a chest of the Keep as this keeper sees it.
type keepChestShown struct {
	pos  [3]float64
	shut bool
}

// chestSeen is how near the camera the Keep's chests are drawn, in blocks.
const chestSeen = 96

// keepChestsNow gives the Keep's chests near the camera, as this keeper
// sees them.
func (g *game) keepChestsNow() []keepChestShown {
	if g.at.realm != proto.Land {
		return nil
	}
	var out []keepChestShown
	for _, c := range g.keepLoot.chests {
		if math.Hypot(float64(g.cam.X)-c.Pos[0], float64(g.cam.Z)-c.Pos[2]) > chestSeen {
			continue
		}
		out = append(out, keepChestShown{pos: c.Pos, shut: g.keepLoot.shut(c)})
	}
	return out
}

// The chests' colours: oak, an iron band, the gold clasp and the glow of
// one still to open.
var (
	keepChestWood = color.RGBA{0x8A, 0x5A, 0x2E, 0xFF}
	keepChestLid  = color.RGBA{0x9C, 0x68, 0x36, 0xFF}
	keepChestBand = color.RGBA{0x4A, 0x44, 0x40, 0xFF}
	keepChestGold = color.RGBA{0xE6, 0xB8, 0x4C, 0xFF}
	keepChestDark = color.RGBA{0x2A, 0x1C, 0x10, 0xFF}
)

// drawKeepChests draws the Keep's chests: a chest still to open is shut,
// its clasp gold, with a soft gold glow that breathes and a sparkle over
// it; one opened has its lid up and is dark inside.
func drawKeepChests(cs []keepChestShown, t float64) {
	v := func(x, y, z float64) rl.Vector3 { return rl.NewVector3(float32(x), float32(y), float32(z)) }
	for _, c := range cs {
		x, y, z := c.pos[0], c.pos[1], c.pos[2]
		rl.DrawCube(v(x, y+0.35, z), 1.2, 0.7, 0.8, keepChestWood)
		rl.DrawCubeWires(v(x, y+0.35, z), 1.2, 0.7, 0.8, keepChestDark)
		rl.DrawCube(v(x, y+0.35, z), 1.24, 0.12, 0.84, keepChestBand)
		if c.shut {
			rl.DrawCube(v(x, y+0.8, z), 1.26, 0.2, 0.86, keepChestLid)
			rl.DrawCubeWires(v(x, y+0.8, z), 1.26, 0.2, 0.86, keepChestDark)
			rl.DrawCube(v(x, y+0.6, z-0.43), 0.2, 0.26, 0.06, keepChestGold)
			breath := 0.5 + 0.5*math.Sin(t*2.4)
			rl.DrawSphere(v(x, y+0.7, z), float32(0.9+0.15*breath), color.RGBA{0xFF, 0xD2, 0x7A, uint8(26 + 24*breath)})
			for i := range 3 {
				a := t*1.3 + float64(i)*2.1
				h := math.Mod(t*0.6+float64(i)/3, 1)
				rl.DrawCube(v(x+0.5*math.Cos(a), y+1.1+0.9*h, z+0.5*math.Sin(a)), 0.07, 0.07, 0.07,
					color.RGBA{0xFF, 0xE8, 0xA0, uint8(230 * (1 - h))})
			}
			continue
		}
		rl.DrawCube(v(x, y+0.68, z), 1.1, 0.04, 0.7, keepChestDark)     // empty inside
		rl.DrawCube(v(x, y+1.1, z+0.42), 1.26, 0.8, 0.12, keepChestLid) // the lid is up
		rl.DrawCubeWires(v(x, y+1.1, z+0.42), 1.26, 0.8, 0.12, keepChestDark)
	}
}

// --- The quest board ---

// drawBoard draws the quest board in the Guide's frame p: BOUNTIES, and
// the day's bounties.
func (s *scene) drawBoard(g *game, p ui.Rect) {
	k := s.hud
	k.Label(p.X+codexEdge, p.Y+22, "BOUNTIES", ui.Title, ui.Display, ui.Gold)
	if k.Choice(ui.Rect{X: p.X + p.W - codexEdge - 96, Y: p.Y + 22, W: 96, H: 36}, "Close", ui.Quiet, false) {
		g.closeMenu()
		return
	}
	k.Rule(p.X+codexEdge, p.Y+codexHead+8, p.W-2*codexEdge)
	x, y := p.X+codexEdge, p.Y+codexHead+24
	k.Label(x, y, "Take a bounty, do it, then come back and claim your reward!", ui.Body, ui.Plain, ui.Text)
	s.drawBountiesPage(g, x, y+36, min(p.W-2*codexEdge, 880))
	k.Label(p.X+codexEdge, p.Y+p.H-codexEdge-float32(ui.Small), g.closeKeys()+" closes the board", ui.Small, ui.Plain, ui.TextDim)
}

// bountyGroups are the words over each group's bounty on the board, and
// homeBountyGroups those in a world with no giant Keep (#549).
var (
	bountyGroups     = []string{"Near the Hearthyard", "The middle wards", "High in the Keep"}
	homeBountyGroups = []string{"The meadow", "The crags and the bog", "The amberwood and the mountain"}
)

// boardWords gives the words over each group's bounty in a land, and where
// its page says the board is.
func boardWords(l worldgen.Land) (groups []string, where string) {
	if !l.HasKeep() {
		return homeBountyGroups, "Take and claim bounties at the quest board by the Central Hearth."
	}
	return bountyGroups, "Take and claim bounties at the quest board in the Keep's Hearthyard."
}

// bountyCard is how tall a bounty is on the Bounties page.
const bountyCard = 112

// rewardWords gives a reward in a line: "+150 XP · 10 Ember Essence · 4
// Root Fibre · a piece".
func rewardWords(r keep.Reward) (words string, uncommon bool) {
	t := gear.Built()
	var parts []string
	if r.XP > 0 {
		parts = append(parts, fmt.Sprintf("+%d XP", r.XP))
	}
	if e := r.Essence; e[1] > 0 {
		n := fmt.Sprint(e[0])
		if e[1] > e[0] {
			n = fmt.Sprintf("%d-%d", e[0], e[1])
		}
		parts = append(parts, n+" Ember Essence")
	}
	if r.Material != "" && r.Chance >= 1 {
		n := fmt.Sprint(r.Count[0])
		if r.Count[1] > r.Count[0] {
			n = fmt.Sprintf("%d-%d", r.Count[0], r.Count[1])
		}
		parts = append(parts, n+" "+t.MaterialName(r.Material))
	}
	what := "a piece"
	if r.Slot == "weapon" {
		what = "a weapon"
	}
	switch {
	case r.PieceChance >= 1 && r.UncommonShare >= 1:
		parts = append(parts, "an Uncommon "+strings.TrimPrefix(what, "a "))
		uncommon = true
	case r.PieceChance >= 1:
		parts = append(parts, what)
	case r.PieceChance > 0:
		parts = append(parts, "maybe "+what)
	}
	return strings.Join(parts, " · "), uncommon
}

// drawBountiesPage draws the day's three bounties, each with its group,
// its words, its count and its reward, and Take it! or Claim! when the
// player stands at the board.
func (s *scene) drawBountiesPage(g *game, x, y, wide float32) {
	k := s.hud
	_, b := keepLootRules()
	here := g.atBoard()
	groups, where := boardWords(g.land)
	if !here {
		k.Label(x, y, where, ui.Small, ui.Strong, ui.Cream)
		y += 28
	}
	if len(g.keepLoot.offers) == 0 {
		k.Label(x, y, "The board is empty. Come back soon!", ui.Body, ui.Plain, ui.TextDim)
		return
	}
	for _, id := range g.keepLoot.offers {
		bt, ok := b.Bounty(id)
		if !ok {
			continue
		}
		r := ui.Rect{X: x, Y: y, W: wide, H: bountyCard}
		taken, isTaken := g.keepLoot.ledger.Taken(id)
		done := isTaken && taken.Count >= bt.Goal.Count
		edge := ui.Border
		if done && !taken.Claimed {
			edge = ui.Gold
		}
		k.Box(r, ui.PanelRaised, edge, ui.BorderWidth)
		group := ""
		if bt.Group >= 1 && bt.Group <= len(groups) {
			group = groups[bt.Group-1]
		}
		k.Label(r.X+16, r.Y+12, strings.ToUpper(group), ui.Small, ui.Strong, ui.TextDim)
		k.Label(r.X+16, r.Y+32, bt.Text, ui.Body, ui.Strong, ui.Text)
		words, uncommon := rewardWords(bt.Reward)
		ink := ui.Gold
		if uncommon {
			ink = qualityInk(loot.Uncommon)
		}
		k.Label(r.X+16, r.Y+r.H-28, words, ui.Small, ui.Strong, ink)
		// The count, and the button.
		bx := r.X + r.W - 16 - 160
		if isTaken {
			share := float32(taken.Count) / float32(bt.Goal.Count)
			bar := ui.Rect{X: r.X + 16, Y: r.Y + 62, W: min(r.W-216, 280), H: 12}
			fill := ui.Gold
			if done {
				fill = ui.Good
			}
			k.Bar(bar, share, fill)
			k.Label(bar.X+bar.W+12, bar.Y-3, fmt.Sprintf("%d / %d", taken.Count, bt.Goal.Count), ui.Small, ui.Strong, ui.Text)
		}
		br := ui.Rect{X: bx, Y: r.Y + (r.H-ui.ButtonHeight)/2, W: 160, H: ui.ButtonHeight}
		switch {
		case !isTaken:
			// Quiet: a bounty to claim has the copper (#542).
			if k.Button(br, "Take it!", ui.Quiet, here) && here {
				g.tell(proto.BountyAct{Act: proto.BountyTake, ID: id})
			}
		case taken.Claimed:
			k.Label(br.X+24, br.Y+(br.H-float32(ui.Body))/2, "Claimed!", ui.Body, ui.Strong, ui.Good)
		case done:
			if k.Button(br, "Claim!", ui.Primary, here) && here {
				g.tell(proto.BountyAct{Act: proto.BountyClaim, ID: id})
			}
		default:
			k.Label(br.X+16, br.Y+(br.H-float32(ui.Small))/2, "Keep going!", ui.Small, ui.Strong, ui.TextDim)
		}
		y += bountyCard + 12
	}
	k.Label(x, y+4, fmt.Sprintf("New bounties every day at %d:00. Friends in your party near you count with you.", b.DayStarts), ui.Small, ui.Plain, ui.TextDim)
}

// --- The bounties taken, at the top right ---

// The size of a line of the bounties taken, in design units (docs/ui.md "The
// Keep's chests and bounties"). They stand under the quest line, with the loot
// toasts under them.
const (
	bountyTrackLine = 24
)

// shortGoal is a bounty's goal in a few words for the tracker.
func shortGoal(bt keep.Bounty) string {
	g := bt.Goal
	switch g.Kind {
	case keep.GoalDefeat:
		if g.Zone != "" && g.Creature == "" {
			return landZoneName(g.Zone)
		}
		if g.Zone != "" && g.Count == 1 {
			return upFirst(strings.ReplaceAll(g.Creature, "_", " "))
		}
		if g.Creature != "" {
			return upFirst(strings.ReplaceAll(g.Creature, "_", " ")) + "s"
		}
		return g.Ward
	case keep.GoalChest:
		return "Chests"
	case keep.GoalReach:
		return "Reach " + g.Ward
	}
	return bt.Text
}

// landZoneName gives a zone of the land its name, by its id.
func landZoneName(id string) string {
	for _, z := range zones.Built().All() {
		if z.ID == id {
			return z.Name
		}
	}
	return ""
}

// drawBountyTracker draws the bounties taken and not yet claimed at the
// right, under the quest line, small and with no panel: each one's goal and
// count, and "Claim!" in gold when it is done.
func (s *scene) drawBountyTracker(g *game, dt float64) {
	g.keepLoot.pop, g.keepLoot.foot = g.keepLoot.pop+dt, 0
	_, b := keepLootRules()
	type line struct {
		bt   keep.Bounty
		t    keep.Taken
		done bool
	}
	var lines []line
	for _, id := range g.keepLoot.offers {
		t, ok := g.keepLoot.ledger.Taken(id)
		bt, known := b.Bounty(id)
		if !ok || !known || t.Claimed {
			continue
		}
		lines = append(lines, line{bt, t, t.Count >= bt.Goal.Count})
	}
	if len(lines) == 0 {
		return
	}
	k := s.hud
	y := g.columnUnder(k)
	// On a low screen only as many as there is room for.
	lines = lines[:max(0, min(len(lines), int((k.H()-questTrackFoot-y)/bountyTrackLine)))]
	if len(lines) == 0 {
		return
	}
	g.keepLoot.foot = y + float32(len(lines))*bountyTrackLine + trackerGap
	end := k.W() - hudMargin
	for _, l := range lines {
		ink := ui.Text
		if l.bt.ID == g.keepLoot.popID && g.keepLoot.pop < 0.4 {
			ink = ui.Cream
		}
		count, gold := "", ui.Gold
		switch {
		case l.done:
			count = "Claim!"
		case l.bt.Goal.Kind != keep.GoalReach:
			count, gold = fmt.Sprintf("%d / %d", l.t.Count, l.bt.Goal.Count), ink
		}
		x := end - k.Measure(count, ui.Small, ui.Strong)
		k.OutlinedThin(x, y, count, ui.Small, ui.Strong, gold)
		if count != "" {
			x -= 10
		}
		name := fitIn(k, shortGoal(l.bt), ui.Small, ui.Strong, questTrackWide-(end-x)-22)
		x -= k.Measure(name, ui.Small, ui.Strong)
		k.OutlinedThin(x, y, name, ui.Small, ui.Strong, ink)
		k.Icon(x-20, y, 14, ui.IconFlag, ui.Gold)
		y += bountyTrackLine
	}
}

// drawKeepLootIcon draws a chest's or a bounty's toast picture.
func drawKeepLootIcon(kind toastKind, scale, x, y, side float32, alpha float64) {
	gold, wood := ui.Gold, keepChestLid
	gold.A, wood.A = uint8(255*alpha), uint8(255*alpha)
	rect := func(rx, ry, rw, rh float32, c color.RGBA) {
		rl.DrawRectangleRec(rl.NewRectangle((x+rx*side)*scale, (y+ry*side)*scale, rw*side*scale, rh*side*scale), c)
	}
	if kind == toastChest {
		rect(0.08, 0.3, 0.84, 0.6, wood)
		rect(0.04, 0.22, 0.92, 0.18, gold)
		rect(0.42, 0.42, 0.16, 0.18, gold)
		return
	}
	// A scroll: paper, its two rolls in gold, and lines of writing.
	paper := ui.Cream
	paper.A = uint8(255 * alpha)
	rect(0.18, 0.12, 0.64, 0.76, paper)
	rect(0.1, 0.06, 0.8, 0.12, gold)
	rect(0.1, 0.82, 0.8, 0.12, gold)
	ink := keepChestDark
	ink.A = uint8(200 * alpha)
	for i := range 3 {
		rect(0.28, 0.3+float32(i)*0.16, 0.44, 0.05, ink)
	}
}

// upFirst gives words with a capital first letter.
func upFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// showKeepLoot shows what a -menu picture of the Keep's loot names (#451),
// and says whether it named one: the quest board with the day's bounties,
// one taken and counting and one done (board); the chest beside the
// keeper opened, by the server (chestopen); or the toasts of a ward
// creature's drop and a bounty done (keepdrop); or the toast of a hidden room
// just found (secretfound).
func showKeepLoot(g *game, what string) bool {
	switch what {
	case "board":
		t := &g.keepLoot
		_, b := keepLootRules()
		if len(t.offers) == 0 {
			t.offers = b.Offers(t.day)
			if !g.land.HasKeep() {
				t.offers = b.HomeOffers(t.day, func(keep.Goal) bool { return true })
			}
		}
		for i, id := range t.offers[:min(2, len(t.offers))] {
			bt, _ := b.Bounty(id)
			t.ledger, _ = t.ledger.Take(id)
			n := bt.Goal.Count // the first done
			if i == 1 {
				n = bt.Goal.Count / 2 // the second on its way
			}
			t.ledger, _ = t.ledger.Count(id, n, bt.Goal.Count)
		}
		if x, y, z, _, ok := g.land.KeepBoard(); ok {
			g.player.Pos = [3]float64{float64(x) + 2.5, float64(y), float64(z) + 0.5}
		}
		g.toggleGuide()
		g.guide.board = true
	case "chestopen":
		if !g.pressKeep() {
			panic("-menu chestopen: no chest of the Keep beside the start")
		}
	case "keepdrop":
		f := gear.Found{Essence: 5, Materials: map[string]int{"bright_sap": 1},
			Pieces: []gear.Piece{{ID: 30, Slot: loot.Gloves, Rarity: loot.Uncommon, Line: gear.Melee, Numbers: loot.Numbers{Defense: 4, Health: 2}}}}
		ts, _ := toastsFor(gear.Built(), f)
		g.gear.toasts = ts
		// The tracker: the Garden's bounty done, and the chests' on its way,
		// or two of a Home world's.
		t := &g.keepLoot
		done, going, n := "garden_sweep", "chest_hunt", 8
		if !g.land.HasKeep() {
			done, going, n = "meadow_sweep", "bog_blobs", 10
		}
		t.offers = []string{done, going}
		t.ledger, _ = t.ledger.Take(done)
		t.ledger, _ = t.ledger.Count(done, n, n)
		t.ledger, _ = t.ledger.Take(going)
		t.ledger, _ = t.ledger.Count(going, 2, 6)
		g.keepNote(proto.KeepNote{Note: proto.NoteDone, ID: done})
		g.gear.bigAge = 1 // faded in
	case "secretfound":
		rooms := g.keepSecrets().Rooms
		for _, r := range rooms[:min(2, len(rooms))] {
			g.secrets.finds, _ = g.secrets.finds.Find(r.ID)
		}
		g.secretNote(proto.SecretNote{Note: proto.SecretFound, Who: me, ID: rooms[min(2, len(rooms)-1)].ID})
	default:
		return false
	}
	return true
}
