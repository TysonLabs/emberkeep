// Package daytime is the day and night of the land (#400): the hour, where
// the sun and the moon are, and the colours of the sky and its light.
//
// The server owns the time. It counts a day as a phase from 0 to 1, from
// one sunrise to the next, and sends it to every game (proto.Clock), so
// every player sees the same hour. The phase turns into an hour here: the
// day, from sunrise to sunset, takes DayShare of the real time and the
// evening, the night and the dawn the rest, so the night is short.
//
// The numbers and colours are in data/daytime/daytime.json. The format is
// in "daytime/daytime.json" in docs/tooling.md. The reader is strict
// (internal/strictjson), as the other data readers are.
//
// It does not use the graphics library.
package daytime

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"sync"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// File is where the file is, in the data folder.
const File = "daytime/daytime.json"

// version is the version of daytime.json this code reads.
const version = 1

// The least and the most a host may set a day to, in real minutes.
const (
	MinDayMinutes = 2
	MaxDayMinutes = 240
)

// Tuning is a daytime.json as it is read. Each name ends in its unit.
type Tuning struct {
	Version int `json:"$schema_version"`
	// DayMinutes is how long a whole day and night takes, in real minutes,
	// on a server whose host has not said.
	DayMinutes float64 `json:"day_minutes"`
	// The sun rises and sets at these hours, 0 to 24.
	SunriseHour float64 `json:"sunrise_hour"`
	SunsetHour  float64 `json:"sunset_hour"`
	// DayShare is the share of the real time from sunrise to sunset. The
	// rest is the evening, the night and the dawn.
	DayShare float64 `json:"day_share"`
	// StartHour is the hour a new world starts at.
	StartHour float64 `json:"start_hour"`
	// The night's animals are out from NightFromHour to NightToHour.
	NightFromHour float64 `json:"night_from_hour"`
	NightToHour   float64 `json:"night_to_hour"`
	// Keys are the looks of the sky at some hours, in order. Between two,
	// the look is mixed; after the last it mixes towards the first of the
	// next day.
	Keys []Key `json:"keys"`
}

// Key is the look of the sky at one hour. The colours are #rrggbb.
type Key struct {
	Hour float64 `json:"hour"`
	// Sky is the colour overhead and Horizon the colour at the horizon,
	// which is also the colour of the fog.
	Sky     string `json:"sky"`
	Horizon string `json:"horizon"`
	// SkyLight and SunLight are how much of the day's light from the sky
	// and from the sun there is, for each colour: #ffffff is the day's.
	// At night the sun's light is the moon's.
	SkyLight string `json:"sky_light"`
	SunLight string `json:"sun_light"`
	// Stars is how bright the stars are, 0 to 1.
	Stars float64 `json:"stars"`
}

// Look is the sky and its light at one hour. Colours are 0 to 1.
type Look struct {
	Sky, Horizon       [3]float32
	SkyLight, SunLight [3]float32
	Stars              float32
}

// Day is the look of the full day: the light the land was always lit with
// before the night came.
var Day = Look{
	Sky:      [3]float32{70.0 / 255, 132.0 / 255, 214.0 / 255},
	Horizon:  [3]float32{135.0 / 255, 190.0 / 255, 235.0 / 255},
	SkyLight: [3]float32{1, 1, 1},
	SunLight: [3]float32{1, 1, 1},
}

// look is a key as numbers.
type look struct {
	hour float64
	Look
}

// Read reads a daytime.json. name is the file's name, for messages.
func Read(name string, b []byte) (*Tuning, error) {
	t, err := read(b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return t, nil
}

func read(b []byte) (*Tuning, error) {
	if _, err := strictjson.Version(b, version); err != nil {
		return nil, err
	}
	t := new(Tuning)
	if err := strictjson.Decode(b, t); err != nil {
		return nil, err
	}
	return t, t.check()
}

func between(v, lo, hi float64) bool { return v >= lo && v <= hi }

// rgb reads a colour #rrggbb.
func rgb(s string) ([3]float32, bool) {
	if len(s) != 7 || s[0] != '#' {
		return [3]float32{}, false
	}
	v, err := strconv.ParseUint(s[1:], 16, 32)
	if err != nil {
		return [3]float32{}, false
	}
	return [3]float32{float32(v>>16&0xff) / 255, float32(v>>8&0xff) / 255, float32(v&0xff) / 255}, true
}

// check checks what a type cannot: ranges, the order of the keys and the
// colours.
func (t *Tuning) check() error {
	switch {
	case !between(t.DayMinutes, MinDayMinutes, MaxDayMinutes):
		return fmt.Errorf("day_minutes %g: want %d to %d", t.DayMinutes, MinDayMinutes, MaxDayMinutes)
	case !between(t.SunriseHour, 3, 9):
		return fmt.Errorf("sunrise_hour %g: want 3 to 9", t.SunriseHour)
	case !between(t.SunsetHour, 15, 21):
		return fmt.Errorf("sunset_hour %g: want 15 to 21", t.SunsetHour)
	case !between(t.DayShare, 0.5, 0.9):
		return fmt.Errorf("day_share %g: want 0.5 to 0.9", t.DayShare)
	case !(t.StartHour >= 0 && t.StartHour < 24):
		return fmt.Errorf("start_hour %g: want 0 to less than 24", t.StartHour)
	case !between(t.NightFromHour, t.SunsetHour, 24):
		return fmt.Errorf("night_from_hour %g: want sunset_hour (%g) to 24", t.NightFromHour, t.SunsetHour)
	case !between(t.NightToHour, 0, t.SunriseHour):
		return fmt.Errorf("night_to_hour %g: want 0 to sunrise_hour (%g)", t.NightToHour, t.SunriseHour)
	case len(t.Keys) < 2:
		return fmt.Errorf("keys: want at least 2, not %d", len(t.Keys))
	}
	for i, k := range t.Keys {
		if !(k.Hour >= 0 && k.Hour < 24) {
			return fmt.Errorf("keys[%d]: hour %g: want 0 to less than 24", i, k.Hour)
		}
		if i > 0 && k.Hour <= t.Keys[i-1].Hour {
			return fmt.Errorf("keys[%d]: hour %g: want after the key before (%g)", i, k.Hour, t.Keys[i-1].Hour)
		}
		for _, c := range []struct{ name, v string }{{"sky", k.Sky}, {"horizon", k.Horizon}, {"sky_light", k.SkyLight}, {"sun_light", k.SunLight}} {
			if _, ok := rgb(c.v); !ok {
				return fmt.Errorf("keys[%d]: %s %q: want #rrggbb", i, c.name, c.v)
			}
		}
		if !between(k.Stars, 0, 1) {
			return fmt.Errorf("keys[%d]: stars %g: want 0 to 1", i, k.Stars)
		}
	}
	return nil
}

// looks gives the keys as numbers.
func (t *Tuning) looks() []look {
	out := make([]look, len(t.Keys))
	for i, k := range t.Keys {
		out[i].hour = k.Hour
		out[i].Sky, _ = rgb(k.Sky)
		out[i].Horizon, _ = rgb(k.Horizon)
		out[i].SkyLight, _ = rgb(k.SkyLight)
		out[i].SunLight, _ = rgb(k.SunLight)
		out[i].Stars = float32(k.Stars)
	}
	return out
}

var (
	builtOnce sync.Once
	built     *Tuning
)

// Built gives the tuning built into the program. A built-in file that does
// not read is a mistake in the program: a test reads it.
func Built() *Tuning {
	builtOnce.Do(func() {
		b, err := data.Daytime.ReadFile(File)
		if err == nil {
			built, err = Read(File, b)
		}
		if err != nil {
			panic(err)
		}
	})
	return built
}

// wrap puts a number in [0, n).
func wrap(v, n float64) float64 {
	v = math.Mod(v, n)
	if v < 0 {
		v += n
	}
	if v >= n { // a tiny negative v rounds up to n
		v = 0
	}
	return v
}

// Wrap puts a phase in [0, 1).
func Wrap(phase float64) float64 { return wrap(phase, 1) }

// Hour gives the hour, 0 to 24, at a phase of the day: 0 is sunrise.
func (t *Tuning) Hour(phase float64) float64 {
	p := Wrap(phase)
	day := t.SunsetHour - t.SunriseHour
	if p < t.DayShare {
		return t.SunriseHour + p/t.DayShare*day
	}
	return wrap(t.SunsetHour+(p-t.DayShare)/(1-t.DayShare)*(24-day), 24)
}

// Phase gives the phase of the day at an hour: the opposite of Hour.
func (t *Tuning) Phase(hour float64) float64 {
	day := t.SunsetHour - t.SunriseHour
	since := wrap(hour-t.SunriseHour, 24) // hours since sunrise
	if since < day {
		return since / day * t.DayShare
	}
	return Wrap(t.DayShare + (since-day)/(24-day)*(1-t.DayShare))
}

// Night says whether the night's animals are out at an hour.
func (t *Tuning) Night(hour float64) bool {
	hour = wrap(hour, 24)
	return hour >= t.NightFromHour || hour < t.NightToHour
}

// At gives the look of the sky at an hour, mixed from the keys on either
// side of it.
func (t *Tuning) At(hour float64) Look {
	ks := t.looks()
	hour = wrap(hour, 24)
	// The key at or before the hour; before the first, the last of the
	// day before.
	i := sort.Search(len(ks), func(i int) bool { return ks[i].hour > hour }) - 1
	a := ks[(i+len(ks))%len(ks)]
	b := ks[(i+1)%len(ks)]
	span := wrap(b.hour-a.hour, 24)
	if span == 0 {
		return a.Look
	}
	f := float32(wrap(hour-a.hour, 24) / span)
	f = f * f * (3 - 2*f) // ease in and out, so a change of light has no corner
	mix3 := func(x, y [3]float32) [3]float32 {
		return [3]float32{x[0] + (y[0]-x[0])*f, x[1] + (y[1]-x[1])*f, x[2] + (y[2]-x[2])*f}
	}
	return Look{
		Sky:      mix3(a.Sky, b.Sky),
		Horizon:  mix3(a.Horizon, b.Horizon),
		SkyLight: mix3(a.SkyLight, b.SkyLight),
		SunLight: mix3(a.SunLight, b.SunLight),
		Stars:    a.Stars + (b.Stars-a.Stars)*f,
	}
}

// The sun's way across the sky. It rises in one direction, passes high
// over, and sets opposite, on a circle tipped by tilt from straight
// overhead. The circle is turned so the sun passes through the direction
// the land's shadows are cast from (mesh.Sun) at shadowHour: the shadows
// are worked out once, when a chunk is meshed, so they keep that hour's
// direction all day.
const (
	tilt       = 25 * math.Pi / 180
	shadowHour = 14.0
)

// Sun gives the direction that points at the sun at an hour, and the moon
// is opposite. Below the horizon its y is less than 0.
func (t *Tuning) Sun(hour float64) [3]float32 {
	a := t.sunAngle(hour)
	e, u := t.arc()
	var d [3]float32
	for i := range d {
		d[i] = float32(math.Cos(a)*e[i] + math.Sin(a)*u[i])
	}
	return d
}

// Moon gives the direction that points at the moon at an hour.
func (t *Tuning) Moon(hour float64) [3]float32 {
	s := t.Sun(hour)
	return [3]float32{-s[0], -s[1], -s[2]}
}

// sunAngle is how far round its circle the sun is at an hour: 0 rising, π
// setting, and on round below the land in the night.
func (t *Tuning) sunAngle(hour float64) float64 {
	day := t.SunsetHour - t.SunriseHour
	since := wrap(hour-t.SunriseHour, 24)
	if since < day {
		return since / day * math.Pi
	}
	return math.Pi + (since-day)/(24-day)*math.Pi
}

// arc gives the circle the sun goes round: e points where it rises, u
// where it is a quarter of the way round, high in the sky.
func (t *Tuning) arc() (e, u [3]float64) {
	dir, _, _ := mesh.Sun()
	b := [3]float64{float64(dir[0]), float64(dir[1]), float64(dir[2])}
	// The angle round the circle at which the sun is at b, and b's way
	// along the ground as a share of e and of the tipped side.
	ab := t.sunAngle(shadowHour)
	c, s := math.Cos(ab), math.Sin(ab)*math.Sin(tilt)
	// e is a direction along the ground at angle φ, the tipped side τ is
	// a quarter turn from it. b's way along the ground is c·e + s·τ.
	phi := math.Atan2(b[2], b[0]) - math.Atan2(s, c)
	e = [3]float64{math.Cos(phi), 0, math.Sin(phi)}
	tau := [3]float64{-math.Sin(phi), 0, math.Cos(phi)}
	u = [3]float64{tau[0] * math.Sin(tilt), math.Cos(tilt), tau[2] * math.Sin(tilt)}
	return e, u
}

// Tint is the share of the full day's light that falls on open ground at
// the hour, for each colour: the sky's and the sun's light together, as
// on a top in the sun. It is for things whose light was worked out for
// the full day (mesh.TopLight), to take the hour's share of it.
func (l Look) Tint() [3]float32 {
	dir, sky, sun := mesh.Sun()
	var out [3]float32
	for c := range out {
		full := sky[c] + sun[c]*dir[1]
		out[c] = (sky[c]*l.SkyLight[c] + sun[c]*dir[1]*l.SunLight[c]) / full
	}
	return out
}
