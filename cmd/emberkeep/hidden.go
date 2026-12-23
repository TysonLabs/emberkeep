package main

import rl "github.com/gen2brain/raylib-go/raylib"

// showWindowEnv, set to anything, shows the window of a picture or a
// measurement, which is hidden otherwise.
const showWindowEnv = "EMBERKEEP_SHOW_WINDOW"

// windowFlags gives how the window is opened. A player's window can be
// resized. A picture (-screenshot) and a measurement (-bench) are made in a
// hidden one, so a run does not come up over the work of whoever is at the
// computer. A measurement does not wait for the screen.
func windowFlags(player, bench, show bool) uint32 {
	flags := uint32(rl.FlagMsaa4xHint)
	if !bench {
		flags |= rl.FlagVsyncHint
	}
	if player {
		return flags | rl.FlagWindowResizable
	}
	if !show {
		flags |= rl.FlagWindowHidden
	}
	return flags
}
