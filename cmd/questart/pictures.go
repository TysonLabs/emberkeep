package main

// The little pictures: what a child who cannot read goes by. One picture
// is one thing wherever it is, on a book and on its shelf, on a candle and
// on the song sheet, and in the icon of the step. A letter is a colour
// (letters, colours.go); '.' is nothing.

var picShip = []string{
	".....k.....",
	".....kw....",
	"...wwkww...",
	"..wwwkwww..",
	".wwwwkwwww.",
	".wwwwkwwww.",
	".....k.....",
	"nnnnnnnnnnn",
	".nmmmmmmmn.",
	"B.nnnnnnn.B",
	"BB.BBB.BBBB",
}

var picPie = []string{
	"...w...w...",
	"....w...w..",
	"...w...w...",
	"...........",
	"...ooooo...",
	".oooRoRooo.",
	"oooRoooRooo",
	"OoooooooooO",
	".sssssssss.",
	"..sssssss..",
	"...........",
}

var picMoon = []string{
	"....YYY....",
	"..YYYY.....",
	".YYYY....W.",
	".YYY.......",
	"YYYY...W...",
	"YYYY.......",
	"YYYY.......",
	".YYYY....Y.",
	".YYYYY..YY.",
	"..YYYYYYY..",
	"....YYY....",
}

var picFrog = []string{
	"..ll...ll..",
	".lWkl.lkWl.",
	".lkkl.lkkl.",
	".lllllllll.",
	"lllllllllll",
	"lkllllllllk",
	"llkkkkkkkll",
	".lllllllll.",
	"gglllllllgg",
	"ggglllllggg",
	".gg.....gg.",
}

var picCrown = []string{
	"...........",
	"y....y....y",
	"R...yBy...R",
	"yy..yyy..yy",
	"yyy.yyy.yyy",
	"yyyyyyyyyyy",
	"yyyyyyyyyyy",
	"yyRyyByyRyy",
	"yyyyyyyyyyy",
	"DDDDDDDDDDD",
	"...........",
}

var picCat = []string{
	"c.......c..",
	"cc.....cc..",
	"ccccccccc..",
	"cckcccckc..",
	"ccccppccc..",
	"cwwkkkwwc.c",
	".cwwwwwc..c",
	"..ccccccc.c",
	".cccccccccc",
	".ccwwwcccc.",
	".cc.cc.cc..",
}

// picEgg is a very large egg in a very small scarf.
var picEgg = []string{
	"....YYY....",
	"...YYYYY...",
	"..YYYYDYY..",
	"..YDYYYYY..",
	".YYYYYYYYY.",
	".YYYYYDYYY.",
	".rrrrrrrrr.",
	".rwrwrwrwr.",
	".YYYrrYYYY.",
	"..YYwrYYY..",
	"...YrrYY...",
}

var picShield = []string{
	"sssssssss",
	"sbbbybbbs",
	"sbbbybbbs",
	"syyyyyyys",
	"sbbbybbbs",
	"sbbbybbbs",
	".sbbybbs.",
	"..sbybs..",
	"...sss...",
}

var picSpoon = []string{
	"...SSS...",
	"..SsssS..",
	"..SsssS..",
	"..SsssS..",
	"...SSS...",
	"....S....",
	"....S....",
	"....S....",
	"...SSS...",
}

var picFlower = []string{
	"..RR.RR..",
	".RRRRRRR.",
	"..RRyRR..",
	".RRyyyRR.",
	"..RRyRR..",
	".RRRgRRR.",
	"..R.g.R..",
	".gg.g.gg.",
	"..ggggg..",
}

var picBook = []string{
	".........",
	"www...www",
	"wwwwwwwww",
	"wkkwwwkkw",
	"wwwwQwwww",
	"wkkwQwkkw",
	"wwwwQwwww",
	"ttttttttt",
	".........",
}

// picHide is a face that smiles behind its own fingers.
var picHide = []string{
	"..nnnnn..",
	".nnnnnnn.",
	".YYYYYYY.",
	"YDYDYDYDY",
	"YDYDYDYDY",
	"YDYDYDYDY",
	"YYYYYYYYY",
	".YkYYYkY.",
	"..YkkkY..",
}

var picBell = []string{
	"....y....",
	"...yyy...",
	"..yYyyy..",
	"..yYyyy..",
	"..yYyyy..",
	".yYyyyyy.",
	".yyyyyyy.",
	"DDDDDDDDD",
	"....k....",
}

var picGate = []string{
	"..eeeee..",
	".eennnee.",
	"eennnnnee",
	"ennnknnne",
	"ennnknnne",
	"ennykynne",
	"ennnknnne",
	"ennnknnne",
	"ennnknnne",
}

var picFire = []string{
	"....y....",
	"...yy....",
	"...yyy...",
	"..yyYyy..",
	".yyYYyy..",
	".yYYWYyy.",
	".yYWWYyy.",
	"nnnnnnnnn",
	".NN...NN.",
}

// picFeet is a pair of feet running: "Ready, steady, here I come."
var picFeet = []string{
	".....Y.Y.",
	"....YYYY.",
	"....YYYY.",
	".....YYY.",
	"Y.Y...Y..",
	"YYYY.....",
	"YYYY.....",
	".YYY.....",
	"..Y......",
}

// picHands is two hands round a small round glow, and not an egg.
var picHands = []string{
	"....G....",
	".G.....G.",
	"...GGG...",
	"..GGWGG..",
	"F..GGG..F",
	"FF.....FF",
	"FFF...FFF",
	".FFFFFFF.",
	"..FF.FF..",
}

var picSquare = []string{
	".........",
	".bbbbbbb.",
	".bBBBBBb.",
	".bBbbbbb.",
	".bBbbbbb.",
	".bBbbbbb.",
	".bBbbbbb.",
	".bbbbbbb.",
	".........",
}

var picCircle = []string{
	"...www...",
	".wwWWWww.",
	".wWwwwww.",
	"wWwwwwwww",
	"wWwwwwwww",
	"wWwwwwwww",
	".wwwwwww.",
	".wwwwwww.",
	"...www...",
}

var picStar = []string{
	"....y....",
	"....y....",
	"...yYy...",
	"yyyyYyyyy",
	".yyYYYyy.",
	"..yyYyy..",
	"..yyyyy..",
	".yyy.yyy.",
	".y.....y.",
}

var picTick = []string{
	".......gg",
	"......ggg",
	".....ggg.",
	"gg..ggg..",
	"ggggggg..",
	".ggggg...",
	"..ggg....",
	"...g.....",
}

var picCross = []string{
	"rr....rr",
	"rrr..rrr",
	".rrrrrr.",
	"..rrrr..",
	"..rrrr..",
	".rrrrrr.",
	"rrr..rrr",
	"rr....rr",
}

var picSmile = []string{
	"..yyyyy..",
	".yyyyyyy.",
	"yykyyykyy",
	"yykyyykyy",
	"yyyyyyyyy",
	"ykyyyyyky",
	"yykkkkkyy",
	".yyyyyyy.",
	"..yyyyy..",
}

var picHeart = []string{
	".RR...RR.",
	"RRRR.RRRR",
	"RWRRRRRRR",
	"RRRRRRRRR",
	".RRRRRRR.",
	"..RRRRR..",
	"...RRR...",
	"....R....",
}

// picClaw is the careful print: three thin toes and a soft round pad.
var picClaw = []string{
	"x...x...x",
	"x...x...x",
	"xx..x..xx",
	".x.xxx.x.",
	"...xxx...",
	"..xxxxx..",
	"..xxxxx..",
	"...xxx...",
}

// picShh is a face with a finger on its lips.
var picShh = []string{
	"..YYYYYY..",
	".YYYYYYYY.",
	"YYkYYYYkYY",
	"YYkYYYYkYY",
	"YYYYFFYYYY",
	"YYkkFFkkYY",
	"YYYYFFYYYY",
	".YYYFFYYY.",
	"..YYFFYY..",
	"....FFFF..",
	"...FFFFF..",
}

// picPan is the Smith's order: one pan, and one egg larger than it.
var picPan = []string{
	"..YYYYY......",
	".YYYYYYY.....",
	".YYYYYDY.....",
	"YYYYYYYYY....",
	"YYDYYYYYY....",
	"YYYYYYYYY....",
	".sssssssiiii.",
	".sssssss.....",
}

var picBowl = []string{
	"...w...w...",
	"....w...w..",
	"...w...w...",
	"...........",
	"ooooooooooo",
	"wOoOoooOoOw",
	".wwwwwwwww.",
	".bwbwbwbwb.",
	"..wwwwwww..",
	"....www....",
}

// picSeated is the Captain's letter: a giant, sitting down, at last.
var picSeated = []string{
	"....yyy......",
	"....YYY......",
	"....YkY......",
	"n...YYY......",
	"n..yyyyy.....",
	"n..yyyyyYY.ww",
	"n..yyyyy..www",
	"nnnyyyyyynnnn",
	"nnnnnnnyy...n",
	"n.....nyy...n",
	"n.....nYYY..n",
}

var picFlame = []string{
	"...y...",
	"..yy...",
	"..yyy..",
	".yyYyy.",
	".yYWYy.",
	".yYWYy.",
	"..yyy..",
}

var picTeapotHouse = []string{
	".......y.......",
	".....vvvvv.....",
	"...vvvvvvvvv...",
	"..vvvvvvvvvvv..",
	".v.VVVVVVVVV.v.",
	"vv.VVVkkkVVV..v",
	".v.VVkYYYkVV..v",
	".vvVVkYYYkVV..v",
	"..vVVnnnnnVV.v.",
	"...VVnnnynVVv..",
	"...VVnnnnnVV...",
}

var picHouse = []string{
	"....rr....",
	"...rrrr...",
	"..rrrrrr..",
	".rrrrrrrr.",
	"rrrrrrrrrr",
	".wwwwwwww.",
	".wkkwwnnw.",
	".wkkwwnnw.",
	".wwwwwnyw.",
	".wwwwwnnw.",
}

var picShelfFalls = []string{
	"n.........",
	"nnn.......",
	"..nnn..rr.",
	"rr..nnnrr.",
	"rr.b..nnn.",
	"...bb...nn",
	"gg..b.....",
	".gg....w..",
	"..g...ww.w",
	"kkkkkkkkkk",
}

var picFountain = []string{
	"..U....U..",
	".U.U..U.U.",
	"U..UUUU..U",
	"...uUUu...",
	"U...ee...U",
	"U.eeeeee.U",
	"....ee....",
	"eeeeeeeeee",
	"euuUuuUuue",
	".eeeeeeee.",
}

var picCow = []string{
	"w.......w..",
	"wwwwwwwww..",
	".wkwwwkw...",
	".wwwwwww...",
	".pppppppnnn",
	".pkpppkpwnw",
	".pppppppwww",
	"..wnnwwwwww",
	"..wnnwwwnnw",
	"..ww.ww.ww.",
	"..kk.kk.kk.",
}

// picLetters are the five letters that can be read, in order. In each,
// something very large comes out a little further from a very small rock.
var picLetters = [5][]string{
	{
		"...............",
		".....yyyyyyy...",
		"....yyyyyyyyy..",
		"...yyyyyyyyyyy.",
		"...yyeeeyyyyyy.",
		"..yyeeeeeyyyyyy",
		"..yeeeeeeeyyyyy",
		"kkkkkkkkkkkkkkk",
	},
	{
		"..y.y..........",
		"..yyy..yyyyyy..",
		"..yky.yyyyyyyy.",
		"..yyyyyyyyyyyy.",
		"...yeeeyyyyyyy.",
		"...eeeeeyyyyyyy",
		"..eeeeeeeyyyyyy",
		"kkkkkkkkkkkkkkk",
	},
	{
		".y.y...........",
		".yyyy..yyyyyy..",
		".kyky.yyyyyyyy.",
		".yyyyyyyyyyyyy.",
		"..xxxxxyyyyyyy.",
		".xxxxxxxeeyyyyy",
		"..xxxxxeeeeyyyy",
		"kkkkkkkkkkkkkkk",
	},
	{
		".y.y...........",
		".yyyy.yyyyyy...",
		".kyky.yyyyyyyy.",
		".yyyyyyyyyyyyy.",
		".ykkyyyyyyyyyyy",
		"....yyyyyyeeeyy",
		"....yy.yyeeeeey",
		"kkkkkkkkkkkkkkk",
	},
	{
		"r.y.y........r.",
		".ryyyy.yyyyyr..",
		"..rkyyyyyyyryy.",
		"..yrryyyyrryyy.",
		".y.yyrrrryyyyyy",
		"xy...yrryyyyyyy",
		"...rryyyyrryeee",
		"krrkkkkkkkkrrkk",
	},
}

// picBorrowed is the note on the tidy pile: a pan, a page, a peg, and an
// arrow back up.
var picBorrowed = []string{
	"......g......",
	".....ggg.....",
	"....ggggg....",
	"......g......",
	"......g......",
	"......g......",
	".............",
	"ssss..ww..nn.",
	"sssii.wk..nn.",
	"ssss..ww..n.n",
}

// picDrawing is the Child's drawing: a keeper, Pip, the house, and a very
// tall person who is all legs, because the paper stopped.
var picDrawing = []string{
	"Y..........n.n..",
	"YY.....rr..n.n..",
	"......rrrr.n.n..",
	".....rrrrrrn.n..",
	"..nn..wwww.n.n..",
	"..FF..wbww.n.n..",
	".tttt.wwnw.n.n..",
	"..tt.y.wnw.n.n..",
	"..bbyy.wnw.n.n..",
	"gggggggggggnnnng",
}

// picSproutling is Mister Moss's people: a leaf, two eyes and two feet.
var picSproutling = []string{
	"....gg...",
	"..gg.....",
	"...g.....",
	".lllllll.",
	".lkllklll",
	".lllllll.",
	".llkklll.",
	"..lllll..",
	"..nn.nn..",
}

// picHand is the small painted hand that means "a friend was here".
var picHand = []string{
	"..w.w.w..",
	"w.w.w.w..",
	"w.w.w.w..",
	"wwwwwww.w",
	".wwwwwwww",
	".wwwwwww.",
	"..wwwww..",
	"..wwwww..",
}

var picRound = []string{
	"..nnn..",
	".nnnnn.",
	"nnnnnnn",
	"nnnnnnn",
	"nnnnnyn",
	".nnnnn.",
	"..nnn..",
}

var picSquareDoor = []string{
	"nnnnnnn",
	"nmmmmmn",
	"nmmmmmn",
	"nmmmmmn",
	"nmmmyyn",
	"nmmmmmn",
	"nnnnnnn",
}

var picPointed = []string{
	"...n...",
	"..nnn..",
	".nnnnn.",
	"nnnnnnn",
	"nnnnnyn",
	"nnnnnnn",
	"nnnnnnn",
}

// picArrow points right.
var picArrow = []string{
	"....y..",
	"....yy.",
	"yyyyyyy",
	"yyyyyyy",
	"....yy.",
	"....y..",
}

// plain gives a picture in one colour, for what is carved or pressed.
func plain(pic []string, letter byte) []string {
	out := make([]string, len(pic))
	for i, row := range pic {
		b := []byte(row)
		for j := range b {
			if b[j] != '.' {
				b[j] = letter
			}
		}
		out[i] = string(b)
	}
	return out
}

// mirrored gives a picture as in a mirror.
func mirrored(pic []string) []string {
	out := make([]string, len(pic))
	for i, row := range pic {
		b := []byte(row)
		for j, k := 0, len(b)-1; j < k; j, k = j+1, k-1 {
			b[j], b[k] = b[k], b[j]
		}
		out[i] = string(b)
	}
	return out
}
