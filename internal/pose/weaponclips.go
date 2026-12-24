package pose

import "strings"

// The clips of the weapons after the starters (#469). They need no code:
// a weapon's clips are the files of data/animation whose names begin with
// the weapon's id, written with dashes.
//
//   - great-axe-idle and great-axe-ready, stances, and great-axe-run when it
//     has one: its rest (weaponrest.go).
//   - great-axe-big-chop: a clip that hits, which a skill of its file may
//     name (SkillClip). It has no reach of its own: the skill's data says
//     what it hits.
//
// They are movements (Moves), so a data folder may change them.

// SkillClip gives the clip a weapon's skill may play by its name, or nil:
// a movement that hits. (The built-in actions a skill may play are package
// combat's to say.)
func SkillClip(name string) *Action {
	if a := Moves[name]; a != nil && !a.Loop && !a.NoHit {
		return a
	}
	return nil
}

// restNamed gives the rest of a weapon whose clips are named after it, or
// the relaxed rest for one with no idle and ready of its own.
func restNamed(weapon string) Rest {
	r := Rest(strings.ReplaceAll(weapon, "_", "-"))
	if weapon == "" || r.Idle() == nil || r.Ready() == nil {
		return RestRelaxed
	}
	return r
}

// useWeaponClips makes a tool show a weapon's clip from the weapon's own
// rest, as the game plays it, and not from the sword's Ready.
func useWeaponClips() {
	for name, a := range Moves {
		if a.NoHit {
			continue
		}
		for at := range name {
			if name[at] != '-' {
				continue
			}
			if r := Rest(name[:at]); r.Idle() != nil && r.Ready() != nil {
				from := Input{Ground: true, Ready: true, Rest: r}
				if a.Loop {
					Motions[name] = Motion{Lead: from, Then: from, Still: 30, Stance: a}
				} else {
					Motions[name] = Motion{Lead: from, Then: from, Act: a}
				}
			}
		}
	}
}

// Repeats gives the part of a clip that plays round and round while a held
// skill lasts, in seconds from its start: from the key named "loop from" to
// the one named "loop to". It says no for a clip without them.
func (a *Action) Repeats() (from, to float64, ok bool) {
	from, to = -1, -1
	for _, k := range a.Keys {
		switch k.Name {
		case "loop from":
			from = k.At
		case "loop to":
			to = k.At
		}
	}
	return from, to, from >= 0 && to > from
}

// LetsGo gives where a held clip goes on from as it is let go, in seconds: its
// key named "let go". It says no for a clip that runs on from where it is.
func (a *Action) LetsGo() (at float64, ok bool) {
	for _, k := range a.Keys {
		if k.Name == "let go" {
			return k.At, true
		}
	}
	return 0, false
}

// Round gives where in the clip a body is that has held it for a time, in
// seconds: the clip's own time up to the end of the part that repeats, and
// round in it after. Animator.Hold takes it.
func (a *Action) Round(held float64) float64 {
	from, to, ok := a.Repeats()
	if !ok || held < to {
		return min(held, a.Length())
	}
	at := held - to
	for at >= to-from {
		at -= to - from
	}
	return from + at
}
