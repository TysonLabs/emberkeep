package ui

// The action bar's layout, shared by the game, which draws the bar, and
// the playground, which shows where it falls over the first-person view
// (see "Action bar" in docs/ui.md).
const (
	BarPad     = 3 * Grid
	BarGap     = 2 * Grid
	BarMargin  = 4 * Grid // between the bar and the bottom of the screen
	BarHead    = 6 * Grid // the height of the first line: the mode and its keys
	FightSlots = 4        // the fighting bar's slots
)

// BarPanel gives the panel of an action bar of n slots at the bottom
// centre of a screen of w by h design units.
func BarPanel(n int, w, h float32) Rect {
	width := float32(n*SlotSize+(n-1)*BarGap) + 2*BarPad
	// From the top: the first line, the slots, the names.
	const nameLine = 4 * Grid
	height := float32(BarPad + BarHead + BarGap + SlotSize + Grid + nameLine + BarGap)
	return Rect{X: (w - width) / 2, Y: h - BarMargin - height, W: width, H: height}
}

// PromptAbove gives a prompt of a width centred just above a bar's panel,
// such as the travel prompt (T Leave).
func PromptAbove(panel Rect, wide, w float32) Rect {
	const h = 9 * Grid
	return Rect{X: (w - wide) / 2, Y: panel.Y - BarGap - h, W: wide, H: h}
}
