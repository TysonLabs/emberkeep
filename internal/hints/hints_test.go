package hints

import (
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/echo"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

func whole(t *testing.T) *codex.Book {
	t.Helper()
	b, errs := codex.Load(data.Codex, "codex")
	for _, err := range errs {
		t.Fatal(err)
	}
	return b
}

func hinted(b *codex.Book) (out []*codex.Entry) {
	for _, c := range b.Categories {
		for _, e := range c.Entries {
			if e.Hinted() {
				out = append(out, e)
			}
		}
	}
	return out
}

// Every mix of docs/storyboards/mixes.md and every Echo of echoes.md is in
// the data. A mix is in the game only when it and both its weapons are, and its
// skills must then be real ones: a weapon that arrives with another id for
// a skill fails here, not by a tile that never shows.
func TestTheMixesAndEchoes(t *testing.T) {
	mixes, echoes, shown := 0, 0, 0
	for _, e := range hinted(whole(t)) {
		if e.Echo != nil {
			echoes++
			k := creature.Named(e.Echo.Creature)
			if k == nil {
				t.Errorf("%s: no creature %q", e.ID, e.Echo.Creature)
			} else if len(e.Chips) != 2 || e.Chips[1] != k.Name {
				t.Errorf("%s: chips %v for %s", e.ID, e.Chips, k.Name)
			}
			continue
		}
		mixes++
		built := combat.BuiltMixes().Of(e.ID) != nil
		for _, h := range []codex.Half{e.Mix.First, e.Mix.Second} {
			f, ok := progress.TypeByID(h.Weapon)
			if !ok {
				t.Errorf("%s: no weapon %q", e.ID, h.Weapon)
			}
			if !f.Built() {
				built = false
				continue
			}
			for _, s := range h.Skills {
				if skill(h.Weapon, s) == nil {
					t.Errorf("%s: %s has no skill %q", e.ID, h.Weapon, s)
				}
			}
			if name := combat.Of(f).Name; !strings.Contains(strings.Join(e.Chips, ","), name) {
				t.Errorf("%s: chips %v lack %s", e.ID, e.Chips, name)
			}
		}
		if got := Book().Entry(e.ID) != nil; got != built {
			t.Errorf("%s: in the game %v, it and its weapons built %v", e.ID, got, built)
		}
		if built {
			shown++
		}
	}
	if mixes != 20 || echoes != 10 || shown < 10 {
		t.Errorf("%d mixes, %d shown, %d Echoes", mixes, shown, echoes)
	}
}

// A riddle can be read aloud as it is (docs/speech.md's rules for a line),
// and never gives the name away. No words of these pages blame anyone.
func TestTheRiddles(t *testing.T) {
	blame := regexp.MustCompile(`(?i)\b(fail|failed|error|wrong|score|lose|lost|miss|missed)\b`)
	for _, e := range hinted(whole(t)) {
		r := e.LockedHint
		if len(r) > 160 || !strings.ContainsAny(r[len(r)-1:], ".!?") || strings.ContainsAny(r, "0123456789…") {
			t.Errorf("%s: %q cannot be a spoken line", e.ID, r)
		}
		if strings.Contains(strings.ToLower(r), strings.ToLower(e.Name)) {
			t.Errorf("%s: the riddle says the name", e.ID)
		}
		for _, w := range strings.Fields(r) {
			if len(strings.Trim(w, ".,!?")) > 9 {
				t.Errorf("%s: %q is a long word for a 6-year-old", e.ID, w)
			}
		}
		if s := blame.FindString(r + " " + e.Body + " " + e.Summary); s != "" {
			t.Errorf("%s says %q", e.ID, s)
		}
	}
}

func TestWhatIsSeenOfAMix(t *testing.T) {
	m := Book().Entry("golden_arrow").Mix
	var k codex.Known
	if Seen(k, m.First) || Seen(k, m.Second) {
		t.Error("seen before anything was")
	}
	id, ok := InMix(progress.FireStaff, 1)
	if !ok || id != "fire_staff_burning_ground" {
		t.Fatalf("Burning Ground is %q, %v", id, ok)
	}
	k, _ = k.Glimpse(id)
	if !Seen(k, m.First) || Seen(k, m.Second) || !Seen(k, Book().Entry("fire_whirl").Mix.First) {
		t.Errorf("after Burning Ground: %+v", k)
	}
	// Any arrow will do.
	snare, _ := InMix(progress.Bow, 5)
	k, _ = k.Glimpse(snare)
	if !Seen(k, m.Second) {
		t.Errorf("a Snare Arrow (%s) is no arrow", snare)
	}
	// A skill of a mix still to come counts already, and one of none does not.
	if _, ok := InMix(progress.SwordShield, 5); !ok {
		t.Error("Shield Charge goes into no mix")
	}
	if id, ok := InMix(progress.Bow, 2); ok {
		t.Errorf("%s goes into a mix", id)
	}
	if id := SkillID(progress.Bow, 99); id != "" {
		t.Errorf("no such skill is %q", id)
	}
	// No entry's id is a skill's: finding an entry would forget the skill.
	for _, f := range progress.AllBuilt() {
		for n := range combat.Of(f).Skills {
			if id := SkillID(f, n+1); whole(t).Entry(id) != nil {
				t.Errorf("%s is an entry and a skill", id)
			}
		}
	}
}

// Every Echo a keeper can do (data/echoes) is the Codex's own, by the same
// id, name and creature: the server keeps one learned by its entry.
func TestTheEchoesAreTheCodexs(t *testing.T) {
	for _, e := range echo.Built().Echoes {
		c := Book().Entry(e.ID)
		if c == nil || c.Echo == nil || c.Name != e.Name || c.Echo.Creature != e.Creature {
			t.Errorf("%s (%s, %s): the Codex has %+v", e.ID, e.Name, e.Creature, c)
		}
	}
}

// Every mix a keeper can do (data/weapons/mixes.json, #484) is the Codex's
// own, by the same id, name and skills: the server keeps one found by its
// entry, and its page must say how it is done.
func TestTheMixesAreTheCodexs(t *testing.T) {
	built := combat.BuiltMixes()
	for i, m := range built {
		if i > 0 && Book().Entry(m.ID).Order <= Book().Entry(built[i-1].ID).Order {
			t.Errorf("%s is after %s in the game, and before it in the Codex", m.ID, built[i-1].ID)
		}
	}
	for _, m := range built {
		c := Book().Entry(m.ID)
		if c == nil || c.Mix == nil || c.Name != m.Name || !reflect.DeepEqual(c.Mix.First, codex.Half(m.First)) || !reflect.DeepEqual(c.Mix.Second, codex.Half(m.Second)) {
			t.Errorf("%s (%s, %+v and %+v): the Codex has %+v", m.ID, m.Name, m.First, m.Second, c)
		}
	}
	for _, e := range hinted(Book()) {
		if e.Mix != nil && built.Of(e.ID) == nil {
			t.Errorf("%s is in the Codex, and no keeper can do it", e.ID)
		}
	}
}
