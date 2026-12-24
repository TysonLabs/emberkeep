package quest

import (
	"fmt"
	"slices"
)

// Cast is the cast file: everyone who talks.
type Cast struct {
	Version int      `json:"$schema_version"`
	Note    string   `json:"note,omitempty"`
	Members []Member `json:"cast"`
}

// Member is one of the cast.
type Member struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Line says in one line who they are, for the Codex.
	Line string `json:"line"`
	// Model is their figure, by its id.
	Model string `json:"model"`
	// Place is where they are when no quest moves them; left out until the
	// quest that brings them has one.
	Place *Place `json:"place,omitempty"`
	// Yaw is the way they face there, in degrees: 0 is east, 90 south.
	Yaw float64 `json:"yaw,omitempty"`
	// Voice is their voice, by its id in tools/speech; left out until they
	// have one.
	Voice string `json:"voice,omitempty"`
	// Carved says that their body is there already, in the Keep's own stone
	// or on a prop: nobody is drawn for them, they talk from their place.
	Carved bool `json:"carved,omitempty"`
	// Rest is how they are at their own place: "sit" or "kneel" where the
	// room is low. Left out, they stand.
	Rest string `json:"rest,omitempty"`
	// Seat is their seat in the Great Hall, from 1; 0 for none.
	Seat int `json:"seat"`
}

// Member gives one of the cast by their id.
func (c *Cast) Member(id string) (Member, bool) {
	i := slices.IndexFunc(c.Members, func(m Member) bool { return m.ID == id })
	if i < 0 {
		return Member{}, false
	}
	return c.Members[i], true
}

// ReadCast reads the cast file. name is the file's name, for messages.
func ReadCast(name string, b []byte) (*Cast, error) {
	c := new(Cast)
	err := decode(b, c)
	if err == nil {
		err = c.check()
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return c, nil
}

func (c *Cast) check() error {
	f := &faults{}
	f.count("cast", len(c.Members), 1, MaxMet)
	ids, seats := map[string]bool{You: true}, map[int]bool{}
	for i, m := range c.Members {
		at := fmt.Sprintf("cast[%d]", i+1)
		f.id(at+".id", m.ID)
		if ids[m.ID] {
			f.bad(at, "%q is there twice, or is the keeper", m.ID)
		}
		ids[m.ID] = true
		f.add(text(at+".name", m.Name, maxName))
		f.add(text(at+".line", m.Line, MaxText))
		f.id(at+".model", m.Model)
		if m.Voice != "" {
			f.id(at+".voice", m.Voice)
		}
		if m.Rest != "" && m.Rest != "sit" && m.Rest != "kneel" {
			f.bad(at+".rest", "%q is not sit or kneel", m.Rest)
		}
		f.count(at+".seat", m.Seat, 0, MaxMet)
		if m.Seat > 0 && seats[m.Seat] {
			f.bad(at+".seat", "seat %d is taken", m.Seat)
		}
		seats[m.Seat] = true
		if m.Place != nil {
			m.Place.check(f, at+".place")
			if m.Place.Near == m.ID {
				f.bad(at+".place", "%q is near themself", m.ID)
			}
		}
	}
	return f.err
}
