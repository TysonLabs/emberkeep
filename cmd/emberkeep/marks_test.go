package main

import (
	"bytes"
	"encoding/json"
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/journal"
	"github.com/TysonLabs/emberkeep/internal/playtest"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/server"
)

// marker gives a keeper with the marks turned on, whose marks go to a folder
// of the test's, and that file.
func marker(t *testing.T) (*game, string) {
	g := fighter()
	at := 100.0
	g.wall = func() float64 { return at }
	g.settings.Playtest = true
	g.marks.path = filepath.Join(t.TempDir(), journal.Folder, journal.MarksFile)
	g.vitals = vitals{health: 60, most: 100}
	g.progress.Character.Level = 1
	return g, g.marks.path
}

// markLines ends the marks and gives the lines in the file.
func markLines(t *testing.T, g *game, path string) (out []map[string]any) {
	t.Helper()
	g.endMarks()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for l := range bytes.Lines(b) {
		var m map[string]any
		if err := json.Unmarshal(l, &m); err != nil {
			t.Fatalf("%v in %s", err, l)
		}
		out = append(out, m)
	}
	return out
}

func shotOf() image.Image { return image.NewRGBA(image.Rect(0, 0, 64, 36)) }

func TestAMarkKeepsTheMomentOfThePress(t *testing.T) {
	g, path := marker(t)
	troll := func(away float64, level int, fading bool) *seen {
		at := g.player.Pos
		at[0] += away
		return &seen{kind: proto.CragTroll, pos: at, level: level, health: 200, most: 300, beast: &beast{fading: fading}}
	}
	g.things = map[int]*seen{1: troll(30, 4, false), 2: troll(6, 5, false), 3: troll(5, 6, true), 4: troll(90, 7, false), 5: {kind: proto.Dummy, pos: g.player.Pos}}
	g.pressMark()
	if !g.marks.due {
		t.Fatal("F9 marks nothing")
	}
	g.takeMark(shotOf(), 58)
	// What changes afterwards is not the mark's.
	g.vitals.health, g.progress.Character.Level = 5, 9
	g.passMarks(0.1, false)
	if !g.noteOpen() || !g.inMenu() {
		t.Fatal("no box for the note")
	}
	g.marks.note.Text = "  I hid behind \"the rock\" "
	g.closeNote(true)
	if g.noteOpen() || g.inMenu() {
		t.Error("Enter left the box open")
	}
	got := markLines(t, g, path)
	if len(got) != 2 {
		t.Fatalf("the file has %v", got)
	}
	m, n := got[0], got[1]
	for k, want := range map[string]any{"event": "mark", "level": 1.0, "health": 60.0, "most": 100.0, "weapon": "sword_shield", "realm": "land", "place": whose(g.land, me, g.player.Pos[0], g.player.Pos[2]), "fps": 58.0} {
		if m[k] != want {
			t.Errorf("%s is %v, want %v", k, m[k], want)
		}
	}
	near, _ := m["near"].([]any)
	if len(near) != 2 || near[0].(map[string]any)["level"] != 5.0 || near[1].(map[string]any)["level"] != 4.0 {
		t.Errorf("the creatures near are %v", near)
	}
	if n["event"] != "note" || n["id"] != m["id"] || n["text"] != `I hid behind "the rock"` {
		t.Errorf("the note is %v", n)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(path), m["picture"].(string))); err != nil {
		t.Error("the picture is not there:", err)
	}
}

func TestAMarkKeepsItsScene(t *testing.T) {
	g, path := marker(t)
	scene, err := playtest.Find("crystal_troll")
	if err != nil {
		t.Fatal(err)
	}
	was, on := playtestScene, playtestServer
	t.Cleanup(func() { playtestScene, playtestServer = was, on })
	playtestScene, playtestServer = scene.WithWeapon("bow"), &server.Server{}
	g.takeMark(shotOf(), 60)
	g.endMarks()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var m journal.Mark
	if err := json.Unmarshal(b, &m); err != nil || m.Scene == nil || m.Scene.Name != scene.Name || m.Scene.Level != scene.Level || m.Scene.Weapon != "bow" {
		t.Errorf("the mark is %s: %v", b, err)
	}
}

func TestEscKeepsTheMarkWithoutANote(t *testing.T) {
	g, path := marker(t)
	g.takeMark(shotOf(), 60)
	g.passMarks(0, false)
	g.marks.note.Text = "half a no"
	g.escape()
	if g.noteOpen() || g.menu.open {
		t.Errorf("Esc: box %v, menu %v", g.noteOpen(), g.menu.open)
	}
	if got := markLines(t, g, path); len(got) != 1 || got[0]["event"] != "mark" {
		t.Errorf("the file has %v", got)
	}
}

func TestAQuitKeepsTheNoteBeingTyped(t *testing.T) {
	g, path := marker(t)
	g.takeMark(shotOf(), 60)
	g.passMarks(0, false)
	g.marks.note.Text = "stuck here"
	if got := markLines(t, g, path); len(got) != 2 || got[1]["text"] != "stuck here" {
		t.Errorf("the file has %v", got)
	}
}

func TestTheBoxWaitsForTheEndOfAFight(t *testing.T) {
	g, _ := marker(t)
	defer g.endMarks()
	at := 100.0
	g.wall = func() float64 { return at }
	g.jokes.started, g.jokes.fought = true, at
	g.takeMark(nil, 60)
	at++
	g.takeMark(nil, 60)
	if g.passMarks(1, false); g.noteOpen() || len(g.marks.waiting) != 2 {
		t.Fatal("the box opened in a fight, or a mark is gone")
	}
	at += jokeFight
	g.rpg.open = rpgCharacter
	if g.passMarks(1, false); g.marks.asking {
		t.Fatal("the box opened over a menu")
	}
	g.rpg.open = rpgNone
	for range 2 {
		if g.passMarks(1, false); !g.noteOpen() {
			t.Fatal("the box did not come after the fight")
		}
		// A fight that starts over the box takes nothing from it.
		g.jokes.fought = at
		if g.passMarks(1, false); !g.noteOpen() {
			t.Fatal("a fight closed the box")
		}
		g.escape()
		at += jokeFight
	}
	if g.passMarks(1, false); g.marks.asking {
		t.Error("a box too many")
	}
}

// The box waits behind the pane of the ten slots and an armour stand's screen
// (#604), and once it is open their keys and the panel's do nothing.
func TestTheBoxWaitsForTheGearScreens(t *testing.T) {
	g, _ := marker(t)
	defer g.endMarks()
	panelWorld(t)
	at := putStand(t, g, 1, 0)
	g.takeMark(nil, 60)
	for _, p := range []rpgPane{rpgCharacter, rpgInventory} {
		g.openRPG(p)
		if g.passMarks(1, false); g.marks.asking || g.lootPane.view == nil {
			t.Fatal("the box opened over the ten slots")
		}
		g.closeRPG()
	}
	g.pressUseKey(true)
	if g.passMarks(1, false); g.marks.asking || !g.stands.pane.open || g.stands.pane.at != at {
		t.Fatal("the box opened over the armour stand")
	}
	for _, key := range []int32{panelKey, levelUpKey} { // a level would start the scene again
		if g.playtestKeys(func(k int32) bool { return k == key }); g.rpg.open != rpgNone || !g.stands.pane.open {
			t.Fatal("the panel opened over the armour stand")
		}
	}
	g.escape()
	if g.passMarks(1, false); !g.noteOpen() {
		t.Fatal("the box did not come after the screens")
	}
	if g.playtestKeys(func(k int32) bool { return k == panelKey }); g.rpg.open != rpgNone {
		t.Error("the panel opened over the box")
	}
}

func TestATalkWaitsForTheNote(t *testing.T) {
	g, _ := marker(t)
	defer g.endMarks()
	if !g.questCalm() {
		t.Fatal("no talk could open before the box")
	}
	g.takeMark(nil, 60)
	if g.passMarks(0, false); g.questCalm() {
		t.Error("a talk may open over the box")
	}
}

// A keeper who runs on with W held gets no wwww in the note.
func TestAKeyHeldAtTheMarkIsNoLetter(t *testing.T) {
	g, _ := marker(t)
	defer g.endMarks()
	g.takeMark(nil, 60)
	g.passMarks(0, true)
	if g.passMarks(0, true); !g.noteOpen() || g.marks.note.Keep {
		t.Fatal("the box takes letters with a key still down")
	}
	if g.passMarks(0, false); !g.marks.note.Keep {
		t.Fatal("the box takes no letters")
	}
	if g.passMarks(0, true); !g.marks.note.Keep {
		t.Fatal("a letter typed ends the typing")
	}
	g.due9(t)
}

// due9 checks that F9 in the box marks nothing more.
func (g *game) due9(t *testing.T) {
	t.Helper()
	if g.pressMark(); g.marks.due {
		t.Error("F9 in the box marks again")
	}
}

func TestMarksAreOffUntilTurnedOn(t *testing.T) {
	g, path := marker(t)
	g.settings.Playtest = false
	if g.pressMark(); g.marks.due || g.said != markOffWords {
		t.Errorf("off: due %v, said %q", g.marks.due, g.said)
	}
	if (settings{}).Playtest {
		t.Error("on by default")
	}
	g.passMarks(1, false)
	g.endMarks()
	if _, err := os.Stat(filepath.Dir(path)); !os.IsNotExist(err) {
		t.Error("a folder was made with the marks off")
	}
}

// In a playtest scene everything is kept without the setting.
func TestASceneKeepsMarksWithoutTheSetting(t *testing.T) {
	g, _ := marker(t)
	g.settings.Playtest = false
	g.slow.path = filepath.Join(t.TempDir(), journal.MomentsFile)
	was := startSceneID
	t.Cleanup(func() { startSceneID = was })
	startSceneID = "crystal_troll"
	if g.pressMark(); !g.marks.due {
		t.Errorf("F9 marks nothing in a scene, and says %q", g.said)
	}
	for range 210 {
		g.passSlow(0.05, true)
	}
	if g.endSlow(); g.slow.out == nil {
		t.Error("no slow moment is written in a scene")
	}
	if !(settings{}).playtestKept() {
		t.Error("the journal of a scene's world is not kept")
	}
	startSceneID = ""
	if (settings{}).playtestKept() {
		t.Error("kept with no scene and the setting off")
	}
}

func TestPlaytestMarksAreTurnedOnAndKept(t *testing.T) {
	g := fighter()
	g.keepAt = filepath.Join(t.TempDir(), settingsFile)
	g.escape()
	g.choose(rowSettings)
	g.menu.set.turnTo(pagePlaytest)
	if g.menu.set.row != setPlaytest || g.picked(setPlaytest) {
		t.Fatalf("row %d, on %v", g.menu.set.row, g.picked(setPlaytest))
	}
	g.press(menuKeys{choose: true})
	if !g.settings.Playtest || !loadSettings(g.keepAt).Playtest {
		t.Error("the choice is not kept")
	}
	doc, err := os.ReadFile("../../docs/ui.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{playtestDescription, markOffWords, markKeptWords, markLaterWords, markLostWords, noteLabel} {
		if !strings.Contains(string(doc), w) {
			t.Errorf("the UI guide does not say %q", w)
		}
	}
}

// A folder that cannot be written stops nothing, and the player is told.
func TestAMarkThatCannotBeSavedIsTold(t *testing.T) {
	g, _ := marker(t)
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	g.marks.path = filepath.Join(file, journal.MarksFile)
	g.takeMark(shotOf(), 60)
	g.marks.out.Close(5 * time.Second)
	if g.passMarks(0, false); g.said != markLostWords || g.marks.sign != 0 {
		t.Errorf("said %q, the sign shows for %v", g.said, g.marks.sign)
	}
}

func TestTheMarkKeyIsFree(t *testing.T) {
	// Function keys the game, its graphics library or Windows uses.
	for _, k := range []int32{rl.KeyF3, rl.KeyF6, rl.KeyF10, rl.KeyF11, rl.KeyF12} {
		if markKey == k {
			t.Errorf("F9's key is %d, which is used", k)
		}
	}
	for _, rk := range rpgKeys {
		if rk.key == markKey {
			t.Error("a menu has the key")
		}
	}
}

func TestTheNoteBoxAndThePageButtonsFit(t *testing.T) {
	for _, win := range [][2]int{{1024, 600}, {1280, 720}, {1366, 768}, {1920, 1080}, {2560, 1440}, {1024, 768}} {
		for z := range uiSizes {
			sc := ui.AutoScale(win[0], win[1], uiSizeOffsets[z])
			w, h := float32(win[0])/sc, float32(win[1])/sc
			box, thumb, line := noteBox(w, h)
			if box.X < 0 || box.Y < 0 || thumb.Y+thumb.H > line.Y-20 || line.Y+line.H > box.Y+box.H-40 {
				t.Errorf("%v %s: the box %+v, picture %+v, line %+v", win, uiSizeWords[z], box, thumb, line)
			}
			p := paneRect(w, h)
			// The buttons start after the title.
			if at := pageButtons(p)[0].X; at < p.X+132+wideText("SETTINGS", ui.Title, ui.Strong)+16 {
				t.Errorf("%v %s: the first page button is at %v of the pane, over the title", win, uiSizeWords[z], at-p.X)
			}
		}
	}
}

func TestMarkPixelsOnA4KScreen(t *testing.T) {
	pixels := make([]byte, 3840*2160*4)
	last := len(pixels) - 1
	pixels[last] = 255
	shot := markPixels(&rl.Image{Width: 3840, Height: 2160, Data: unsafe.Pointer(&pixels[0]), Format: rl.UncompressedR8g8b8a8})
	pixels[last] = 0
	if shot.Pix[last] != 255 {
		t.Fatal("mark did not retain its own pixels")
	}
}

func TestLocalMarkUsesServerName(t *testing.T) {
	old := playerName
	defer func() { playerName = old }()
	playerName = ""
	g, _ := marker(t)
	if got := g.markNow(time.Now(), 60).Keeper; got != "Player" {
		t.Fatalf("keeper %q", got)
	}
}
