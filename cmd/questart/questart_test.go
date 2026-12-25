package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/vox"
	"github.com/TysonLabs/emberkeep/models"
)

const top = "../.."

// The committed props and icons are what this command draws, and it has no
// file that it does not draw.
func TestTheFilesAreWhatItDraws(t *testing.T) {
	list, err := files(finished())
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{}
	want[modelsDir+"/armor_stand.vox"] = true // Design's own, for the loot (#604)
	for _, f := range list {
		want[f.path] = true
		got, err := os.ReadFile(filepath.Join(top, filepath.FromSlash(f.path)))
		if err != nil {
			t.Fatalf("%v: run go run ./cmd/questart", err)
		}
		if strings.HasSuffix(f.path, ".png") {
			// The pixels, and not the file: a compressor may change.
			a, b := decode(t, got), decode(t, f.body)
			if !bytes.Equal(a.Pix, b.Pix) {
				t.Errorf("%s is not what is drawn: run go run ./cmd/questart", f.path)
			}
		} else if !bytes.Equal(got, f.body) {
			t.Errorf("%s is not what is drawn: run go run ./cmd/questart", f.path)
		}
	}
	for _, pattern := range []string{piecesDir + "/" + prefix + "*.json", modelsDir + "/*"} {
		found, _ := filepath.Glob(filepath.Join(top, filepath.FromSlash(pattern)))
		for _, p := range found {
			rel, _ := filepath.Rel(top, p)
			if !want[filepath.ToSlash(rel)] {
				t.Errorf("%s is drawn by nothing", rel)
			}
		}
	}
}

func decode(t *testing.T, b []byte) *image.NRGBA {
	t.Helper()
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds() != image.Rect(0, 0, Size, Size) {
		t.Fatalf("an icon is %v, want %d x %d", img.Bounds(), Size, Size)
	}
	// One without a clear pixel is read as another kind of picture.
	n := image.NewNRGBA(img.Bounds())
	draw.Draw(n, n.Rect, img, image.Point{}, draw.Src)
	return n
}

// Every icon that a step of quests 7 to 25 names is drawn once, and no two
// icons are the same picture.
func TestEveryIconTheScriptsNameIsDrawn(t *testing.T) {
	drawn := map[string]bool{}
	looks := map[string]string{}
	for _, ic := range icons {
		if drawn[ic.id] || sharedIcons[ic.id] {
			t.Errorf("%s is drawn twice", ic.id)
		}
		drawn[ic.id] = true
		pix := string(ic.picture().Pix)
		if other := looks[pix]; other != "" {
			t.Errorf("%s and %s are one picture", ic.id, other)
		}
		looks[pix] = ic.id
	}
	names := regexp.MustCompile("\\*\\*Icon:\\*\\* `([a-z0-9_]+)`")
	scripts, _ := filepath.Glob(filepath.Join(top, "docs/quests/scripts/*.md"))
	named := map[string]bool{}
	for _, path := range scripts {
		if filepath.Base(path) < "07" {
			continue
		}
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range names.FindAllSubmatch(b, -1) {
			id := string(m[1])
			named[id] = true
			if !drawn[id] && !sharedIcons[id] {
				t.Errorf("%s names the icon %s, which is not drawn", filepath.Base(path), id)
			}
		}
	}
	if len(named) < 100 {
		t.Fatalf("only %d icons found in the scripts", len(named))
	}
	for id := range drawn {
		if !named[id] {
			t.Errorf("no script names the icon %s", id)
		}
	}
}

// A piece costs no more than a shipped piece may, and a prop glows only in
// cream, gold or sky blue.
func TestThePropsKeepTheBudget(t *testing.T) {
	seen := map[string]bool{}
	for _, h := range finished() {
		if seen[h.name] {
			t.Errorf("%s is there twice", h.name)
		}
		seen[h.name] = true
		if h.quest < 7 || h.quest > 25 || h.what == "" || strings.ContainsAny(h.what, "|\n") {
			t.Errorf("%s: quest %d, %q", h.name, h.quest, h.what)
		}
		if h.isModel() {
			if strings.Contains(h.what, "to build with") {
				t.Errorf("%s is a model, and a builder can only put down pieces", h.name)
			}
			if h.size[0] > vox.MaxSide || h.size[1] > vox.MaxSide || h.size[2] > vox.MaxSide {
				t.Errorf("%s is %v, more than a .vox file holds", h.name, h.size)
			}
			continue
		}
		p, err := detail.ReadPiece(h.name, h.piece())
		if err != nil {
			t.Errorf("%s: %v", h.name, err)
			continue
		}
		full, half := len(p.Quads(false)), len(p.Quads(true))
		if full > 700 || half > 350 || half == 0 || half > full+full/4 {
			t.Errorf("%s: %d faces, %d at half fineness; want at most 700 and 350, and half no more than a quarter over full", h.name, full, half)
		}
	}
	for c, d := range inks {
		if r, b := d.rgb>>16, d.rgb&0xFF; d.glow && b < 0x60 && r > 0 {
			t.Errorf("ink %d glows %06x: orange and red light is danger", c, d.rgb)
		}
	}
}

// The models in the program can be read, are as large as the list says, and
// have the list's anchor inside them.
func TestTheModelsOfThePropsAreInTheProgram(t *testing.T) {
	b, err := models.Props.ReadFile("props/props.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct{ Props []modelEntry }
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Props) == 0 {
		t.Fatal("no models")
	}
	for _, e := range doc.Props {
		b, err := models.Props.ReadFile("props/" + e.Name + ".vox")
		if err != nil {
			t.Error(err)
			continue
		}
		f, err := vox.Decode(bytes.NewReader(b))
		if err != nil {
			t.Errorf("%s: %v", e.Name, err)
			continue
		}
		if len(f.Models) != 1 || f.Models[0].Size != [3]int{e.Size[0], e.Size[2], e.Size[1]} {
			t.Errorf("%s has not the size %v", e.Name, e.Size)
		}
		for a := range 3 {
			if e.Anchor[a] < 0 || e.Anchor[a] >= e.Size[a] {
				t.Errorf("%s: anchor %v outside %v", e.Name, e.Anchor, e.Size)
			}
		}
	}
}

// A row of a little picture that is too short or has a wrong letter would
// draw a hole.
func TestTheLittlePicturesAreWhole(t *testing.T) {
	all := map[string][]string{
		"ship": picShip, "pie": picPie, "moon": picMoon, "frog": picFrog, "crown": picCrown, "cat": picCat, "egg": picEgg,
		"shield": picShield, "spoon": picSpoon, "flower": picFlower, "book": picBook, "hide": picHide, "bell": picBell,
		"gate": picGate, "fire": picFire, "feet": picFeet, "hands": picHands, "square": picSquare, "circle": picCircle,
		"star": picStar, "tick": picTick, "claw": picClaw, "pan": picPan, "seated": picSeated, "drawing": picDrawing,
		"borrowed": picBorrowed, "sproutling": picSproutling, "teapot house": picTeapotHouse, "cow": picCow,
		"letter 1": picLetters[0], "letter 2": picLetters[1], "letter 3": picLetters[2], "letter 4": picLetters[3], "letter 5": picLetters[4],
	}
	for name, p := range all {
		for i, row := range p {
			if len(row) != len(p[0]) {
				t.Errorf("%s: row %d is %d wide, want %d", name, i, len(row), len(p[0]))
			}
			for _, c := range []byte(row) {
				if c != '.' && letters[c] == none {
					t.Errorf("%s: row %d has the letter %q", name, i, c)
				}
			}
		}
	}
}
