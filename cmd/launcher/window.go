package main

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/prefs"
	kit "github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/cmd/internal/winkeep"

	"github.com/TysonLabs/emberkeep/internal/client"
	"github.com/TysonLabs/emberkeep/internal/host"
	"github.com/TysonLabs/emberkeep/internal/lan"
	"github.com/TysonLabs/emberkeep/internal/server"
	"github.com/TysonLabs/emberkeep/internal/version"
)

const (
	nameMax = 24
	addrMax = 80
	passMax = 64
)

// The screens of the launcher.
type screen int

const (
	atHome      screen = iota // the chosen world with PLAY, and playing with friends
	atJoin                    // the address of a server to join
	atHost                    // before a server is started
	atHosting                 // a server is running
	atFiles                   // where the game's files are kept
	atBackups                 // the copies of a world
	atWorlds                  // the list of worlds
	atWorldName               // a name for a new world, or a new name for one
	atName                    // the player's name: on the first start, or to change it
	atNews                    // What's new: the notes of each version
)

// field is a line of text the player types.
type field struct {
	text string
	max  int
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
	solo, waiting       bool
	waitFrom            time.Time
	wasBusy, wasPlaying bool // something ran when keepUp last looked

	recent  []recent // the servers joined before, the latest first
	joining string   // the address typed for the game that runs, until its server lets it in
	calling string   // the name to keep for that game, or ""

	net        *homeNet    // finding games at home; nil for none
	found      []lan.Found // the games open on the home network now
	cardsAt    time.Time   // when the cards of Friends last moved
	earlyPress bool        // the press of now began before the cards were still
	noEnter    bool        // the keyboard was taken off a part of Friends: Enter alone joins nothing

	kit  *kit.Kit // the UI kit, while there is a window
	art  gallery  // the launcher's own pictures
	pics pictures // the worlds' pictures
	quit bool     // Esc on Home asked to end the launcher

	ff         friendFields // what Friends and hosting show and ask
	nameCard   kit.Field    // the name on the name card
	firstRun   bool         // no name was ever kept: the name card comes first
	nameOpened bool         // the name card opened during this frame: do not reuse its key press
	tab        tab          // the part of Settings that is open
	moving     bool         // Settings shows the row for a new folder of the game
	folder     kit.Field    // the new folder of the game, as typed or chosen
	worldCard  kit.Field    // the name on the world's name screen
	avatar     string       // the player's picture, one of avatars
	cardAvatar string       // and the one chosen on the name card
	prefs      prefs.Prefs  // the choices of the game that Settings shows
	prefsPath  string       // the game's settings file, or "" for none
	prefsOld   bool         // a game runs, which may change them
	loud       bool         // the volume was moved and is not kept yet
	drawer     bool         // the drawer for grown-ups is open on Worlds

	playedAt      map[string]played // when each world was last played
	begun         bool              // the world list is explicit
	firstFromHome bool
	starting      bool // the name screen names the first world

	notes      []note     // What's new, newest first
	build      string     // this launcher's version, which a "next" note is shown as
	high       highlights // the pictures of the newest version
	newsTab    int        // the open tab of What's New
	newsOlder  bool       // the list shows the older versions too
	seenNews   string     // the version whose news was opened last
	newsAt     int        // the note What's new shows
	newsScroll float32    // how far its notes are scrolled
	newsTall   float32    // how tall its notes were when last drawn
}

func newUI(f *flow, dir string) *ui {
	set, listed := loadSettingsAndWorlds(dir)
	firstRun := set.Name == ""
	if set.Name == "" {
		set.Name = "Player"
	}
	u := &ui{
		f: f, dir: dir,
		name:     field{text: set.Name, max: nameMax},
		addr:     field{text: set.Join, max: addrMax},
		joinPass: field{max: passMax},
		hostPass: field{max: passMax},
		path:     field{max: pathMax},
		files:    set.Files,
		wname:    field{max: nameMax},
		worlds:   tidyWorlds(set.Worlds), // settings that were never written have no list
	}
	u.begun = listed
	u.firstRun = firstRun
	u.world = chosenWorld(u.worlds, set.World)
	u.backOf = u.world
	u.recent, u.seenNews, u.avatar = nameGames(set.Recent), set.SeenNews, set.Avatar
	u.prefs = prefs.Load("") // until window says where the game keeps them
	u.notes, u.build = loadNotes(), version.Version
	u.high = highlightsOf(u.notes, u.build)
	return u
}

// player gives the name as a server takes it, and whether it is one.
func (u *ui) player() (string, bool) { return server.CleanName(u.name.text) }

func (u *ui) say(msg string, isBad bool) { u.msg, u.msgBad = msg, isBad }

// remember keeps the name and the address for the next run, and says
// whether it could be kept.
func (u *ui) remember() bool {
	if err := u.save(); err != nil {
		fmt.Fprintln(stderr, "launcher: the settings were not saved:", err)
		return false
	}
	return true
}

// save writes the settings as they are now.
func (u *ui) save() error {
	name, _ := u.player()
	s := settings{Name: name, Join: strings.TrimSpace(u.addr.text), Recent: u.recent, Files: u.files, Worlds: u.worlds, World: u.world, SeenNews: u.seenNews, Avatar: u.avatar}
	// An absent list already means the first world to older launchers.
	if u.noWorld() {
		s.Worlds, s.World = nil, ""
	}
	return s.save(u.dir)
}

// join starts the game on the server whose address is typed. The server
// goes in the list of those joined before once it has let the game in:
// an address that was wrong, or a password that was, adds nothing.
func (u *ui) join() {
	addr, err := client.Address(strings.TrimSpace(u.addr.text))
	if err != nil {
		return
	}
	before := u.game
	u.play(addr, u.joinPass.text)
	if u.game != nil && u.game != before {
		u.joining, u.calling = strings.TrimSpace(u.addr.text), ""
		if u.ff.grown {
			u.calling = u.ff.name.Text
		}
	}
}

// joined puts the server the game is on first in the list of those joined
// before, once, when the server has let the game in.
func (u *ui) joined() {
	if u.joining == "" || u.game == nil || !u.game.letIn() {
		return
	}
	u.recent = nameGames(addRecent(u.recent, u.joining, time.Now()))
	if strings.TrimSpace(u.calling) != "" {
		u.recent = keepRecent(u.recent, u.joining, u.calling)
	}
	u.joining, u.calling = "", ""
	u.remember()
}

// play starts the game: alone, or on the server at an address.
func (u *ui) play(join, password string) {
	s := u.f.status()
	name, ok := u.player()
	if s.stage != ready || !ok || u.game != nil {
		return
	}
	// A solo server can become ready during a slider drag.
	if u.loud {
		u.keepVolume()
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

// host starts a server on this computer for others to join, with password.
func (u *ui) host(password string) {
	if u.serve(password, "") {
		// Keep the password of the server that actually started. In
		// particular, Home starts one without a password even if Friends
		// still held one from an earlier visit.
		u.hostPass.text, u.ff.hostPass.Text = password, password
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
	p, info, err := startServer(s.server, u.dir, home, password, addr, prefs.Load(u.prefsPath).Playtest)
	if err != nil {
		llog.Printf("the server %s could not be started: %v", s.server, err)
		u.say("The server could not be started: "+err.Error(), true)
		return false
	}
	if err := hosted(home, s.version); err != nil {
		llog.Printf("the version that opened the world was not noted: %v", err)
	}
	llog.Printf("started the server %s, process %d, listening on %q, on the world %q in %s", s.server, p.cmd.Process.Pid, addr, u.named(u.world), home)
	p.version = s.version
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
				u.olderGame()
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
			why := u.srv.why("The server")
			u.srv, u.info = nil, nil
			if !u.solo {
				u.dismissQuestions()
				u.show(atHost)
			}
			u.say(why, true)
		}
	}
	u.watchSolo()
}

// stopServer saves the world and stops the server this launcher started.
func (u *ui) stopServer() {
	if u.srv == nil {
		return
	}
	if u.net != nil {
		u.net.closeHost() // nobody new comes while the world is saved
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

func (u *ui) show(at screen) {
	if u.loud { // a volume that was still being moved is kept
		u.keepVolume()
	}
	if u.at != at {
		u.dropFocus()
		u.noEnter = false
	}
	u.at = at
}

// dropFocus takes the keyboard off every part. A question does it when it
// opens: the Enter that asked it must not also answer it.
func (u *ui) dropFocus() {
	if u.kit != nil {
		u.kit.DropFocus()
	}
}

// Drawing. Each of these draws one thing and says whether it was clicked.

// selectRecent types a remembered server's address. A password belongs to
// one server, so one typed for another server is cleared: it is not sent
// to this one. A click on the server already typed keeps it.
func (u *ui) selectRecent(addr string) {
	if !strings.EqualFold(strings.TrimSpace(u.addr.text), addr) {
		u.joinPass.text = ""
	}
	u.addr.text = addr
	u.ff.addr.Text, u.ff.joinPass.Text = addr, u.joinPass.text
}

// frame draws the window once and does what the player asked.
func (u *ui) frame() {
	u.pics.take()
	u.watch()
	u.meet()
	u.keepUp(time.Now())
	u.chosen()
	if rl.IsKeyPressed(rl.KeyEscape) {
		u.escape()
	}
	// Watching a game can reject the version that just ended and go back to
	// the one before it. Read the status afterwards so this frame's version
	// line describes the version now in use.
	s := u.f.status()
	u.followPrefs()
	rl.ClearBackground(slate.Ground)
	k := u.kit
	k.SetScale(kit.AutoScale(rl.GetScreenWidth(), rl.GetScreenHeight(), prefs.SizeOffsets[u.prefs.Size]))
	k.Begin()
	u.backdrop()
	// Alt+Enter is full screen: it plays nothing.
	enter := (rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeyKpEnter)) && !altDown()
	switch u.at {
	case atHome:
		u.drawHome(s, enter)
	case atName:
		u.drawName(enter)
	case atJoin, atHost:
		u.drawFriends(s, enter)
	case atHosting:
		u.drawHosting(s, enter)
	case atWorlds:
		u.drawWorlds(s, enter)
	case atWorldName:
		u.drawWorldName(enter)
	case atFiles:
		u.drawSettings(s, enter)
	case atBackups:
		u.drawBackups(enter)
	case atNews:
		u.drawNews(s)
	}
	// The sidebar is drawn last, so that Tab goes to the page first. A page
	// that opened another one this frame is drawn next frame.
	if !(u.firstRun && u.at == atName) {
		u.sidebar(s, !u.busy())
	}
	u.hints()
	k.End()
}

// saving shows, at once, that the world is being saved: stopping a server
// can take a moment, and nothing else is drawn meanwhile.
func (u *ui) saving() {
	if !rl.IsWindowReady() || rl.IsWindowMinimized() {
		return // a launcher with no window, as in a test, or one nobody sees
	}
	k := u.kit
	for range 2 { // both buffers, so it shows whichever is presented
		rl.EndDrawing()
		rl.BeginDrawing()
		rl.ClearBackground(slate.Ground)
		k.Begin()
		u.backdrop()
		word := "Saving the world…"
		k.Label((k.W()-k.Measure(word, kit.Title, kit.Strong))/2, k.H()/2-20, word, kit.Title, kit.Strong, slate.Gold)
		k.End()
	}
}

// window shows the launcher until the player closes it. It reports
// whether a newer launcher is to be started in its place. With snap it
// saves a picture of the window, of the screen named, and ends.
func window(u *ui, snap, snapOf, size string) (again bool, err error) {
	rl.SetTraceLogLevel(rl.LogWarning)
	// It runs while it is minimized too: a game it hosts begins and ends then.
	flags := uint32(rl.FlagVsyncHint | rl.FlagWindowResizable | rl.FlagMsaa4xHint | rl.FlagWindowAlwaysRun)
	if snap != "" {
		// A window with a title bar is made to fit under the menu bar of a
		// Mac: a picture of 1920x1080 would be lower than asked for.
		flags |= rl.FlagWindowUndecorated
	}
	rl.SetConfigFlags(flags)
	rl.InitWindow(kit.RefWidth, kit.RefHeight, "Emberkeep")
	defer rl.CloseWindow()
	if !rl.IsWindowReady() {
		return false, errors.New("could not open a window")
	}
	rl.SetWindowMinSize(kit.MinWidth, kit.MinHeight)
	if w, h, ok := snapSize(size); ok {
		rl.SetWindowSize(w, h)
	}
	// The window opens as it was left, and is kept when it closes. A
	// picture has a fixed window, and keeps nothing.
	var win winkeep.Watch
	kept := snap == ""
	if kept {
		path := filepath.Join(u.dir, winkeep.LauncherFile)
		win.Restore(path, false)
		defer func() {
			if err := winkeep.Save(path, win.Kept()); err != nil {
				llog.Printf("the launcher's window could not be kept: %v", err)
			}
		}()
	}
	u.kit = kit.Load(1)
	defer u.kit.Unload()
	u.startUp()
	u.kit.Use(slate)
	u.art = loadArt()
	defer u.art.unload()
	rl.SetTargetFPS(60)
	rl.SetExitKey(0) // Escape does not close a window with fields in it
	defer u.stopServer()
	defer u.pics.unload()
	if kept { // a picture asks nothing of the network
		u.net = newHomeNet()
		defer u.net.close()
	}
	defer func() { u.picker.close() }() // the window for a folder does not outlive this one
	settled, asked := 0, false
	for !rl.WindowShouldClose() && !u.quit {
		s := u.f.status()
		if s.stage == restarting {
			return true, nil
		}
		if rl.IsWindowMinimized() {
			// Nothing is seen, so nothing is drawn.
			u.watch()
			u.keepUp(time.Now())
			u.followPrefs()
			u.meet()
			rl.WaitTime(0.05)
			rl.PollInputEvents()
			continue
		}
		rl.BeginDrawing()
		u.frame()
		rl.EndDrawing()
		win.FollowFrame(kept, fullKey())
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
			case "join-found":
				u.preview(snapOf)
			case "address":
				u.show(atJoin)
				u.openGrown()
			case "files":
				u.openSettings(tabFiles)
			case "settings":
				u.openSettings(tabPlayer)
			case "settings-game":
				u.openSettings(tabGame)
			case "move":
				u.openSettings(tabFiles)
				u.startMove()
			case "backups":
				u.showBackups(u.world)
			case "update":
				// Home as it looks when a newer version is out.
				u.f.mu.Lock()
				u.f.st.newer = "99.0.0"
				u.f.mu.Unlock()
			case "failed":
				// Home as it looks after an update that failed.
				st := u.f.status()
				st.rejected, st.note = "2.6.1", held("2.6.1", st.version)
				u.f.set(st)
			case "player":
				u.openName()
			case "worlds":
				u.show(atWorlds)
			case "worlds-grownups":
				u.show(atWorlds)
				u.drawer = true
			case "worlds-remove", "news", "news-grownups":
				u.preview(snapOf)
			case "hosting":
				u.host("")
			case "name":
				u.firstRun = true
				u.openName()
			case "hosting-look":
				// The hosting screen as it looks, with a made-up address
				// and no server: for a picture where the port is taken.
				u.info = &served{listening: true, addrs: []string{"192.168.1.20:27400"}}
				u.at = atHosting
			}
		}
		if snapOf == "hosting" && u.srv != nil && rl.GetTime() < 90 {
			if listening, _ := u.info.state(); !listening {
				continue
			}
		}
		// The worlds' pictures are drawn first, as a player would see
		// them after a moment.
		if u.pics.busy() && rl.GetTime() < 60 {
			continue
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

// A snapshot must not save a world selection or mark the news as seen.
func (u *ui) preview(screen string) {
	switch screen {
	case "join-found":
		u.show(atJoin)
		u.found = []lan.Found{
			{Game: lan.Game{ID: "1", Host: "Dad", World: "Pine Hollow", Version: u.f.status().version}, Addr: "192.168.1.20:27400"},
			{Game: lan.Game{ID: "2", Host: "Maya", World: "Stonehaven", Version: u.f.status().version, Password: true}, Addr: "192.168.1.21:27400"},
		}
	case "worlds-remove":
		u.show(atWorlds)
		if len(u.worlds) > 1 {
			u.world = u.worlds[1].ID
			u.drawer, u.removing = true, true
		}
	case "news", "news-grownups":
		u.show(atNews)
		if screen == "news-grownups" {
			u.newsTab = newsGrown
		}
	}
}

// altDown says whether an Alt key is held.
func altDown() bool { return rl.IsKeyDown(rl.KeyLeftAlt) || rl.IsKeyDown(rl.KeyRightAlt) }

// fullKey says whether F11 or Alt+Enter was pressed: they make the window
// full screen without a border, and back, as in the game.
func fullKey() bool {
	return rl.IsKeyPressed(rl.KeyF11) || (altDown() && (rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeyKpEnter)))
}
