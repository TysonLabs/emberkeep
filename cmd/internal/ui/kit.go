package ui

import (
	_ "embed"
	"image/color"
	"math"
	"unicode/utf8"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The faces. Their licences are in the fonts folder.
var (
	//go:embed fonts/BarlowSemiCondensed-Regular.ttf
	textFace []byte
	//go:embed fonts/BarlowSemiCondensed-SemiBold.ttf
	strongFace []byte
	//go:embed fonts/Cinzel-Bold.ttf
	titleFace []byte
)

// Face is one of the kit's three faces.
type Face int

const (
	Plain   Face = iota // text
	Strong              // labels of buttons, names, numbers that matter
	Display             // titles only: EMBERKEEP, SKILLS, CHARACTER
)

// Kit draws the parts. One is made after the window is open, and used
// every frame between Begin and End.
type Kit struct {
	scale float32
	faces [3]rl.Font

	focus focus
	// The pointer, in design units, and what its button is doing.
	mx, my         float32
	down, released bool
	fresh          bool // the button went down this frame
	grip           grip // the slider the pointer holds
	activate       bool // Enter or Space was pressed: the part with the keyboard is used
	typed          []rune
	erase          bool
	keys           bool // the keyboard was used last, so the focus ring shows
	hoverAt        Rect // the part the pointer rested on last frame
	hoverFor       float32
	tip            *tip // the tooltip to draw at the end of the frame
	caretT         float32
	over           Rect  // the part the pointer was last on, and
	heard          Heard // what it has done, for the sounds (heard.go)
	heardOver      bool  // a usable part was under the pointer this frame
	// forced, when set, is how every part looks, and ringed whether each
	// has the focus ring: for the sheet, which shows states no still
	// picture could catch.
	forced *state
	ringed bool
	// shown says the kit only shows: the pointer and the keys belong to
	// the game, as they do while a player walks and builds.
	shown bool
	// hovers says that a kit that only shows still follows the pointer,
	// so that a part under it looks hovered. Nothing is used by it.
	hovers bool
	theme  *Theme // the look it draws in (slate.go); nil is Hearth
	// frames are the panel frame's picture at each whole number of
	// pixels it is drawn at, made when first wanted (frame.go).
	frames [int(MaxScale) + 1]rl.Texture2D
}

type tip struct {
	anchor      Rect
	title, body string
}

// glyphs are the letters the faces are loaded with: Latin, and the marks
// the screens use.
func glyphs() []rune {
	var out []rune
	for r := rune(32); r < 127; r++ {
		out = append(out, r)
	}
	for r := rune(160); r < 256; r++ {
		out = append(out, r)
	}
	return append(out, '–', '—', '‘', '’', '“', '”', '•', '…', '›', '‹')
}

// Load makes a kit at a UI scale. The window must be open.
func Load(scale float32) *Kit {
	k := &Kit{scale: ClampScale(scale), focus: focus{at: -1}}
	// A face is loaded once, large, and drawn smaller: it stays sharp at
	// every size and scale the kit uses.
	for i, f := range []struct {
		data []byte
		px   int32
	}{{textFace, 64}, {strongFace, 64}, {titleFace, 128}} {
		k.faces[i] = rl.LoadFontFromMemory(".ttf", f.data, f.px, glyphs())
		rl.GenTextureMipmaps(&k.faces[i].Texture)
		rl.SetTextureFilter(k.faces[i].Texture, rl.FilterTrilinear)
	}
	return k
}

// Unload gives back what Load took.
func (k *Kit) Unload() {
	for _, f := range k.faces {
		rl.UnloadFont(f)
	}
	k.unloadFrames()
}

// Scale gives the UI scale, and SetScale changes it.
func (k *Kit) Scale() float32     { return k.scale }
func (k *Kit) SetScale(s float32) { k.scale = ClampScale(s) }

// W and H give the size of the screen in design units.
func (k *Kit) W() float32 { return float32(rl.GetScreenWidth()) / k.scale }
func (k *Kit) H() float32 { return float32(rl.GetScreenHeight()) / k.scale }

// ShowOnly says whether the kit only shows. A HUD drawn while the player
// walks and builds is only shown: no part is under the pointer, none takes
// the keyboard, none is used, and the kit reads no key, so Tab and what is
// typed stay the game's. A menu turns it off.
func (k *Kit) ShowOnly(on bool) { k.shown = on }

// Hovers says whether a kit that only shows follows the pointer: a part
// under it looks hovered, but no part is used and no key is read. The game
// does what a click on the HUD does. See issue #81.
func (k *Kit) Hovers(on bool) { k.hovers = on }

// Begin starts a frame: it reads the pointer and the keys.
func (k *Kit) Begin() {
	k.caretT += rl.GetFrameTime()
	k.tip = nil
	if k.shown {
		k.mx, k.my = -1, -1 // on no part
		if k.hovers {
			m := rl.GetMousePosition()
			k.mx, k.my = m.X/k.scale, m.Y/k.scale
		}
		k.down, k.released, k.activate, k.erase, k.keys = false, false, false, false, false
		k.fresh, k.grip = false, grip{}
		k.typed = k.typed[:0]
		k.focus.begin(0)
		k.focus.drop()
		return
	}
	m := rl.GetMousePosition()
	moved := m.X/k.scale != k.mx || m.Y/k.scale != k.my
	k.mx, k.my = m.X/k.scale, m.Y/k.scale
	k.down = rl.IsMouseButtonDown(rl.MouseButtonLeft)
	k.fresh = rl.IsMouseButtonPressed(rl.MouseButtonLeft)
	k.released = rl.IsMouseButtonReleased(rl.MouseButtonLeft)
	if k.grip.begin(k.down) {
		k.released = false // it let go of a slider, and uses nothing else
	}
	move := 0
	if rl.IsKeyPressed(rl.KeyTab) {
		move = 1
		if rl.IsKeyDown(rl.KeyLeftShift) || rl.IsKeyDown(rl.KeyRightShift) {
			move = -1
		}
		k.keys = true
	}
	if moved || k.down {
		k.keys = false
	}
	k.focus.begin(move)
	// Alt+Enter is full screen, in the game and the launcher: it uses
	// nothing on the screen.
	alt := rl.IsKeyDown(rl.KeyLeftAlt) || rl.IsKeyDown(rl.KeyRightAlt)
	k.activate = (rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeyKpEnter)) && !alt
	k.typed = k.typed[:0]
	for r := rl.GetCharPressed(); r != 0; r = rl.GetCharPressed() {
		k.typed = append(k.typed, r)
	}
	k.erase = rl.IsKeyPressed(rl.KeyBackspace) || rl.IsKeyPressedRepeat(rl.KeyBackspace)
}

// End ends a frame: it draws what lies over everything else.
func (k *Kit) End() {
	if k.tip != nil {
		k.drawTip(*k.tip)
	}
	// Leaving every part makes coming back onto the same one a new move.
	// Keep the last rectangle only across consecutive frames over a part.
	if !k.heardOver {
		k.over = Rect{}
	}
	k.heardOver = false
}

func (k *Kit) px(v float32) float32 { return v * k.scale }

func (k *Kit) rec(r Rect) rl.Rectangle {
	return rl.NewRectangle(k.px(r.X), k.px(r.Y), k.px(r.W), k.px(r.H))
}

// round gives the roundness the graphics library wants for the kit's one
// radius on a box.
func round(r Rect) float32 { return roundTo(r, Radius) }

// round gives it for the radius of the look the kit draws in.
func (k *Kit) round(r Rect) float32 { return roundTo(r, k.style().Radius) }

func roundTo(r Rect, radius float32) float32 {
	short := r.W
	if r.H < short {
		short = r.H
	}
	if short <= 0 {
		return 0
	}
	v := 2 * radius / short
	if v > 1 {
		v = 1
	}
	return v
}

func (k *Kit) fill(r Rect, c color.RGBA) {
	rl.DrawRectangleRounded(k.rec(r), k.round(r), 8, c)
}

func (k *Kit) line(r Rect, width float32, c color.RGBA) {
	in := r.Inset(width / 2)
	rl.DrawRectangleRoundedLinesEx(k.rec(in), k.round(in), 8, k.px(width), c)
}

// shadow draws the one soft shadow every panel has.
func (k *Kit) shadow(r Rect) {
	for i := float32(ShadowReach); i >= 2; i -= 2 {
		box := Rect{r.X - i/2, r.Y + Grid - i/2, r.W + i, r.H + i}
		rl.DrawRectangleRounded(k.rec(box), k.round(box), 8, color.RGBA{0, 0, 0, 26})
	}
}

// Measure gives how wide text is.
func (k *Kit) Measure(text string, size Size, face Face) float32 {
	return rl.MeasureTextEx(k.faces[face], text, float32(size)*k.scale, k.track(face, size)).X / k.scale
}

// track gives the space between letters: the display face is set wide.
func (k *Kit) track(face Face, size Size) float32 {
	if face == Display {
		return float32(size) * 0.06 * k.scale
	}
	return 0
}

// Label draws one line of text with its top left corner at a point.
func (k *Kit) Label(x, y float32, text string, size Size, face Face, c color.RGBA) {
	rl.DrawTextEx(k.faces[face], text, rl.NewVector2(k.px(x), k.px(y)), float32(size)*k.scale, k.track(face, size), c)
}

// Outlined draws text with a dark outline round it and a shadow below,
// so it reads over any ground: a number over a target in the world. The
// outline and shadow take the text's opacity, so they fade with it.
func (k *Kit) Outlined(x, y float32, text string, size Size, face Face, c color.RGBA) {
	k.outlined(x, y, text, size, face, c, OutlineWidth, ShadowDrop)
}

// OutlinedThin draws small text with a one-unit dark outline and no
// shadow: a hint or a label on the HUD that may lie over bright ground.
func (k *Kit) OutlinedThin(x, y float32, text string, size Size, face Face, c color.RGBA) {
	k.outlined(x, y, text, size, face, c, 1, 0)
}

func (k *Kit) outlined(x, y float32, text string, size Size, face Face, c color.RGBA, width, drop float32) {
	dark := Ground
	dark.A = c.A
	if drop > 0 {
		shade := Ground
		shade.A = uint8(int(c.A) * 3 / 5)
		k.Label(x, y+width+drop, text, size, face, shade)
	}
	for _, d := range [8][2]float32{{-1, -1}, {0, -1}, {1, -1}, {-1, 0}, {1, 0}, {-1, 1}, {0, 1}, {1, 1}} {
		k.Label(x+d[0]*width, y+d[1]*width, text, size, face, dark)
	}
	k.Label(x, y, text, size, face, c)
}

// MeasureSpaced gives how wide text is with a room between its letters,
// in design units, in place of the face's own.
func (k *Kit) MeasureSpaced(text string, size Size, face Face, spacing float32) float32 {
	return rl.MeasureTextEx(k.faces[face], text, float32(size)*k.scale, k.px(spacing)).X / k.scale
}

// LabelSpaced draws one line of text with a room between its letters, in
// design units, in place of the face's own: a menu's title.
func (k *Kit) LabelSpaced(x, y float32, text string, size Size, face Face, spacing float32, c color.RGBA) {
	rl.DrawTextEx(k.faces[face], text, rl.NewVector2(k.px(x), k.px(y)), float32(size)*k.scale, k.px(spacing), c)
}

// LabelIn draws one line of text in the middle of a box.
func (k *Kit) LabelIn(r Rect, text string, size Size, face Face, c color.RGBA) {
	w := k.Measure(text, size, face)
	k.Label(r.X+(r.W-w)/2, r.Y+(r.H-float32(size))/2, text, size, face, c)
}

// Lines draws text wrapped to a width, and gives the height it took.
func (k *Kit) Lines(x, y, width float32, text string, size Size, face Face, c color.RGBA) float32 {
	step := float32(size) * 1.35
	lines := Wrap(text, width, func(s string) float32 { return k.Measure(s, size, face) })
	for i, l := range lines {
		k.Label(x, y+float32(i)*step, l, size, face, c)
	}
	return float32(len(lines)) * step
}

// Fill covers the screen with a colour: Ground where there is no world,
// Scrim over the world behind a full-screen menu.
func (k *Kit) Fill(c color.RGBA) {
	rl.DrawRectangle(0, 0, int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight()), c)
}

// Panel draws the body every screen is built on: the nine-slice frame,
// with its gold corners, on a panel large enough for it (Framed), and the
// plain body and edge on a smaller one. A menu, a question or a Sparring
// screen is a Panel.
func (k *Kit) Panel(r Rect) {
	k.shadow(r)
	if !k.frame(r) {
		k.plain(r)
	}
}

// PlainPanel draws a panel's body and edge with no frame: a bar or a
// prompt on the HUD, whose parts sit closer to its edge than the frame's
// corners reach, and a tooltip.
func (k *Kit) PlainPanel(r Rect) {
	k.shadow(r)
	k.plain(r)
}

func (k *Kit) plain(r Rect) {
	k.fill(r, k.style().Panel)
	k.line(r, BorderWidth, k.style().Edge)
}

// Rule draws a thin line across a panel.
func (k *Kit) Rule(x, y, w float32) {
	rl.DrawRectangleRec(k.rec(Rect{x, y, w, 1}), k.style().Edge)
}

// part works out how a part that can be pressed looks, and whether it was
// used this frame: with the pointer, or with Enter while the keyboard is
// on it.
func (k *Kit) part(r Rect, can bool) (s state, focused, used bool) {
	if k.forced != nil {
		if !can {
			return disabled, false, false
		}
		return *k.forced, k.ringed, false
	}
	over := r.Has(k.mx, k.my)
	// Enter uses a part only while its ring shows. Once the pointer has
	// moved the ring is hidden, and a part nobody can see is marked must
	// not be used by a key: Tab shows the ring again.
	focused = k.focus.take(can) && k.keys
	s = look(can, over, k.down)
	used = can && ((over && k.released) || (focused && k.activate))
	k.hark(r, can, over, used)
	return s, focused, used
}

// ring draws the mark of the part the keyboard is on.
func (k *Kit) ring(r Rect) {
	k.line(Rect{r.X - 3, r.Y - 3, r.W + 6, r.H + 6}, SelectWidth, k.style().Gold)
}

// Kind is the weight of a button.
type Kind int

const (
	Quiet       Kind = iota // most buttons
	Primary                 // the one thing a screen is for
	Destructive             // quit, delete
	Positive                // a good next step, in warm gold: orange is for enemy danger (#338)
)

// buttonColours gives the opaque text and body pair for a button, plus
// its edge. Disabled buttons lose their kind's colour instead of losing
// the contrast needed to read their label.
func buttonColours(kind Kind, s state) (body, edge, word color.RGBA) {
	body, edge, word = PanelRaised, Border, Text
	switch kind {
	case Primary:
		body, edge, word = Copper, Gold, TextOnLight
	case Destructive:
		body, edge, word = DangerPanel, faded(Danger, 0.6), DangerText
	case Positive:
		body, edge, word = WarmGold, Cream, TextOnLight
	}
	switch s {
	case hovered:
		body, edge = lit(body, 0.14), Gold
	case pressed:
		body, edge = lit(body, 0.06), Gold
	case disabled:
		body, edge, word = PanelRaised, faded(edge, DisabledAlpha), TextDim
	}
	if kind == Positive && (s == hovered || s == pressed) {
		edge = Cream // a gold edge would not show on the gold body
	}
	return body, edge, word
}

// Button draws a button and reports whether it was used. A button that
// cannot be used is drawn plain and dim, whatever its kind, and never
// reports true.
func (k *Kit) Button(r Rect, label string, kind Kind, can bool) bool {
	return k.ButtonArt(r, label, Heading, kind, can, 0, nil)
}

// ButtonArt draws a button whose label is of a size given, with a
// picture before it, side across, that art draws in the colour of the
// label (nil and 0 for none). The label and the picture are centred
// together. It reports whether the button was used.
func (k *Kit) ButtonArt(r Rect, label string, size Size, kind Kind, can bool, side float32, art func(box Rect, ink color.RGBA)) bool {
	s, focused, used := k.part(r, can)
	body, edge, word := k.buttonColours(kind, s)
	switch s {
	case pressed:
		r.Y++
	}
	k.body(r, kind, s, body)
	k.line(r, BorderWidth, edge)
	if art == nil || side <= 0 {
		k.LabelIn(r, label, size, Strong, word)
	} else {
		w := k.Measure(label, size, Strong)
		x := r.X + (r.W-side-3*Grid-w)/2
		ink := word
		if s == disabled {
			ink = faded(ink, 0.6)
		}
		art(Rect{x, r.Y + (r.H-side)/2, side, side}, ink)
		k.Label(x+side+3*Grid, r.Y+(r.H-float32(size))/2, label, size, Strong, word)
	}
	if focused {
		k.ring(r)
	}
	return used
}

// TextButton draws a button that is only words: gold, underlined with a
// one-unit gold line, in the middle of its box, which is what the pointer
// and the keyboard's ring use. It reports whether it was used.
func (k *Kit) TextButton(r Rect, label string, size Size, can bool) bool {
	s, focused, used := k.part(r, can)
	ink := k.style().Gold
	switch s {
	case hovered:
		ink = lit(k.style().Gold, 0.14)
	case pressed:
		r.Y++
	case disabled:
		ink = k.style().Dim
	}
	w := k.Measure(label, size, Strong)
	x, y := r.X+(r.W-w)/2, r.Y+(r.H-float32(size))/2
	k.Label(x, y, label, size, Strong, ink)
	rl.DrawRectangleRec(k.rec(Rect{x, y + float32(size) + 1, w, 1}), ink)
	if focused {
		k.ring(r)
	}
	return used
}

// Slot is what a slot holds.
type Slot struct {
	Key      string  // the key that uses it, shown in its corner; may be empty
	Count    int     // shown when more than 1
	Selected bool    // the gold outline and glow
	Cooling  float32 // from 0 to 1: how much of a wait is left
	Edge     color.RGBA
	// Draw draws what is in the slot, in the box given, in real pixels.
	// Nil is an empty slot.
	Draw func(box rl.Rectangle)
}

// Slot draws a slot of an action bar or an inventory, and reports whether
// it was used and whether the pointer is over it.
func (k *Kit) Slot(r Rect, s Slot) (used, over bool) {
	st, focused, used := k.part(r, true)
	edge := Border
	if s.Edge.A != 0 {
		edge = s.Edge
	}
	if s.Selected {
		glow := Rect{r.X - 3, r.Y - 3, r.W + 6, r.H + 6}
		rl.DrawRectangleRounded(k.rec(glow), k.round(glow), 8, faded(Gold, 0.28))
	}
	body := PanelRaised
	if st == hovered || st == pressed {
		body = lit(body, 0.1)
	}
	k.fill(r, body)
	if s.Draw != nil {
		s.Draw(k.rec(r.Inset(2 * Grid)))
	}
	if s.Cooling > 0 {
		// The wait is a dark cover that drains from the top.
		c := s.Cooling
		if c > 1 {
			c = 1
		}
		rl.DrawRectangleRec(k.rec(Rect{r.X + 1, r.Y + 1 + (r.H-2)*(1-c), r.W - 2, (r.H - 2) * c}), color.RGBA{0, 0, 0, 170})
	}
	switch {
	case s.Selected:
		k.line(r, SelectWidth, Gold)
	case st == hovered || st == pressed:
		k.line(r, BorderWidth, Gold)
	default:
		k.line(r, BorderWidth, edge)
	}
	// The key and the count sit on a dark chip, so that they read over
	// whatever is in the slot.
	chip := func(x, y float32, text string, c color.RGBA, right bool) {
		w := k.Measure(text, Small, Strong) + 2*Grid
		if right {
			x -= w
		}
		box := Rect{x, y, w, float32(Small) + Grid}
		rl.DrawRectangleRounded(k.rec(box), 0.4, 4, color.RGBA{0x14, 0x11, 0x0F, 0xE0})
		k.Label(x+Grid, y+1, text, Small, Strong, c)
	}
	if s.Key != "" {
		chip(r.X+2, r.Y+2, s.Key, Gold, false)
	}
	if s.Count > 1 {
		chip(r.X+r.W-2, r.Y+r.H-float32(Small)-Grid-2, itoa(s.Count), Text, true)
	}
	if focused {
		k.ring(r)
	}
	return used, st == hovered || st == pressed
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for ; n > 0; n /= 10 {
		i--
		b[i] = byte('0' + n%10)
	}
	return string(b[i:])
}

// Field is a line of text a player types.
type Field struct {
	Label  string
	Text   string
	Max    int             // the most letters
	Secret bool            // shown as dots
	Allow  func(rune) bool // nil allows every letter the faces have
	on     bool            // the keyboard is in it
}

// Typing says whether the keyboard is in the field: keys are then the
// field's, not the game's.
func (f *Field) Typing() bool { return f.on }

// Stop takes the keyboard out of the field.
func (f *Field) Stop() { f.on = false }

// Field draws a field with its label above it, takes what is typed while
// the keyboard is in it, and reports whether Enter was pressed in it. The
// box is the field itself; the label is drawn above the box.
func (k *Kit) Field(r Rect, f *Field) (entered bool) {
	over := r.Has(k.mx, k.my)
	focused := k.focus.take(true)
	if over && k.released {
		f.on = true
	} else if k.released || (k.keys && !focused) {
		f.on = false
	}
	if focused && k.keys {
		f.on = true
	}
	if f.on {
		text := []rune(f.Text)
		for _, r := range k.typed {
			if len(text) < f.Max && r >= 32 && (f.Allow == nil || f.Allow(r)) {
				text = append(text, r)
			}
		}
		if k.erase && len(text) > 0 {
			text = text[:len(text)-1]
		}
		f.Text = string(text)
		entered = k.activate
	}
	k.drawField(r, f, over)
	return entered
}

// drawField draws a field as it is.
func (k *Kit) drawField(r Rect, f *Field, over bool) {
	k.Label(r.X, r.Y-float32(Small)-2*Grid+2, f.Label, Small, Strong, k.style().Dim)
	k.fill(r, k.style().Raised)
	edge := k.style().Edge
	if f.on {
		edge = k.style().Gold
	} else if over {
		edge = lit(k.style().Edge, 0.3)
	}
	k.line(r, BorderWidth, edge)
	shown := f.Text
	if f.Secret {
		shown = ""
		for range []rune(f.Text) {
			shown += "•"
		}
	}
	tx, ty := r.X+3*Grid+2, r.Y+(r.H-float32(Heading))/2
	// Text too long for the box shows its end, where the caret is.
	for k.Measure(shown, Heading, Plain) > r.W-8*Grid && len(shown) > 0 {
		_, size := utf8.DecodeRuneInString(shown)
		shown = shown[size:]
	}
	k.Label(tx, ty, shown, Heading, Plain, k.style().Text)
	if f.on && int(k.caretT*2)%2 == 0 {
		cx := tx + k.Measure(shown, Heading, Plain) + 2
		rl.DrawRectangleRec(k.rec(Rect{cx, ty, 2, float32(Heading)}), k.style().Gold)
	}
}

// Tag draws a small filled label, such as the name of a mode, and gives
// its width.
func (k *Kit) Tag(x, y float32, text string, body, word color.RGBA) float32 {
	w := k.Measure(text, Small, Strong) + 6*Grid
	r := Rect{x, y, w, 6 * Grid}
	k.fill(r, body)
	k.LabelIn(r, text, Small, Strong, word)
	return w
}

// KeyCap draws the name of a key in a small box, and gives its width.
func (k *Kit) KeyCap(x, y float32, key string) float32 {
	return k.KeyCapIn(x, y, key, Small, false)
}

// KeyCapOff draws a key that does nothing here, and gives its width.
func (k *Kit) KeyCapOff(x, y float32, key string) float32 {
	return k.KeyCapIn(x, y, key, Small, true)
}

// KeyCapWidth gives the width of a key cap without drawing it.
func (k *Kit) KeyCapWidth(key string) float32 { return k.KeyCapWidthIn(key, Small) }

// KeyCapWidthIn gives the width of a key cap whose key is in a size of
// type, without drawing it. The box is as tall as at any size.
func (k *Kit) KeyCapWidthIn(key string, size Size) float32 {
	return max(6*Grid, k.Measure(key, size, Strong)+3*Grid)
}

// KeyCapIn draws a key cap with its key in a size of type, dim where it
// does nothing here, and gives its width. The fighting bar's mode pill
// uses it; other screens use KeyCap.
func (k *Kit) KeyCapIn(x, y float32, key string, size Size, off bool) float32 {
	word := k.style().Text
	if off {
		word = k.style().Dim
	}
	w := k.KeyCapWidthIn(key, size)
	r := Rect{x, y, w, 6 * Grid}
	k.line(r, BorderWidth, k.style().Edge)
	k.LabelIn(r, key, size, Strong, word)
	return w
}

// NoticeWidth gives the width of a notice without drawing it.
func (k *Kit) NoticeWidth(text, key, hint string) float32 {
	return 2*Grid + k.Measure(text, Body, Strong) + 2*Grid + k.KeyCapWidth(key) +
		Grid + k.Measure(hint, Small, Plain) + 2*Grid
}

// Notice draws a small label that names something shown in the world,
// with the key that hides it: "Your land border [H] hide". It is centred
// on x with its top at y, at a share of its opacity so that it can fade.
// It gives its box.
func (k *Kit) Notice(x, y float32, text, key, hint string, share float32) Rect {
	share = clampShare(share)
	w, h := k.NoticeWidth(text, key, hint), float32(8*Grid)
	r := Rect{x - w/2, y, w, h}
	if share <= 0 {
		return r
	}
	k.fill(r, faded(Panel, share))
	k.line(r, 2, faded(Gold, share))
	at := r.X + 2*Grid
	tw := k.Measure(text, Body, Strong)
	k.LabelIn(Rect{at, y, tw, h}, text, Body, Strong, faded(Text, share))
	at += tw + 2*Grid
	kw := k.KeyCapWidth(key)
	cap := Rect{at, y + Grid, kw, 6 * Grid}
	k.line(cap, BorderWidth, faded(Border, share))
	k.LabelIn(cap, key, Small, Strong, faded(Text, share))
	at += kw + Grid
	k.LabelIn(Rect{at, y, k.Measure(hint, Small, Plain), h}, hint, Small, Plain, faded(TextDim, share))
	return r
}

// Bar draws a bar that is part full: health, the way to a level, a
// download.
func (k *Kit) Bar(r Rect, share float32, c color.RGBA) {
	k.BarTrail(r, share, 0, c)
}

// BarTrail draws a bar that is part full, with a pale trail behind the
// fill out to trail: what was just lost. A trail no longer than the fill
// is not drawn.
func (k *Kit) BarTrail(r Rect, share, trail float32, c color.RGBA) {
	share, trail = clampShare(share), clampShare(trail)
	k.fill(r, k.style().Well)
	in := r.Inset(1)
	if trail > share {
		t := in
		t.W *= trail
		if t.W >= 2 {
			k.fill(t, Trail)
		}
	}
	if share > 0 {
		in.W *= share
		if in.W >= 2 {
			k.fill(in, c)
		}
	}
	k.line(r, BorderWidth, k.style().Edge)
}

// clampShare keeps a share of a bar between 0 and 1. Not a number is 0.
func clampShare(s float32) float32 {
	if !(s > 0) {
		return 0
	}
	return min(s, 1)
}

// Frame draws the frame of a meter on the HUD, such as the player's
// health: a dark body, a border, and gold marks on its corners.
func (k *Kit) Frame(r Rect) {
	k.fill(r, Panel)
	k.line(r, BorderWidth, Border)
	const arm, thick = 2 * Grid, 2
	for _, c := range [4][2]float32{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
		x := r.X + c[0]*(r.W-thick)
		y := r.Y + c[1]*(r.H-thick)
		ax := r.X + c[0]*(r.W-arm)
		ay := r.Y + c[1]*(r.H-arm)
		rl.DrawRectangleRec(k.rec(Rect{ax, y, arm, thick}), Gold)
		rl.DrawRectangleRec(k.rec(Rect{x, ay, thick, arm}), Gold)
	}
}

// Sweep darkens what is left of a wait over a square part, as a sector
// that clears clockwise from the top: left is from 0 to 1.
func (k *Kit) Sweep(r Rect, left float32) {
	left = clampShare(left)
	if left <= 0 {
		return
	}
	box := k.rec(r)
	rl.BeginScissorMode(int32(box.X), int32(box.Y), int32(box.Width), int32(box.Height))
	centre := rl.NewVector2(box.X+box.Width/2, box.Y+box.Height/2)
	reach := float32(math.Hypot(float64(box.Width), float64(box.Height))) / 2
	// Angles run clockwise on the screen; the top is -90.
	rl.DrawCircleSector(centre, reach, -90+360*(1-left), 270, 48, CoolShade)
	rl.EndScissorMode()
}

// Tooltip asks for a tooltip for a part the pointer is over. It shows once
// the pointer has rested on the part for TooltipDelay, at the end of the
// frame, over everything.
func (k *Kit) Tooltip(anchor Rect, title, body string) {
	if !anchor.Has(k.mx, k.my) {
		return
	}
	if anchor != k.hoverAt {
		k.hoverAt, k.hoverFor = anchor, 0
	}
	k.hoverFor += rl.GetFrameTime()
	if k.hoverFor >= TooltipDelay {
		k.tip = &tip{anchor, title, body}
	}
}

// ShowTooltip draws a tooltip at once, without a pointer. It is for
// pictures of a screen.
func (k *Kit) ShowTooltip(anchor Rect, title, body string) { k.tip = &tip{anchor, title, body} }

func (k *Kit) drawTip(t tip) {
	const width, pad = 280, 3 * Grid
	inner := float32(width - 2*pad)
	measure := func(s string) float32 { return k.Measure(s, Small, Plain) }
	h := float32(pad*2) + float32(Body)*1.35
	if t.body != "" {
		h += Grid + float32(len(Wrap(t.body, inner, measure)))*float32(Small)*1.35
	}
	r := TooltipPlace(t.anchor, width, h, k.W(), k.H())
	k.PlainPanel(r)
	k.Label(r.X+pad, r.Y+pad, t.title, Body, Strong, k.style().Gold)
	if t.body != "" {
		k.Lines(r.X+pad, r.Y+pad+float32(Body)*1.35+Grid, inner, t.body, Small, Plain, k.style().Dim)
	}
}

// Pointer gives where the pointer is, in design units, and whether the
// left button is down, for a part the caller draws and handles itself
// (the block painter's canvas). A kit that only shows gives (-1, -1,
// false), or where the pointer is with Hovers.
func (k *Kit) Pointer() (x, y float32, down bool) { return k.mx, k.my, k.down }
