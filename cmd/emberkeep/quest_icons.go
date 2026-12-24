package main

import (
	"image/color"
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// The pictures of the quests (#464, docs/ui.md "Quests"): what an objective
// is about, for a keeper who cannot read yet. Each is original pixel art 12
// by 12, kept as text so that a new one is easy to add. The HUD draws one
// flat, in whole pixels, and the world draws the same one thick, as a thing
// to find or a reward that turns. A quest file names them: a step's and a
// quest's icon, and a prop's model.

// questInk are the colours of the pictures, by their letter.
var questInk = map[byte]color.RGBA{
	'g': {0xD9, 0xA4, 0x41, 0xFF}, 'G': {0xF6, 0xD2, 0x7A, 0xFF}, 'c': {0xFF, 0xF4, 0xDC, 0xFF},
	'd': {0x3A, 0x28, 0x18, 0xFF}, 'b': {0x8A, 0x5A, 0x2E, 0xFF}, 'B': {0xB9, 0x82, 0x48, 0xFF},
	'k': {0x6B, 0x66, 0x60, 0xFF}, 's': {0xA9, 0xB4, 0xBC, 0xFF}, 'S': {0xE6, 0xEC, 0xEE, 0xFF},
	'e': {0xFF, 0x8A, 0x24, 0xFF}, 'l': {0x5E, 0x9A, 0x4E, 0xFF}, 'L': {0x9C, 0xCB, 0x7A, 0xFF},
	'w': {0x4E, 0x94, 0xC8, 0xFF}, 'W': {0x9A, 0xCF, 0xEA, 0xFF}, 'p': {0xF0, 0xA0, 0xBE, 0xFF},
	'v': {0x82, 0x6E, 0xC0, 0xFF},
}

// questPixels is the side of a picture, in its own pixels.
const questPixels = 12

// questArt are the pictures, by name: 12 rows of 12 letters, a dot for
// nothing.
var questArt = map[string]string{
	// What to do.
	"talk": `
..cccccccc..
.cccccccccc.
cccccccccccc
ccddccddccdd
ccddccddccdd
cccccccccccc
.cccccccccc.
..cccccccc..
...ccc......
..ccc.......
.cc.........
............`,
	"go": `
............
.bb.........
.BBb........
.BBb...bb...
.BBb...BBb..
.BBBb..BBb..
.BBBBb.BBb..
.dddddb.BBBb
.......BBBBB
.......ddddd
............
............`,
	"find": `
...gggg.....
..gWWWWg....
.gWcWWWWg...
.gWWWWWWg...
.gWWWWWWg...
.gWWWWWWg...
..gWWWWg....
...gggggB...
.......BBb..
........BBb.
.........BB.
............`,
	"bring": `
............
...bbbbbb...
..b......b..
.b..pp.GG.b.
.b.pppGGG.b.
BBBBBBBBBBBB
.BbBbBbBbBb.
.bBbBbBbBbB.
.BbBbBbBbBb.
..bBbBbBbB..
..BBBBBBBB..
............`,
	"use": `
.....G......
.G...G...G..
..G.....G...
....cc......
....cc......
....cccc....
....cccccc..
.cc.cccccc..
.ccccccccc..
..cccccccc..
...cccccc...
...gggggg...`,
	"order": `
............
G...........
G...GG......
G....G..GGG.
G...G.....G.
G...GG...G..
..........G.
gg..gg..GGG.
gg..gg..gggg
gg..gggggggg
gggggggggggg
............`,
	"match": `
............
..WWW..WWW..
..WWWWWWWW..
..WWW..WWW..
..WWWWWWWW..
............
..gg....gg..
..gggggggg..
..gggggggg..
..gggggggg..
..gggggggg..
............`,
	"follow": `
............
...cc.......
..cccc......
..cccc..GG..
...cc..GGGG.
.......GGGG.
..cc....GG..
.cccc.......
.cccc..GG...
..cc..GGGG..
......GGGG..
.......GG...`,
	"chase": `
............
.......cc...
W......cc...
.WW..ccc....
....cccccc..
WW...ccc....
.....cccc...
.WW.cc..cc..
W...c....c..
...cc....cc.
............
............`,
	"build": `
.....SS.....
..ssssssb...
..ssssssB...
.....bb.....
.....BB.....
.....bb.....
.....BB.....
.ggg.bb.ggg.
.ggg.BB.ggg.
............
ggg.ggg.gggg
ggg.ggg.gggg`,
	"choose": `
...cccccc...
..cccccccc..
..cc....ccc.
.........cc.
.......ccc..
.....ccc....
.....cc.....
.....cc.....
............
.....GG.....
.....GG.....
............`,
	"star": `
.....GG.....
.....GG.....
....GGGG....
....GGGG....
GGGGGGGGGGGG
.GGGGGGGGGG.
..GGGGGGGG..
..GGGGGGGG..
.GGGG..GGGG.
.GGG....GGG.
.G........G.
............`,
	"sword": `
.........SS.
........SSs.
.......SSs..
......SSs...
.....SSs....
.g..SSs.....
.ggSSs......
..ggs.......
..ggg.......
.bb.gg......
bb..........
b...........`,
	"shield": `
.gggggggggg.
.gwwwGGwwwg.
.gwwwGGwwwg.
.gwwwGGwwwg.
.gGGGGGGGGg.
.gGGGGGGGGg.
.gwwwGGwwwg.
.gwwwGGwwwg.
..gwwGGwwg..
...gwGGwg...
....gggg....
.....gg.....`,
	// The weapons.
	"sword_shield": `
..........S.
ggggggg..Ss.
gwwGwwg.Ss..
gwwGwwgSs...
gGGGGGSs....
gwwGwSs.....
gwwGSsg.....
.gwgsg......
..ggg.......
.gg.g.......
bb..........
b...........`,
	"bow": `
....BBBb....
..BB....b...
.B......cb..
.b......c...
B.......c...
Bssssssssse.
B.......c...
.b......c...
.B......cb..
..BB....b...
....BBBb....
............`,
	"fire_staff": `
........e...
.......eG...
......eGGe..
......eGce..
.......ee...
......bb....
.....bB.....
....bB......
...bB.......
..bB........
.bB.........
.b..........`,
	"ember_censer": `
.....gg.....
....g..g....
...g....g...
...g....g...
...g....g...
..gggggggg..
.ggeGccGegg.
.geGcccGeeg.
.ggeGGGGegg.
..gggggggg..
....gggg....
...gggggg...`,
	// Things.
	"book": `
............
..vvvvvvvv..
.vvvvvvvvvv.
.vvGGGGGGvv.
.vvGvvvvGvv.
.vvGvGGvGvv.
.vvGvvvvGvv.
.vvGGGGGGvv.
.vvvvvvvvvv.
.vcccccccccv
.vvvvvvvvvv.
............`,
	"letter": `
............
............
cccccccccccc
cBccccccccBc
ccBccccccBcc
cccBccccBccc
cccc.BB.cccc
cccccggccccc
ccccccgccccc
cccccccccccc
............
............`,
	"lantern": `
.....gg.....
....g..g....
....gggg....
...gggggg...
..gGGGGGGg..
..gGGccGGg..
..gGccccGg..
..gGccccGg..
..gGGccGGg..
..gGGGGGGg..
..gggggggg..
...gggggg...`,
	"ember": `
......e.....
.....ee.....
.....eee....
..e.eeee....
..eeeGGee.e.
..eeGGGGeee.
.eeGGGGGGee.
.eeGGccGGee.
.eeGccccGee.
..eGccccGe..
...eGGGGe...
....eeee....`,
	"home": `
.....BB.....
....BBBB....
...BBBBBB...
..BBBBBBBB..
.BBBBBBBBBB.
BBccccccccBB
..cccccGGc..
..cbbccGGc..
..cbbccccc..
..cbbccccc..
..cbbccccc..
............`,
	"pot": `
...c....c...
....c....c..
...c....c...
............
kkkkkkkkkkkk
.kGGGGGGGGk.
.kkkkkkkkkk.
.kkskkkkkkk.
.kkskkkkkkk.
.kkkkkkkkkk.
..kkkkkkkk..
...k....k...`,
	"flower": `
...pp.pp....
..pppppp....
..ppGGpp....
...pGGp.....
..ppGGpp....
..pppppp....
...pp.pp....
.....l......
.LL..l......
..LL.l.LL...
....Ll.L....
.....l......`,
	"leaf": `
.........LL.
.......LLLL.
.....LLLLll.
....LLLLll..
...LLLlLl...
..LLLlLLl...
..LLlLLl....
..LlLLl.....
..lLLl......
.lll........
.l..........
............`,
	"water": `
.....W......
.....W......
....WWW.....
....WwW.....
...WWwwW....
..WWwwwwW...
..WwwwwwW...
.WWwwwwwwW..
.WcwwwwwwW..
.WccwwwwwW..
..WWwwwwW...
....WWWW....`,
	"hat": `
............
....pp......
...LppL.....
....BBBB....
...BBBBBB...
...BBBBBB...
...gggggg...
...BBBBBB...
BBBBBBBBBBBB
.bbbbbbbbbb.
............
............`,
	"dummy": `
....GGGG....
...GGGGGG...
...GdGGdG...
...GGGGGG...
....GGGG....
bbbbBBBBbbbb
bbbBGGGGBbbb
...BGggGB...
...BGGGGB...
....BBBB....
.....bb.....
...bbbbbb...`,
	"banner": `
.gggggggggg.
..vvvvvvvv..
..vvvGGvvv..
..vvGccGvv..
..vGccccGv..
..vGccccGv..
..vvGGGGvv..
..vvvvvvvv..
..vvvvvvvv..
..vvv..vvv..
..vv....vv..
............`,
	"gift": `
...gg..gg...
..g..gg..g..
...gggggg...
wwwwwggwwwww
wwwwwggwwwww
.wwwwggwwww.
.wwwwggwwww.
.gggggggggg.
.wwwwggwwww.
.wwwwggwwww.
.wwwwggwwww.
............`,
	"key": `
............
............
..ggg.......
.g...g......
g.....g.....
g.....gggggg
g.....gggggg
.g...g..g.g.
..ggg...g.g.
............
............
............`,
	"bell": `
.....gg.....
.....gg.....
...gGGggg...
..gGGggggg..
..gGGggggg..
..gGGggggg..
..gGGggggg..
.gGGggggggg.
gggggggggggg
gggggggggggg
.....bb.....
.....bb.....`,
	"chair": `
..BB....BB..
..BBBBBBBB..
..BB....BB..
..BBBBBBBB..
..BB....BB..
..BBBBBBBB..
.pppppppppp.
.pppppppppp.
.BBBBBBBBBB.
.BB......BB.
.BB......BB.
.BB......BB.`,
	"keeper": `
...ssssss...
..sSSssssk..
..sSSssssk..
.sggggggggk.
.scccccccck.
.sccdccdcck.
.scccccccck.
.sskccccksk.
..sskkkkss..
..wwwwwwww..
.wwwwGGwwww.
.wwwwGGwwww.`,
	"scroll": `
.gggggggggg.
.gggggggggg.
..cccccccc..
..cddddddc..
..cccccccc..
..cdddddcc..
..cccccccc..
..cddddddc..
..cccccccc..
.gggggggggg.
.gggggggggg.
............`,
}

// questAlso are other names of the pictures, so that a quest may say what
// it means.
var questAlso = map[string]string{
	"walk": "go", "boots": "go", "look": "find", "search": "find", "carry": "bring", "basket": "bring",
	"hand": "use", "lever": "use", "fight": "sword", "calm": "sword", "fire": "ember", "flame": "ember",
	"hearth": "ember", "house": "home", "soup": "pot", "saucepan": "pot", "herb": "leaf", "plant": "leaf",
	"weed": "leaf", "seed": "leaf", "water_can": "water", "watering_can": "water", "question": "choose",
	"flag": "banner", "present": "gift", "quest": "scroll", "list": "scroll", "seat": "chair", "you": "keeper",
	"defeat": "sword", "protect": "shield", "wear_or_hold": "sword_shield", "scene": "star", "lamp": "lantern",
}

// questPicture gives the name of the picture an id asks for: its own, or
// the one of the first word it has that is known, or that of or, which is
// a kind of step or a picture that is there.
func questPicture(id, or string) string {
	try := func(n string) (string, bool) {
		if a, ok := questAlso[n]; ok {
			n = a
		}
		_, ok := questArt[n]
		return n, ok
	}
	if n, ok := try(id); ok {
		return n
	}
	for _, word := range strings.Split(id, "_") {
		if n, ok := try(word); ok {
			return n
		}
	}
	if n, ok := try(or); ok {
		return n
	}
	return "gift"
}

// stepPicture gives the picture of a step: the one it names, or that of
// its kind.
func stepPicture(s *quest.Step) string { return questPicture(s.Icon, s.Kind) }

// questRow is a run of one colour in a picture.
type questRow struct {
	x, y, wide int
	ink        color.RGBA
}

// questRuns gives a picture's runs, row by row.
func questRuns(name string) []questRow {
	rows := strings.Split(strings.TrimPrefix(questArt[name], "\n"), "\n")
	var out []questRow
	for y, row := range rows {
		for x := 0; x < len(row); {
			n := 1
			for x+n < len(row) && row[x+n] == row[x] {
				n++
			}
			if c, ok := questInk[row[x]]; ok {
				out = append(out, questRow{x, y, n, c})
			}
			x += n
		}
	}
	return out
}

// drawQuestPicture draws a picture as large as it fits in a square of side
// design units at x, y in whole pixels of the screen, so that its pixels
// stay square; turn, 1 for none, is how wide it shows of its whole width,
// for one that turns.
func drawQuestPicture(k *ui.Kit, name string, x, y, side, alpha, turn float32) {
	sc := k.Scale()
	px := max(1, float32(math.Floor(float64(side*sc/questPixels))))
	left := float32(math.Round(float64((x+side/2)*sc))) - px*questPixels/2*turn
	top := float32(math.Round(float64((y+side/2)*sc))) - px*questPixels/2
	for _, r := range questRuns(name) {
		rl.DrawRectangleRec(rl.NewRectangle(left+float32(r.x)*px*turn, top+float32(r.y)*px, float32(r.wide)*px*turn, px), fadedBy(r.ink, alpha))
	}
}

// drawQuestThing draws a picture as a thing in the world: a pixel thick,
// tall blocks high, standing on at and turned by yaw.
func drawQuestThing(name string, at [3]float64, tall, yaw float64) {
	px := float32(tall / questPixels)
	rl.PushMatrix()
	rl.Translatef(float32(at[0]), float32(at[1]), float32(at[2]))
	rl.Rotatef(float32(yaw*180/math.Pi), 0, 1, 0)
	for _, r := range questRuns(name) {
		mid := rl.NewVector3((float32(r.x)+float32(r.wide)/2-questPixels/2)*px, (questPixels-float32(r.y)-0.5)*px, 0)
		rl.DrawCube(mid, float32(r.wide)*px, px, px*1.6, r.ink)
	}
	rl.PopMatrix()
}
