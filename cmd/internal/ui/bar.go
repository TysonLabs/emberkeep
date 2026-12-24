package ui

// The action bars' layout, shared by the game, which draws the bars, and
// the playground, which shows where they fall over the first-person view
// (see "Action bar" in docs/ui.md).
const (
	BarPad    = 3 * Grid
	BarGap    = 2 * Grid
	BarMargin = 4 * Grid // between the bar and the bottom of the screen
	BarHead   = 6 * Grid // the height of the first line: the mode and its keys
)

// BarPanel gives the panel of the build bar of n slots at the bottom
// centre of a screen of w by h design units.
func BarPanel(n int, w, h float32) Rect {
	width := float32(n*SlotSize+(n-1)*BarGap) + 2*BarPad
	// From the top: the first line, the slots, the names.
	const nameLine = 4 * Grid
	height := float32(BarPad + BarHead + BarGap + SlotSize + Grid + nameLine + BarGap)
	return Rect{X: (w - width) / 2, Y: h - BarMargin - height, W: width, H: height}
}

// The fighting bar (action bar v2, 16 December 2026): a row of slots
// centred at the bottom, with no panel behind it. Each slot has its key
// cap half over its foot and its name under it. The mode pill is above
// the row. Distances are from the top of the slots.
const (
	FightFoot     = 104 // from the top of the slots to the bottom of the screen
	FightCapDrop  = 54  // from the top of a slot to the top of its key cap
	FightCapTall  = 20
	FightNameDrop = 78 // from the top of a slot to the top of its name
	FightNameFoot = 95 // to the foot of the names: 9 above the bottom at 720
	FightNameTwo  = 76 // to the top of a name on two lines (NameLines)
	FightNameStep = 12 // from its first line to its second
	FightPillRise = 36 // from the top of the mode pill to the top of the slots
	FightPillTall = 24
	FightSide     = 40 // between the last slot and the group on the right
	PromptGap     = 20 // between a prompt (T Leave) and the bar under it
)

// FightRow gives the boxes of a fighting bar of n slots, centred on a
// screen of w by h design units.
func FightRow(n int, w, h float32) []Rect {
	width := float32(n*SlotSize + max(0, n-1)*BarGap)
	x, y := (w-width)/2, h-FightFoot
	row := make([]Rect, n)
	for i := range row {
		row[i] = Rect{X: x + float32(i*(SlotSize+BarGap)), Y: y, W: SlotSize, H: SlotSize}
	}
	return row
}

// FightBand gives the part of the screen the fighting bar of n slots
// takes: across the row, from the top of the mode pill to the foot of the
// names.
func FightBand(n int, w, h float32) Rect {
	width := float32(n*SlotSize + max(0, n-1)*BarGap)
	top := h - FightFoot - FightPillRise
	return Rect{X: (w - width) / 2, Y: top, W: width, H: FightPillRise + FightNameFoot}
}

// PromptAbove gives a prompt of a width centred above a bar, such as the
// travel prompt (T Leave), PromptGap above top.
func PromptAbove(top, wide, w float32) Rect {
	const h = 9 * Grid
	return Rect{X: (w - wide) / 2, Y: top - PromptGap - h, W: wide, H: h}
}
