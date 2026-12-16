package main

import (
	"encoding/json"
	"os"
	"path/filepath"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
)

// The game's window can be resized, maximised and made full screen. Its
// size, place and whether it was maximised are kept between runs. See
// "Window and scale" in docs/ui.md and issue #85.

// windowFile is where the window is kept, in the game's own folder.
const windowFile = "window.json"

// windowState is the window as it is kept. Full screen is not kept: the
// game always starts in a window.
type windowState struct {
	X         int  `json:"x"`
	Y         int  `json:"y"`
	Width     int  `json:"width"`
	Height    int  `json:"height"`
	Maximised bool `json:"maximised"`
}

// windowPath gives the file the window is kept in, or "" if there is no
// folder for it.
func windowPath() string {
	base, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(base, "Emberkeep", windowFile)
}

// loadWindow reads the kept window. ok is false if there is none, or it
// cannot be used.
func loadWindow(path string) (w windowState, ok bool) {
	if path == "" {
		return w, false
	}
	b, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(b, &w) != nil {
		return windowState{}, false
	}
	if w.Width < ui.MinWidth || w.Height < ui.MinHeight || w.Width > 16384 || w.Height > 16384 {
		return windowState{}, false
	}
	return w, true
}

// saveWindow keeps the window. The file is replaced in one step.
func saveWindow(path string, w windowState) error {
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

// onAScreen says whether enough of a window at x, y to grab it, its title
// bar, lies on one of the screens. A window kept on a screen that is gone
// opens centred instead.
func onAScreen(w windowState, screens []screen) bool {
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

// windowWatch follows the window, so that it can be kept when the game
// closes. While the window is full screen or maximised the last plain
// size is kept, so that the window comes back to it.
type windowWatch struct {
	plain     windowState // the last size and place as a plain window
	maximised bool
	full      bool // borderless full screen
}

// remember records a window before it is maximised or made full screen.
func (ww *windowWatch) remember(w windowState) {
	ww.maximised = w.Maximised
	w.Maximised = false
	ww.plain = w
}

// restore opens the window as it was kept. The window must be open.
func (ww *windowWatch) restore(path string) {
	p := rl.GetWindowPosition()
	ww.remember(windowState{X: int(p.X), Y: int(p.Y), Width: rl.GetScreenWidth(), Height: rl.GetScreenHeight()})
	w, ok := loadWindow(path)
	if !ok {
		return
	}
	rl.SetWindowSize(w.Width, w.Height)
	if onAScreen(w, screens()) {
		rl.SetWindowPosition(w.X, w.Y)
	} else {
		p = rl.GetWindowPosition()
		w.X, w.Y = int(p.X), int(p.Y)
	}
	ww.remember(w)
	if w.Maximised {
		rl.MaximizeWindow()
	}
}

// followFrame handles the window controls and notes the window this frame.
// Fixed screenshot and benchmark windows do neither.
func (ww *windowWatch) followFrame(enabled, toggle bool) {
	if !enabled {
		return
	}
	if toggle {
		ww.toggleFull()
	}
	ww.follow()
}

// follow notes the window this frame.
func (ww *windowWatch) follow() {
	if ww.full {
		return
	}
	if ww.maximised = rl.IsWindowMaximized(); ww.maximised {
		return
	}
	p := rl.GetWindowPosition()
	ww.plain = windowState{X: int(p.X), Y: int(p.Y), Width: rl.GetScreenWidth(), Height: rl.GetScreenHeight()}
}

// toggleFull makes the window full screen without a border, or a window
// again.
func (ww *windowWatch) toggleFull() {
	rl.ToggleBorderlessWindowed()
	ww.full = !ww.full
}

// kept gives the window to keep.
func (ww *windowWatch) kept() windowState {
	w := ww.plain
	w.Maximised = ww.maximised
	return w
}
