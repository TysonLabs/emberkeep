// Command questart draws the things and the icons of quests 7 to 25
// (docs/quests/scripts): every prop as a piece of 3 cm voxels in
// data/pieces, or as a .vox model in models/props where it is larger than
// a piece may be; the icon of every step in cmd/emberkeep/art/quest;
// and the table of them, docs/quests/props.md. They are original work made
// for Emberkeep, drawn by code, so a change is a reviewed diff and the art
// can be made again. It opens no window.
//
//	go run ./cmd/questart                      (writes all of it)
//	go run ./cmd/questart -sheet DIR           (only draws the sheets to DIR)
//	go run ./cmd/questart -sheet DIR -only cat (props and icons with "cat" in the name)
//
// A test checks that the files are what this draws.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// file is one thing this command writes, from the top of the source.
type file struct {
	path string
	body []byte
}

const (
	piecesDir = "data/pieces"
	modelsDir = "models/props"
	iconsDir  = "cmd/emberkeep/art/quest"
	tableFile = "docs/quests/props.md"
)

// finished gives every prop's shape, in the order of the quests.
var finished = sync.OnceValue(finishAll)

func finishAll() []shape {
	out := make([]shape, len(props))
	var wait sync.WaitGroup
	for i, p := range props {
		wait.Go(func() { out[i] = p.finish() })
	}
	wait.Wait()
	sort.SliceStable(out, func(i, j int) bool { return out[i].quest < out[j].quest })
	return out
}

func files(shapes []shape) ([]file, error) {
	var out []file
	for _, h := range shapes {
		if !h.isModel() {
			out = append(out, file{piecesDir + "/" + h.name + ".json", h.piece()})
			continue
		}
		b, err := h.model()
		if err != nil {
			return nil, fmt.Errorf("%s: %w", h.name, err)
		}
		out = append(out, file{modelsDir + "/" + h.name + ".vox", b})
	}
	out = append(out, file{modelsDir + "/props.json", modelList(shapes)})
	for _, ic := range icons {
		var b bytes.Buffer
		if err := png.Encode(&b, ic.picture()); err != nil {
			return nil, err
		}
		out = append(out, file{iconsDir + "/" + ic.id + "_48.png", b.Bytes()})
	}
	list, err := table(shapes)
	if err != nil {
		return nil, err
	}
	return append(out, file{tableFile, list}), nil
}

func run() error {
	sheets := flag.String("sheet", "", "only draw sheets of the props and the icons, to this folder")
	only := flag.String("only", "", "with -sheet: only what has one of these in its name, commas between")
	from := flag.Int("from", 0, "with -sheet: only the props from this quest")
	to := flag.Int("to", 99, "with -sheet: only the props to this quest")
	flag.Parse()
	if flag.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q", flag.Arg(0))
	}
	shapes := finished()
	if *sheets != "" {
		return drawSheets(*sheets, shapes, *only, *from, *to)
	}
	list, err := files(shapes)
	if err != nil {
		return err
	}
	for _, f := range list {
		if err := os.WriteFile(filepath.FromSlash(f.path), f.body, 0o644); err != nil {
			return err
		}
	}
	fmt.Printf("%d props and %d icons\n", len(shapes), len(icons))
	return nil
}

func drawSheets(dir string, shapes []shape, only string, from, to int) error {
	wanted := func(name string) bool {
		for _, o := range strings.Split(only, ",") {
			if strings.Contains(name, o) {
				return true
			}
		}
		return false
	}
	var some []shape
	for _, h := range shapes {
		if wanted(h.name) && h.quest >= from && h.quest <= to {
			some = append(some, h)
		}
	}
	const a = 7 * 6 // on one page
	for i := 0; i < len(some); i += a {
		if err := savePNG(filepath.Join(dir, fmt.Sprintf("props-%d.png", i/a+1)), propSheet(some[i:min(i+a, len(some))], 7)); err != nil {
			return err
		}
	}
	var marks []icon
	for _, ic := range icons {
		if wanted(ic.id) {
			marks = append(marks, ic)
		}
	}
	const b = 10 * 5
	for i := 0; i < len(marks); i += b {
		if err := savePNG(filepath.Join(dir, fmt.Sprintf("icons-%d.png", i/b+1)), iconSheet(marks[i:min(i+b, len(marks))], 10)); err != nil {
			return err
		}
	}
	return nil
}

func savePNG(path string, img image.Image) error {
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		return err
	}
	return os.WriteFile(path, b.Bytes(), 0o644)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "questart:", err)
		os.Exit(1)
	}
}
