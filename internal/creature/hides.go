package creature

import (
	"errors"
	"fmt"
	"strings"
)

// Hides are bones a clip does not show for a part of it: what the creature
// has put away to have its hands free. All that hangs on such a bone goes
// with it.
type Hides struct {
	Bones    []string
	From, To float64 // seconds from the start of the clip
	hidden   []bool  // by bone
}

type hidesFile struct {
	Bones  []string `json:"bones,omitempty"`
	FromMS *float64 `json:"from_ms,omitempty"`
	ToMS   *float64 `json:"to_ms,omitempty"`
}

func (k *Kind) readHides(f *hidesFile, length float64) (*Hides, error) {
	switch {
	case length < 0:
		return nil, errors.New("only an action hides bones, not a stance that loops")
	case len(f.Bones) == 0:
		return nil, errors.New("no bones")
	case f.FromMS == nil || f.ToMS == nil || !(*f.FromMS >= 0 && *f.ToMS > *f.FromMS && *f.ToMS <= length*1000+1e-6):
		return nil, errors.New("from_ms and to_ms: two times within the clip, the first before the second")
	}
	h := &Hides{Bones: f.Bones, From: *f.FromMS / 1000, To: *f.ToMS / 1000, hidden: make([]bool, len(k.Rig.Bones))}
	for _, n := range f.Bones {
		i, ok := k.Rig.Find(n)
		if !ok {
			return nil, fmt.Errorf("the creature has no bone %q", n)
		}
		h.hidden[i] = true
	}
	for i, b := range k.Rig.Bones { // a bone comes after its parent
		h.hidden[i] = h.hidden[i] || b.Parent >= 0 && h.hidden[b.Parent]
	}
	return h, nil
}

func (h *Hides) write(ms func(float64) string) string {
	if h == nil {
		return ""
	}
	return fmt.Sprintf("  \"hides\": {\n    \"bones\": [\"%s\"],\n    \"from_ms\": %s,\n    \"to_ms\": %s\n  },\n",
		strings.Join(h.Bones, "\", \""), ms(h.From), ms(h.To))
}

// Hidden gives the bones, by their place in the rig, that the clip the
// creature plays hides now. It is nil with none.
func (a *Animator) Hidden() []bool {
	c := a.clip()
	if !a.attacking || c == nil || c.Hides == nil || a.attackAt < c.Hides.From || a.attackAt >= c.Hides.To {
		return nil
	}
	return c.Hides.hidden
}
