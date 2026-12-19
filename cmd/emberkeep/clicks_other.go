//go:build !darwin

package main

// osClicks: on Windows and Linux the library keeps a press that was let go
// within a frame down for that frame, so IsMouseButtonPressed sees it.
func osClicks() (left, right bool) { return false, false }
