package main

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	kit "github.com/TysonLabs/emberkeep/cmd/internal/ui"

	"github.com/TysonLabs/emberkeep/internal/client"
	"github.com/TysonLabs/emberkeep/internal/host"
	"github.com/TysonLabs/emberkeep/internal/logfile"
	"github.com/TysonLabs/emberkeep/internal/server"
)

const (
	winW, winH = 720, 470 // the canvas the screens of today are drawn on

	nameMax = 24
	addrMax = 80
	passMax = 64
)

var (
	paper = rl.NewColor(24, 22, 26, 255)
	panel = rl.NewColor(60, 56, 62, 255)
	ink   = rl.NewColor(236, 228, 214, 255)
	dim   = rl.NewColor(150, 142, 132, 255)
	ember = rl.NewColor(255, 138, 36, 255)
	glow  = rl.NewColor(255, 170, 80, 255)
	bad   = rl.NewColor(232, 96, 80, 255)
)

// wrap breaks a line into lines of at most width letters, at spaces.
func wrap(text string, width int) []string {
	var out []string
	line := ""
	for _, word := range strings.Fields(text) {
		if line != "" && len(line)+1+len(word) > width {
			out = append(out, line)
			line = ""
		}
		if line != "" {
			line += " "
		}
		line += word
	}
	if line != "" {
		out = append(out, line)
	}
	return out
}

// The screens of the launcher.
type screen int

const (
	atHome      screen = iota // the name, and the three ways to play
	atJoin                    // the address of a server to join
	atHost                    // before a server is started
	atHosting                 // a server is running
	atFiles                   // where the game's files are kept
	atBackups                 // the copies of a world
	atWorlds                  // the list of worlds
	atWorldName               // a name for a new world, or a new name for one
)

// field is a line of text the player types.
type field struct {
	label  string
	text   string
	max    int
	secret bool // shown as stars
}

// ui is what the window is showing and what it has started.
type ui struct {
	f   *flow
	dir string

	at                             screen
	name, addr, joinPass, hostPass field
	path                           field  // on the files screen: the folder to move the game to
	files                          string // the folder noted in the settings, "" for the launcher's own
	aboutAt                        time.Time
	aboutOf, aboutText             string
	focus                          *field

	game *proc // the game, while it runs
	srv  *proc // the server, while this launcher hosts
	info *served

	msg    string // what last went wrong, or was done
	msgBad bool

	worlds   []world // the list of worlds
	world    string  // the id of the one that is chosen
	backOf   string  // the id of the world whose copies are shown
	wname    field   // on the name screen
	renaming bool    // the name screen renames the chosen world; if not, it makes a new one
	removing bool    // the player is asked about removing the chosen world

	picker    *picker // the window for choosing a folder, while it is open
	backTo    screen  // the screen WORLD BACKUPS was opened from
	restoring string  // the copy the player is asked about putting back
	askedAt   time.Time
	askedBusy bool // whether another server answered when last asked

	// solo says the server is for a game played alone; waiting, that the
	// game starts when that server has opened the world.
	solo, waiting bool
	waitFrom      time.Time

	recent  []recent // the servers joined before, the latest first
	joining string   // the address typed for the game that runs, until its server lets it in

	kit  *kit.Kit     // the UI kit, while there is a window
	back rl.Texture2D // the backdrop
	quit bool         // Esc on Home asked to end the launcher
}

func newUI(f *flow, dir string) *ui {
	set := loadSettings(dir)
	if set.Name == "" {
		set.Name = "Player"
	}
	u := &ui{
		f: f, dir: dir,
		name:     field{label: "Your name", text: set.Name, max: nameMax},
		addr:     field{label: "The server's address", text: set.Join, max: addrMax},
		joinPass: field{label: "Password, if the server has one", max: passMax, secret: true},
		hostPass: field{label: "A password for your server (may be empty)", max: passMax, secret: true},
		path:     field{label: "Move the game to this folder (choose it, or type its path)", max: pathMax},
		files:    set.Files,
		wname:    field{label: "The world's name", max: nameMax},
		worlds:   tidyWorlds(set.Worlds), // settings that were never written have no list
	}
	u.world = chosenWorld(u.worlds, set.World)
	u.backOf = u.world
	u.focus = &u.name
	u.recent = set.Recent
	return u
}

// player gives the name as a server takes it, and whether it is one.
func (u *ui) player() (string, bool) { return server.CleanName(u.name.text) }

func (u *ui) say(msg string, isBad bool) { u.msg, u.msgBad = msg, isBad }

// remember keeps the name and the address for the next run.
func (u *ui) remember() {
	if err := u.save(); err != nil {
		fmt.Fprintln(stderr, "launcher: the settings were not saved:", err)
	}
}

// save writes the settings as they are now.
func (u *ui) save() error {
	name, _ := u.player()
	return (settings{Name: name, Join: strings.TrimSpace(u.addr.text), Recent: u.recent, Files: u.files, Worlds: u.worlds, World: u.world}).save(u.dir)
}

// join starts the game on the server whose address is typed. The server
// goes in the list of those joined before once it has let the game in:
// an address that was wrong, or a password that was, adds nothing.
func (u *ui) join() {
	addr, err := client.Address(u.addr.text)
	if err != nil {
		return
	}
	before := u.game
	u.play(addr, u.joinPass.text)
	if u.game != nil && u.game != before {
		u.joining = strings.TrimSpace(u.addr.text)
	}
}

// joined puts the server the game is on first in the list of those joined
// before, once, when the server has let the game in.
func (u *ui) joined() {
	if u.joining == "" || u.game == nil || !u.game.letIn() {
		return
	}
	u.recent = addRecent(u.recent, u.joining, time.Now())
	u.joining = ""
	u.remember()
}

// play starts the game: alone, or on the server at an address.
func (u *ui) play(join, password string) {
	s := u.f.status()
	name, ok := u.player()
	if s.stage != ready || !ok || u.game != nil {
		return
	}
	u.remember()
	g, err := startGame(s.path, u.dir, choice{name: name, join: join, password: password})
	if err != nil {
		llog.Printf("the game %s could not be started: %v", s.path, err)
		// A new version that cannot even be started: go back one.
		if u.f.store.Ran(s.version) || !u.goBack(s.version) {
			u.say("The game could not be started: "+err.Error(), true)
		}
		return
	}
	g.version, g.proven = s.version, u.f.store.Ran(s.version)
	u.game = g
	llog.Printf("started the game %s with %q, process %d", s.path, gameArgs(u.dir, choice{name: name, join: join}), g.cmd.Process.Pid)
	u.say("The game is running.", false)
}

// host starts a server on this computer for others to join.
func (u *ui) host() {
	if u.serve(u.hostPass.text, "") {
		u.at = atHosting
	}
}

// serve starts the server program on the world, and says whether it did.
// addr is where it listens: with none, on every address of this computer.
func (u *ui) serve(password, addr string) bool {
	s := u.f.status()
	if s.stage != ready || s.server == "" || u.srv != nil {
		return false
	}
	// A version that has not opened this world before gets a copy of it
	// first. With no copy the server is not started: a world is worth more
	// than an evening.
	home := u.home()
	copied, err := backupWorld(home, s.version, time.Now())
	if err != nil {
		llog.Printf("the world could not be copied before version %s opens it: %v", s.version, err)
		u.say("The world could not be copied before this version opens it, so it was not opened: "+err.Error(), true)
		return false
	}
	if copied != "" {
		llog.Printf("copied the world to %s before version %s opens it", filepath.Join(backupsDir(home), copied), s.version)
	}
	p, info, err := startServer(s.server, u.dir, home, password, addr)
	if err != nil {
		llog.Printf("the server %s could not be started: %v", s.server, err)
		u.say("The server could not be started: "+err.Error(), true)
		return false
	}
	if err := hosted(home, s.version); err != nil {
		llog.Printf("the version that opened the world was not noted: %v", err)
	}
	llog.Printf("started the server %s, process %d, listening on %q, on the world %q in %s", s.server, p.cmd.Process.Pid, addr, u.named(u.world), home)
	u.srv, u.info = p, info
	u.say("", false)
	if copied != "" {
		u.say("Your world was copied before version "+s.version+" opened it. WORLD BACKUPS lists the copies.", false)
	}
	return true
}

// local is the address of a server this launcher started, for a game on
// the same computer.
func local() string { return fmt.Sprintf("127.0.0.1:%d", host.DefaultPort) }

// watch sees to the programs that have ended.
func (u *ui) watch() {
	if u.game != nil {
		over, err := u.game.ended()
		u.joined() // after ended: a game that has ended has said all it will
		g, ran := u.game, time.Since(u.game.began)
		if !g.proven && (ran >= startWindow || (over && err == nil)) {
			// This version starts on this computer: it is never taken
			// for one that does not.
			g.proven = u.f.store.MarkRan(g.version) == nil
		}
		if over {
			u.joining = ""
			u.game = nil
			how := judge(err, ran, g.proven, g.said.lastLine())
			if err != nil {
				llog.Printf("%s (%v)", g.why("The game"), err)
			}
			switch how {
			case endedWell:
				llog.Printf("the game ended")
				u.say("", false)
			case endedOlder:
				u.say("The server is newer than this game. Looking for a newer version...", true)
				u.f.again()
			case endedUnstarted:
				if !u.goBack(g.version) {
					u.say(g.why("The game"), true)
				}
			default:
				u.say(g.why("The game"), true)
			}
		}
	}
	if u.srv != nil {
		if over, err := u.srv.ended(); over {
			llog.Printf("%s (%v)", u.srv.why("The server"), err)
			u.say(u.srv.why("The server"), true)
			u.srv, u.info = nil, nil
			if !u.solo {
				u.at = atHost
			}
		}
	}
	u.watchSolo()
}

// stopServer saves the world and stops the server this launcher started.
func (u *ui) stopServer() {
	if u.srv == nil {
		return
	}
	if err := u.srv.stop(stopTime); err != nil {
		llog.Printf("%s (%v)", u.srv.why("The server"), err)
		u.say(u.srv.why("The server"), true)
	} else {
		llog.Printf("the server saved the world and stopped")
		u.say("The server saved the world and stopped.", false)
	}
	u.srv, u.info = nil, nil
}

// fields gives the fields of the screen being shown, in order.
func (u *ui) fields() []*field {
	switch u.at {
	case atHome:
		return []*field{&u.name}
	case atJoin:
		return []*field{&u.addr, &u.joinPass}
	case atHost:
		return []*field{&u.hostPass}
	case atFiles:
		return []*field{&u.path}
	case atWorldName:
		return []*field{&u.wname}
	}
	return nil
}

func (u *ui) show(at screen) {
	u.at = at
	u.focus = nil
	if f := u.fields(); len(f) > 0 {
		u.focus = f[0]
	}
}

// typing puts what was typed this frame into the field in use.
func (u *ui) typing() {
	fields := u.fields()
	if len(fields) == 0 {
		return
	}
	if rl.IsKeyPressed(rl.KeyTab) {
		for i, f := range fields {
			if f == u.focus {
				u.focus = fields[(i+1)%len(fields)]
				break
			}
		}
	}
	if u.focus == nil {
		return
	}
	var typed []rune
	for c := rl.GetCharPressed(); c != 0; c = rl.GetCharPressed() {
		typed = append(typed, c)
	}
	command := rl.IsKeyDown(rl.KeyLeftControl) || rl.IsKeyDown(rl.KeyRightControl) ||
		rl.IsKeyDown(rl.KeyLeftSuper) || rl.IsKeyDown(rl.KeyRightSuper)
	if command && rl.IsKeyPressed(rl.KeyV) {
		typed = []rune(strings.TrimSpace(rl.GetClipboardText()))
	} else if command {
		typed = nil
	}
	back := 0
	if rl.IsKeyPressed(rl.KeyBackspace) || rl.IsKeyPressedRepeat(rl.KeyBackspace) {
		back = 1
	}
	u.focus.text = typeInto(u.focus.text, typed, back, u.focus.max)
}

// Drawing. Each of these draws one thing and says whether it was clicked.

func (u *ui) drawField(f *field, x, y, w int32) {
	box := rl.NewRectangle(float32(x), float32(y+22), float32(w), 36)
	if rl.IsMouseButtonPressed(rl.MouseButtonLeft) && rl.CheckCollisionPointRec(rl.GetMousePosition(), box) {
		u.focus = f
	}
	rl.DrawText(f.label, x, y, 16, dim)
	rl.DrawRectangleRec(box, panel)
	text := f.text
	if f.secret {
		text = strings.Repeat("*", len([]rune(text)))
	}
	for rl.MeasureText(text, 20) > w-28 && len(text) > 0 {
		text = text[1:] // the end of a long text is what is shown
	}
	rl.DrawText(text, x+10, y+30, 20, ink)
	if u.focus == f {
		rl.DrawRectangleLinesEx(box, 2, ember)
		if int(rl.GetTime()*2)%2 == 0 {
			rl.DrawRectangle(x+12+rl.MeasureText(text, 20), y+29, 2, 22, ink)
		}
	}
}

// selectRecent types a remembered server's address. A password belongs to
// one server, so one typed for another server is cleared: it is not sent
// to this one. A click on the server already typed keeps it.
func (u *ui) selectRecent(addr string) {
	if !strings.EqualFold(strings.TrimSpace(u.addr.text), addr) {
		u.joinPass.text = ""
	}
	u.addr.text, u.focus = addr, &u.joinPass
}

// drawRecent draws the servers joined before, the latest first. A click on
// one types its address, and puts the keyboard in the password.
func (u *ui) drawRecent(now time.Time) {
	if len(u.recent) == 0 {
		return
	}
	rl.DrawText("Joined before", left, 306, 16, dim)
	for i, r := range u.recent {
		if i == recentShown {
			break
		}
		x := int32(left + i*(third+gap))
		box := rl.NewRectangle(float32(x), 328, third, 46)
		over := rl.CheckCollisionPointRec(rl.GetMousePosition(), box)
		rl.DrawRectangleRec(box, panel)
		if over {
			rl.DrawRectangleLinesEx(box, 2, ember)
		}
		addr := r.Addr
		for rl.MeasureText(addr, 16) > third-20 && len(addr) > 1 {
			addr = addr[:len(addr)-1] // the start of a long address is what is shown
		}
		rl.DrawText(addr, x+10, 334, 16, ink)
		rl.DrawText(ago(r.At, now), x+10, 354, 16, dim)
		if over && rl.IsMouseButtonReleased(rl.MouseButtonLeft) {
			u.selectRecent(r.Addr)
		}
	}
}

func button(label string, x, y, w int32, can bool) bool {
	return press(label, x, y, w, 48, can)
}

// press is a button of any height.
func press(label string, x, y, w, h int32, can bool) bool {
	box := rl.NewRectangle(float32(x), float32(y), float32(w), float32(h))
	over := can && rl.CheckCollisionPointRec(rl.GetMousePosition(), box)
	face, word := panel, dim
	if can {
		face, word = ember, paper
		if over {
			face = glow
		}
	}
	rl.DrawRectangleRec(box, face)
	rl.DrawText(label, x+(w-rl.MeasureText(label, 20))/2, y+(h-20)/2, 20, word)
	return over && rl.IsMouseButtonReleased(rl.MouseButtonLeft)
}

func lines(text string, x, y int32, colour rl.Color) {
	for i, line := range wrap(text, 62) {
		rl.DrawText(line, x, y+int32(i*26), 20, colour)
	}
}

const (
	left   = 42
	third  = 200 // the width of one of three buttons
	gap    = 18
	row    = 388 // where the buttons are
	second = left + third + gap
	last   = second + third + gap
)

// frame draws the window once and does what the player asked.
func (u *ui) frame() {
	u.watch()
	u.chosen()
	u.typing()
	if rl.IsKeyPressed(rl.KeyEscape) {
		u.escape()
	}
	// Watching a game can reject the version that just ended and go back to
	// the one before it. Read the status afterwards so this frame's version
	// line describes the version now in use.
	s := u.f.status()
	rl.ClearBackground(rl.Color(kit.Ground))
	k := u.kit
	k.SetScale(kit.AutoScale(rl.GetScreenWidth(), rl.GetScreenHeight(), 0))
	k.Begin()
	u.backdrop()
	u.sidebar(s, u.game == nil && u.srv == nil)
	u.onCanvas(func() { u.screen(s) })
	u.hints()
	k.End()
}

// screen draws the screen of today that is open, on the canvas.
func (u *ui) screen(s status) {
	_, named := u.player()
	free := s.stage == ready && u.game == nil && !u.waiting
	enter := rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeyKpEnter)

	if u.msg != "" {
		colour := dim
		if u.msgBad {
			colour = bad
		}
		if u.at == atBackups || u.at == atWorlds && !u.removing {
			// The list has the middle of this screen.
			rl.DrawText(u.msg, left, winH-26, 16, colour)
		} else {
			lines(u.msg, left, 322, colour)
		}
	}

	switch u.at {
	case atHome:
		colour := ink
		if s.stage == failed {
			colour = bad
		}
		lines(s.note, left, 124, colour)
		if s.stage == downloading && s.of > 0 {
			rl.DrawRectangle(left, 190, winW-2*left, 14, panel)
			rl.DrawRectangle(left, 190, int32(float64(winW-2*left)*float64(s.done)/float64(s.of)), 14, ember)
			rl.DrawText(fmt.Sprintf("%.1f of %.1f MB", float64(s.done)/(1<<20), float64(s.of)/(1<<20)), left, 210, 16, dim)
		}
		u.drawField(&u.name, left, 236, 300)
		if !named {
			rl.DrawText("1 to 24 letters, digits, spaces, - or _", left, 298, 16, bad)
		}
		// Where the logs are, for a player who is asked to send one.
		if button("LOGS", winW-left-96, 30, 96, true) {
			if err := openFolder(logfile.Dir(u.dir)); err != nil {
				llog.Printf("the logs folder could not be shown: %v", err)
				u.say("The logs are in "+logfile.Dir(u.dir), false)
			}
		}
		if button("FILES", winW-left-96-12-96, 30, 96, true) {
			u.say("", false)
			u.show(atFiles)
		}
		// The world PLAY ALONE and HOST A GAME open. The button opens the list.
		rl.DrawText("Your world (press it)", last, 236, 16, dim)
		if press(u.named(u.world), last, 258, third, 36, true) {
			u.say("", false)
			u.removing = false
			u.show(atWorlds)
		}
		if s.rejected != "" && s.stage == ready {
			// The note on this screen names the version. The button stays
			// clear of the title.
			if button("TRY AGAIN", winW-left-96-12-96-12-140, 30, 140, u.game == nil && u.srv == nil) {
				u.tryAgain()
			}
		}
		if button("PLAY ALONE", left, row, third, free && named) || (enter && free && named) {
			u.alone()
		}
		if button("HOST A GAME", second, row, third, free && named && s.server != "") {
			u.show(atHost)
			if u.srv != nil {
				u.at = atHosting
			}
		}
		if button("JOIN A GAME", last, row, third, free && named) {
			u.show(atJoin)
		}
		hint := "Enter plays alone. Your world is saved when you close the game."
		if s.stage == ready && s.server == "" {
			hint = "This version has no server program for this kind of computer."
		}
		rl.DrawText(hint, left, winH-26, 16, dim)

	case atFiles:
		rl.DrawText("The game's files", left, 124, 26, ink)
		kept := u.f.store.Dir
		for rl.MeasureText(kept, 18) > winW-2*left && len(kept) > 4 {
			kept = "..." + kept[4:] // the end of a long path is what is shown
		}
		rl.DrawText(kept, left, 162, 18, ink)
		rl.DrawText(u.about(time.Now()), left, 190, 16, dim)
		u.drawField(&u.path, left, 228, winW-2*left-third-gap)
		if button("CHOOSE FOLDER", last, 244, third, u.picker == nil) {
			u.choose()
		}
		rl.DrawText("Your settings, logs and hosted world stay in the launcher's folder.", left, 294, 16, dim)
		if button("OPEN FOLDER", left, row, third, true) {
			if err := openFolder(u.f.store.Dir); err != nil {
				llog.Printf("the game's folder could not be shown: %v", err)
				u.say("The folder could not be opened.", true)
			}
		}
		idle := u.game == nil && u.srv == nil && (s.stage == ready || s.stage == failed)
		// The check compares the files with the release and fetches again
		// what is damaged. The first screen shows how it goes.
		if button("CHECK FILES", winW-left-170, 30, 170, idle) {
			llog.Printf("a check of the files was asked for")
			u.f.again()
			u.say("", false)
			u.show(atHome)
		}
		can := idle && u.picker == nil && strings.TrimSpace(u.path.text) != ""
		if button("MOVE", second, row, third, can) || (enter && can) {
			u.moveTo()
		}
		if button("BACK", last, row, third, true) {
			u.say("", false)
			u.show(atHome)
		}

	case atJoin:
		rl.DrawText("Join a game", left, 124, 26, ink)
		u.drawField(&u.addr, left, 166, winW-2*left)
		u.drawField(&u.joinPass, left, 240, winW-2*left)
		_, err := client.Address(u.addr.text)
		can := free && named && err == nil
		if button("JOIN", left, row, third, can) || (enter && can) {
			u.join()
		}
		u.drawRecent(time.Now())
		if button("BACK", second, row, third, true) {
			u.show(atHome)
		}
		rl.DrawText("The host's window shows the address: numbers such as 192.168.1.20", left, winH-26, 16, dim)

	case atHost:
		rl.DrawText("Host a game", left, 124, 26, ink)
		lines("This computer runs the server. Keep it on, and this window open, while others play. The world is saved when you stop.", left, 162, dim)
		u.drawField(&u.hostPass, left, 250, winW-2*left)
		can := s.stage == ready && s.server != "" && u.srv == nil
		if button("START", left, row, third, can) || (enter && can) {
			u.host()
		}
		if button("BACK", second, row, third, true) {
			u.show(atHome)
		}
		if button("WORLD BACKUPS", last, row, third, true) {
			u.showBackups(u.world)
		}
		rl.DrawText("Anyone who can reach this computer can join, unless you set a password.", left, winH-26, 16, dim)

	case atWorlds:
		rl.DrawText("Your worlds", left, 124, 26, ink)
		open := u.worldOpen()
		if u.removing {
			lines("Remove "+u.named(u.world)+" from the list? Its files are not deleted: they are kept in the launcher's folder, under worlds/removed.", left, 170, ink)
			if button("YES, REMOVE IT", left, row, third+60, true) {
				u.dropWorld()
			}
			if button("NO", left+third+60+gap, row, third, true) {
				u.removing = false
			}
			break
		}
		for i, w := range u.worlds {
			y := int32(162 + i*36)
			colour, mark := ink, "PLAY THIS"
			if w.ID == u.world {
				colour, mark = ember, "CHOSEN"
			}
			rl.DrawText(w.Name, left, y+6, 20, colour)
			if press("BACKUPS", winW-left-150-12-120, y, 120, 30, true) {
				u.showBackups(w.ID)
			}
			if press(mark, winW-left-150, y, 150, 30, w.ID != u.world && !open) {
				u.chooseWorld(w.ID)
			}
		}
		const fourth = (winW - 2*left - 3*12) / 4
		if press("NEW WORLD", left, row, fourth, 48, !open && len(u.worlds) < worldsMax) {
			u.renaming, u.wname.text = false, ""
			u.say("", false)
			u.show(atWorldName)
		}
		if press("RENAME", left+fourth+12, row, fourth, 48, true) {
			u.renaming, u.wname.text = true, u.named(u.world)
			u.say("", false)
			u.show(atWorldName)
		}
		if press("REMOVE", left+2*(fourth+12), row, fourth, 48, !open && u.world != firstWorld) {
			u.say("", false)
			u.removing = true
		}
		if press("BACK", left+3*(fourth+12), row, fourth, 48, true) {
			u.say("", false)
			u.show(atHome)
		}
		if u.msg == "" {
			hint := "PLAY ALONE and HOST A GAME open the chosen world."
			if open {
				hint = "Close the game and stop the server to choose another world."
			} else if len(u.worlds) >= worldsMax {
				hint = fmt.Sprintf("The list holds %d worlds. Remove one to make another.", worldsMax)
			}
			rl.DrawText(hint, left, winH-26, 16, dim)
		}

	case atWorldName:
		title := "A new world"
		if u.renaming {
			title = "A new name for " + u.named(u.world)
		}
		rl.DrawText(title, left, 124, 26, ink)
		u.drawField(&u.wname, left, 180, 360)
		_, can := worldName(u.wname.text)
		if button("OK", left, row, third, can) || (enter && can) {
			u.nameWorld()
		}
		if button("CANCEL", second, row, third, true) {
			u.say("", false)
			u.show(atWorlds)
		}

	case atBackups:
		rl.DrawText("Backups of "+u.named(u.backOf), left, 124, 26, ink)
		if u.restoring != "" {
			lines("Put back the world of "+describe(u.restoring, time.Local)+"? The world as it is now is copied first, so you can undo this.", left, 170, ink)
			if button("YES, PUT IT BACK", left, row, third+60, true) {
				u.restore()
			}
			if button("NO", left+third+60+gap, row, third, true) {
				u.restoring = ""
			}
			break
		}
		list := backups(u.backHome())
		busy := u.worldBusy()
		if len(list) == 0 {
			lines("There are no copies yet. One is made by itself before a new version opens your world. BACK UP NOW makes one.", left, 170, dim)
		}
		for i, name := range list {
			if i == backupsShown {
				break
			}
			y := int32(166 + i*40)
			rl.DrawText(describe(name, time.Local), left, y+6, 20, ink)
			if press("PUT BACK", winW-left-130, y, 130, 32, busy == "") {
				u.say("", false)
				u.restoring = name
			}
		}
		if u.msg == "" {
			hint := busy
			if hint != "" && len(list) > 0 {
				hint += " Then a copy can be put back."
			} else if len(list) > backupsShown {
				hint = fmt.Sprintf("%d older copies are in the folder.", len(list)-backupsShown)
			} else {
				hint = ""
			}
			rl.DrawText(hint, left, winH-26, 16, dim)
		}
		if button("BACK UP NOW", left, row, third, true) {
			u.backUpNow()
		}
		if button("OPEN FOLDER", second, row, third, true) {
			if err := openFolder(backupsDir(u.backHome())); err != nil {
				llog.Printf("the backups folder could not be shown: %v", err)
				u.say("The folder could not be opened.", true)
			}
		}
		if button("BACK", last, row, third, true) {
			u.say("", false)
			u.show(u.backTo)
		}

	case atHosting:
		listening, addrs := false, []string(nil)
		if u.info != nil {
			listening, addrs = u.info.state()
		}
		if !listening {
			rl.DrawText("Starting your server...", left, 124, 26, ink)
			lines("A new world takes a few seconds to make.", left, 162, dim)
		} else {
			rl.DrawText("Your server is running", left, 124, 26, ink)
			rl.DrawText("Players on your network join at:", left, 166, 18, dim)
			if len(addrs) == 0 {
				addrs = []string{"this computer only: " + local()}
			}
			for i, a := range addrs {
				rl.DrawText(a, left, int32(192+i*30), 26, ember)
			}
		}
		can := listening && free && named
		if button("PLAY", left, row, third, can) || (enter && can) {
			u.play(local(), u.hostPass.text)
		}
		if button("STOP SERVER", second, row, third, u.srv != nil && u.game == nil) {
			u.saving()
			u.stopServer()
			u.show(atHost)
		}
		rl.DrawText("Closing this window saves the world and stops the server.", left, winH-26, 16, dim)
	}
}

// saving shows, at once, that the world is being saved: stopping a server
// can take a moment, and nothing else is drawn meanwhile.
func (u *ui) saving() {
	if !rl.IsWindowReady() {
		return // a launcher with no window, as in a test
	}
	rl.EndDrawing()
	rl.BeginDrawing()
	rl.ClearBackground(paper)
	rl.DrawText("EMBERKEEP", left, 30, 44, ember)
	rl.DrawText("Saving the world...", left, 124, 26, ink)
	rl.EndDrawing()
	rl.BeginDrawing()
	rl.ClearBackground(paper)
}

// window shows the launcher until the player closes it. It reports
// whether a newer launcher is to be started in its place. With snap it
// saves a picture of the window, of the screen named, and ends.
func window(u *ui, snap, snapOf, size string) (again bool, err error) {
	rl.SetTraceLogLevel(rl.LogWarning)
	rl.SetConfigFlags(rl.FlagVsyncHint | rl.FlagWindowResizable)
	rl.InitWindow(kit.RefWidth, kit.RefHeight, "Emberkeep")
	defer rl.CloseWindow()
	if !rl.IsWindowReady() {
		return false, errors.New("could not open a window")
	}
	rl.SetWindowMinSize(kit.MinWidth, kit.MinHeight)
	if w, h, ok := snapSize(size); ok {
		rl.SetWindowSize(w, h)
	}
	u.kit = kit.Load(1)
	defer u.kit.Unload()
	if img := rl.LoadImageFromMemory(".png", backdropPNG, int32(len(backdropPNG))); img.Data != nil {
		u.back = rl.LoadTextureFromImage(img)
		rl.UnloadImage(img)
		defer rl.UnloadTexture(u.back)
	}
	rl.SetTargetFPS(60)
	rl.SetExitKey(0) // Escape does not close a window with fields in it
	defer u.stopServer()
	defer func() { u.picker.close() }() // the window for a folder does not outlive this one
	settled, asked := 0, false
	for !rl.WindowShouldClose() && !u.quit {
		s := u.f.status()
		if s.stage == restarting {
			return true, nil
		}
		rl.BeginDrawing()
		u.frame()
		rl.EndDrawing()
		if snap == "" || (s.stage != ready && s.stage != failed) {
			continue
		}
		// For a picture: go to the screen asked for, and wait until it
		// shows what it will show.
		if !asked {
			asked = true
			switch snapOf {
			case "join":
				u.show(atJoin)
			case "host":
				u.show(atHost)
			case "files":
				u.show(atFiles)
			case "backups":
				u.showBackups(u.world)
			case "worlds":
				u.show(atWorlds)
			case "hosting":
				u.host()
			}
		}
		if snapOf == "hosting" && u.srv != nil && rl.GetTime() < 90 {
			if listening, _ := u.info.state(); !listening {
				continue
			}
		}
		if settled++; settled > 3 {
			img := rl.LoadImageFromScreen()
			saved := rl.ExportImage(*img, snap)
			rl.UnloadImage(img)
			if !saved {
				return false, fmt.Errorf("could not save the picture to %s", snap)
			}
			return false, nil
		}
	}
	if u.srv != nil {
		rl.BeginDrawing()
		u.saving()
		rl.EndDrawing()
	}
	return false, nil
}
