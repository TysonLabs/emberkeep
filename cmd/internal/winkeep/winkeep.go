// Package winkeep keeps a resizable window's size, place and whether it
// was maximised between runs, and makes it full screen without a border.
// The game and the launcher use it. See "Window and scale" in docs/ui.md.
package winkeep

import (
	"encoding/json"
	"os"
	"path/filepath"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
)

// GameFile is where the game's window is kept, in the game's own folder,
// and LauncherFile the launcher's, beside the launcher's settings.
const (
	GameFile     = "window.json"
	LauncherFile = "launcher-window.json"
)

// State is the window as it is kept. Full screen is not in it: the game
// keeps that with its settings, and the launcher starts in a window.
type State struct {
	X         int  `json:"x"`
	Y         int  `json:"y"`
	Width     int  `json:"width"`
	Height    int  `json:"height"`
	Maximised bool `json:"maximised"`
}

// GamePath gives the file the game's window is kept in, or "" if there is
// no folder for it.
func GamePath() string {
	base, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(base, "Emberkeep", GameFile)
}

// Load reads the kept window. ok is false if there is none, or it
// cannot be used.
func Load(path string) (w State, ok bool) {
	if path == "" {
		return w, false
	}
	b, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(b, &w) != nil {
		return State{}, false
	}
	if w.Width < ui.MinWidth || w.Height < ui.MinHeight || w.Width > 16384 || w.Height > 16384 {
		return State{}, false
	}
	return w, true
}

// Save keeps the window. The file is replaced in one step.
func Save(path string, w State) error {
	if path == "" {
		return nil
	}
	b, err := json.Marshal(w)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".new"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// screen is a rectangle of a monitor, in the window system's coordinates.
type screen struct{ x, y, w, h int }

// OnAScreen says whether enough of a window at x, y to grab it, its title
// bar, lies on one of the screens. A window kept on a screen that is gone
// opens centred instead.
func OnAScreen(w State, screens []screen) bool {
	const grab = 64 // pixels of the top of the window that must show
	for _, s := range screens {
		if w.X+grab <= s.x+s.w && w.X+w.Width-grab >= s.x && w.Y >= s.y && w.Y+grab <= s.y+s.h {
			return true
		}
	}
	return false
}

// screens gives the monitors. The window must be open.
func screens() []screen {
	var out []screen
	for i := 0; i < rl.GetMonitorCount(); i++ {
		p := rl.GetMonitorPosition(i)
		out = append(out, screen{int(p.X), int(p.Y), rl.GetMonitorWidth(i), rl.GetMonitorHeight(i)})
	}
	return out
}

// Watch follows the window, so that it can be kept when the game
// closes. While the window is full screen or maximised the last plain
// size is kept, so that the window comes back to it.
type Watch struct {
	plain     State // the last size and place as a plain window
	maximised bool
	full      bool // borderless full screen
}

// remember records a window before it is maximised or made full screen.
func (ww *Watch) remember(w State) {
	ww.maximised = w.Maximised
	w.Maximised = false
	ww.plain = w
}

// Restore opens the window as it was kept, and makes it full screen, on
// the monitor it was kept on, if full is set. The window must be open.
func (ww *Watch) Restore(path string, full bool) {
	ww.restore(path, full)
	if full {
		ww.ToggleFull()
	}
}

func (ww *Watch) restore(path string, full bool) {
	p := rl.GetWindowPosition()
	ww.remember(State{X: int(p.X), Y: int(p.Y), Width: rl.GetScreenWidth(), Height: rl.GetScreenHeight()})
	w, ok := Load(path)
	if !ok {
		return
	}
	rl.SetWindowSize(w.Width, w.Height)
	if OnAScreen(w, screens()) {
		rl.SetWindowPosition(w.X, w.Y)
	} else {
		p = rl.GetWindowPosition()
		w.X, w.Y = int(p.X), int(p.Y)
	}
	ww.remember(w)
	if w.Maximised && !full { // from full screen it is maximised on the way back
		rl.MaximizeWindow()
	}
}

// FollowFrame handles the window controls and notes the window this frame.
// Fixed screenshot and benchmark windows do neither.
func (ww *Watch) FollowFrame(enabled, toggle bool) {
	if !enabled {
		return
	}
	if toggle {
		ww.ToggleFull()
	}
	ww.follow()
}

// follow notes the window this frame.
func (ww *Watch) follow() {
	if ww.full {
		return
	}
	if ww.maximised = rl.IsWindowMaximized(); ww.maximised {
		return
	}
	p := rl.GetWindowPosition()
	ww.plain = State{X: int(p.X), Y: int(p.Y), Width: rl.GetScreenWidth(), Height: rl.GetScreenHeight()}
}

// ToggleFull makes the window full screen without a border, or a window
// again.
func (ww *Watch) ToggleFull() {
	rl.ToggleBorderlessWindowed()
	if ww.full = !ww.full; !ww.full && ww.maximised {
		rl.MaximizeWindow()
	}
}

// Full says whether the window is full screen.
func (ww *Watch) Full() bool { return ww.full }

// Kept gives the window to keep.
func (ww *Watch) Kept() State {
	w := ww.plain
	w.Maximised = ww.maximised
	return w
}
