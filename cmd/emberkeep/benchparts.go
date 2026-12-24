package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"runtime/pprof"
	"slices"
	"strings"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Where a bench's frames go (docs/playtest.md): what each part of the
// drawing of a fight costs the processor, and, by leaving a part out and
// measuring again, what it costs in all, the graphics card's time with it.
var (
	benchPartsFlag = flag.Bool("bench-parts", false, "with -bench: also print the processor's time a frame in each part of the drawing of a fight")
	benchSkipFlag  = flag.String("bench-skip", "", "with -bench: leave these parts of the drawing out, by the names -bench-parts prints, with commas between them")
	benchCPUFlag   = flag.String("bench-cpu", "", "with -bench: write a processor profile of the measured frames to this file, for go tool pprof")
)

// partTimes are the times of a bench's parts. With neither flag it only
// runs the parts.
type partTimes struct {
	on    bool
	skip  []string
	names []string
	spent map[string]time.Duration
	file  *os.File
	// flushes and most are how often the queued shapes were sent to the
	// graphics card, in all the frames and in the one with the most.
	flushes, most int
}

var parts partTimes

// partFlagsOK checks the flags of this file.
func partFlagsOK(bench bool) error {
	if (*benchPartsFlag || *benchSkipFlag != "" || *benchCPUFlag != "") && !bench {
		return errors.New("-bench-parts, -bench-skip and -bench-cpu need -bench")
	}
	return nil
}

// begin starts the count, with the first frame measured.
func (p *partTimes) begin() error {
	p.on, p.names, p.spent = *benchPartsFlag, nil, map[string]time.Duration{}
	if *benchSkipFlag != "" {
		p.skip = strings.Split(*benchSkipFlag, ",")
	}
	if *benchCPUFlag == "" {
		return nil
	}
	f, err := os.Create(*benchCPUFlag)
	if err != nil {
		return err
	}
	p.file = f
	return pprof.StartCPUProfile(f)
}

// run does a part's work, unless it is left out, and counts its time. What
// it queued is sent to the graphics card within it.
func (p *partTimes) run(name string, work func()) {
	if slices.Contains(p.skip, name) {
		return
	}
	if !p.on {
		work()
		return
	}
	rl.DrawRenderBatchActive()
	from := time.Now()
	work()
	rl.DrawRenderBatchActive()
	if _, known := p.spent[name]; !known {
		p.names = append(p.names, name)
	}
	p.spent[name] += time.Since(from)
}

// flushed counts a frame's flushes (batchring).
func (p *partTimes) flushed(n int) { p.flushes, p.most = p.flushes+n, max(p.most, n) }

// report ends the profile and gives the parts' times a frame.
func (p *partTimes) report(frames int) string {
	if p.file != nil {
		pprof.StopCPUProfile()
		p.file.Close()
	}
	var b strings.Builder
	if len(p.skip) > 0 {
		fmt.Fprintf(&b, "left out: %s (-bench-skip)\n", strings.Join(p.skip, ", "))
	}
	for _, n := range p.names {
		fmt.Fprintf(&b, "part %-10s %.3f ms\n", n, p.spent[n].Seconds()*1000/float64(max(1, frames)))
	}
	fmt.Fprintf(&b, "flushes a frame %.1f, at most %d\n", float64(p.flushes)/float64(max(1, frames)), p.most)
	return b.String()
}
