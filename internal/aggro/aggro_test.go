package aggro

import "testing"

// Every number out of its range is said, and good ones pass.
func TestCheckFindsWhatIsWrong(t *testing.T) {
	good := Tuning{FastNotice: 10, FastSpeed: 11.5, Ledge: 4, Call: 8, Alert: 0.6, Leash: 27, Sight: 6, HomeSpeed: 1.5, Heal: 1.5}
	if errs := good.Check(); len(errs) != 0 {
		t.Fatalf("good numbers: %v", errs)
	}
	for name, spoil := range map[string]func(*Tuning){
		"fast notice":            func(a *Tuning) { a.FastNotice = 0 },
		"fast speed":             func(a *Tuning) { a.FastSpeed = 0 },
		"ledge":                  func(a *Tuning) { a.Ledge = -1 },
		"call":                   func(a *Tuning) { a.Call = -1 },
		"a beat under the least": func(a *Tuning) { a.Alert = 0.39 },
		"leash":                  func(a *Tuning) { a.Leash = 0 },
		"sight":                  func(a *Tuning) { a.Sight = 0 },
		"home speed":             func(a *Tuning) { a.HomeSpeed = 0 },
		"heal":                   func(a *Tuning) { a.Heal = -1 },
	} {
		bad := good
		spoil(&bad)
		if len(bad.Check()) == 0 {
			t.Errorf("%s: nothing said", name)
		}
	}
}
