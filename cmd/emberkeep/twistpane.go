package main

import (
	"bytes"
	"embed"
	"fmt"
	"image/jpeg"
	"math"
	"strings"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	rl "github.com/gen2brain/raylib-go/raylib"
)

// The Twists (#477) in Talents & Abilities (K): the TWISTS section, a row
// for each pick place of the weapon, and the choice screen a row opens,
// with a picture and one short sentence for each choice. The server keeps
// the picks (PickTwist); its Progress changes the screens.

// twistPictures are the choice screen's pictures, by the Twist's id: cut
// from the combat storyboards by tools/twist_pictures.py.
//
//go:embed art/twists/*.jpg
var twistPictures embed.FS

// twistState is how a pick place stands for a keeper.
type twistState int

const (
	twistLocked twistState = iota // above the weapon's level
	twistComing                   // open, with nothing built to pick yet
	twistDue                      // open, and nothing picked
	twistPicked
)

// twistRow is one row of TWISTS: a pick place and how it stands.
type twistRow struct {
	at      int // the place, from 0; progress.TwistMastery for the mastery
	level   int // the weapon level that opens it
	skill   *combat.Skill
	choices []combat.Twist
	picked  *combat.Twist // nil unless state is twistPicked
	state   twistState
}

// twistRows gives the rows of a weapon for a keeper, in level order.
func twistRows(t *progress.Tuning, c progress.Character, f progress.Type) (rows []twistRow) {
	w := combat.Of(f)
	for at := range progress.TwistMastery + 1 {
		choices := w.Choices(at)
		if len(choices) == 0 {
			continue
		}
		r := twistRow{at: at, level: t.MasteryLevel, skill: w.Pick(choices[0].Skill), choices: choices, state: twistLocked}
		if at < progress.TwistMastery {
			r.level = t.TwistLevels[at]
		}
		if c.TwistOpen(t, f, at) {
			r.state = twistComing
			for i := range choices {
				if choices[i].Built {
					r.state = twistDue
				}
			}
			if p := (combat.Pick{At: at, Choice: c.Weapons[f].Twists.At(at)}); w.Offers(p) {
				r.state, r.picked = twistPicked, w.Choice(p)
			}
		}
		rows = append(rows, r)
	}
	return rows
}

// kind names what is picked at a row's place.
func (r twistRow) kind() string {
	if r.at == progress.TwistMastery {
		return "Mastery"
	}
	return "Twist"
}

// says gives a row's words and its button's: what is on, or what there is
// to choose from.
func (r twistRow) says() (words, button string) {
	var names []string
	for _, c := range r.choices {
		names = append(names, c.Name)
	}
	switch or := strings.Join(names, " or "); r.state {
	case twistPicked:
		return r.picked.Name, "Change"
	case twistDue:
		return or + "?", "Choose!"
	default:
		return or, "Look"
	}
}

// twistWhy says why a choice cannot be picked now, "" when it can: busy is
// why nothing changes now (weaponWhy), hearth says the keeper is beside
// one. The server checks it all again (Server.pickTwist).
func (r twistRow) twistWhy(choice int, busy string, hearth bool) string {
	switch {
	case !r.choices[choice].Built:
		return "Coming soon!"
	case r.state == twistLocked:
		return fmt.Sprintf("Reach Level %d", r.level)
	case busy != "":
		return busy
	case r.picked != nil && !hearth:
		return "Change it at a hearth"
	}
	return ""
}

// twistNames gives the names of the picks on for skill n of a weapon:
// "Downpour", or "Downpour + Encore!" with its mastery too.
func twistNames(w *combat.Weapon, tw progress.Twists, n int) string {
	var names []string
	for at := range progress.TwistMastery + 1 {
		p := combat.Pick{At: at, Choice: tw.At(at)}
		if t := w.Choice(p); t != nil && t.Built && t.Skill == n {
			names = append(names, t.Name)
		}
	}
	return strings.Join(names, " + ")
}

// byHearth says whether the player stands beside any hearth, their own, a
// friend's or the Hearthyard's: where a Twist is changed.
func (g *game) byHearth() bool {
	if g.at.realm != proto.Land || g.flying {
		return false
	}
	for _, h := range g.land.Hearths() {
		if math.Hypot(g.player.Pos[0]-h[0], g.player.Pos[2]-h[1]) <= hearthNear {
			return true
		}
	}
	return false
}

// twistBack goes back from the choice screen to Talents & Abilities; it
// says whether the choice screen was open.
func (g *game) twistBack() bool {
	v := &g.rpg.skills
	if g.rpg.open != rpgTalents || !v.choosing {
		return false
	}
	v.choosing = false
	return true
}

// pickTwist asks the server for a choice.
func (g *game) pickTwist(f progress.Type, at, choice int) {
	g.tell(proto.PickTwist{Type: f, At: at, Choice: choice})
}

// drawTwists draws the TWISTS section in r: its rows.
func (s *scene) drawTwists(g *game, r ui.Rect, f progress.Type) {
	k := s.hud
	t := progress.Built()
	c := g.progress.Character
	in := s.section(r, "TWISTS", "Each one changes what a skill does", "")
	if n := len(combat.Of(f).Due(t, c)); n > 0 {
		ready := "1 Twist ready to pick!"
		if n > 1 {
			ready = fmt.Sprintf("%d Twists ready to pick!", n)
		}
		k.Label(r.X+r.W-rpgSecPad-k.Measure(ready, ui.Small, ui.Strong), r.Y+(rpgSecHead-float32(ui.Small))/2+2, ready, ui.Small, ui.Strong, ui.Gold)
	}
	rows := twistRows(t, c, f)
	for i, row := range rows {
		r := twistPlace(in, i, len(rows))
		if i > 0 {
			k.Hair(r.X, r.Y, r.W)
		}
		levelChip(k, ui.Rect{X: r.X, Y: r.Y + (r.H-24)/2, W: twistChipW, H: 24}, row.level, row.state != twistLocked, row.state == twistDue)
		if s.twistLine(ui.Rect{X: r.X + twistChipW + 12, Y: r.Y, W: r.W - twistChipW - 12, H: r.H}, row) {
			v := &g.rpg.skills
			v.family, v.chosen = f, true // the row's weapon, whatever is held
			v.choosing, v.place = true, row.at
		}
	}
}

// twistChipW is the width of a row's level.
const twistChipW = 64

// twistPlace gives row i of n in the TWISTS section.
func twistPlace(in ui.Rect, i, n int) ui.Rect {
	h := min(56, in.H/float32(max(1, n)))
	return ui.Rect{X: in.X, Y: in.Y + float32(i)*h, W: in.W, H: h}
}

// twistLine draws a row: the skill at the left; then what is on, with a
// gold star and a gold "On", or what there is to choose from; and
// the button that opens the choice screen. It says whether it was used.
func (s *scene) twistLine(r ui.Rect, row twistRow) bool {
	k := s.hud
	ink := ui.Text
	if row.state == twistLocked || row.state == twistComing {
		ink = ui.TextDim
	}
	x := r.X
	if draw := s.icons.skill(row.skill.Name); draw != nil {
		// At its own size at least (iconNative pixels); a row too low for
		// it goes without.
		if side := max(32, iconNative/k.Scale()); side <= r.H {
			draw(pixels(k, ui.Rect{X: x, Y: r.Y + (r.H-side)/2, W: side, H: side}), ui.White)
			x += side + 10
		}
	}
	skillW := min(150, r.W*0.22)
	name := row.skill.Name
	if row.at == progress.TwistMastery {
		k.Label(x, r.Y+r.H/2-float32(ui.Small)-1, "Mastery of", ui.Small, ui.Plain, ui.TextDim)
		k.Label(x, r.Y+r.H/2, fitIn(k, name, ui.Small, ui.Strong, skillW), ui.Small, ui.Strong, ink)
	} else {
		k.Label(x, r.Y+(r.H-float32(ui.Small))/2, fitIn(k, name, ui.Small, ui.Strong, skillW), ui.Small, ui.Strong, ink)
	}
	x += skillW + 10

	words, button := row.says()
	kind := ui.Quiet
	if row.state == twistDue {
		kind = ui.Primary
	}
	bh := min(32, r.H-6)
	btn := ui.Rect{X: r.X + r.W - 84, Y: r.Y + (r.H-bh)/2, W: 84, H: bh}
	used := k.ButtonArt(btn, button, ui.Small, kind, true, 0, nil)
	end := btn.X - 10
	switch row.state {
	case twistPicked:
		w := k.Measure("On", ui.Small, ui.Strong) + 20
		pill(k, end-w, r.Y+(r.H-24)/2, "On", true)
		end -= w + 10
		drawStar(k.Scale(), x+8, r.Y+r.H/2, min(8, r.H/3), ui.Gold)
		x += 24
	case twistLocked, twistComing:
		say := "Coming soon!"
		if row.state == twistLocked {
			say = fmt.Sprintf("Reach Level %d", row.level)
			k.Icon(x, r.Y+(r.H-16)/2, 16, ui.IconLock, ui.TextDim)
			x += 24
		}
		w := k.Measure(say, ui.Small, ui.Plain)
		k.Label(end-w, r.Y+(r.H-float32(ui.Small))/2, say, ui.Small, ui.Plain, ui.TextDim)
		end -= w + 10
	}
	wide := end - x
	if row.picked == nil || r.H < 40 {
		k.Label(x, r.Y+(r.H-float32(ui.Body))/2, fitIn(k, words, ui.Body, ui.Strong, wide), ui.Body, ui.Strong, ink)
	} else {
		k.Label(x, r.Y+r.H/2-float32(ui.Body), fitIn(k, words, ui.Body, ui.Strong, wide), ui.Body, ui.Strong, ink)
		k.Label(x, r.Y+r.H/2+2, fitIn(k, row.picked.Line, ui.Small, ui.Plain, wide), ui.Small, ui.Plain, ui.TextDim)
	}
	return used
}

// The choice screen's cards, in design units: the widest one is, and the
// room under its picture for its name, its sentence and its button.
const (
	twistCardMost = 560
	twistCardFoot = 176
	twistCardGap  = 20
)

// twistCards gives where the cards go in a room: side by side, in its
// middle, each a picture's shape with the words under it.
func twistCards(room ui.Rect, n int) []ui.Rect {
	wide := (room.W - float32(n-1)*twistCardGap) / float32(n)
	wide = min(wide, twistCardMost, (room.H-twistCardFoot)*1.5+16)
	tall := (wide-16)/1.5 + twistCardFoot
	x := room.X + (room.W-float32(n)*wide-float32(n-1)*twistCardGap)/2
	out := make([]ui.Rect, n)
	for i := range out {
		out[i] = ui.Rect{X: x + float32(i)*(wide+twistCardGap), Y: room.Y + (room.H-tall)/2, W: wide, H: tall}
	}
	return out
}

// drawTwistChoice draws the choice screen of the place chosen in TWISTS.
func (s *scene) drawTwistChoice(g *game) {
	k := s.hud
	v := &g.rpg.skills
	f := v.family
	rows := twistRows(progress.Built(), g.progress.Character, f)
	var row *twistRow
	for i := range rows {
		if rows[i].at == v.place {
			row = &rows[i]
		}
	}
	if row == nil {
		v.choosing = false
		return
	}
	busy, hearth := g.weaponWhy(), g.byHearth()
	head := "Choose one! You can't pick wrong."
	switch {
	case row.at == progress.TwistMastery && row.state == twistDue:
		head = "The big one!"
	case row.state == twistPicked && hearth:
		head = "You are at a hearth: change it for free!"
	case row.state == twistPicked:
		head = "Change it for free at any hearth"
	case row.state == twistLocked:
		head = fmt.Sprintf("Yours at Weapon Level %d", row.level)
	case row.state == twistComing:
		head = "Coming soon!"
	}
	title := fmt.Sprintf("LEVEL %d %s", row.level, strings.ToUpper(row.kind()))
	room, closed := s.rpgFrame(title, combat.Of(f).Name+" · "+row.skill.Name, "ESC Back  ·  K Close", func(x, y float32) {
		k.Label(x-k.Measure(head, ui.Body, ui.Strong), y-float32(ui.Body)/2, head, ui.Body, ui.Strong, ui.Gold)
	})
	if closed {
		g.closeRPG()
		return
	}
	if k.Button(ui.Rect{X: room.X, Y: room.Y, W: 120, H: 36}, "Back", ui.Quiet, true) {
		g.twistBack()
		return
	}
	// The skill itself, that both change.
	line := "Now: " + row.skill.Note
	k.Label(room.X+140, room.Y+10, fitIn(k, line, ui.Body, ui.Plain, room.W-140), ui.Body, ui.Plain, ui.TextDim)
	room.Y, room.H = room.Y+48, room.H-48
	for i, card := range twistCards(room, len(row.choices)) {
		if s.twistCard(card, row, i, row.twistWhy(i, busy, hearth)) {
			g.pickTwist(f, row.at, i+1)
		}
	}
}

// twistCard draws a choice: its picture, name and sentence, and Pick; the
// one that is on has a gold edge, a star and "On". why is why it cannot be
// picked. It says whether Pick was used.
func (s *scene) twistCard(r ui.Rect, row *twistRow, i int, why string) bool {
	k := s.hud
	t := &row.choices[i]
	on := row.picked == t
	edge, width := ui.Border, float32(ui.BorderWidth)
	if on {
		edge, width = ui.Gold, ui.SelectWidth
	}
	k.Box(r, ui.PanelRaised, edge, width)
	pic := ui.Rect{X: r.X + 8, Y: r.Y + 8, W: r.W - 16, H: r.H - twistCardFoot}
	tint := ui.White
	if !on && (row.state == twistLocked || !t.Built) {
		tint = fadedBy(ui.White, 0.6)
	}
	k.InnerPicture(pic, s.sparArt.twist(t.ID), tint)
	x, y := r.X+20, pic.Y+pic.H+14
	if on {
		drawStar(k.Scale(), x+10, y+float32(ui.Heading)/2, 11, ui.Gold)
		x += 30
	}
	k.Label(x, y, fitIn(k, t.Name, ui.Heading, ui.Strong, r.X+r.W-20-x), ui.Heading, ui.Strong, ui.Gold)
	k.Lines(r.X+20, y+float32(ui.Heading)+10, r.W-40, t.Line, ui.Body, ui.Plain, ui.Text)
	btn := ui.Rect{X: r.X + 20, Y: r.Y + r.H - 16 - 44, W: r.W - 40, H: 44}
	switch {
	case on:
		k.Box(btn, fadedBy(ui.Gold, 0.12), ui.Gold, ui.BorderWidth)
		k.LabelIn(btn, "On", ui.Body, ui.Strong, ui.Gold)
		return false
	case why != "":
		k.ButtonArt(btn, fitIn(k, why, ui.Body, ui.Strong, btn.W-24), ui.Body, ui.Quiet, false, 0, nil)
		return false
	}
	label := "Pick " + t.Name
	if k.Measure(label, ui.Body, ui.Strong) > btn.W-24 {
		label = "Pick"
	}
	return k.ButtonArt(btn, label, ui.Body, ui.Primary, true, 0, nil)
}

// twist gives a choice's picture, loaded the first time it shows. One that
// does not load is empty, and draws nothing.
func (a sparArt) twist(id string) rl.Texture2D {
	return a.picture(twistPictures, "art/twists/"+id+".jpg")
}

// picture gives a picture of the storyboards, loaded the first time it
// shows, by its path in files.
func (a sparArt) picture(files embed.FS, path string) rl.Texture2D {
	if t, ok := a.twists[path]; ok || a.twists == nil {
		return t
	}
	var tex rl.Texture2D
	if b, err := files.ReadFile(path); err != nil {
		glog.Printf("pictures: %v", err)
	} else if pic, err := jpeg.Decode(bytes.NewReader(b)); err != nil {
		glog.Printf("pictures: %s: %v", path, err)
	} else {
		img := rl.NewImageFromImage(pic)
		tex = rl.LoadTextureFromImage(img)
		rl.UnloadImage(img)
		rl.GenTextureMipmaps(&tex)
		rl.SetTextureFilter(tex, rl.FilterTrilinear)
	}
	a.twists[path] = tex
	return tex
}

// showTwist opens the choice screen for a picture (-menu): twist, a pick
// that waits; twistchange, one picked, beside a hearth; mastery, the Bow's
// at level 10. It says whether what is one of them.
func showTwist(g *game, what string) bool {
	v := &g.rpg.skills
	switch what {
	case "twist", "twistchange", "mastery":
		g.progress.Character = sampleKeeper()
		w := &g.progress.Character.Weapons[progress.Bow]
		v2 := skillsView{family: progress.Bow, chosen: true, choosing: true}
		switch what {
		case "twist":
			w.Twists = progress.Twists{}
		case "mastery":
			w.Level, v2.place = progress.MaxLevel, progress.TwistMastery
		}
		g.wield(progress.Bow)
		g.openRPG(rpgTalents)
		*v = v2
		return true
	}
	return false
}
