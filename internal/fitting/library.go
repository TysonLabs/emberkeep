package fitting

import "strings"

// Group is one heading of the Build Library's Small Things, with its kinds
// in the order they are shown.
type Group struct {
	Name  string
	Kinds []Spec
}

// Groups gives the headings in the order they are shown. The slices must not
// be changed.
func (c *Catalogue) Groups() []Group { return c.groups }

// Search gives the kinds that a player's words find, in the Library's order,
// those found by their name alone first. Each word must begin a word of the
// kind's name, of its group or of its search words; capitals do not matter.
// With no words it gives every kind.
func (c *Catalogue) Search(text string) []*Spec {
	asked := strings.Fields(strings.ToLower(text))
	var named, others []*Spec
	for i := range c.list {
		s := &c.list[i]
		name := strings.Fields(strings.ToLower(s.Name))
		switch {
		case begins(asked, name):
			named = append(named, s)
		case begins(asked, append(append(name, strings.ToLower(s.Group)), s.Words...)):
			others = append(others, s)
		}
	}
	return append(named, others...)
}

// begins reports whether each word asked for begins one of the words.
func begins(asked, words []string) bool {
	for _, a := range asked {
		found := false
		for _, w := range words {
			found = found || strings.HasPrefix(w, a)
		}
		if !found {
			return false
		}
	}
	return true
}

// PictureTurn gives the quarter turns that show the kind best in a picture
// taken from the south: 0, its front, for most. A shop sign stands out from
// its wall, and from the front it is a thin edge, so it is turned to show its
// board.
func (s *Spec) PictureTurn() uint8 {
	if s.Mount == Wall && s.Size[2] >= 3*s.Size[0] {
		return 1
	}
	return 0
}
