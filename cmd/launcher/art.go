package main

import (
	"bytes"
	"embed"
	"image"
	"image/draw"
	_ "image/jpeg"
	_ "image/png"
	"runtime"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The launcher's pictures. Which of them are placeholders is said in
// art/README.md.
//
//go:embed art
var artFiles embed.FS

// gallery holds the pictures the window has loaded, by their path in art
// with no ending: "hero", "keepers/wayfarer".
type gallery map[string]rl.Texture2D

// readArt reads one of the launcher's pictures.
func readArt(path string) (*image.RGBA, error) {
	b, err := artFiles.ReadFile("art/" + path)
	if err != nil {
		return nil, err
	}
	src, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	img := image.NewRGBA(image.Rect(0, 0, src.Bounds().Dx(), src.Bounds().Dy()))
	draw.Draw(img, img.Bounds(), src, src.Bounds().Min, draw.Src)
	// The graphics library wants colours that are not multiplied by their
	// opacity.
	for i := 0; i < len(img.Pix); i += 4 {
		if a := int(img.Pix[i+3]); a > 0 && a < 255 {
			for c := range 3 {
				img.Pix[i+c] = uint8(min(255, int(img.Pix[i+c])*255/a))
			}
		}
	}
	return img, nil
}

// artPaths gives the path of every picture in art.
func artPaths() []string {
	var out []string
	var walk func(dir string)
	walk = func(dir string) {
		list, _ := artFiles.ReadDir(dir)
		for _, e := range list {
			path := dir + "/" + e.Name()
			switch {
			case e.IsDir():
				walk(path)
			case strings.HasSuffix(path, ".png") || strings.HasSuffix(path, ".jpg"):
				out = append(out, strings.TrimPrefix(path, "art/"))
			}
		}
	}
	walk("art")
	return out
}

// loadArt loads every picture. The window must be open. One that cannot be
// loaded is left out: its place shows an empty box.
func loadArt() gallery {
	g := gallery{}
	for _, path := range artPaths() {
		img, err := readArt(path)
		if err != nil {
			llog.Printf("the picture %s could not be read: %v", path, err)
			continue
		}
		t := rl.LoadTextureFromImage(rl.NewImage(img.Pix, int32(img.Rect.Dx()), int32(img.Rect.Dy()), 1, rl.UncompressedR8g8b8a8))
		runtime.KeepAlive(img)
		if t.ID == 0 {
			continue
		}
		rl.GenTextureMipmaps(&t)
		rl.SetTextureFilter(t, rl.FilterTrilinear)
		name, _, _ := strings.Cut(path, ".")
		g[name] = t
	}
	return g
}

func (g gallery) unload() {
	for _, t := range g {
		rl.UnloadTexture(t)
	}
}
