package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/detail"
)

// modelEntry is one .vox prop in models/props/props.json. The size and the
// anchor are in the game's directions, as a piece's are: x east, y up,
// z south, the front to the south.
type modelEntry struct {
	Name     string `json:"name"`
	PerBlock int    `json:"voxels_per_block"`
	Size     vec    `json:"size"`
	Anchor   vec    `json:"anchor"`
}

func modelList(shapes []shape) []byte {
	doc := struct {
		Version int          `json:"$schema_version"`
		Props   []modelEntry `json:"props"`
	}{Version: 1}
	for _, h := range shapes {
		if h.isModel() {
			doc.Props = append(doc.Props, modelEntry{h.name, h.perBlock(), h.size, h.anchor})
		}
	}
	b, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		panic(err) // it is only numbers and names
	}
	return append(b, '\n')
}

var questNames = map[int]string{
	7: "Slightly Overdue", 8: "A Fork Until It Is a Spoon", 9: "Nobody Said Stop", 10: "Hide and Seek", 11: "The Forgotten Song",
	12: "The House Went Boo", 13: "The Soup of the Century", 14: "One Boot, Hardly Used", 15: "The Last Brick", 16: "Who Moved the Moon?",
	17: "The Statue That Blinked", 18: "A Playhouse, Please", 19: "Window Box Wars", 20: "A Reasonably Large Chair",
	21: "Who Took the Blankets?", 22: "The Careful Scratches", 23: "The Lullaby", 24: "The Warm Thing Under the Mountain", 25: "A Seat at the Table",
}

// sharedIcons are the pictures that the quests before these need too: they
// are drawn with those.
var sharedIcons = map[string]bool{"brazier_cold": true, "seat_taken": true, "spoon_soup": true, "old_keeper": true, "stair_lantern": true}

// table writes docs/quests/props.md.
func table(shapes []shape) ([]byte, error) {
	var b bytes.Buffer
	models := 0
	for _, h := range shapes {
		if h.isModel() {
			models++
		}
	}
	fmt.Fprintf(&b, `# Props and icons of quests 7 to 25

<!-- Written by "go run ./cmd/questart". Change cmd/questart, not this file. -->

The things that the scripts of [quests 7 to 25](scripts/00-read-me-first.md) need: %d pieces of 3 cm voxels in
`+"`data/pieces`"+`, %d models that are too large or too round for a piece in `+"`models/props`"+`, and %d icons in `+"`cmd/emberkeep/art/quest`"+`. They are
drawn by code. A quest's things are in the game as the quest is: `+"`data/questprops`"+` says where each is used.

- A prop's `+"`model`"+` in a quest file ([Quests](../quests.md)) can be a name from this table. Every one starts with `+"`quest_`"+`.
- **Size** and **anchor** are in voxels, 16 to a block unless the table says other. A front faces south. Every piece is passable.
- A thing that changes is two or more props: take one away and put the other at its place. The anchor is the middle of the
  thing's foot (of its back's foot, for a thing on a wall), so it moves a little when a leg is out or a door is open.
- **Faces** are what a piece costs at level Full, and **half** at level Fine, as in [The pieces](../pieces.md).
- A model's size and anchor for the program are in `+"`models/props/props.json`"+`. In the .vox file Z is up and the front looks along -Y.
  A glowing colour has the material `+"`_emit`"+`, as a creature's has.
- Light here is cream, gold or sky blue. Orange and red light is danger, so no prop has any.

`+"```sh"+`
go run ./cmd/questart                       # writes the props, the icons and this file
go run ./cmd/questart -sheet DIR            # draws them all on sheets; opens no window
go run ./cmd/questart -sheet DIR -only boot # only what has "boot" in its name
go test ./cmd/questart                      # the files are what it draws, and every icon a script names is there
`+"```"+`

The giants, Pip, the ghost, the burglar, the stone guardians and the dragon are bodies that move, and are not here. Nor are
the weapons.
`, len(shapes)-models, models, len(icons))
	last := 0
	for _, h := range shapes {
		if h.quest != last {
			last = h.quest
			fmt.Fprintf(&b, "\n## %d. %s\n\n| Prop | What it is | Size | Anchor | Faces | Half |\n|---|---|---|---|---|---|\n", last, questNames[last])
		}
		full, half := "model", "-"
		if !h.isModel() {
			p, err := detail.ReadPiece(h.name, h.piece())
			if err != nil {
				return nil, fmt.Errorf("%s: %w", h.name, err)
			}
			full, half = fmt.Sprint(len(p.Quads(false))), fmt.Sprint(len(p.Quads(true)))
		} else if h.coarse != 0 {
			full = fmt.Sprintf("model, %d to a block", h.coarse)
		}
		fmt.Fprintf(&b, "| `%s` | %s | %d x %d x %d | %d, %d, %d | %s | %s |\n", h.name, h.what,
			h.size[0], h.size[1], h.size[2], h.anchor[0], h.anchor[1], h.anchor[2], full, half)
	}
	b.WriteString("\n## Icons\n\n48 by 48, each file `<id>_48.png`. A step's `icon` is the id. `brazier_cold`, `seat_taken`, `spoon_soup`, `old_keeper` and `stair_lantern`\nare drawn with the props of quests 1 to 6.\n\n")
	ids := make([]string, len(icons))
	for i, ic := range icons {
		ids[i] = "`" + ic.id + "`"
	}
	for len(ids) > 0 {
		n := min(6, len(ids))
		b.WriteString(strings.Join(ids[:n], ", "))
		if ids = ids[n:]; len(ids) > 0 {
			b.WriteString(",")
		} else {
			b.WriteString(".")
		}
		b.WriteString("\n")
	}
	return b.Bytes(), nil
}
