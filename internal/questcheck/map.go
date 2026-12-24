package questcheck

import (
	"fmt"
	"html"
	"slices"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// The quest map: every quest as a box, a row for each chapter, each quest
// to the right of those it needs, and an arrow to each that needs it. A box
// says who gives it, what it needs and what it opens.

const (
	boxW, boxGapX    = 250, 70
	boxGapY, lineH   = 18, 17
	mapEdge, headH   = 24, 30
	mapFont          = "font-family=\"Verdana, DejaVu Sans, sans-serif\""
	inkDark, inkSoft = "#33291f", "#6b5a48"
)

// chapterColours are each chapter's box colour and its edge's, in the order
// of quest.Chapters.
var chapterColours = [][2]string{
	{"#fff3cf", "#c99a2e"}, {"#e6f1dc", "#6f9a4c"}, {"#e2ecf7", "#5a86b5"}, {"#f7e6ef", "#b56a92"}, {"#efe6f9", "#8467b0"},
}

type box struct {
	q     *quest.Quest
	lines []string
	x, y  int
	h     int
}

// Map draws the quests of a book as an SVG picture.
func Map(b *quest.Book) []byte {
	boxes := map[string]*box{}
	// A quest's column: one more than the furthest of those it needs.
	var column func(q *quest.Quest) int
	column = func(q *quest.Quest) int {
		n := 0
		for _, id := range q.Needs.Quests {
			if o := b.Quest(id); o != nil {
				n = max(n, column(o)+1)
			}
		}
		return n
	}
	y, right := mapEdge+headH, 0
	var rows strings.Builder
	for ci, ch := range quest.Chapters {
		below := map[int]int{} // each column's next free height in this row
		bottom := 0
		for _, q := range b.Quests {
			if q.Chapter != ch.ID {
				continue
			}
			c := column(q)
			top := max(below[c], y+headH)
			bx := &box{q: q, lines: about(b, q), x: mapEdge + c*(boxW+boxGapX), y: top}
			bx.h = 32 + lineH*len(bx.lines)
			boxes[q.ID] = bx
			below[c] = top + bx.h + boxGapY
			bottom, right = max(bottom, below[c]), max(right, bx.x+boxW)
		}
		if bottom == 0 {
			continue
		}
		fmt.Fprintf(&rows, "<text x=\"%d\" y=\"%d\" font-size=\"16\" font-weight=\"bold\" fill=\"%s\">%s</text>\n", mapEdge, y+18, chapterColours[ci%len(chapterColours)][1], html.EscapeString(ch.Name))
		y = bottom + 10
	}
	right = max(right, 420)
	var out strings.Builder
	fmt.Fprintf(&out, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"%d\" height=\"%d\" viewBox=\"0 0 %[1]d %[2]d\" %s>\n", right+mapEdge, y+mapEdge, mapFont)
	fmt.Fprintf(&out, "<rect width=\"100%%\" height=\"100%%\" fill=\"#fffdf8\"/>\n<defs><marker id=\"to\" viewBox=\"0 0 8 8\" refX=\"8\" refY=\"4\" markerWidth=\"8\" markerHeight=\"8\" orient=\"auto\"><path d=\"M0 0 L8 4 L0 8 z\" fill=\"%s\"/></marker></defs>\n", inkSoft)
	fmt.Fprintf(&out, "<text x=\"%d\" y=\"%d\" font-size=\"20\" font-weight=\"bold\" fill=\"%s\">The quests: %d</text>\n", mapEdge, mapEdge+14, inkDark, len(b.Quests))
	out.WriteString(rows.String())
	// The arrows are under the boxes.
	for _, q := range b.Quests {
		to := boxes[q.ID]
		for i, id := range q.Needs.Quests {
			from := boxes[id]
			if from == nil {
				continue
			}
			x0, y0, x1 := from.x+boxW, from.y+from.h/2, to.x
			y1 := to.y + (i+1)*to.h/(len(q.Needs.Quests)+1)
			fmt.Fprintf(&out, "<path d=\"M%d %d C%d %d %d %d %d %d\" fill=\"none\" stroke=\"%s\" stroke-width=\"1.5\" marker-end=\"url(#to)\"/>\n",
				x0, y0, x0+boxGapX*2/3, y0, x1-boxGapX*2/3, y1, x1, y1, inkSoft)
		}
	}
	for _, q := range b.Quests {
		bx := boxes[q.ID]
		col := chapterColours[slices.IndexFunc(quest.Chapters, func(c quest.Chapter) bool { return c.ID == q.Chapter })%len(chapterColours)]
		fmt.Fprintf(&out, "<rect x=\"%d\" y=\"%d\" width=\"%d\" height=\"%d\" rx=\"8\" fill=\"%s\" stroke=\"%s\" stroke-width=\"1.5\"/>\n", bx.x, bx.y, boxW, bx.h, col[0], col[1])
		fmt.Fprintf(&out, "<text x=\"%d\" y=\"%d\" font-size=\"13\" font-weight=\"bold\" fill=\"%s\">%s</text>\n", bx.x+10, bx.y+20, inkDark, html.EscapeString(short(q.Name, 28)))
		for i, l := range bx.lines {
			fmt.Fprintf(&out, "<text x=\"%d\" y=\"%d\" font-size=\"11\" fill=\"%s\">%s</text>\n", bx.x+10, bx.y+38+i*lineH, inkSoft, html.EscapeString(short(l, 38)))
		}
	}
	out.WriteString("</svg>\n")
	return []byte(out.String())
}

// short cuts a text to n characters.
func short(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}

// about says what a box says under the quest's name.
func about(b *quest.Book, q *quest.Quest) []string {
	who := func(id string) string {
		if m, ok := b.Cast.Member(id); ok {
			return m.Name
		}
		return id
	}
	title := func(id string) string { return strings.ReplaceAll(id, "_", " ") }
	steps := "steps"
	if len(q.Steps) == 1 {
		steps = "step"
	}
	out := []string{fmt.Sprintf("%s · %d %s", who(q.Giver), len(q.Steps), steps)}
	if q.Needs.Level > 1 {
		out = append(out, fmt.Sprintf("needs keeper level %d", q.Needs.Level))
	}
	if q.Needs.Weapon != "" {
		out = append(out, "needs the "+title(q.Needs.Weapon))
	}
	if len(q.Needs.Any) > 0 {
		out = append(out, "needs one of:")
		for _, id := range q.Needs.Any {
			name := title(id)
			if o := b.Quest(id); o != nil {
				name = o.Name
			}
			out = append(out, "- "+name)
		}
	}
	r := q.Rewards
	if r.Weapon != "" {
		kind := "weapon"
		if t, ok := progress.TypeByID(r.Weapon); ok {
			if f, ok := t.Family(); ok {
				kind = f.ID()
			}
		}
		out = append(out, fmt.Sprintf("+ %s (%s)", title(r.Weapon), kind))
	}
	if r.Keepsake != "" {
		out = append(out, "+ keepsake: "+title(r.Keepsake))
	}
	for _, id := range r.Opens {
		out = append(out, "+ opens: "+title(id))
	}
	for _, id := range r.Seats {
		out = append(out, "+ a seat for "+who(id))
	}
	n := len(q.Memories)
	memories := "Memories"
	if n == 1 {
		memories = "Memory"
	}
	return append(out, fmt.Sprintf("+ %d %s, %d XP", n, memories, r.XP))
}
