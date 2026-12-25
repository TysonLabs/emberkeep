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

// The fighting bar (#542): a row of tiles centred at the bottom, with no
// panel behind it, each with its key inside at the foot, and the dodge as a
// smaller pill after the last. The mode pill is above the row. A tile's name
// is in its tooltip. Distances are from the top of the tiles.
const (
	FightFoot     = SlotSize + BarMargin // to the bottom of the screen
	FightCapDrop  = 43                   // from the top of a tile to the top of its key cap
	FightCapTall  = 18
	FightPillRise = 30 // from the top of the mode pill to the top of the tiles
	FightPillTall = 22
	DodgeWide     = 68 // the dodge's pill
	DodgeTall     = 28
	PromptGap     = 14 // between a prompt (T Leave) and the bar under it
)

// FightRow gives the boxes of a fighting bar of n slots on a screen of w by h
// design units: the tiles, centred, and last the dodge's pill, at their foot.
// With the dodge alone, it is in the middle.
func FightRow(n int, w, h float32) []Rect {
	if n < 1 {
		return nil
	}
	tiles := n - 1
	width := float32(tiles*(SlotSize+BarGap) - BarGap)
	if tiles == 0 {
		width = -DodgeWide - 2*BarGap
	}
	x, y := (w-width)/2, h-FightFoot
	row := make([]Rect, n)
	for i := range tiles {
		row[i] = Rect{X: x + float32(i*(SlotSize+BarGap)), Y: y, W: SlotSize, H: SlotSize}
	}
	row[tiles] = Rect{X: x + width + BarGap, Y: y + SlotSize - DodgeTall, W: DodgeWide, H: DodgeTall}
	return row
}

// FightBand gives the part of the screen the fighting bar of n slots
// takes: across the row, from the top of the mode pill to the foot of the
// tiles.
func FightBand(n int, w, h float32) Rect {
	r := Rect{X: w / 2, Y: h - FightFoot - FightPillRise, H: FightPillRise + SlotSize}
	if row := FightRow(n, w, h); n > 0 {
		last := row[n-1]
		r.X, r.W = row[0].X, last.X+last.W-row[0].X
	}
	return r
}

// PromptAbove gives a prompt of a width centred above a bar, such as the
// travel prompt (T Leave), PromptGap above top.
func PromptAbove(top, wide, w float32) Rect {
	const h = 9 * Grid
	return Rect{X: (w - wide) / 2, Y: top - PromptGap - h, W: wide, H: h}
}
