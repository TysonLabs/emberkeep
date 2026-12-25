package main

import (
	"image"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/journal"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/server"
	"github.com/TysonLabs/emberkeep/internal/version"
)

// "Mark this" (#622, docs/playtest-journal.md): with Playtest marks on in
// Settings, F9 keeps a picture of the screen and how things stand, at the
// press. A small box then asks for a note. The mark is written before the
// box opens, so it is kept whatever comes of the box. All of it stays on
// this computer: the server is told nothing.

// markKey marks this moment. Every letter and digit is taken, and F9 is far
// from the keys a hand rests on; F10 opens a window's menu on Windows, and
// F12 is the graphics library's own picture key.
const markKey = rl.KeyF9

const playtestDescription = "Press F9 to mark a moment, with a picture and a note. A world you open also writes down its fights and quests, from its next start. It all stays on this computer."

// playtestList is the rows of the Playtest page of the Settings pane: Game
// has no room for one more in a small window.
var playtestList = []settingRow{
	{"PLAYTEST", setPlaytest, "Playtest marks", settingButton, playtestDescription},
}

const (
	noteMost     = 200  // the letters of a note
	marksWaiting = 12   // the marks that wait to be asked about, at the most
	nearMost     = 12   // the creatures kept with a mark
	nearWithin   = 40.0 // blocks
	markSignFor  = 2.0  // seconds the sign that a mark is kept shows
	thumbWide    = 640  // the width of the box's own small picture, in pixels
)

const (
	markOffWords   = "F9 marks a moment. Turn on Playtest marks in Settings."
	noteLabel      = "What happened?"
	markKeptWords  = "Mark kept!"
	markLaterWords = "Mark kept. The note comes later."
	markLostWords  = "This could not be saved. Is the disk full?"
)

// marks is what the game keeps of the marks: the file, and those that wait
// for their note.
type marks struct {
	out  *journal.Writer // nil when nothing is kept
	path string          // the file, or "" for a picture and a test
	due  bool            // the key was pressed: taken once this frame is drawn
	lost int64           // what out had lost at the last look

	waiting []waitingMark // the first is the one the box asks about
	note    ui.Field
	asking  bool // the box is open; it hides while something else has the screen
	armed   bool // the keys that were down when it came up are let go
	sign    float64
}

type waitingMark struct {
	id    string
	small rl.Texture2D
}

// setPlaytestOn turns the marks on or off, and keeps the choice.
func (g *game) setPlaytestOn(on bool) {
	if g.settings.Playtest == on {
		return
	}
	g.settings.Playtest = on
	g.keepSettings()
}

// playtestKept says whether marks, slow moments and the own server's journal
// are kept: with the setting on, and always in a playtest scene.
func (s settings) playtestKept() bool { return s.Playtest || sceneAsked() }

// pressMark is F9: the mark is taken when this frame has been drawn. While a
// note is typed it does nothing.
func (g *game) pressMark() {
	switch {
	case !g.settings.playtestKept():
		g.say(markOffWords)
	case !g.noteOpen():
		g.marks.due = true
	}
}

// takeMark keeps a mark of this moment, with the picture shot.
func (g *game) takeMark(shot image.Image, fps int) {
	m := &g.marks
	m.due = false
	if m.out == nil && m.path != "" {
		m.out = journal.Open(m.path, glog.Printf)
	}
	e := g.markNow(time.Now(), fps)
	m.out.Line(e)
	if shot != nil {
		m.out.Picture(e.Picture, shot)
	}
	m.sign = markSignFor
	if len(m.waiting) < marksWaiting {
		m.waiting = append(m.waiting, waitingMark{id: e.ID})
	}
}

func journalKeeper() string {
	name, ok := server.CleanName(playerName)
	if !ok {
		return "Player"
	} // enter uses this for a local world
	return name
}

// markNow gives a mark of how things stand.
func (g *game) markNow(at time.Time, fps int) journal.Mark {
	v := g.shownVitals()
	id := journal.MarkID(at)
	e := journal.Mark{
		Event: journal.EventMark, ID: id, At: at, Seed: g.land.Seed,
		Keeper: journalKeeper(), Realm: realmWord(g.at.realm), Place: g.placeNow(), Pos: g.player.Pos, Facing: g.turned,
		Level: g.progress.Character.Level, Weapon: g.inHand().ID(), Health: v.health, Most: v.most, Fight: g.inFight(),
		Near: g.creaturesNear(), FPS: fps, Version: version.Version, Picture: journal.PictureName(id),
	}
	if g.inHand() < 0 {
		e.Weapon = "bare hands"
	}
	if g.sclock.known {
		e.Server = g.sclock.server(g.now())
	}
	if o, ok := g.objective(); ok {
		e.Quest, e.Step, e.Objective = o.quest.ID, o.step.ID, o.step.Objective
	}
	if playtestServer != nil { // #624
		scene := server.SceneOf(playtestScene)
		e.Scene = &scene
	}
	return e
}

// realmWord names a world of the server for the journal.
func realmWord(realm int) string {
	switch realm {
	case proto.Land:
		return "land"
	case proto.Grounds:
		return "training grounds"
	case proto.Workshop:
		return "workshop"
	case proto.Dungeon:
		return "dungeon"
	case proto.Scene:
		return "quest scene"
	}
	return "unknown"
}

// placeNow names where the keeper stands.
func (g *game) placeNow() string {
	switch {
	case g.at.realm == proto.Dungeon && g.dungeon != nil:
		return g.dungeon.id
	case g.at.realm != proto.Land:
		return realmWord(g.at.realm)
	case g.ward != nil && g.ward.name != "":
		return g.ward.name
	}
	return whose(g.land, me, g.player.Pos[0], g.player.Pos[2])
}

// creaturesNear gives the creatures close by, the nearest first.
func (g *game) creaturesNear() []journal.Near {
	var out []journal.Near
	for _, t := range g.things {
		k := kindOf(t.kind)
		away := dist(t.pos, g.player.Pos)
		if k == nil || t.beast == nil || t.beast.fading || away > nearWithin {
			continue
		}
		out = append(out, journal.Near{Name: k.Name, Level: t.level, Health: t.health, Most: t.most, Away: math.Round(away*10) / 10})
	}
	slices.SortFunc(out, func(a, b journal.Near) int {
		if a.Away != b.Away {
			return int(math.Copysign(1, a.Away-b.Away))
		}
		return strings.Compare(a.Name, b.Name)
	})
	return out[:min(len(out), nearMost)]
}

// inFight says whether the keeper is in a fight, or was a moment ago: the
// note waits until it is over.
func (g *game) inFight() bool {
	return g.jokes.started && g.now()-g.jokes.fought < jokeFight || g.quests.calmIn > 0 || g.downed() ||
		g.quests.fight != nil || g.spar != nil && g.spar.phase == proto.SparFight ||
		g.dungeon != nil && g.dungeon.phase == proto.DungeonFight
}

// noteOpen says whether the box for a note has the screen. It hides while
// something else has it, and comes back with what was typed.
func (g *game) noteOpen() bool { return g.marks.asking && !g.otherMenu() && !g.busy() }

// passMarks lets dt seconds pass: it opens the box for the next mark when
// the keeper is out of the fight and out of every menu. typed says that a key
// is down that would write a letter.
func (g *game) passMarks(dt float64, typed bool) {
	m := &g.marks
	m.sign = math.Max(0, m.sign-dt)
	if n := m.out.Lost(); n > m.lost {
		m.lost, m.sign = n, 0
		g.say(markLostWords)
	}
	if !m.asking && len(m.waiting) > 0 && !m.due && !g.inFight() && !g.inMenu() && !g.busy() {
		m.asking, m.note = true, ui.Field{Label: noteLabel, Max: noteMost}
		g.fight.PutAway() // as every menu does
	}
	if !g.noteOpen() {
		m.armed = false // a key let go behind a talk is not a letter of the note
	} else if !typed {
		m.armed = true // a held W is not the first letter of the note
	}
	m.note.Keep = m.armed && m.asking
}

// closeNote closes the box. The mark is kept already; the note is written
// with it when keep says so and something was typed.
func (g *game) closeNote(keep bool) {
	m := &g.marks
	if !m.asking {
		return
	}
	w := m.waiting[0]
	if text := strings.TrimSpace(m.note.Text); keep && text != "" {
		m.out.Line(journal.Note{Event: journal.EventNote, ID: w.id, At: time.Now(), Text: text})
	}
	if w.small.ID != 0 {
		rl.UnloadTexture(w.small)
	}
	m.waiting = slices.Delete(m.waiting, 0, 1)
	m.asking, m.armed, m.note = false, false, ui.Field{}
	g.settle()
}

// endMarks keeps what is typed when the game closes, and waits a moment for
// the disk.
func (g *game) endMarks() {
	g.closeNote(true)
	g.marks.out.Close(3 * time.Second)
}

// letterDown says whether a key is down that writes a letter, or Enter.
func letterDown() bool {
	for k := int32(rl.KeySpace); k <= rl.KeyGrave; k++ {
		if rl.IsKeyDown(k) {
			return true
		}
	}
	return rl.IsKeyDown(rl.KeyEnter) || rl.IsKeyDown(rl.KeyKpEnter)
}

// LoadImageFromScreen always supplies RGBA8. Copy before UnloadImage.
// Raylib's ToImage caps the slice at 16 MiB and leaves native colours allocated.
func markPixels(grab *rl.Image) *image.RGBA {
	shot := image.NewRGBA(image.Rect(0, 0, int(grab.Width), int(grab.Height)))
	copy(shot.Pix, unsafe.Slice((*byte)(grab.Data), len(shot.Pix)))
	return shot
}

// snapMark takes the picture of a mark that is due from the frame as drawn,
// before it is shown.
func (g *game) snapMark() {
	if !g.marks.due {
		return
	}
	rl.DrawRenderBatchActive()
	grab := rl.LoadImageFromScreen()
	shot := markPixels(grab)
	rl.UnloadImage(grab)
	g.slow.pass(0, false) // the frame is long because of the picture
	before := len(g.marks.waiting)
	g.takeMark(shot, int(rl.GetFPS()))
	if len(g.marks.waiting) > before {
		small := rl.NewImageFromImage(journal.Smaller(shot, thumbWide))
		t := rl.LoadTextureFromImage(small)
		rl.UnloadImage(small)
		rl.SetTextureFilter(t, rl.FilterBilinear)
		g.marks.waiting[before].small = t
	}
}

// The box for a note, in design units: small, over the middle of the screen,
// with the world going on round it.
const (
	noteWide  = 560
	notePad   = 24
	noteThumb = 200
)

// noteBox gives the box on a screen of a size, and in it the small picture
// and the line to type in.
func noteBox(wide, tall float32) (box, thumb, line ui.Rect) {
	const thumbTall = noteThumb * 9 / 16
	h := float32(notePad + 40 + thumbTall + 38 + 44 + 16 + 24 + notePad)
	box = ui.Rect{X: (wide - noteWide) / 2, Y: (tall - h) / 2, W: noteWide, H: h}
	thumb = ui.Rect{X: box.X + notePad, Y: box.Y + notePad + 40, W: noteThumb, H: thumbTall}
	line = ui.Rect{X: box.X + notePad, Y: thumb.Y + thumb.H + 38, W: noteWide - 2*notePad, H: 44}
	return box, thumb, line
}

// drawMarks draws the box for a note, or the small sign that a mark is kept.
func (s *scene) drawMarks(g *game) {
	k, m := s.hud, &g.marks
	if !g.noteOpen() {
		if m.sign > 0 || len(m.waiting) > 0 {
			s.drawMarkSign(g)
		}
		return
	}
	box, thumb, line := noteBox(k.W(), k.H())
	k.SolidFrame(box)
	k.Label(box.X+notePad, box.Y+notePad-4, "MOMENT MARKED", ui.Heading, ui.Strong, ui.Gold)
	k.Picture(thumb, m.waiting[0].small)
	words := "Your picture is saved. Type a note about it, if you like."
	x, wide := thumb.X+thumb.W+20, box.W-thumb.W-2*notePad-20
	took := k.Lines(x, thumb.Y, wide, words, ui.Body, ui.Plain, ui.Text)
	if n := len(m.waiting); n > 1 {
		k.Lines(x, thumb.Y+took+8, wide, countWord(n-1)+" after this.", ui.Body, ui.Plain, ui.TextDim)
	}
	entered := k.Field(line, &m.note)
	y := line.Y + line.H + 16
	x = line.X
	x += k.KeyCap(x, y, "Enter") + 8
	k.Label(x, y+4, "Save the note", ui.Small, ui.Plain, ui.TextDim)
	x += k.Measure("Save the note", ui.Small, ui.Plain) + 24
	x += k.KeyCap(x, y, "Esc") + 8
	k.Label(x, y+4, "No note", ui.Small, ui.Plain, ui.TextDim)
	if entered && m.armed {
		g.closeNote(true)
	}
}

// countWord says how many more marks are asked about.
func countWord(n int) string {
	if n == 1 {
		return "One more"
	}
	return strconv.Itoa(n) + " more"
}

// signBox gives where the sign goes: over the row of menu buttons at the
// bottom right, where nothing of a fight shows and the quests' column ends.
func signBox(mode mode, wide, tall, words float32) ui.Rect {
	panel, _ := microPanel(mode, wide, tall)
	r := ui.Rect{W: words + 6*ui.Grid, H: 7 * ui.Grid}
	r.X, r.Y = panel.X+panel.W-r.W, panel.Y-8-r.H
	return r
}

// drawMarkSign draws the small sign that a mark is kept.
func (s *scene) drawMarkSign(g *game) {
	k := s.hud
	words := markKeptWords
	if g.marks.sign == 0 { // it waits for its note
		words = markLaterWords
	}
	r := signBox(g.mode, k.W(), k.H(), k.Measure(words, ui.Small, ui.Strong))
	k.PlainPanel(r)
	k.LabelIn(r, words, ui.Small, ui.Strong, ui.Gold)
}

// showMark puts the box for a note, or the sign, in a picture, as -menu asks.
func showMark(g *game, what string) bool {
	m := &g.marks
	if !strings.HasPrefix(what, "mark") {
		return false
	}
	m.due = true
	g.snapMark() // of the frame just drawn; nothing is written
	m.note = ui.Field{Label: noteLabel, Max: noteMost, Keep: true}
	switch what {
	case "mark":
		m.asking, m.note.Text = true, "The troll hit me behind the rock"
	case "mark-many":
		m.asking, m.note.Text = true, strings.Repeat("The troll came back and I could not see it. ", 4)
		m.waiting = append(m.waiting, m.waiting[0], m.waiting[0])
	case "marksign-later":
		m.sign = 0
	case "marksign":
	default:
		return false
	}
	return true
}
