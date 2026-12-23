package dress

import "strings"

// The fifteen windows of the Great Hall, each a story of the Keep. A
// window is 24 by 72 stitches; both faces of the glass show it, so from
// outside it is seen in a mirror. Most of every window is amber, because
// the sun's shafts fall in amber (cmd/emberkeep, alive.go). A figure has
// a line of lead round it, which is what makes it read from the door.

// greatFolk is somebody seen from the front, without their arms: h hair,
// d beard (or chin), x robe, z belt, n boots, e eye.
var greatFolk = greatRows(
	"..hhhh..",
	".hhhhhh.",
	".hpppph.",
	".heppeh.",
	"..pppp..",
	"..dddd..",
	".xxxxxx.",
	".xxxxxx.",
	".xxxxxx.",
	".xxxxxx.",
	".zzzzzz.",
	".xxxxxx.",
	".xxxxxx.",
	".xxxxxx.",
	"..n..n..",
	".nn..nn.",
)

// greatBack is somebody who walks away.
var greatBack = greatRows(
	"..hhhh..",
	".hhhhhh.",
	".hhhhhh.",
	".hhhhhh.",
	"..hhhh..",
	"..xxxx..",
	".xxxxxx.",
	".xxxxxx.",
	".xxxxxx.",
	".xxxxxx.",
	".zzzzzz.",
	".xxxxxx.",
	".xxxxxx.",
	".xxxxxx.",
	"..n..n..",
	"..n..n..",
)

// greatSomebody draws a figure at (x, y): dyes are its colours (greatArt.dye),
// arms the left and the right arm as seen: d down, u up, o out, "." none.
func greatSomebody(a, body *greatArt, x, y, scale int, dyes string, arms string) {
	robe := byte('x')
	d := strings.Fields(dyes)
	for _, p := range d {
		if p[0] == 'x' {
			robe = p[1]
		}
	}
	for i := 0; i < 2; i++ {
		col, out := 0, -1
		if i == 1 {
			col, out = 7, 1
		}
		arm := func(cx, cy, w, h int, k byte) { a.rect(x+cx*scale, y+cy*scale, w*scale, h*scale, k) }
		switch arms[i] {
		case 'd':
			arm(col, 6, 1, 6, robe)
			arm(col, 12, 1, 1, 'p')
		case 'u':
			arm(col, 3, 1, 5, robe)
			arm(col, 2, 1, 1, 'p')
		case 'o':
			arm(min(col, col+out), 7, 2, 1, robe)
			arm(col+2*out, 7, 1, 1, 'p')
		}
	}
	a.draw(body.dye(append(d, "el")...), x, y, scale)
}

// greatPane is a window with its frame and its ground, before its story.
func greatPane(ground byte) *greatArt {
	a := greatNewArt(24, 72, ground)
	for y := 0; y < 72; y++ {
		k := byte('A')
		if y/4%2 == 1 {
			k = 'r'
		}
		a.set(1, y, k)
		a.set(22, y, k)
	}
	for _, x := range []int{0, 2, 21, 23} {
		a.rect(x, 0, 1, 72, 'l')
	}
	a.rect(0, 0, 24, 1, 'l')
	a.rect(0, 71, 24, 1, 'l')
	return a
}

// greatStory puts a story's figures in a pane: within the frame, with
// their lead, and under them a band of ruby with a line of lead.
func greatStory(a, fig *greatArt) *greatArt {
	inner := greatNewArt(24, 72, '.')
	for y := 1; y < 71; y++ {
		for x := 3; x < 21; x++ {
			inner.set(x, y, fig.at(x, y))
		}
	}
	for _, y := range []int{12, 34, 54} { // the bars that carry the glass
		for x := 3; x < 21; x++ {
			if inner.at(x, y) == '.' {
				a.set(x, y, 'l')
			}
		}
	}
	a.lead(inner, 'l')
	return a
}

func greatFig() *greatArt { return greatNewArt(24, 72, '.') }

// greatHill draws a stepped hill with its top at (x, y) down to the
// bottom of the window, falling a stitch every run stitches.
func greatHill(a *greatArt, x, y, run int, k byte) {
	for i := 3; i < 21; i++ {
		top := y + iabs(i-x)/run
		a.rect(i, top, 1, 71-top, k)
	}
}

// greatHeartfire is the north middle window: two pairs of hands hold up
// the fire of the Spire, and under them the Keep stands on its green hill.
func greatHeartfire() *greatArt {
	a := greatPane('B')
	a.disc(24, 56, 36, 'b')
	for _, s := range [][2]int{{5, 3}, {17, 5}, {11, 2}, {4, 13}, {19, 11}} {
		a.set(s[0], s[1], 'w')
	}
	f := greatFig()
	f.rect(8, 8, 8, 6, 'a')
	f.rect(6, 14, 12, 6, 'a')
	f.rect(4, 20, 16, 17, 'a')
	f.rect(11, 10, 2, 4, 'o')
	f.rect(10, 13, 4, 5, 'o')
	f.rect(9, 18, 6, 6, 'o')
	f.rect(8, 24, 8, 13, 'o')
	f.rect(11, 17, 2, 4, 'A')
	f.rect(10, 21, 4, 5, 'A')
	f.rect(9, 26, 6, 11, 'A')
	f.rect(11, 25, 2, 12, 'y')
	// the bowl, and the hands under it
	f.rect(5, 37, 14, 3, 'i')
	f.rect(7, 40, 10, 2, 'i')
	f.rect(9, 42, 6, 2, 'i')
	f.rect(3, 36, 2, 8, 'p')
	f.rect(19, 36, 2, 8, 'p')
	f.rect(4, 42, 5, 5, 'p')
	f.rect(15, 42, 5, 5, 'p')
	f.rect(3, 47, 6, 4, 'w')
	f.rect(15, 47, 6, 4, 'w')
	greatStory(a, f)
	// the Keep on its hill, small under the great hands
	h := greatFig()
	greatHill(h, 12, 62, 3, 'g')
	h.rect(10, 53, 4, 10, 'p')
	h.rect(11, 50, 2, 3, 'r')
	h.rect(6, 58, 3, 6, 'p')
	h.rect(15, 58, 3, 6, 'p')
	h.rect(6, 56, 3, 2, 'r')
	h.rect(15, 56, 3, 2, 'r')
	h.rect(9, 60, 6, 3, 'p')
	h.rect(11, 60, 2, 3, 'n')
	h.set(11, 56, 'y')
	h.set(12, 56, 'y')
	h.set(7, 60, 'y')
	h.set(16, 60, 'y')
	for y := 50; y < 71; y++ {
		for x := 3; x < 21; x++ {
			if h.at(x, y) == '.' {
				h.set(x, y, 'b')
			}
			a.set(x, y, h.at(x, y))
		}
	}
	a.rect(3, 50, 18, 1, 'l')
	return greatFrameAgain(a)
}

// greatSpark: the first spark, and three giants look up at it.
func greatSpark() *greatArt {
	a := greatPane('B')
	a.disc(24, 44, 40, 'b')
	a.disc(24, 44, 26, 'a')
	a.disc(24, 44, 15, 'A')
	f := greatFig()
	f.rect(11, 14, 2, 16, 'y')
	f.rect(4, 21, 16, 2, 'y')
	f.rect(9, 19, 6, 6, 'y')
	f.rect(10, 20, 4, 4, 'w')
	greatStory(a, f)
	g := greatFig()
	greatSomebody(g, greatFolk, 0, 45, 1, "hn dn xr za nn", "..")
	for i, dye := range []string{"hn dp xr", "hi dw xg", "ho dp xv"} {
		x := 3 + 6*i
		y := 46 - i%2*6
		h := greatRows(
			"hhhhhh",
			"hhhhhh",
			"heppeh",
			"heppeh",
			"pppppp",
			"pnnnnp",
			".dddd.",
			"xddddx",
			"xxddxx",
		).dye(append(strings.Fields(dye), "el", "nr")...)
		g = greatFig()
		g.draw(h, x, y, 1)
		g.rect(x, y+9, 6, 71, strings.Fields(dye)[2][1])
		g.rect(x, y+13, 6, 2, 'a')
		// hands held up to the light
		if i != 1 {
			g.rect(x+2, y+15, 2, 5, 'p')
		}
		in := greatFig()
		for yy := 30; yy < 71; yy++ {
			for xx := 3; xx < 21; xx++ {
				in.set(xx, yy, g.at(xx, yy))
			}
		}
		a.lead(in, 'l')
	}
	return greatFrameAgain(a)
}

// greatFrameAgain lays the frame over what a story drew over it.
func greatFrameAgain(a *greatArt) *greatArt {
	p := greatPane('.')
	a.draw(p, 0, 0, 1)
	return a
}

// greatCarrying: the carrying of the stones, and a keeper with a pebble.
func greatCarrying() *greatArt {
	a := greatPane('a')
	a.disc(34, 14, 14, 'A')
	f := greatFig()
	greatHill(f, 22, 30, 1, 'g')
	greatStory(a, f)
	f = greatFig()
	greatSomebody(f, greatFolk, 4, 15, 1, "hn dn xv za nn", "uu")
	f.rect(3, 10, 11, 7, 'i')
	greatStory(a, f)
	f = greatFig()
	greatHill(f, 2, 52, 2, 'G')
	greatStory(a, f)
	f = greatFig()
	greatSomebody(f, greatFolk, 5, 38, 2, "ho do xr za nn", "uu")
	f.rect(4, 31, 17, 9, 'i')
	f.rect(5, 32, 6, 3, 'w')
	greatStory(a, f)
	f = greatFig()
	f.draw(greatRows("..iii", "..iii", ".hhh.", ".ppp.", "xxxxx", ".xxx.", ".n.n.").dye("hn", "xb"), 3, 62, 1)
	greatStory(a, f)
	return greatFrameAgain(a)
}

// greatGateOpened: the gate stands open, and the keepers walk in.
func greatGateOpened() *greatArt {
	a := greatPane('a')
	f := greatFig()
	f.rect(3, 14, 18, 57, 'i')
	for i := 0; i < 6; i++ {
		f.rect(3+3*i, 11, 2, 3, 'i')
	}
	greatStory(a, f)
	f = greatFig()
	f.rect(6, 26, 12, 40, 'A')
	f.rect(8, 23, 8, 3, 'A')
	f.rect(10, 21, 4, 2, 'A')
	greatStory(a, f)
	a.disc(24, 74, 14, 'y')
	f = greatFig()
	f.rect(3, 26, 4, 40, 'n')
	f.rect(17, 26, 4, 40, 'n')
	greatStory(a, f)
	for _, y := range []int{32, 44, 58} {
		a.rect(3, y, 4, 2, 'l')
		a.rect(17, y, 4, 2, 'l')
	}
	f = greatFig()
	f.rect(3, 65, 18, 6, 'g')
	small := greatRows(".hhh.", ".hhh.", ".xxx.", "xxxxx", ".xxx.", ".xxx.", ".n.n.")
	for i, d := range []string{"hn xr", "ho xb", "hi xg"} {
		f.draw(small.dye(strings.Fields(d)...), 4+6*i, 60-i%2, 1)
	}
	for i, d := range []string{"hn xv", "hn xw"} {
		f.draw(small.dye(strings.Fields(d)...), 7+6*i, 48, 1)
	}
	greatStory(a, f)
	// the dog, last of all
	f = greatFig()
	f.draw(greatRows("n......nn", "n......nw", "nnnnnnnn.", ".nnnnnn..", ".n.n.n.n."), 6, 66, 1)
	a.draw(f, 0, 0, 1)
	return greatFrameAgain(a)
}

// greatLongWalk: the giants go away into the blue hills, and one waves.
func greatLongWalk() *greatArt {
	a := greatPane('a')
	a.disc(24, 26, 26, 'A')
	a.disc(24, 26, 16, 'y')
	hill := func(x, y, run int, k byte) {
		f := greatFig()
		greatHill(f, x, y, run, k)
		greatStory(a, f)
	}
	hill(18, 24, 2, 'v')
	hill(4, 32, 2, 'B')
	f := greatFig()
	f.draw(greatRows(".hh.", ".hh.", "xxxx", "xxxx", "xxxx", ".xx.", ".nn.").dye("hn", "xi"), 14, 19, 1)
	greatStory(a, f)
	hill(18, 42, 3, 'b')
	f = greatFig()
	greatSomebody(f, greatBack, 4, 27, 1, "hi xg za nn", "du")
	greatStory(a, f)
	hill(6, 60, 3, 'g')
	f = greatFig()
	greatSomebody(f, greatBack, 5, 43, 2, "hn xr za nn", "du")
	greatStory(a, f)
	return greatFrameAgain(a)
}

// greatTree is the tree of the four seasons: it stands at one place in
// all of them. crown "." leaves it bare.
func greatTree(a *greatArt, crown byte) {
	f := greatFig()
	f.rect(10, 30, 4, 34, 'n')
	f.rect(8, 61, 8, 3, 'n')
	f.rect(5, 26, 2, 8, 'n')
	f.rect(5, 33, 6, 2, 'n')
	f.rect(16, 22, 2, 9, 'n')
	f.rect(13, 30, 5, 2, 'n')
	f.rect(11, 16, 2, 15, 'n')
	if crown != '.' {
		f.disc(24, 42, 17, crown)
		f.disc(14, 52, 10, crown)
		f.disc(35, 50, 11, crown)
		f.disc(22, 26, 9, crown)
	}
	greatStory(a, f)
}

func greatSpring() *greatArt {
	a := greatPane('A')
	a.rect(3, 1, 18, 24, 'b')
	a.disc(12, 14, 8, 'w')
	a.disc(20, 16, 6, 'w')
	f := greatFig()
	greatHill(f, 12, 62, 6, 'g')
	greatStory(a, f)
	greatTree(a, '.')
	// new leaves in tufts, and blossom
	f = greatFig()
	for _, p := range [][2]int{{4, 24}, {8, 30}, {10, 14}, {15, 20}, {17, 28}, {13, 24}} {
		f.rect(p[0], p[1], 4, 3, 'g')
		f.rect(p[0]+1, p[1]-1, 2, 2, 'p')
	}
	greatStory(a, f)
	f = greatFig()
	f.draw(greatRows(".w...w.", "gegg.eg", "ggggggg", "gwwwwwg", "gg...gg").dye("el", ".g"), 13, 64, 1)
	greatStory(a, f)
	for i, k := range []byte{'r', 'y', 'v'} {
		a.set(4+3*i, 66-i%2, k)
		a.set(4+3*i, 67-i%2, 'G')
	}
	return greatFrameAgain(a)
}

func greatSummer() *greatArt {
	a := greatPane('b')
	a.disc(34, 14, 18, 'a')
	a.disc(34, 14, 11, 'y')
	a.rect(3, 40, 18, 31, 'A')
	greatTree(a, 'g')
	f := greatFig()
	for x := 3; x < 21; x += 2 {
		f.rect(x, 58+x%3, 1, 12, 'a')
		f.rect(x, 54+x%3, 1, 5, 'o')
	}
	a.draw(f, 0, 0, 1)
	a.rect(3, 68, 18, 3, 'n')
	bee := greatRows("ww.", "yly", ".ly")
	f = greatFig()
	f.draw(bee, 4, 44, 1)
	f.draw(bee, 15, 40, 1)
	f.draw(bee, 16, 50, 1)
	greatStory(a, f)
	return greatFrameAgain(a)
}

func greatAutumn() *greatArt {
	a := greatPane('A')
	a.rect(3, 1, 18, 34, 'a')
	f := greatFig()
	greatHill(f, 12, 61, 5, 'G')
	greatStory(a, f)
	greatTree(a, 'o')
	for _, p := range [][2]int{{5, 24}, {9, 20}, {14, 23}, {17, 27}, {10, 13}, {7, 30}, {13, 29}, {17, 21}} {
		a.rect(p[0], p[1], 2, 2, 'r')
	}
	f = greatFig()
	f.draw(greatRows(".r.rr.", "rrrrrr", "nnnnnn", "nanana", "nnnnnn", ".nnnn."), 4, 63, 1)
	f.draw(greatRows("..nnn..", ".ninin.", "ninininp", "nnnnnpel", ".p..p...").dye("el"), 13, 64, 1)
	greatStory(a, f)
	for _, p := range [][2]int{{5, 42}, {17, 46}, {7, 54}, {16, 57}} {
		a.rect(p[0], p[1], 2, 1, 'o')
	}
	return greatFrameAgain(a)
}

func greatWinter() *greatArt {
	a := greatPane('B')
	a.disc(12, 14, 12, 'w')
	a.disc(16, 12, 10, 'B')
	for i := 0; i < 16; i++ {
		a.set(4+(i*7)%16, 3+(i*11)%50, 'w')
	}
	f := greatFig()
	greatHill(f, 12, 58, 5, 'w')
	greatStory(a, f)
	greatTree(a, '.')
	// snow along the boughs, and the owl on one of them
	for _, r := range [][3]int{{5, 32, 5}, {14, 29, 3}, {5, 25, 2}, {16, 21, 2}, {11, 15, 2}, {8, 60, 2}, {14, 60, 2}} {
		a.rect(r[0], r[1], r[2], 1, 'w')
	}
	f = greatFig()
	f.draw(greatRows("n..n", "nnnn", "yeye", "nooN", "nwwn", "nwwn", ".oo.").dye("el", "Nn"), 14, 22, 1)
	greatStory(a, f)
	// the cottage with its lights on
	f = greatFig()
	f.rect(12, 56, 9, 10, 'n')
	f.rect(11, 53, 10, 3, 'w')
	f.rect(13, 51, 8, 2, 'w')
	f.rect(18, 47, 2, 4, 'i')
	f.rect(14, 58, 3, 3, 'y')
	f.rect(18, 59, 2, 7, 'r')
	greatStory(a, f)
	a.rect(3, 66, 18, 5, 'A')
	a.rect(3, 66, 18, 2, 'w')
	return greatFrameAgain(a)
}

// greatWarden is a window with one giant in it, and round their head a
// pale round of light.
func greatWarden(dyes, arms string, ground byte) *greatArt {
	a := greatPane('a')
	a.disc(24, 44, 24, 'A')
	f := greatFig()
	f.rect(3, 60, 18, 11, ground)
	greatStory(a, f)
	f = greatFig()
	greatSomebody(f, greatFolk, 4, 15, 2, dyes, arms)
	// a taller skirt: giants are long
	robe := strings.Fields(dyes)[2][1]
	body := greatFig()
	for y := 15; y < 43; y++ {
		for x := 0; x < 24; x++ {
			body.set(x, y, f.at(x, y))
		}
	}
	body.rect(6, 41, 12, 16, robe)
	body.rect(7, 57, 4, 4, 'n')
	body.rect(13, 57, 4, 4, 'n')
	greatStory(a, body)
	a.rect(8, 45, 1, 12, 'l') // a fold in it
	a.rect(14, 43, 1, 14, 'l')
	return a
}

func greatWith(a *greatArt, draw func(f *greatArt)) *greatArt {
	f := greatFig()
	draw(f)
	greatStory(a, f)
	return greatFrameAgain(a)
}

func greatGardener() *greatArt {
	a := greatWarden("hn dn xg za nn", "du", 'G')
	return greatWith(a, func(f *greatArt) {
		// the flower, as tall as the gardener
		f.rect(4, 26, 2, 42, 'g')
		f.rect(6, 48, 3, 2, 'g')
		f.disc(10, 44, 9, 'r')
		f.disc(10, 44, 4, 'y')
		// the can held up over it
		f.rect(16, 11, 5, 6, 'i')
		f.rect(12, 9, 5, 2, 'i')
		f.rect(11, 12, 1, 2, 'w')
		f.rect(9, 14, 1, 2, 'w')
	})
}

func greatBellRinger() *greatArt {
	a := greatWarden("hi dw xv zy nn", "uu", 'r')
	return greatWith(a, func(f *greatArt) {
		f.rect(10, 1, 4, 2, 'n')
		f.rect(9, 3, 6, 4, 'y')
		f.rect(8, 6, 8, 4, 'y')
		f.rect(6, 10, 12, 3, 'y')
		f.rect(11, 13, 2, 2, 'o')
	})
}

func greatLibrarian() *greatArt {
	a := greatWarden("hi dp xb zw nn", "oo", 'n')
	return greatWith(a, func(f *greatArt) {
		f.rect(5, 32, 14, 8, 'w')
		f.rect(5, 40, 14, 2, 'r')
		f.rect(11, 32, 2, 10, 'n')
		// the children, and the owl
		kid := greatRows(".hhh.", "hhhhh", ".hhh.", "xxxxx", "xxxxx")
		for i, d := range []string{"hn xr", "ho xg", "hy xv"} {
			f.draw(kid.dye(strings.Fields(d)...), 3+6*i, 61+i%2, 1)
		}
		f.draw(greatRows("n..n", "nnnn", "yeye", "nnnn", "nwwn", "nwwn").dye("el"), 17, 52, 1)
	})
}

func greatCaptain() *greatArt {
	a := greatWarden("hi do xr zy nn", "do", 'G')
	return greatWith(a, func(f *greatArt) {
		f.rect(5, 13, 14, 6, 'i') // the helmet
		f.rect(11, 9, 2, 4, 'r')
		f.rect(11, 19, 2, 3, 'i')
		greatSomebody(f, greatFolk, 13, 52, 1, "hi dp xb zy nn", "dd")
		f.rect(13, 50, 8, 3, 'i')
		f.rect(16, 48, 2, 2, 'o')
	})
}

func greatBaker() *greatArt {
	a := greatWarden("hw dp xw zr nn", "oo", 'n')
	return greatWith(a, func(f *greatArt) {
		f.rect(7, 9, 10, 6, 'w') // the hat
		f.rect(9, 7, 6, 2, 'w')
		f.rect(4, 36, 16, 5, 'o') // the pie
		f.rect(6, 33, 12, 3, 'o')
		f.rect(9, 34, 6, 1, 'r')
		f.rect(3, 41, 18, 2, 'i')
		for i := 0; i < 2; i++ { // its steam, either side of the face
			f.rect(4+14*i, 21, 1, 5, 'w')
			f.rect(5+14*i, 16, 1, 5, 'w')
			f.rect(4+14*i, 11, 1, 5, 'w')
		}
		f.rect(8, 44, 8, 11, 'r') // the apron
	})
}

func greatSmith() *greatArt {
	a := greatWarden("hn dn xi zo nn", "du", 'r')
	return greatWith(a, func(f *greatArt) {
		f.rect(18, 10, 2, 9, 'n') // the hammer, up
		f.rect(14, 5, 7, 6, 'b')
		f.rect(3, 50, 11, 4, 'B') // the anvil
		f.rect(6, 54, 5, 6, 'B')
		f.rect(4, 60, 9, 3, 'B')
		f.rect(4, 47, 7, 3, 'o')
		for _, p := range [][2]int{{4, 43}, {7, 40}, {3, 38}, {11, 44}, {5, 35}} {
			f.rect(p[0], p[1], 1, 1, 'y')
		}
	})
}
