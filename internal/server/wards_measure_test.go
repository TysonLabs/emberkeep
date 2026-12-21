package server

import (
	"fmt"
	"math"
	"os"
	"slices"
	"syscall"
	"testing"
	"time"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/wire"
)

// TestMeasureWards measures the wards' cost (#443) as #369's creature
// count spike did: 18 keepers, two in each ward and the rest at home,
// every keeper walking small circles and reporting at the host's 20 Hz,
// with 0, 10 and 40 creatures awake (most_awake), with and without
// interest management. It reports the tick's mean and 99th percentile,
// the CPU the loop uses (tick, Events and encoding every keeper's frames,
// as the host does) as cores at real time, and the bytes a second each
// keeper is sent. It runs only with EMBERKEEP_WARD_MEASURE=1 (docs/keep.md
// "Measured (K9)").
func TestMeasureWards(t *testing.T) {
	if os.Getenv("EMBERKEEP_WARD_MEASURE") == "" {
		t.Skip("set EMBERKEEP_WARD_MEASURE=1 to measure")
	}
	for _, awake := range []int{0, 10, 40} {
		for _, all := range []bool{true, false} {
			m := measureWards(t, awake, all)
			t.Log(m)
		}
	}
}

func measureWards(t *testing.T, awake int, tellAll bool) string {
	s, err := New(Config{Seed: 1, Capacity: 18})
	if err != nil {
		t.Fatal(err)
	}
	rules := *s.wardRules()
	rules.MostAwake = awake
	s.wardsRules, s.wardsTellAll = &rules, tellAll
	s.makeWards()
	type keeper struct {
		c      *client
		centre [3]float64
		inWard bool
	}
	var ks []*keeper
	for i := range 18 {
		c := join(t, s, fmt.Sprintf("K%02d", i))
		k := &keeper{c: c}
		if i < 2*len(s.keepWards) {
			kw := s.keepWards[i/2]
			k.centre, k.inWard = wardSpot(t, s, kw, true, 4+float64(i%2)*3, 40, 13), true
		} else {
			x, z := s.home(c.who)
			k.centre = [3]float64{x, s.at(c.who).pos[1], z}
		}
		s.at(c.who).safeUntil = math.Inf(1) // never downed: every creature keeps after them
		ks = append(ks, k)
	}
	const dt, warm, secs = 0.05, 3.0, 20.0
	step := func(n int) {
		for i, k := range ks {
			a := float64(n)*dt*0.8 + float64(i)
			pos := [3]float64{k.centre[0] + 2*math.Cos(a), k.centre[1], k.centre[2] + 2*math.Sin(a)}
			if k.inWard {
				if kw := s.keepWards[i/2]; true {
					if y, ok := s.floorIn(kw, pos[0], pos[2]); ok {
						pos[1] = y
					}
				}
			}
			s.Handle(k.c.who, proto.Moved{Pos: pos, Yaw: a})
		}
		s.Tick(dt)
	}
	bytesTo := make([]int, len(ks))
	encode := func(count bool) {
		var buf []byte
		for i, k := range ks {
			for _, e := range s.Events(k.c.who) {
				var err error
				buf, err = wire.Append(buf[:0], e)
				if err != nil {
					t.Fatal(err)
				}
				if count {
					bytesTo[i] += len(buf) + 4 // and its length's frame
				}
			}
		}
	}
	n := 0
	for ; float64(n)*dt < warm; n++ {
		step(n)
		encode(false)
	}
	var ticks []float64
	var before syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &before)
	for i := 0; float64(i)*dt < secs; i, n = i+1, n+1 {
		start := time.Now()
		step(n)
		ticks = append(ticks, float64(time.Since(start).Microseconds())/1000)
		encode(true)
	}
	var after syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &after)
	cpu := func(r syscall.Rusage) float64 {
		return float64(r.Utime.Sec+r.Stime.Sec) + float64(r.Utime.Usec+r.Stime.Usec)/1e6
	}
	slices.Sort(ticks)
	mean := 0.0
	for _, v := range ticks {
		mean += v
	}
	mean /= float64(len(ticks))
	var home, ward, most float64
	nh, nw := 0, 0
	for i, k := range ks {
		b := float64(bytesTo[i]) / secs / 1024
		most = max(most, b)
		if k.inWard {
			ward += b
			nw++
		} else {
			home += b
			nh++
		}
	}
	return fmt.Sprintf("awake %d (out %d), tell all %v: tick mean %.3f ms, p99 %.3f ms; %.1f%% of a core; KB/s a keeper: in a ward %.1f, at home %.1f, most %.1f",
		awake, s.awake(), tellAll, mean, ticks[len(ticks)*99/100], 100*(cpu(after)-cpu(before))/secs, ward/float64(nw), home/float64(nh), most)
}
