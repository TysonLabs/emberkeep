package main

import (
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Ctrl+P saves the window's picture, as it is drawn, for design reviews.
// The file is named for what it shows, so a folder of them sorts and reads
// without opening them: the character, the movement, the view and the
// time, such as "ironbound-slash-first-person-332ms.png". A name already
// taken gets "-2", "-3" and so on: a picture is never written over.

// savePicture saves the frame just drawn, and gives the file it saved.
func (v *viewer) savePicture() (string, error) {
	if err := os.MkdirAll(v.pictures, 0o755); err != nil {
		return "", fmt.Errorf("could not make the folder for pictures: %v", err)
	}
	path := pictureName(v.pictures, v.pictureWords(), func(p string) bool {
		_, err := os.Stat(p)
		return !errors.Is(err, os.ErrNotExist)
	})
	img := rl.LoadImageFromScreen()
	if img == nil || img.Width == 0 {
		return "", errors.New("could not read the window's picture")
	}
	defer rl.UnloadImage(img)
	if !rl.ExportImage(*img, path) {
		return "", fmt.Errorf("could not save the picture to %s", path)
	}
	return path, nil
}

// pictureWords are the parts of a picture's name: the character, the
// movement, the view, and the time through the movement if it has one.
func (v *viewer) pictureWords() []string {
	words := []string{v.models[v.model].Name, v.motions[v.motion]}
	if v.posed.on {
		words[1] += " posing"
	}
	if v.beast.Kind == nil {
		words = append(words, viewNames[v.view])
	}
	if v.clip != nil && v.beast.Kind == nil {
		_, into := v.clip.cycle(v.clock)
		words = append(words, fmt.Sprintf("%dms", int(math.Round(into*1000))))
	}
	return words
}

// pictureName gives the file for a picture named by words in dir: the
// words in lower case, joined by dashes, with anything but letters and
// digits made a dash. taken says whether a file is there already.
func pictureName(dir string, words []string, taken func(string) bool) string {
	var parts []string
	for _, w := range words {
		w = strings.Map(func(r rune) rune {
			switch {
			case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
				return r
			case r >= 'A' && r <= 'Z':
				return r - 'A' + 'a'
			}
			return '-'
		}, w)
		for strings.Contains(w, "--") {
			w = strings.ReplaceAll(w, "--", "-")
		}
		if w = strings.Trim(w, "-"); w != "" {
			parts = append(parts, w)
		}
	}
	base := strings.Join(parts, "-")
	if base == "" {
		base = "picture"
	}
	path := filepath.Join(dir, base+".png")
	for n := 2; taken(path); n++ {
		path = filepath.Join(dir, fmt.Sprintf("%s-%d.png", base, n))
	}
	return path
}
