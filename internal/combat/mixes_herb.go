package combat

import "fmt"

// The three mixes with the Herb Satchel (#469): The Garden Fence, Room
// Service and Tucked In. None of them takes harm from an enemy.

// MixFlower makes a raised fence flower: it holds each enemy that bumps into
// it once, for Hold seconds.
type MixFlower struct {
	Hold float64 `json:"hold_s"`
}

// MixLids sends a lid with a cup on it to each hurt friend within Reach
// blocks, the most hurt first, at the most Most. Each mends one friend for
// Mend, and harms no one.
type MixLids struct {
	Most  int     `json:"most"`
	Reach float64 `json:"reach_blocks"`
	Speed float64 `json:"blocks_s"`
	Mend  int     `json:"mend"`
}

// MixTuck puts a blanket round a sleeper: the first Touches hits or bumps do
// not wake it.
type MixTuck struct {
	Touches int `json:"touches"`
}

// herbNumbers checks what these mixes do by themselves.
func (m *Mix) herbNumbers(at string) error {
	in := func(v, lo, hi float64) bool { return v >= lo && v <= hi }
	if f := m.Flower; f != nil && !in(f.Hold, 0.5, 5) {
		return fmt.Errorf("%s.flower: hold_s 0.5 to 5", at)
	}
	if l := m.Lids; l != nil && !(in(float64(l.Most), 1, 8) && in(l.Reach, 2, 16) && in(l.Speed, 2, 40) && in(float64(l.Mend), 1, 100)) {
		return fmt.Errorf("%s.lids: most 1 to 8, reach_blocks 2 to 16, blocks_s 2 to 40, mend 1 to 100", at)
	}
	if t := m.Tuck; t != nil && !in(float64(t.Touches), 1, 3) {
		return fmt.Errorf("%s.tuck: touches 1 to 3", at)
	}
	return nil
}

// herbFits checks them against one of their skills, the first or the second.
func (m *Mix) herbFits(at string, k *Skill, first bool) error {
	sp, id := k.Spot, mixID(k)
	switch {
	case first && m.Flower != nil && (k.Raise == nil || k.Raise.Radius > 0 && !k.Raise.Ring):
		return fmt.Errorf("%s.first: %s is no fence to flower", at, id)
	case first && m.Tuck != nil && (sp == nil || sp.Sleep == nil):
		return fmt.Errorf("%s.first: %s puts nobody to sleep", at, id)
	case first && m.Lids != nil && sp != nil && float64(m.Lids.Mend) > MostMore*float64(sp.Heal*sp.Ticks()):
		return fmt.Errorf("%s.lids: a mend of %d is more than a quarter of %s (%d)", at, m.Lids.Mend, id, sp.Heal*sp.Ticks())
	case !first && (m.Flower != nil || m.Tuck != nil) && (sp == nil || !(sp.Pin > 0)):
		return fmt.Errorf("%s.second: %s has no vines that hold", at, id)
	case !first && m.Lids != nil && (sp == nil || sp.Friendly() || !sp.AtSelf):
		return fmt.Errorf("%s.second: %s is no storm round its keeper", at, id)
	}
	return nil
}
