package main

import (
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// The end of a quest (#464): each thing it gives on a page of its own, turning
// slowly, with what it does in one line; and on the first the Memory gained and
// who has taken their seat.

// rewardOpen says whether the end of a quest has the screen: once its last
// objective has had its tick, and no talk waits.
func (g *game) rewardOpen() bool {
	q := &g.quests
	return len(q.rewards) > 0 && q.doneLeft == 0 && (q.talk == nil || g.rewardFirst()) && g.questCalm()
}

// closeReward goes on to the next page or the next reward, or back to play.
func (g *game) closeReward() {
	q := &g.quests
	if len(q.rewards) == 0 || q.rewardAge < talkGrace {
		return
	}
	q.rewardAge = 0
	if q.rewardPage++; q.rewardPage < len(g.rewardPages()) {
		return
	}
	// The server keeps the creatures off for as long as the pages show (#501).
	g.tell(proto.TalkAct{Act: proto.TalkEnd, Quest: q.rewards[0].Quest})
	q.rewards, q.rewardPage = q.rewards[1:], 0
	if len(q.rewards) == 0 {
		g.settle()
	}
}

// weaponDoes says what a weapon type does, for one who has just got it.
var weaponDoes = map[progress.Type]string{
	progress.SwordShield: "Hit things up close. Hold up the shield to block.",
	progress.Bow:         "Hit things from far away.",
	progress.FireStaff:   "Throw fire where you point.",
	progress.EmberCenser: "Heal your friends and yourself.",

	progress.HerbSatchel:  "Seeds, tea and a polite weed. It heals your friends.",
	progress.FrostStaff:   "Snow and ice. It slows them all down.",
	progress.GreatAxe:     "Swing big and slow, and hit many at once.",
	progress.WarDrum:      "Play for your friends, and they do more.",
	progress.Sling:        "Throw pots that splat, and pots that help.",
	progress.WardingBell:  "Every ring rings twice, and keeps your friends safe.",
	progress.TwinDaggers:  "Quick cuts, and you are gone again.",
	progress.ThrowingAxes: "Throw them, then call them back.",
	progress.Crossbow:     "Slow, and very strong. It shoots through a whole line.",
	progress.StoneWand:    "Throw bricks, and put up pillars and walls.",
	progress.StormRod:     "Let lightning jump from one foe to the next.",
	progress.Spear:        "Keep foes away with a long reach.",
}

// rewardShown is what the end screen shows as the reward.
type rewardShown struct {
	name, does string
	art        string       // its picture
	item       *figure.Item // the thing itself, when there is one
	other      *figure.Item // and the one for the other hand: a pair of daggers

	weapon progress.Type // NoWeapon for any other thing
	how    string        // how it is put on
}

// rewardPages gives the pages of the end that shows, none for a quest this
// game does not know.
func (g *game) rewardPages() []rewardShown {
	if len(g.quests.rewards) == 0 {
		return nil
	}
	e := g.quests.rewards[0]
	if q := g.questBook().Quest(e.Quest); q != nil {
		return g.rewardsOf(e, q)
	}
	return nil
}

// holdNow gives the weapon on the page that shows, when the keeper has it and
// not in hand.
func (g *game) holdNow() (progress.Type, bool) {
	if !g.rewardOpen() {
		return progress.NoWeapon, false
	}
	at := g.rewardPages()
	if g.quests.rewardPage >= len(at) {
		return progress.NoWeapon, false
	}
	t := at[g.quests.rewardPage].weapon
	c := g.progress.Character
	return t, t.Built() && c.Has(t) && c.Hand != t && g.weaponWhy() == ""
}

// holdReward takes the weapon that shows in hand.
func (g *game) holdReward() {
	if t, ok := g.holdNow(); ok && g.quests.rewardAge >= talkGrace {
		g.pickWeapon(t)
	}
}

// weaponShown gives a weapon type as it is shown to one who gets it.
func weaponShown(t progress.Type) rewardShown {
	r := rewardShown{name: typeName(t), does: weaponDoes[t], art: questPicture(t.ID(), "sword_shield"), weapon: t}
	if r.does == "" {
		r.does = "A new weapon for you. Find it under Weapons."
	}
	if t.Built() && len(models) > 0 {
		main, off := arms(&models[0], t)
		if r.item = main; main == nil {
			r.item = off
		} else if t == progress.TwinDaggers {
			r.other = off
		}
		if m, ok := madeFor(t, 1); ok && m.worn != nil {
			if it := m.worn.OnShow(m.worn.Name); it != nil {
				r.item = it // the bag, not the trowel
			}
		}
	}
	return r
}

// rewardsOf gives what a quest's end shows, a page for each thing.
func (g *game) rewardsOf(e proto.QuestReward, q *quest.Quest) (out []rewardShown) {
	t := e.Type
	if t == progress.NoWeapon && q.Rewards.Weapon != "" {
		if w, ok := progress.TypeByID(q.Rewards.Weapon); ok {
			t = w
		}
	}
	if t != progress.NoWeapon {
		r := weaponShown(t)
		if e.Piece == 0 && q.Rewards.Keepsake == "" && t.Built() {
			r.how = "You have this one already. Now you know how to use it!" // from the rack (rack.go)
		}
		out = append(out, r)
	}
	if id := q.Rewards.Keepsake; id != "" {
		r := rewardShown{name: keepsakeName(id), does: "A keepsake to wear.", art: questPicture(id, "gift"), weapon: progress.NoWeapon}
		if k, ok := gear.KeepsakeOf(id); ok && k.Words != "" {
			r.does = k.Words
		}
		r.how = "Press I after this, and wear it!"
		out = append(out, r)
	}
	for _, id := range q.Rewards.Opens {
		name, does := rewardOpens(id, !g.land.HasKeep()) // quest_lasting.go
		out = append(out, rewardShown{name: name, does: does, art: questPicture(opensArt(id), q.Picture(true)), weapon: progress.NoWeapon})
	}
	if len(out) == 0 {
		out = append(out, rewardShown{name: "Well done!", does: "You helped, and that is the best part.", art: questPicture(q.Picture(true), "gift"), weapon: progress.NoWeapon})
	}
	return out
}

// keepsakeName gives a keepsake's name.
func keepsakeName(id string) string {
	if k, ok := gear.KeepsakeOf(id); ok {
		return k.Name
	}
	return idWords(id)
}

// drawQuestDone draws the end of a quest.
func (s *scene) drawQuestDone(g *game) {
	if !g.rewardOpen() {
		return
	}
	e := g.quests.rewards[0]
	q := g.questBook().Quest(e.Quest)
	if q == nil {
		g.quests.rewards, g.quests.rewardPage = g.quests.rewards[1:], 0
		return
	}
	k := s.hud
	still := g.settings.ReducedMotion
	age := g.quests.rewardAge
	w, h := min(720, k.W()-2*hudMargin), min(560, k.H()-2*hudMargin)
	k.Fill(ui.Scrim)
	r := ui.Rect{X: (k.W() - w) / 2, Y: (k.H() - h) / 2, W: w, H: h}
	k.SolidFrame(r)
	mid := r.X + r.W/2
	centred := func(y float32, words string, size ui.Size, face ui.Face, ink rl.Color) {
		words = fitIn(k, words, size, face, r.W-48)
		k.Label(mid-k.Measure(words, size, face)/2, y, words, size, face, ink)
	}
	centred(r.Y+22, "QUEST DONE!", ui.Title, ui.Display, ui.Gold)
	centred(r.Y+62, q.Name, ui.Heading, ui.Strong, ui.Text)

	// The reward, turning in its own light.
	pages := g.rewardsOf(e, q)
	page := min(g.quests.rewardPage, len(pages)-1)
	show, first := pages[page], page == 0
	const side = 168
	box := ui.Rect{X: mid - side/2, Y: r.Y + 94, W: side, H: side}
	sc := k.Scale()
	cx, cy := box.X+side/2, box.Y+side/2
	rl.DrawCircleGradient(rl.NewVector2(cx*sc, cy*sc), 120*sc, fadedBy(ui.WarmGold, 0.42), fadedBy(ui.WarmGold, 0))
	turn := age * 1.1
	if still {
		turn = 0.5
	}
	if show.item != nil {
		s.drawTurning(show.item, show.other, box, turn)
	} else {
		wide := math.Cos(turn)
		if math.Abs(wide) < 0.08 {
			wide = 0.08
		}
		drawQuestPicture(k, show.art, box.X+24, box.Y+24, side-48, 1, float32(math.Abs(wide)))
	}
	if !still {
		s.drawQuestBurst(cx, cy, age, false)
		for i := range 5 {
			a := age*0.5 + float64(i)*2*math.Pi/5
			drawSparkle(sc, cx+float32(math.Cos(a))*100-6, cy+float32(math.Sin(a))*74-6, 12, fadedBy(ui.WarmGold, float32(0.55+0.45*math.Sin(age*3+float64(i)*1.9))))
		}
	}
	y := box.Y + side + 8
	centred(y, show.name, ui.Dialog, ui.Strong, ui.Gold)
	centred(y+32, show.does, ui.Body, ui.Strong, ui.Text)
	y += 60
	if show.how != "" {
		centred(y, show.how, ui.Body, ui.Strong, ui.Cream)
		y += 28
	}
	gains := ""
	if e.XP > 0 && first {
		gains = fmt.Sprintf("+%d XP", e.XP)
	}
	if e.Essence > 0 && first {
		if gains != "" {
			gains += "   ·   "
		}
		gains += fmt.Sprintf("+%d Ember Essence", e.Essence)
	}
	if gains != "" {
		centred(y, gains, ui.Heading, ui.Strong, ui.WarmGold)
		y += 32
	}
	button := ui.Rect{X: mid - 110, Y: r.Y + r.H - 20 - ui.ButtonHeight, W: 220, H: ui.ButtonHeight}
	seats := ""
	for _, id := range q.Rewards.Seats {
		if !first {
			break
		}
		if seats != "" {
			seats += " and "
		}
		seats += g.castName(id)
	}
	below := button.Y - 12
	if seats != "" {
		below -= 26
		centred(below, seats+" came to the Great Hall!", ui.Body, ui.Strong, ui.Cream)
	}
	if first && len(q.Memories) > 0 && below-y >= 64 {
		// The Memory, with who told it. More than one: the first, and how
		// many more are in the story so far.
		m := q.Memories[0]
		c := ui.Rect{X: r.X + 32, Y: y, W: r.W - 64, H: min(92, below-y-8)}
		k.Box(c, ui.PanelRaised, ui.Border, ui.BorderWidth)
		face := c.H - 16
		s.drawFace(g, q.Teller(), ui.Rect{X: c.X + 8, Y: c.Y + 8, W: face, H: face})
		x := c.X + face + 22
		name := "New Memory: " + m.Name
		if n := len(q.Memories) - 1; n > 0 {
			name += fmt.Sprintf("  (+%d more)", n)
		}
		k.Label(x, c.Y+9, name, ui.Body, ui.Strong, ui.Gold)
		ty := c.Y + 32
		for _, l := range ui.Wrap(m.Text, c.X+c.W-12-x, func(t string) float32 { return k.Measure(t, ui.Body, ui.Plain) }) {
			if ty+18 > c.Y+c.H {
				break // the whole of it is in the story so far
			}
			k.Label(x, ty, l, ui.Body, ui.Plain, ui.Text)
			ty += 20
		}
	}
	hold, may := g.holdNow()
	if show.weapon.Built() && (may || g.progress.Character.Hand == show.weapon) {
		// Beside each other: the new weapon in hand, and on. On is the
		// main button, and Space (#542).
		b := ui.Rect{X: r.X + 32, Y: button.Y, W: 220, H: button.H}
		button.X = r.X + r.W - 32 - 76 - button.W
		if may {
			if k.ButtonArt(b, "Hold it now", ui.Heading, ui.Quiet, true, 0, nil) {
				g.holdReward()
			}
			k.KeyCap(b.X+b.W+12, b.Y+(b.H-24)/2, "U")
		} else if hold == show.weapon {
			k.LabelIn(b, "It is in your hand!", ui.Heading, ui.Strong, ui.Gold)
		}
	}
	word := "Hooray!"
	if page+1 < len(pages) {
		word = "And there is more!"
	}
	used := k.ButtonArt(button, word, ui.Heading, ui.Primary, true, 0, nil)
	k.KeyCap(button.X+button.W+12, button.Y+(button.H-24)/2, "Space")
	if used {
		g.closeReward()
	}
}

// drawTurning draws a thing standing on its end and turning, in a box; with
// the other of a pair, the two cross over each other as they turn.
func (s *scene) drawTurning(it, other *figure.Item, box ui.Rect, turn float64) {
	sc := s.hud.Scale()
	px := int32(box.W * sc * 2) // twice as fine: its edges are smooth
	c := &s.quest.reward
	c.Begin(px, px)
	rl.ClearBackground(rl.Blank)
	tall, wide := float32(it.Hi[1]-it.Lo[1]), float32(math.Max(it.Hi[0]-it.Lo[0], it.Hi[2]-it.Lo[2]))
	tall = max(tall, wide)
	const lens = 30.0
	far := tall * 0.62 / float32(math.Tan(lens/2*math.Pi/180))
	mid := rl.NewVector3(0, float32(it.Hi[1]-it.Lo[1])/2, 0)
	rl.BeginMode3D(rl.Camera3D{Position: rl.NewVector3(far*0.25, mid.Y+far*0.15, far), Target: mid, Up: rl.NewVector3(0, 1, 0), Fovy: lens})
	if other == nil {
		(&figure.Display{Item: it, Yaw: float32(turn), Sun: 1}).Draw()
	} else {
		sin, cos := math.Sincos(turn)
		apart := float64(wide) * 0.75
		for i, one := range []*figure.Item{it, other} {
			e := float64(1 - 2*i)
			(&figure.Display{Item: one, X: float32(e * apart * cos), Z: float32(-e * apart * sin), Yaw: float32(turn), Sun: 1}).Draw()
		}
	}
	rl.EndMode3D()
	c.End()
	c.Lay(rl.NewRectangle(box.X*sc, box.Y*sc, box.W*sc, box.H*sc))
}
