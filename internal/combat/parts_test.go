package combat

import (
	"encoding/json"
	"math"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// partSkill reads a weapons.json whose Sword & Shield has a skill of its
// own as its signature: the given fields, over a name, a note, a clip and
// a wait.
func partSkill(t *testing.T, fields string) (*Skill, error) {
	t.Helper()
	b, err := data.Weapons.ReadFile(WeaponsFile)
	if err != nil {
		t.Fatal(err)
	}
	var f map[string]any
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	skill := map[string]any{"id": "part", "level": 1, "name": "Part", "note": "A part.", "clip": "slam", "harm": 0, "wait_s": 5}
	if err := json.Unmarshal([]byte("{"+fields+"}"), &skill); err != nil {
		t.Fatalf("%s: %v", fields, err)
	}
	w0 := f["weapons"].([]any)[0].(map[string]any)
	w0["skills"] = []any{skill}
	delete(w0, "twists")
	delete(w0, "masteries")
	if b, err = json.Marshal(f); err != nil {
		t.Fatal(err)
	}
	w, err := ReadWeapons("weapons.json", b)
	if err != nil {
		return nil, err
	}
	return &w[progress.SwordShield].Skills[0], nil
}

const (
	aShot  = `"clip":"bow-shot","harm":10,"shot":{"speed_blocks_s":30,"range_blocks":20,"width_blocks":1,"assist_deg":12`
	aMend  = `"clip":"bow-shot","shot":{"speed_blocks_s":30,"range_blocks":20,"width_blocks":1,"assist_deg":12`
	aSpot  = `"clip":"cast","spot":{"range_blocks":14,"radius_blocks":3,"heal":0,"seconds":4,"every_seconds":0.5`
	atSelf = `"clip":"cast","self":true,"spot":{"at_self":true,"radius_blocks":3,"heal":0,"seconds":4,"every_seconds":0.5`
)

// Every shared part of #480 is read from the data.
func TestThePartsAreRead(t *testing.T) {
	for name, fields := range map[string]string{
		"March!":           atSelf + `,"follow":{"who":"user"},"haste":{"share":1.2,"seconds":1}}`,
		"Walking Ring":     strings.Replace(atSelf, `"heal":0`, `"heal":4`, 1) + `,"follow":{"who":"user"}}`,
		"Kitchen Storm":    `"harm":5,` + atSelf + `,"follow":{"who":"user"},"end":{"harm":12,"wave":{"from_blocks":4,"to_blocks":7,"blocks_s":10,"thick_blocks":1}}}`,
		"Hoop":             `"harm":2,` + atSelf + `,"follow":{"who":"user"},"push_blocks":2}`,
		"Following Cloud":  `"harm":6,` + aSpot + `,"follow":{"who":"enemy","blocks_s":2}}`,
		"Creeping Fire":    `"harm":4,` + aSpot + `,"follow":{"who":"way","blocks_s":1.5}}`,
		"Giant Marble":     `"harm":30,"knock_blocks":3,"wave":{"length_blocks":16,"width_blocks":4,"blocks_s":12,"thick_blocks":4,"aside":true}`,
		"Smoke Ring":       `"harm":5,"self":true,"wave":{"to_blocks":7,"blocks_s":10,"thick_blocks":1}`,
		"Boomerangs":       aShot + `,"count":3,"spread_deg":12,"returns":true}`,
		"Leapfrog":         aShot + `,"hops":{"count":3,"reach_blocks":5}}`,
		"Chop Chop":        aShot + `,"count":3,"spread_deg":15,"sticks":{"seconds":8,"most":4}}`,
		"Come Back!":       `"harm":9,"self":true,"recall":{"speed_blocks_s":30,"width_blocks":1.5,"most_hits":3}`,
		"Come Here":        `"harm":5,"self":true,"around":{"radius_blocks":6},"pull_to_blocks":2`,
		"Hook and Haul":    `"harm":12,"pull_to_blocks":2`,
		"Biggest Spoon":    `"harm":30,"toss_blocks":3`,
		"Rocket":           `"harm":8,"self":true,"around":{"radius_blocks":3.5},"move":{"blocks":0,"seconds":0.4,"up_blocks":3}`,
		"Eagle Hop":        `"self":true,"move":{"blocks":6,"seconds":0.4,"back":true,"up_blocks":3}`,
		"Ski Jump":         `"self":true,"move":{"blocks":0,"seconds":0.4,"up_blocks":3}`,
		"Hurrah":           `"harm":5,"self":true,"around":{"radius_blocks":6},"haste":{"share":1.3,"seconds":4}`,
		"Little Wall":      `"clip":"cast","raise":{"ahead_blocks":1.5,"width_blocks":4,"depth_blocks":1,"height_blocks":2,"seconds":3,"shots":"all"}`,
		"Up You Go":        `"clip":"cast","harm":24,"toss_blocks":2,"raise":{"range_blocks":14,"radius_blocks":1.5,"height_blocks":2.5,"seconds":4}`,
		"Popcorn":          `"harm":4,` + aSpot + `,"end":{"harm":12,"knock_blocks":1}}`,
		"Downpour":         `"clip":"cast","spot":{"range_blocks":14,"radius_blocks":3,"heal":0,"seconds":1,"every_seconds":1,"end":{"harm":24}}`,
		"Late Bloom":       strings.Replace(aSpot, `"heal":0`, `"heal":2`, 1) + `,"end":{"heal":20}}`,
		"Boing":            `"self":true,"guard":{"seconds":2.5,"share":0.3,"arc_deg":120,"shots":{"does":"turn","harm":10}}`,
		"Ring Back":        `"clip":"cast","parry":{"does":"turn","harm":12,"arc_deg":120,"radius_blocks":5,"seconds":1.5}`,
		"Shush!":           `"clip":"cast","parry":{"does":"stop","arc_deg":70,"radius_blocks":7,"seconds":0.1}`,
		"Gift Wrap":        `"clip":"cast","parry":{"does":"catch","ward":{"absorb":8,"seconds":6},"arc_deg":120,"radius_blocks":5,"seconds":1.5}`,
		"Finders Keepers":  `"clip":"cast","parry":{"does":"catch","harm":12,"most":3,"arc_deg":120,"radius_blocks":5,"seconds":1.5}`,
		"Fire Curtain":     `"clip":"cast","harm":3,"spot":{"strip":{"length_blocks":10,"width_blocks":2},"heal":0,"seconds":3,"every_seconds":0.5,"shots":{"does":"stop"}}`,
		"Join the Stars":   `"clip":"cast","harm":50,"stars":{"range_blocks":16,"apart_blocks":8,"seconds":5,"delay_s":0.3}`,
		"Giggle Smoke":     aSpot + `,"wander_s":2}`,
		"Smoke Pot":        atSelf + `,"hide_s":1}`,
		"Lullaby":          aSpot + `,"sleep":{"drowsy_s":1.5,"slow":0.5,"seconds":5}}`,
		"Pea Soup":         aSpot + `,"slow":0.5,"no_throw":true,"shots":{"does":"stop"}}`,
		"Special Delivery": aMend + `,"count":3,"spread_deg":12,"mend":12}`,
		// The owner's words: it helps friends and trips enemies on the
		// same ice. Speed is not a heal, so rule 9 holds.
		"Frost Path": `"clip":"cast","spot":{"strip":{"length_blocks":10,"width_blocks":3},"heal":0,"first_harm":28,"seconds":4,"every_seconds":0.5,"haste":{"share":1.4,"seconds":0.6}}`,
	} {
		if _, err := partSkill(t, fields); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	s, err := partSkill(t, `"clip":"cast","parry":{"does":"stop","arc_deg":90,"radius_blocks":5,"seconds":1}`)
	if err != nil || math.Abs(s.Parry.Arc-math.Pi/2) > 1e-9 {
		t.Errorf("a parry's arc is %+v (%v), want radians", s.Parry, err)
	}
}

// A file that breaks a part's rules is refused, with words that say what.
func TestBadPartsAreRefused(t *testing.T) {
	healing := strings.Replace(aSpot, `"heal":0`, `"heal":4`, 1)
	for name, c := range map[string]struct{ fields, want string }{
		// One spot never both heals and harms (rule 9), whatever the part.
		"heal and an end's harm":  {healing + `,"end":{"harm":5}}`, "never both"},
		"heal and a push":         {healing + `,"push_blocks":1}`, "never both"},
		"heal and wander":         {healing + `,"wander_s":2}`, "never both"},
		"heal and sleep":          {healing + `,"sleep":{"drowsy_s":1,"slow":0.5,"seconds":5}}`, "never both"},
		"heal and no throwing":    {healing + `,"no_throw":true}`, "never both"},
		"harm and an end's heal":  {`"harm":4,` + aSpot + `,"end":{"heal":5}}`, "never both"},
		"slow and an end's heal":  {aSpot + `,"slow":0.5,"end":{"heal":5}}`, "never both"},
		"an end with both":        {`"harm":4,` + aSpot + `,"end":{"harm":5,"heal":5}}`, "one of them"},
		"an end with neither":     {`"harm":4,` + aSpot + `,"end":{"knock_blocks":2}}`, "one of them"},
		"a spot that does nought": {aSpot + `}`, "not neither"},
		"a mending shot harms":    {aShot + `,"mend":5}`, "rule 9"},
		"a mending shot burns":    {aMend + `,"mend":5,"burn":{"harm":1,"ticks":1,"every_seconds":1}}`, "rule 9"},
		"mend 0":                  {aMend + `,"mend":0}`, "mend 0"},
		"a shot with no harm":     {aMend + `}`, "needs harm"},

		"follow whom":           {`"harm":4,` + aSpot + `,"follow":{"who":"bob"}}`, "who \"bob\""},
		"placed, follows user":  {`"harm":4,` + aSpot + `,"follow":{"who":"user"}}`, "at_self"},
		"follow at no speed":    {`"harm":4,` + aSpot + `,"follow":{"who":"way"}}`, "blocks_s"},
		"end knock too far":     {`"harm":4,` + aSpot + `,"end":{"harm":5,"knock_blocks":9}}`, "knock_blocks"},
		"end wave a strip":      {`"harm":4,` + aSpot + `,"end":{"harm":5,"wave":{"length_blocks":5,"width_blocks":2,"blocks_s":5,"thick_blocks":1}}}`, "a ring"},
		"push 0":                {`"harm":4,` + aSpot + `,"push_blocks":0}`, "push_blocks"},
		"haste too fast":        {aSpot + `,"haste":{"share":3,"seconds":1}}`, "share"},
		"haste on a blow":       {`"harm":5,"haste":{"share":1.2,"seconds":1}`, "around"},
		"wave with no harm":     {`"wave":{"length_blocks":14,"width_blocks":4,"blocks_s":10,"thick_blocks":1}`, "needs harm"},
		"wave with a spot":      {`"harm":5,` + aSpot + `},"wave":{"length_blocks":14,"width_blocks":4,"blocks_s":10,"thick_blocks":1}`, "one of"},
		"wave ring aimed":       {`"harm":5,"wave":{"to_blocks":5,"blocks_s":10,"thick_blocks":1}`, "self skill"},
		"wave ring inside out":  {`"harm":5,"self":true,"wave":{"from_blocks":5,"to_blocks":5,"blocks_s":10,"thick_blocks":1}`, "from_blocks"},
		"wave too long":         {`"harm":5,"wave":{"length_blocks":40,"width_blocks":4,"blocks_s":10,"thick_blocks":1}`, "length_blocks"},
		"returns and hops":      {aShot + `,"returns":true,"hops":{"count":1,"reach_blocks":5}}`, "returns"},
		"hops and pierce":       {aShot + `,"pierce":true,"hops":{"count":1,"reach_blocks":5}}`, "pierce"},
		"hops for ever":         {aShot + `,"hops":{"count":99,"reach_blocks":5}}`, "count 99"},
		"sticks too many":       {aShot + `,"sticks":{"seconds":5,"most":50}}`, "most 50"},
		"recall aimed":          {`"harm":9,"recall":{"speed_blocks_s":30,"width_blocks":1.5,"most_hits":3}`, "self"},
		"pull and push":         {`"harm":9,"pull_to_blocks":2,"knock_blocks":2`, "not both"},
		"pull 0":                {`"harm":9,"pull_to_blocks":0`, "pull_to_blocks"},
		"pull on a shot":        {`"pull_to_blocks":2,` + aShot + `}`, "pull_to_blocks"},
		"toss to the moon":      {`"harm":9,"toss_blocks":50`, "toss_blocks"},
		"toss on a spot":        {`"toss_blocks":2,"harm":4,` + aSpot + `}`, "toss_blocks"},
		"up too high":           {`"self":true,"move":{"blocks":0,"seconds":0.4,"up_blocks":30}`, "up_blocks"},
		"a move nowhere":        {`"self":true,"move":{"blocks":0,"seconds":0.4}`, "blocks 0"},
		"raise nowhere":         {`"clip":"cast","raise":{"radius_blocks":1.5,"height_blocks":2,"seconds":3}`, "range_blocks"},
		"raise for ever":        {`"clip":"cast","raise":{"ahead_blocks":2,"radius_blocks":1.5,"height_blocks":2,"seconds":300}`, "seconds"},
		"raise wall and pillar": {`"clip":"cast","raise":{"ahead_blocks":2,"radius_blocks":1.5,"width_blocks":3,"depth_blocks":1,"height_blocks":2,"seconds":3}`, "pillar"},
		"raise stops whom":      {`"clip":"cast","raise":{"ahead_blocks":2,"radius_blocks":1.5,"height_blocks":2,"seconds":3,"shots":"bob"}`, "shots \"bob\""},
		"parry does what":       {`"clip":"cast","parry":{"does":"eat","arc_deg":120,"radius_blocks":5,"seconds":1}`, "does \"eat\""},
		"parry turns for 0":     {`"clip":"cast","parry":{"does":"turn","arc_deg":120,"radius_blocks":5,"seconds":1}`, "harm from 1"},
		"parry keeps for ever":  {`"clip":"cast","parry":{"does":"catch","harm":5,"arc_deg":120,"radius_blocks":5,"seconds":1}`, "most from 1"},
		"stars at once":         {`"clip":"cast","harm":5,"self":true,"stars":{"range_blocks":16,"apart_blocks":8,"seconds":5,"delay_s":0.3}`, "not self"},
		"stars too far apart":   {`"clip":"cast","harm":5,"stars":{"range_blocks":16,"apart_blocks":80,"seconds":5,"delay_s":0.3}`, "apart_blocks"},
		"sleep for ever":        {aSpot + `,"sleep":{"drowsy_s":1,"slow":0.5,"seconds":60}}`, "seconds"},
		"an unknown field":      {aSpot + `,"wander_s":2,"giggle":true}`, "giggle"},
	} {
		if _, err := partSkill(t, c.fields); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", name, err, c.want)
		}
	}
}

// Haste, hiding and stopping shots neither heal nor harm: they do not make
// a spot a healing one, which games draw sky blue with a plus.
func TestSpeedIsNoHeal(t *testing.T) {
	s, err := partSkill(t, atSelf+`,"haste":{"share":1.2,"seconds":1}}`)
	if err != nil || s.Spot.Friendly() || s.Spot.Harms(s.Harm) {
		t.Errorf("%+v, %v", s, err)
	}
}

// What the keeper's levels and gear give reaches the parts' harm and
// heals, and never the weapon's own skill.
func TestLevelsReachTheParts(t *testing.T) {
	read := func(fields string) *Skill {
		t.Helper()
		s, err := partSkill(t, fields)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	pop := read(`"harm":4,` + aSpot + `,"end":{"harm":10},"shots":{"does":"turn","harm":10}}`)
	if l := Levelled(pop, 1.5, 3); l.Spot.End.Harm != 15 || l.Spot.Shots.Harm != 15 || pop.Spot.End.Harm != 10 || pop.Spot.Shots.Harm != 10 {
		t.Errorf("an end's harm levelled: %+v, was %+v", l.Spot.End, pop.Spot.End)
	}
	if l := Stronger(pop, 50); l.Spot.End.Harm <= 10 || pop.Spot.End.Harm != 10 {
		t.Errorf("an end's harm with gear: %+v", l.Spot.End)
	}
	bloom := read(strings.Replace(aSpot, `"heal":0`, `"heal":2`, 1) + `,"end":{"heal":20}}`)
	if l := Levelled(bloom, 3, 1.5); l.Spot.End.Heal != 30 || l.Spot.End.Harm != 0 || bloom.Spot.End.Heal != 20 {
		t.Errorf("an end's heal levelled: %+v", l.Spot.End)
	}
	post := read(aMend + `,"mend":10}`)
	if l := Stronger(Levelled(post, 3, 1.5), 50); l.Shot.Mend != 15 || post.Shot.Mend != 10 {
		t.Errorf("a mending shot levelled: %+v", l.Shot)
	}
	gift := read(`"clip":"cast","parry":{"does":"catch","ward":{"absorb":10,"seconds":6},"arc_deg":120,"radius_blocks":5,"seconds":1.5}`)
	if l := Levelled(gift, 3, 1.5); l.Parry.Ward.Absorb != 15 || gift.Parry.Ward.Absorb != 10 {
		t.Errorf("a gift's ward levelled: %+v", l.Parry.Ward)
	}
	boing := read(`"self":true,"guard":{"seconds":2.5,"share":0.3,"arc_deg":120,"shots":{"does":"turn","harm":10}}`)
	if l := Levelled(boing, 1.5, 3); l.Guard.Shots.Harm != 15 || boing.Guard.Shots.Harm != 10 {
		t.Errorf("a guard's turned shot levelled: %+v", l.Guard.Shots)
	}
}

func TestATriangleHoldsWhatIsInIt(t *testing.T) {
	for _, turned := range []bool{false, true} { // both ways round
		a := Area{Form: Triangle, At: [3]float64{10, 5, 10}, B: [2]float64{18, 10}, C: [2]float64{10, 18}}
		if turned {
			a.B, a.C = a.C, a.B
		}
		for _, c := range []struct {
			x, z, girth float64
			want        bool
		}{{12, 12, 0, true}, {10, 10, 0, true}, {14, 14, 0, true}, {15, 15, 0, false}, {15, 15, 1.5, true}, {9, 14, 0.5, false}, {9, 14, 1, true}, {20, 9, 1, false}} {
			if got := a.Inside([3]float64{c.x, 5, c.z}, c.girth); got != c.want {
				t.Errorf("turned %v: %v, %v of girth %v is in: %v", turned, c.x, c.z, c.girth, got)
			}
		}
		if a.Inside([3]float64{12, 5 + Tall + 1, 12}, 1) || a.Inside([3]float64{math.NaN(), 5, 12}, 1) {
			t.Error("too high, or nowhere, is in")
		}
	}
	line := Area{Form: Triangle, B: [2]float64{4, 0}, C: [2]float64{8, 0}}
	if !line.Inside([3]float64{6, 0, 0.4}, 0.5) || line.Inside([3]float64{6, 0, 2}, 0.5) || line.Inside([3]float64{12, 0, 0}, 0.5) {
		t.Error("three stars in a row are a line")
	}
}

// Three presses make a shape: the wait starts at the third, and stars put
// down too long ago are gone.
func TestThreePressesStartOneWait(t *testing.T) {
	st, err := partSkill(t, `"clip":"cast","harm":50,"stars":{"range_blocks":16,"apart_blocks":8,"seconds":5,"delay_s":0.3}`)
	if err != nil {
		t.Fatal(err)
	}
	var f Fighter
	f.Hold(&Weapon{Skills: []Skill{*st}})
	press := func(waits, aimed bool) {
		t.Helper()
		if s, n := f.UseSkill(1, true); s == nil || n != 1 {
			t.Fatal("a press did nothing")
		}
		_, n := f.Aimed()
		if left, _ := f.Waiting(1); (left > 0) != waits || (n == 1) != aimed {
			t.Fatalf("waits %v s, aimed %d", left, n)
		}
	}
	f.Aim(1)
	press(false, true)
	press(false, true)
	press(true, false)
	f.Advance(st.Wait)
	f.Aim(1)
	press(false, true)
	press(false, true)
	f.Advance(5.1) // too late for the third
	press(false, true)
	press(false, true)
	press(true, false)

	at := st.Stars.Place([][3]float64{{0, 0, 0}, {8, 0, 0}}, [3]float64{30, 0, 30})
	for _, o := range []float64{0, 8} {
		if d := math.Hypot(at[0]-o, at[2]); d > 8+0.01 {
			t.Errorf("the third star is %.2f from another", d)
		}
	}
}

// A move that goes up says so once, at its start.
func TestAMoveUpHopsOnce(t *testing.T) {
	s := MoveStep(&Move{Seconds: 0.4, Up: 3}, 0)
	if !s.On() || s.Hop() != 3 || s.Hop() != 0 {
		t.Error("it does not hop once")
	}
	if dx, dz := s.Advance(0.2); dx != 0 || dz != 0 {
		t.Errorf("straight up moved %v, %v", dx, dz)
	}
	stopped := MoveStep(&Move{Blocks: 4, Seconds: 0.4, Up: 3}, 0)
	stopped.Stop()
	if stopped.Hop() != 0 {
		t.Error("a stopped move hops")
	}
}
