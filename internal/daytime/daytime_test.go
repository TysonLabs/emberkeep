package daytime

import (
	"math"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/mesh"
)

func TestTheBuiltInFileReads(t *testing.T) {
	b, err := data.Daytime.ReadFile(File)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Read(File, b); err != nil {
		t.Fatal(err)
	}
	if Built().DayMinutes != 20 {
		t.Fatalf("a day takes %g minutes, want 20 (#400)", Built().DayMinutes)
	}
}

func TestMistakesAreRefused(t *testing.T) {
	good, _ := data.Daytime.ReadFile(File)
	for _, c := range []struct{ from, to, want string }{
		{`"day_minutes": 20`, `"day_minutes": 1`, "day_minutes"},
		{`"day_share": 0.75`, `"day_share": 0.95`, "day_share"},
		{`"start_hour": 8`, `"start_hour": 24`, "start_hour"},
		{`"night_from_hour": 19.5`, `"night_from_hour": 12`, "night_from_hour"},
		{`{"hour": 4.5,`, `{"hour": 0,`, "after the key before"},
		{`"horizon": "#87beeb"`, `"horizon": "blue"`, "horizon"},
		{`"stars": 0.35`, `"stars": 2`, "stars"},
	} {
		bad := strings.Replace(string(good), c.from, c.to, 1)
		if bad == string(good) {
			t.Fatalf("%q is not in the file", c.from)
		}
		if _, err := Read("x.json", []byte(bad)); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want an error about %s", c.to, err, c.want)
		}
	}
}

func TestHourAndPhaseAreOpposites(t *testing.T) {
	d := Built()
	for p := 0.0; p < 1; p += 0.01 {
		if got := d.Phase(d.Hour(p)); math.Abs(got-p) > 1e-9 {
			t.Fatalf("phase %g: back from hour %g it is %g", p, d.Hour(p), got)
		}
	}
	if h := d.Hour(0); h != d.SunriseHour {
		t.Errorf("phase 0 is hour %g, want sunrise", h)
	}
	if h := d.Hour(d.DayShare); math.Abs(h-d.SunsetHour) > 1e-9 {
		t.Errorf("phase day_share is hour %g, want sunset", h)
	}
}

// The night is short (#400): the hours from sunset to sunrise take only
// a quarter of the real time, and real darkness less still.
func TestTheNightIsShort(t *testing.T) {
	d := Built()
	dark := 0
	const steps = 10000
	for i := range steps {
		if d.Night(d.Hour(float64(i) / steps)) {
			dark++
		}
	}
	share := float64(dark) / steps
	if share > 0.2 || share < 0.1 {
		t.Fatalf("night animals are out %.0f%% of the time, want 10%% to 20%%", share*100)
	}
	minutes := share * d.DayMinutes
	t.Logf("night: %.1f of %g minutes", minutes, d.DayMinutes)
}

func TestTheLookIsTheKeysAtTheirHours(t *testing.T) {
	d := Built()
	ks := d.looks()
	for _, k := range ks {
		if got := d.At(k.hour); got != k.Look {
			t.Errorf("hour %g: got %+v, want the key's %+v", k.hour, got, k.Look)
		}
	}
	noon := d.At(12)
	if noon.SkyLight != Day.SkyLight || noon.SunLight != Day.SunLight || noon.Horizon != Day.Horizon {
		t.Errorf("noon looks like %+v, want the full day", noon)
	}
	// Between two keys it is between them, and nowhere does it jump.
	prev := d.At(0)
	for h := 0.05; h < 24; h += 0.05 {
		l := d.At(h)
		for c := range 3 {
			if math.Abs(float64(l.SkyLight[c]-prev.SkyLight[c])) > 0.05 {
				t.Fatalf("hour %g: the sky's light jumps from %v to %v", h, prev.SkyLight, l.SkyLight)
			}
		}
		prev = l
	}
}

// The night is gentle (#400): the land is never darker than a third of
// the day's light, so a young player never stands in the black.
func TestTheNightIsNeverBlack(t *testing.T) {
	d := Built()
	for h := 0.0; h < 24; h += 0.25 {
		l := d.At(h)
		lum := 0.3*l.SkyLight[0] + 0.59*l.SkyLight[1] + 0.11*l.SkyLight[2]
		if lum < 0.3 {
			t.Fatalf("hour %g: the sky's light is %.2f of the day's", h, lum)
		}
	}
}

func TestTheSunRisesClimbsAndSets(t *testing.T) {
	d := Built()
	if y := d.Sun(d.SunriseHour)[1]; math.Abs(float64(y)) > 1e-6 {
		t.Errorf("at sunrise the sun is at height %g, want on the horizon", y)
	}
	if y := d.Sun(d.SunsetHour)[1]; math.Abs(float64(y)) > 1e-6 {
		t.Errorf("at sunset the sun is at height %g", y)
	}
	if y := d.Sun(12)[1]; y < 0.85 {
		t.Errorf("at noon the sun is at height %g, want high", y)
	}
	if y := d.Sun(0)[1]; y > -0.85 {
		t.Errorf("at midnight the sun is at height %g, want far below", y)
	}
	if y := d.Moon(0)[1]; y < 0.85 {
		t.Errorf("at midnight the moon is at height %g, want high", y)
	}
	// Where the land's shadows fall from, the sun passes in the
	// afternoon, so the shadows agree with it then.
	want, _, _ := mesh.Sun()
	got := d.Sun(shadowHour)
	for i := range 3 {
		if math.Abs(float64(got[i]-want[i])) > 0.02 {
			t.Fatalf("at %g the sun is at %v, want the shadows' %v", shadowHour, got, want)
		}
	}
	// It is a direction.
	for h := 0.0; h < 24; h += 1.5 {
		s := d.Sun(h)
		if l := math.Sqrt(float64(s[0]*s[0] + s[1]*s[1] + s[2]*s[2])); math.Abs(l-1) > 1e-5 {
			t.Fatalf("hour %g: the sun's direction is %g long", h, l)
		}
	}
}

func TestTheClockRunsOnFromWhatTheServerSaid(t *testing.T) {
	var c Clock
	if c.Known() {
		t.Fatal("a new clock knows the time")
	}
	c.Set(0.9, 100, 50)
	if got := c.Phase(50); math.Abs(got-0.9) > 1e-12 {
		t.Fatalf("got %g at once, want 0.9", got)
	}
	if got := c.Phase(70); math.Abs(got-0.1) > 1e-12 {
		t.Fatalf("got %g 20 s later, want 0.1 (round past midnight of the phase)", got)
	}
	c.Set(0.3, 0, 0)
	if got := c.Phase(1000); got != 0.3 {
		t.Fatalf("a stopped clock moved to %g", got)
	}
}

func TestTheTintIsTheShareOfTheDaysLight(t *testing.T) {
	for _, v := range Day.Tint() {
		if math.Abs(float64(v)-1) > 1e-6 {
			t.Fatalf("the full day's tint is %v, want 1s", Day.Tint())
		}
	}
	night := Built().At(0).Tint()
	for c := range 3 {
		if night[c] > 0.6 || night[c] < 0.25 {
			t.Fatalf("the night's tint is %v: want darker than the day, never black", night)
		}
	}
	if night[2] <= night[0] {
		t.Fatalf("the night's tint %v: want bluer than red", night)
	}
}
