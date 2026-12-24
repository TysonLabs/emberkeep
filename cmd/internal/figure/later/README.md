# Clips that wait for their weapons

The stances and skills of the Herb Satchel, the Frost Staff, the Great Axe and the War Drum (#469, #476). They follow
`docs/storyboards`. Nothing in the game plays them yet: the game loads every clip in `data/animation`, so each file moves
there when its weapon is built.

- A skill's clip is `<weapon>-<skill>.json`. It starts and ends in the weapon's `-ready` stance.
- Every skill's clip moves its own feet. Its action needs that said (`Steps`), so that no foot is planted.
- Two clips have a part to repeat while the key is held, from the key named "loop from" to the one named "loop to":
  `great-axe-round-and-round` (561 to 1061 ms) and `war-drum-drum-roll` (250 to 750 ms).
- `great-axe-sweep` and `great-axe-sweep-back` take turns.
- What the hands hold for one skill is in `../outfit_props.go`. When, in milliseconds: the teapot 330 to 560 of
  `tea-time`, the cup all of `quick-sip`, the jar 130 to 400 of `stinky-cloud`, the second beater 100 to 1400 of `drum-roll`.
- The drum must rise on its straps when a knee comes up: `../outfit_ride.go`.

`outfit_skills_test.go` checks them, and draws them with no window:

    OUTFIT_SKILL_SHEETS=/tmp/sheets go test -run TestDrawOutfitSkillSheets ./cmd/internal/figure
