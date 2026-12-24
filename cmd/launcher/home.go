package main

import (
	"io/fs"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	kit "github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/server"
)

// Home and the name card (issues #92 and #540; see "Home" in docs/ui.md).

const (
	nameCardW = 480
	nameCardH = 300
)

// offline is what a status says it is behind for when there is no network.
const offline = "Offline"

// playLabel gives PLAY's words, and whether it can be pressed.
func (u *ui) playLabel(s status) (string, bool) {
	_, named := u.player()
	switch {
	case u.game != nil:
		return "PLAYING…", false
	case u.waiting:
		return "OPENING YOUR WORLD…", false
	case s.stage == downloading || s.stage == restarting:
		return "GETTING THE UPDATE…", false
	case s.stage == checking:
		return "LOOKING FOR UPDATES…", false
	}
	return "PLAY", s.stage == ready && named
}

// lastPlayed gives when a world's saves were last written, or the zero
// time if it has none.
func lastPlayed(dir, id string) time.Time {
	var last time.Time
	root := worldDir(worldHome(dir, id))
	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if info, err := d.Info(); err == nil && info.ModTime().After(last) {
			last = info.ModTime()
		}
		return nil
	})
	return last
}

// playedWords says when a world was last played, in a few words.
func playedWords(at, now time.Time) string {
	if at.IsZero() {
		return "Not played yet"
	}
	day := ago(at.Unix(), now)
	if day == "today" || day == "yesterday" {
		return "Last played " + day + ", " + at.In(now.Location()).Format("3:04 PM")
	}
	return "Last played " + day
}

// playedNow gives when a world was last played, looked up at most once a
// second: it is asked for each world in every frame.
func (u *ui) playedNow(id string) time.Time {
	p, ok := u.playedAt[id]
	if !ok || time.Since(p.asked) > time.Second {
		if u.playedAt == nil {
			u.playedAt = map[string]played{}
		}
		p = played{at: lastPlayed(u.dir, id), asked: time.Now()}
		u.playedAt[id] = p
	}
	return p.at
}

// played is when a world was last played, and when that was looked up.
type played struct{ at, asked time.Time }

// noWorld says whether the player has made no world yet: the list holds
// only the first one, with no name of its own and nothing saved in it.
func (u *ui) noWorld() bool {
	return !u.begun && len(u.worlds) == 1 && u.worlds[0] == world{ID: firstWorld, Name: firstName} && u.playedNow(firstWorld).IsZero()
}

var anAddress = regexp.MustCompile(`\[[^\]\s]*:[^\]\s]*\](:\d+)?|\b\d{1,3}(\.\d{1,3}){3}(:\d+)?\b|\b[\w.-]+:\d{4,5}\b`)

// homeLine gives what Home has to say, or "": what last happened, or why
// there is no newest version. It never holds an address.
func (u *ui) homeLine(s status) (line string, bad bool) {
	switch {
	case u.msg != "":
		line, bad = u.msg, u.msgBad
	case s.stage == failed || s.rejected != "" || (s.behind != "" && s.behind != offline):
		line = s.note
	}
	return anAddress.ReplaceAllString(line, "that game"), bad
}

// homeSizes are the places of Home's card, in design units.
type homeSizes struct {
	card, picture       kit.Rect
	play, family, pill  kit.Rect
	left, wide          float32 // the words' left, and their width
	head, title, played float32 // where each line of words is
	titleSize           kit.Size
}

// homeLayout places the card at the foot of a window w by h: the words and
// the buttons at the left, the world's picture at the right.
func homeLayout(w, h float32) homeSizes {
	x, cw := contentOf(w)
	tall, pad, map_, foot := float32(322), float32(36), float32(334), float32(36)
	z := homeSizes{head: 30, title: 54, played: 118, titleSize: 52}
	row, pill, button := float32(170), float32(250), float32(58)
	if h < lowBelow || cw < 860 {
		tall, pad, map_, foot = 266, 26, 236, 28
		z.head, z.title, z.played, z.titleSize = 22, 42, 92, 42
		row, pill, button = 126, 202, 54
	}
	z.card = kit.Rect{X: x, Y: h - foot - tall, W: cw, H: tall}
	const in = 18 // from the card's edge to the picture
	z.picture = kit.Rect{X: x + cw - in - map_, Y: z.card.Y + in, W: map_, H: tall - 2*in}
	z.left = x + pad
	z.wide = z.picture.X - in - z.left
	half := (z.wide - 14) / 2
	z.play = kit.Rect{X: z.left, Y: z.card.Y + row, W: half, H: button}
	z.family = kit.Rect{X: z.left + half + 14, Y: z.play.Y, W: half, H: button}
	z.pill = kit.Rect{X: z.left, Y: z.card.Y + pill, W: z.wide, H: kit.MinTarget - 2}
	z.head, z.title, z.played = z.card.Y+z.head, z.card.Y+z.title, z.card.Y+z.played
	return z
}

// drawHome draws Home: the world to go on with, PLAY, playing with the
// family, and what is new.
func (u *ui) drawHome(s status, enter bool) {
	k := u.kit
	z := homeLayout(k.W(), k.H())
	u.homeNote(s, z.card)
	k.Card(z.card)
	k.Picture(z.picture, u.worldTexture(u.world))

	none := u.noWorld()
	head, title, when := "CONTINUE WORLD", u.named(u.world), playedWords(u.playedNow(u.world), time.Now())
	if none {
		head, title, when = "WELCOME", "Make your first world", "Give it a name. Then go and explore!"
	}
	u.caps(z.left, z.head, head)
	size := z.titleSize
	for size > 28 && k.Measure(title, size, kit.Strong) > z.wide {
		size--
	}
	k.Label(z.left, z.title+(float32(z.titleSize)-float32(size))/2, u.clip(title, z.wide, size, kit.Strong), size, kit.Strong, slate.Text)
	k.Label(z.left, z.played, when, kit.Heading, kit.Plain, slate.Dim)

	label, can := u.playLabel(s)
	if none && can {
		if u.bigButton(z.play, "New world", kit.Primary, true) || (enter && !k.Keys()) {
			u.newWorld()
			return
		}
	} else if u.bigButton(z.play, label, kit.Primary, can) || (enter && can && !k.Keys()) {
		u.alone()
	}
	if s.stage == downloading && s.of > 0 {
		k.Bar(kit.Rect{X: z.play.X, Y: z.play.Y + z.play.H + 5, W: z.play.W, H: 6}, float32(s.done)/float32(s.of), slate.Gold)
	}
	if k.Button(z.family, "Play with Family", kit.Quiet, true) {
		u.goTo(spotFriends)
	}
	u.newsPill(z.pill)
}

// homeNote draws a strip over the card with what Home has to say, if it
// has anything to say.
func (u *ui) homeNote(s status, card kit.Rect) {
	line, bad := u.homeLine(s)
	if line == "" {
		return
	}
	k := u.kit
	ink := slate.Text
	if bad {
		ink = kit.Danger
	}
	lines := kit.Wrap(line, card.W-48, func(t string) float32 { return k.Measure(t, kit.Body, kit.Plain) })
	if len(lines) > 3 {
		lines = append(lines[:2], u.clip(strings.Join(lines[2:], " "), card.W-48, kit.Body, kit.Plain))
	}
	const step = 22
	h := float32(len(lines))*step + 22
	box := kit.Rect{X: card.X, Y: card.Y - 12 - h, W: card.W, H: h}
	k.Card(box)
	for i, l := range lines {
		k.Label(box.X+24, box.Y+13+float32(i)*step, l, kit.Body, kit.Plain, ink)
	}
}

// worldTexture gives a world's picture, drawn from its seed (see
// pictures.go). Until there is one, the dusk art stands in for it.
func (u *ui) worldTexture(id string) rl.Texture2D {
	if t := u.pics.texture(u.dir, id, worldHome(u.dir, id)); t.ID != 0 {
		return t
	}
	return u.art["backdrop"]
}

// joinRecent joins a server joined before, at once.
func (u *ui) joinRecent(addr string) {
	u.selectRecent(addr)
	u.join()
}

// openName opens the name card: on the first start, or to change the
// name.
func (u *ui) openName() {
	u.say("", false)
	u.removing, u.restoring = false, ""
	u.nameCard = kit.Field{Label: "Your name", Text: u.name.text, Max: nameMax}
	if u.firstRun {
		u.nameCard.Text = ""
	}
	u.nameCard.Focus()
	u.show(atName)
	u.nameOpened = true
}

// nameOK says whether a name can be taken.
func nameOK(text string) bool {
	_, ok := server.CleanName(text)
	return ok
}

// takeName keeps the name on the card, and goes Home.
func (u *ui) takeName() {
	name, ok := server.CleanName(u.nameCard.Text)
	if !ok {
		return
	}
	old := u.name.text
	u.name.text = name
	if !u.remember() {
		u.name.text = old
		u.say("Your name could not be saved. Try again.", true)
		return
	}
	u.firstRun = false
	u.show(atHome)
}

// nameAction carries out a name-card button. The card can be opened by
// Enter on the player chip while that same Enter is still live. Its first
// draw only clears that opening press; a later Enter may save the name.
func (u *ui) nameAction(cancel, save bool) {
	if u.nameOpened {
		u.nameOpened = false
		return
	}
	if cancel {
		u.show(atHome)
		return
	}
	if save {
		u.takeName()
	}
}

// drawName draws the name card: "Welcome, adventurer!" on the first
// start, in the middle of the window; "Your name" when it is changed.
func (u *ui) drawName(enter bool) {
	k := u.kit
	opened := u.nameOpened
	x, w := u.content()
	if u.firstRun {
		x, w = 0, k.W()
	}
	card := kit.Rect{X: x + (w-nameCardW)/2, Y: max(170, (k.H()-nameCardH)/2), W: nameCardW, H: nameCardH}
	k.Box(card, slate.Panel, slate.Edge, kit.BorderWidth)
	title, ask, button := "Welcome, adventurer!", "What should we call you?", "START"
	if !u.firstRun {
		title, ask, button = "Your name", "Your friends see it over your head.", "SAVE"
	}
	k.Label(card.X+32, card.Y+28, title, kit.Title, kit.Strong, slate.Gold)
	k.Label(card.X+32, card.Y+72, ask, kit.Body, kit.Plain, slate.Dim)
	field := kit.Rect{X: card.X + 32, Y: card.Y + 124, W: card.W - 64, H: kit.FieldHeight}
	entered := k.Field(field, &u.nameCard)
	ok := nameOK(u.nameCard.Text)
	help, ink := "1 to 24 letters, digits, spaces, - or _", slate.Dim
	if u.msgBad && u.msg != "" {
		help, ink = u.msg, kit.Danger
	} else if !ok && u.nameCard.Text != "" {
		ink = kit.Danger
	}
	k.Label(field.X, field.Y+field.H+8, help, kit.Small, kit.Plain, ink)
	bw := card.W - 64
	cancel := false
	if !u.firstRun {
		bw = (card.W - 64 - 12) / 2
		cancel = k.Button(kit.Rect{X: card.X + 32 + bw + 12, Y: card.Y + card.H - 32 - kit.ButtonHeight, W: bw, H: kit.ButtonHeight}, "CANCEL", kit.Quiet, true)
	}
	start := kit.Rect{X: card.X + 32, Y: card.Y + card.H - 32 - kit.ButtonHeight, W: bw, H: kit.ButtonHeight}
	save := k.Button(start, button, kit.Primary, ok) || (ok && (entered || (enter && !k.Keys())))
	u.nameAction(cancel, save)
	if opened {
		// A pointer release on the player chip also reaches Field during this
		// first draw. Keep the field ready to type in as openName intended.
		u.nameCard.Focus()
	}
}

// startUp opens the first screen: the name card if no name was ever kept.
func (u *ui) startUp() {
	if u.firstRun {
		u.openName()
		// startUp runs before input is read, so there is no opening key press
		// to discard on the first frame.
		u.nameOpened = false
	}
}
