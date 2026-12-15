// The launcher gets the newest version of the game and starts it.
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
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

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

// client is what the launcher asks the network with. A site that does not
// answer is given up on; a download may take as long as it needs.
func client() *http.Client {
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

// start runs the game and does not wait for it.
func start(path, dir string) error {
	cmd := exec.Command(path)
	cmd.Dir = dir // the game looks for a models folder here
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Start()
}

func run() error {
	def, err := home()
	if err != nil {
		return err
	}
	dir := flag.String("dir", def, "the folder to keep the game in")
	from := flag.String("from", releases, "where releases are published")
	only := flag.Bool("check", false, "get the newest version, print where the game is, and exit: no window")
	snap := flag.String("snap", "", "save a picture of the window to this file once the check has ended, and exit")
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
	f := &flow{
		store:  update.Store{Dir: *dir},
		source: update.Source{Base: base, Client: client()},
		keys:   update.Keys(append(append([]string{}, update.ReleaseKeys...), buildKey)),
		os:     runtime.GOOS, arch: runtime.GOARCH,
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
	finished := make(chan struct{})
	go func() { f.run(ctx); close(finished) }()
	play, err := window(f, *snap)
	cancel()
	// A download that was stopped is left to end, so no half file is kept.
	select {
	case <-finished:
	case <-time.After(3 * time.Second):
	}
	if err != nil || !play {
		return err
	}
	s := f.status()
	return start(s.path, *dir)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "launcher:", err)
		os.Exit(1)
	}
}

// The window.

const (
	winW, winH = 720, 400
)

var (
	paper = rl.NewColor(24, 22, 26, 255)
	ink   = rl.NewColor(236, 228, 214, 255)
	dim   = rl.NewColor(150, 142, 132, 255)
	ember = rl.NewColor(255, 138, 36, 255)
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

// window shows the launcher until the player chooses to play or closes it.
// It reports whether to play. With snap it saves a picture of the window
// once the check has ended, and does not play.
func window(f *flow, snap string) (play bool, err error) {
	rl.SetTraceLogLevel(rl.LogWarning)
	rl.SetConfigFlags(rl.FlagVsyncHint)
	rl.InitWindow(winW, winH, "Emberkeep")
	defer rl.CloseWindow()
	if !rl.IsWindowReady() {
		return false, errors.New("could not open a window")
	}
	rl.SetTargetFPS(60)
	button := rl.NewRectangle(winW/2-110, 270, 220, 56)
	settled := 0 // frames drawn since the check ended, for snap
	for !rl.WindowShouldClose() {
		s := f.status()
		can := s.stage == ready
		over := rl.CheckCollisionPointRec(rl.GetMousePosition(), button)
		if can && ((over && rl.IsMouseButtonReleased(rl.MouseButtonLeft)) || rl.IsKeyPressed(rl.KeyEnter)) {
			return true, nil
		}
		rl.BeginDrawing()
		rl.ClearBackground(paper)
		rl.DrawText("EMBERKEEP", 40, 36, 44, ember)
		rl.DrawText("launcher "+version.Version, 42, 88, 16, dim)
		colour := ink
		if s.stage == failed {
			colour = bad
		}
		for i, line := range wrap(s.note, 62) {
			rl.DrawText(line, 42, int32(140+i*26), 20, colour)
		}
		if s.stage == downloading && s.of > 0 {
			rl.DrawRectangle(42, 226, winW-84, 14, rl.NewColor(60, 56, 62, 255))
			rl.DrawRectangle(42, 226, int32(float64(winW-84)*float64(s.done)/float64(s.of)), 14, ember)
			rl.DrawText(fmt.Sprintf("%.1f of %.1f MB", float64(s.done)/(1<<20), float64(s.of)/(1<<20)), 42, 246, 16, dim)
		}
		face, word := rl.NewColor(60, 56, 62, 255), dim
		if can {
			face, word = ember, paper
			if over {
				face = rl.NewColor(255, 170, 80, 255)
			}
		}
		rl.DrawRectangleRec(button, face)
		rl.DrawText("PLAY", int32(button.X)+72, int32(button.Y)+15, 28, word)
		rl.DrawText("Enter or click to play. Close the window to leave.", 42, winH-36, 16, dim)
		rl.EndDrawing()
		if snap != "" && (s.stage == ready || s.stage == failed) {
			if settled++; settled > 2 {
				img := rl.LoadImageFromScreen()
				saved := rl.ExportImage(*img, snap)
				rl.UnloadImage(img)
				if !saved {
					return false, fmt.Errorf("could not save the picture to %s", snap)
				}
				return false, nil
			}
		}
	}
	return false, nil
}
