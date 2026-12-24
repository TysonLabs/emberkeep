package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/TysonLabs/emberkeep/internal/synth"
)

// The measures of a sheet in pixels.
const (
	panelW, panelH = 480, 250
	plotX, plotW   = 34, 436 // of the panel
	waveY, waveH   = 30, 36
	specY, specH   = 70, 160
	columns        = 4
	pageOf         = 20 // panels on one picture
	lowHz, highHz  = 40.0, 20000.0
	darkest        = -84.0 // dB under the sound's loudest
)

var (
	paper = color.RGBA{24, 26, 32, 255}
	plot  = color.RGBA{8, 8, 12, 255}
	ink   = color.RGBA{236, 236, 240, 255}
	faint = color.RGBA{150, 154, 168, 255}
	blue  = color.RGBA{110, 180, 250, 255}
)

// heat goes from black over purple and orange to pale yellow.
func heat(v float64) color.RGBA {
	stops := [][3]float64{{8, 8, 12}, {60, 18, 95}, {150, 40, 110}, {225, 85, 65}, {250, 170, 60}, {255, 250, 200}}
	v = math.Max(0, math.Min(0.9999, v)) * float64(len(stops)-1)
	i := int(v)
	mix := func(k int) uint8 { return uint8(stops[i][k] + (stops[i+1][k]-stops[i][k])*(v-float64(i))) }
	return color.RGBA{mix(0), mix(1), mix(2), 255}
}

// sheet draws a panel for each sound: its name, its wave, and its pitches
// from low to high over time.
func sheet(items []item, file string, w io.Writer) error {
	pages := (len(items) + pageOf - 1) / pageOf
	pics := make([]*image.RGBA, pages)
	for p := range pics {
		n := min(pageOf, len(items)-p*pageOf)
		pics[p] = image.NewRGBA(image.Rect(0, 0, panelW*min(columns, n), panelH*((n+columns-1)/columns)))
		draw.Draw(pics[p], pics[p].Rect, image.NewUniform(paper), image.Point{}, draw.Src)
	}
	var mu sync.Mutex
	err := each(items, func(i int, s *synth.Sound) error {
		one := panel(items[i], s)
		k := i % pageOf
		at := image.Pt(k%columns*panelW, k/columns*panelH)
		mu.Lock()
		defer mu.Unlock()
		draw.Draw(pics[i/pageOf], one.Rect.Add(at), one, image.Point{}, draw.Src)
		return nil
	})
	if err != nil {
		return err
	}
	for p, pic := range pics {
		name := file
		if p > 0 {
			ext := filepath.Ext(file)
			name = fmt.Sprintf("%s-%d%s", strings.TrimSuffix(file, ext), p+1, ext)
		}
		f, err := os.Create(name)
		if err != nil {
			return err
		}
		if err := errorsFirst(png.Encode(f, pic), f.Close()); err != nil {
			return err
		}
		fmt.Fprintf(w, "%s: %d sounds\n", name, min(pageOf, len(items)-p*pageOf))
	}
	return nil
}

func errorsFirst(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

func panel(it item, s *synth.Sound) *image.RGBA {
	pic := image.NewRGBA(image.Rect(0, 0, panelW, panelH))
	fill := func(x, y, w, h int, c color.RGBA) {
		draw.Draw(pic, image.Rect(x, y, x+w, y+h), image.NewUniform(c), image.Point{}, draw.Src)
	}
	fill(0, 0, panelW, panelH, paper)
	n := measure(s)
	name := it.label()
	if it.recipe == nil {
		name = filepath.Base(name)
	}
	if it.note != "" {
		name += " " + it.note
	}
	text(pic, 6, 5, name, ink)
	facts := fmt.Sprintf("%.2f S  %.0f LUFS  PEAK %.1f", n.seconds, n.loud, n.peak)
	if s.R != nil {
		facts += "  2 EARS"
	}
	if s.Loop {
		facts += "  LOOP"
	}
	text(pic, panelW-6-textWidth(facts), 5, facts, faint)
	if it.recipe != nil {
		about := it.recipe.About
		if most := (panelW - 12) / glyphW; len(about) > most {
			about = about[:most-3] + "..."
		}
		text(pic, 6, 17, about, faint)
	}

	e := both(s)
	fill(plotX, waveY, plotW, waveH, plot)
	fill(plotX, specY, plotW, specH, plot)
	if len(e) == 0 {
		return pic
	}
	// The spectrogram: the most of a few looks in each column.
	perX := float64(len(e)) / plotW
	looks := int(math.Max(1, math.Min(4, perX/(fftSize/4))))
	cells := make([]float64, plotW*specH)
	top := 1e-12
	for x := range plotW {
		for k := range looks {
			sp := spectrum(e, int((float64(x)+(float64(k)+0.5)/float64(looks))*perX))
			for y := range specH {
				bin := lowHz * math.Pow(highHz/lowHz, (float64(specH-1-y)+0.5)/specH) / binHz
				b0 := int(bin)
				p := sp[b0] + (sp[min(b0+1, len(sp)-1)]-sp[b0])*(bin-float64(b0))
				cells[y*plotW+x] = math.Max(cells[y*plotW+x], p)
				top = math.Max(top, p)
			}
		}
		lo, hi := 1.0, -1.0
		for i := int(float64(x) * perX); i <= int(float64(x+1)*perX) && i < len(e); i++ {
			lo, hi = math.Min(lo, float64(e[i])), math.Max(hi, float64(e[i]))
		}
		if hi >= lo {
			y0, y1 := waveY+waveH/2-int(hi*(waveH/2-1)), waveY+waveH/2-int(lo*(waveH/2-1))
			fill(plotX+x, y0, 1, y1-y0+1, blue)
		}
	}
	for i, p := range cells {
		v := 10 * math.Log10(p/top+1e-12)
		pic.SetRGBA(plotX+i%plotW, specY+i/plotW, heat(1-v/darkest))
	}
	for _, hz := range []float64{100, 1000, 10000} {
		y := specY + specH - 1 - int(math.Log(hz/lowHz)/math.Log(highHz/lowHz)*specH)
		label := fmt.Sprintf("%.0f", hz)
		if hz >= 1000 {
			label = fmt.Sprintf("%.0fK", hz/1000)
		}
		text(pic, plotX-4-textWidth(label), y-3, label, faint)
		fill(plotX-3, y, 3, 1, faint)
	}
	every := 0.01
	for i := 0; s.Seconds()/every > 8; i++ {
		every *= [3]float64{2, 2.5, 2}[i%3]
	}
	for t := 0.0; t < s.Seconds(); t += every {
		x := plotX + int(t*synth.Rate/perX)
		fill(x, specY+specH, 1, 3, faint)
		if label := fmt.Sprintf("%.4g", t); x+textWidth(label) < panelW {
			text(pic, x-1, specY+specH+5, label, faint)
		}
	}
	return pic
}
