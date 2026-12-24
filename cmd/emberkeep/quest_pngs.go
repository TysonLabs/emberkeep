package main

import (
	"embed"
	"math"
	"path"
	"strings"
	"sync"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
)

// The painted pictures of the quests (#467): 48 by 48 pixel art, one file
// for each icon a quest file names, art/quest/<icon>_48.png, drawn by
// cmd/skillicons. An icon with no file is one of questArt's, which are text.

//go:embed art/quest/*_48.png
var questPNGs embed.FS // original art made for Emberkeep

// questSkillPNGs are the pictures of the skills a step may ask for.
var questSkillPNGs = map[string][]byte{
	"shield_slam": shieldSlamPNG, "rain_of_arrows": rainOfArrowsPNG, "burning_ground": burningGroundPNG, "ring_of_embers": ringOfEmbersPNG,
}

const questPNGSide = 48 // pixels

// questPainted are the names of the painted pictures, and their files.
var questPainted = sync.OnceValue(func() map[string][]byte {
	out := map[string][]byte{}
	for id, b := range questSkillPNGs {
		out[id] = b
	}
	all, _ := questPNGs.ReadDir("art/quest")
	for _, f := range all {
		if b, err := questPNGs.ReadFile(path.Join("art/quest", f.Name())); err == nil {
			out[strings.TrimSuffix(f.Name(), "_48.png")] = b
		}
	}
	return out
})

// questTextures are those that have been drawn, on the graphics card.
var questTextures = map[string]rl.Texture2D{}

// drawQuestPainted draws a painted picture, if there is one of the name, as
// drawQuestPicture does: whole pixels, or on a small screen as large as the
// place is.
func drawQuestPainted(k *ui.Kit, name string, x, y, side, alpha, turn float32) bool {
	b, ok := questPainted()[name]
	if !ok {
		return false
	}
	t, ok := questTextures[name]
	if !ok {
		im := rl.LoadImageFromMemory(".png", b, int32(len(b)))
		t = rl.LoadTextureFromImage(im)
		rl.UnloadImage(im)
		rl.SetTextureFilter(t, rl.FilterPoint)
		questTextures[name] = t
	}
	sc := k.Scale()
	wide := side * sc
	if n := float32(math.Floor(float64(wide / questPNGSide))); n >= 1 {
		wide = n * questPNGSide
	}
	across := wide * turn
	at := rl.NewRectangle(float32(math.Round(float64((x+side/2)*sc-across/2))), float32(math.Round(float64((y+side/2)*sc-wide/2))), across, wide)
	rl.DrawTexturePro(t, rl.NewRectangle(0, 0, float32(t.Width), float32(t.Height)), at, rl.Vector2{}, 0, fadedBy(rl.White, alpha))
	return true
}

// unloadQuestPainted frees them, at the end of the game.
func unloadQuestPainted() {
	for id, t := range questTextures {
		rl.UnloadTexture(t)
		delete(questTextures, id)
	}
}
