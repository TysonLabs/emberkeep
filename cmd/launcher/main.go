// The launcher gets the newest version of the game and starts it: alone,
// on a server it starts on this computer, or on a server somewhere else.
//
// It asks where releases are published for the newest one, checks that it
// is signed by the makers of the game, downloads the game for this
// computer, checks the download against the release's list, and keeps it
// in a folder of its own. If it cannot reach a release it plays the game
// that is already there.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/TysonLabs/emberkeep/cmd/internal/prefs"
	"github.com/TysonLabs/emberkeep/cmd/internal/winkeep"
	"github.com/TysonLabs/emberkeep/internal/logfile"
	"github.com/TysonLabs/emberkeep/internal/update"
	"github.com/TysonLabs/emberkeep/internal/version"
)

// releases is where the files of the newest release are.
const releases = "https://github.com/TysonLabs/emberkeep/releases/latest/download"

// home is the folder the game is kept in.
func home() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "Emberkeep"), nil
}

// web is what the launcher asks the network with. A site that does not
// answer is given up on; a download may take as long as it needs.
func web() *http.Client {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.ResponseHeaderTimeout = 20 * time.Second
	return &http.Client{
		Transport: t,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if !allowedSourceURL(req.URL) {
				return http.ErrUseLastResponse
			}
			// A remote HTTPS site must not turn the launcher into a way to
			// make requests to services on this computer.
			if req.URL.Scheme == "http" && (len(via) == 0 || via[0].URL.Scheme != "http" || !allowedSourceURL(via[0].URL)) {
				return http.ErrUseLastResponse
			}
			return nil
		},
	}
}

func allowedSourceURL(u *url.URL) bool {
	if u == nil || u.Host == "" || u.User != nil {
		return false
	}
	if u.Scheme == "https" {
		return true
	}
	if u.Scheme != "http" {
		return false
	}
	host := u.Hostname()
	ip := net.ParseIP(host)
	return strings.EqualFold(host, "localhost") || ip != nil && ip.IsLoopback()
}

func sourceBase(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || u.RawQuery != "" || u.Fragment != "" || !allowedSourceURL(u) {
		return "", errors.New("-from must be an https address, except for a loopback address")
	}
	return strings.TrimRight(raw, "/"), nil
}

// stderr is where the launcher says what went wrong.
var stderr = os.Stderr

func run() error {
	def, err := home()
	if err != nil {
		return err
	}
	dir := flag.String("dir", def, "the launcher's folder: settings, logs, the hosted world and, unless it was moved, the game")
	from := flag.String("from", releases, "where releases are published")
	only := flag.Bool("check", false, "get the newest version, print where the game is, and exit: no window")
	snap := flag.String("snap", "", "save a picture of the window to this file once the check has ended, and exit")
	snapOf := flag.String("screen", "home", "with -snap: the screen to take the picture of: home, name (the first start), player (the name card), join, address, host, settings, settings-game, files, move, backups, worlds, worlds-grownups, worlds-remove, news, news-grownups, update (Home when a newer version is out), hosting (which starts a server), or hosting-look (the hosting screen with a made-up address, and no server)")
	snapAt := flag.String("size", "", "with -snap: the window's size, such as 1024x600")
	flag.Parse()
	if flag.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q", flag.Arg(0))
	}
	// A release is checked by its signature, not by where it comes from.
	// All the same, nothing but https is asked, except on this computer.
	base, err := sourceBase(*from)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(*dir, 0o755); err != nil {
		return err
	}
	if kept, err := logfile.Open(logOf(*dir, "launcher.log")); err != nil {
		fmt.Fprintln(os.Stderr, "launcher: no log is kept:", err)
	} else {
		llog = kept
		defer llog.Close()
		llog.Crashes()
		llog.Start("launcher", version.Version)
	}
	files := filesDir(*dir, loadSettings(*dir))
	llog.Printf("the launcher's folder is %s; the game is kept in %s; releases come from %s", *dir, files, base)
	f := &flow{
		store:  update.Store{Dir: files},
		source: update.Source{Base: base, Client: web()},
		keys:   update.Keys(append(append([]string{}, update.ReleaseKeys...), buildKey)),
		os:     runtime.GOOS, arch: runtime.GOARCH,
		launcher: version.Version,
	}
	// A launcher takes a newer launcher's place only when it is a released
	// one and has a window, and not in the first check after it was itself
	// started that way.
	exe, exeErr := self()
	if exeErr == nil {
		os.Remove(oldName(exe)) // the launcher this one took the place of
		clearHalfLaunchers(exe, time.Now())
	}
	if exeErr == nil && version.Version != "0.0.0" && !*only {
		f.swapped = os.Getenv(swappedEnv) != ""
		f.swap = func(newer string) error { return replaceWith(exe, newer) }
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if *only {
		f.run(ctx)
		s := f.status()
		fmt.Println(s.note)
		if s.stage != ready {
			return errors.New("there is no game to play")
		}
		fmt.Println(s.path)
		return nil
	}
	f.ctx = ctx // for the checks the window asks for later
	finished := make(chan struct{})
	go func() { f.run(ctx); close(finished) }()
	u := newUI(f, *dir)
	// The game's own settings, which Settings changes some of. A picture
	// shows the ones in the launcher's folder, and touches no others.
	if *snap != "" {
		u.keepPrefs(filepath.Join(*dir, prefs.File))
	} else if at := winkeep.GamePath(); at != "" {
		u.keepPrefs(filepath.Join(filepath.Dir(at), prefs.File))
	}
	again, err := window(u, *snap, *snapOf, *snapAt)
	cancel()
	// A download that was stopped is left to end, so no half file is kept.
	select {
	case <-finished:
	case <-time.After(3 * time.Second):
	}
	if err != nil || !again {
		if err != nil {
			llog.Printf("stopped with an error: %v", err)
		} else {
			llog.Printf("stopped")
		}
		return err
	}
	llog.Printf("a newer launcher is in this one's place: starting it")
	llog.Close() // the newer launcher keeps a log of its own
	return startAgain(exe)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "launcher:", err)
		os.Exit(1)
	}
}
