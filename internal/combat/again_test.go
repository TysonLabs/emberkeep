package combat

import (
	"encoding/json"
	"maps"
	"reflect"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// A null in the change of a second press takes the field away from that press,
// whether the skill or its Twist has the press.
func TestASecondPressMayTakeAFieldAway(t *testing.T) {
	raw := json.RawMessage(`{"id":"pop_pop","level":1,"name":"Pop","note":"Pop!","clip":"sling-smoke-pot","self":true,"harm":5,"wait_s":9,
		"spot":{"at_self":true,"radius_blocks":3,"seconds":3,"every_seconds":0.5,"heal":0}}`)
	k, err := twistSkill(raw, "x", json.RawMessage(`{"again":{"within_s":3,"change":{"spot":null,"around":{"radius_blocks":3}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if k.Spot == nil || k.Again == nil || k.Again.Skill.Spot != nil || k.Again.Skill.Around != 3 {
		t.Errorf("%+v, and again %+v", k, k.Again)
	}
}

// oldMerged is how a change was put over a skill before a null in a second
// press's change was kept.
func oldMerged(old, change map[string]any) map[string]any {
	out := maps.Clone(old)
	if out == nil {
		out = map[string]any{}
	}
	for k, v := range change {
		switch v := v.(type) {
		case nil:
			delete(out, k)
		case map[string]any:
			was, _ := out[k].(map[string]any)
			out[k] = oldMerged(was, v)
		default:
			out[k] = v
		}
	}
	return out
}

// No built weapon has such a null: every skill with every Twist, mastery and
// second press comes out as it did before it was kept.
func TestKeepingANullChangesNoBuiltWeapon(t *testing.T) {
	looked := 0
	for f := range families {
		b, err := data.Weapons.ReadFile(WeaponsDir + "/" + f.ID() + ".json")
		if err != nil {
			t.Fatal(err)
		}
		var file struct {
			Weapon struct {
				Skills    []map[string]any `json:"skills"`
				Twists    [][]twistRaw     `json:"twists"`
				Masteries []twistRaw       `json:"masteries"`
			} `json:"weapon"`
		}
		if err := json.Unmarshal(b, &file); err != nil {
			t.Fatal(err)
		}
		same := func(id string, skill map[string]any, changes ...map[string]any) {
			looked++
			a, b := skill, skill
			for _, c := range changes {
				a, b = merged(a, c), oldMerged(b, c)
			}
			if !reflect.DeepEqual(a, b) {
				t.Errorf("%s %s: %v, was %v", f.ID(), id, a, b)
			}
			if again, ok := a["again"].(map[string]any); ok {
				c := again["change"].(map[string]any)
				if x, y := merged(a, c), oldMerged(a, c); !reflect.DeepEqual(x, y) {
					t.Errorf("%s %s, the second press: %v, was %v", f.ID(), id, x, y)
				}
			}
		}
		skills := map[string]map[string]any{}
		for _, s := range file.Weapon.Skills {
			skills[s["id"].(string)] = s
			same(s["id"].(string), s)
		}
		for _, pair := range file.Weapon.Twists {
			for _, tw := range pair {
				if tw.Change != nil {
					same(tw.ID, skills[tw.Skill], tw.Change)
				}
			}
		}
		for _, m := range file.Weapon.Masteries {
			if m.Change == nil {
				continue
			}
			same(m.ID, skills[m.Skill], m.Change)
			for _, pair := range file.Weapon.Twists {
				for _, tw := range pair {
					if tw.Skill != m.Skill || tw.Change == nil {
						continue
					}
					last := m.Change
					if w := m.With[tw.ID]; w != nil {
						last = w
					}
					same(tw.ID+" with "+m.ID, skills[m.Skill], tw.Change, last)
				}
			}
		}
	}
	if looked < 15*progress.Perks {
		t.Errorf("only %d skills were looked at", looked)
	}
}

type twistRaw struct {
	ID     string                    `json:"id"`
	Skill  string                    `json:"skill"`
	Change map[string]any            `json:"change"`
	With   map[string]map[string]any `json:"with"`
}
