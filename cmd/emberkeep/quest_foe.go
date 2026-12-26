package main

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/castmodel"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// One of the cast in a very bad mood (#468): a quest's creature that has the
// name of one of the cast is drawn as themselves, grown, and gets smaller as
// the mood goes.

const (
	crossTall = 5.2 // how tall one is that is as cross as can be, in blocks
	calmTall  = 1.8 // and just before they are not cross any more
)

// foeCast gives who a creature of a kind is in the set piece the keeper is
// in, and their figure.
func (g *game) foeCast(kind *creature.Kind) (who quest.Member, tall float64, ok bool) {
	if kind == nil || g.at.realm != proto.Scene {
		return who, 0, false
	}
	b := g.questBook()
	for _, q := range b.Quests {
		if e, on := g.quests.journal.Quest(q.ID); !on || e.Done {
			continue
		}
		for _, s := range q.Steps {
			if s.Scene == nil {
				continue
			}
			for _, f := range s.Scene.Foes {
				if f.Name == "" || f.Kind != kind.Folder {
					continue
				}
				for _, m := range b.Cast.Members {
					if m.Name != f.Name {
						continue
					}
					c, err := castmodel.Shipped()
					if err != nil || c.Figure(m.Model) == nil {
						return who, 0, false
					}
					return m, c.Figure(m.Model).Top, true
				}
			}
		}
	}
	return who, 0, false
}

// drawFoeCast has a creature that is one of the cast drawn as themselves this
// frame, and says whether it was one.
func (g *game) drawFoeCast(id int, t *seen, shrink, local float64) bool {
	b := t.beast
	who, tall, ok := g.foeCast(b.kind)
	if !ok {
		return false
	}
	share := 1.0
	if t.most > 0 {
		share = min(1, max(0, float64(t.health)/float64(t.most)))
	}
	size := (calmTall + (crossTall-calmTall)*share) * shrink
	b.top = size
	clip, beat := "", 0
	if w := b.wind; w != nil {
		clip, beat = "talk", int(w.start*10) // it tells everybody what it thinks
	}
	if size > 0.05 {
		g.crossFolk = append(g.crossFolk, castSpot{Key: "foe " + who.ID, Who: who.Model, At: b.shown, Yaw: b.turned,
			Flash: float32(b.flash(local)), Rest: castmodel.Stand, Clip: clip, Beat: beat, Scale: size / math.Max(tall, 0.1)})
	}
	return true
}
