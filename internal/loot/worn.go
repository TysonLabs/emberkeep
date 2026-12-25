package loot

// Worn is what a keeper wears, by slot: nil for an empty one. It is never
// changed in place: a change gives a new one. Nobody's level or weapon is
// asked for: anyone may wear anything.
type Worn [Slots]*Item

// ComesOff gives the pieces that come off when item is put on: the one in
// its slot, the off-hand piece for a two-handed weapon, and a two-handed
// weapon for an off-hand piece.
func (w Worn) ComesOff(item Item) (off []*Item) {
	if item.Slot < 0 || item.Slot >= Slots {
		return nil
	}
	take := func(s Slot) {
		if w[s] != nil {
			off = append(off, w[s])
		}
	}
	take(item.Slot)
	switch {
	case item.Slot == MainHand && item.TwoHanded:
		take(OffHand)
	case item.Slot == OffHand && w[MainHand] != nil && w[MainHand].TwoHanded:
		take(MainHand)
	}
	return off
}

// Wear puts a piece on. It gives the new set and every piece that came off,
// which the caller puts in the pack: nothing is lost. A piece of no slot is
// not worn, and is given back itself.
func (w Worn) Wear(item Item) (Worn, []*Item) {
	if item.Slot < 0 || item.Slot >= Slots {
		return w, []*Item{&item}
	}
	off := w.ComesOff(item)
	for _, o := range off {
		w[o.Slot] = nil
	}
	w[item.Slot] = &item
	return w, off
}

// Change gives what wearing item would change in each number: above 0 is
// better. It counts every piece that would come off.
func (w Worn) Change(item Item) Numbers { return ChangeAll(item, w.ComesOff(item)...) }

// Numbers gives what the whole set gives.
func (w Worn) Numbers() (n Numbers) {
	for _, it := range w {
		if it != nil {
			n.Attack += it.Attack
			n.Defense += it.Defense
			n.Health += it.Health
		}
	}
	return n
}
