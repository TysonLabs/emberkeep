# The dragon and its egg

The dragon under the mountain (#473, quests 21 to 25) is big, shy and soft. It lies curled round the Heartfire, with the
egg in the bend of one arm. It has no attack, no roar and no chase. Its colours are cream, gold and warm brown. No
orange is used: orange is danger.

**State:** built and in the game: it is in `warm_way`, the set piece of quest 24. `dragon` in that file says where it lies and how
it is from step to step ([A set piece](quests.md#a-set-piece)), and `cmd/emberkeep/quest_dragon.go` does it for each keeper. In the
bad dream the light of the fire goes down. The egg taps back as often as the keeper tapped. Its body in the set piece is
rock three blocks high that nobody sees, so that nobody walks through it. It has no attack, and nothing a keeper does wakes it.

| Where | What |
|---|---|
| `internal/dragon` | The voxels, the bones and the movements. It does not use the graphics library |
| `cmd/dragontool` | Pictures of it, with no window |
| `cmd/emberkeep/dragonview.go` | Draws it in the game, with the light of the fire on it |

## The room it needs

Places are in blocks from the middle of the floor inside the curl: x to the right of one who looks at the face, y up, z
towards the one who looks. The names are in `internal/dragon/dragon.go`.

| Name | Where | What |
|---|---|---|
| `Reach`, `Top` | 30 round, 26 high | All of it in every movement |
| `FireAt` | (0.5, 0, -1.5) | The foot of the Heartfire: up to 5 across and 7 high. The scene draws the fire itself |
| `EggAt` | (-1, 0, 6.2) | The floor under the egg |
| `SongAt` | (0, 0, 24) | Before the sleeping face |
| `SeeAt` | (-3, 0, 27) | Where the egg is seen best when the arms open. Asleep, the egg is hidden from here |
| `PatAt` | (-2.2, 0, 12.9) | Before the egg. The paw comes down to a keeper's height here, and not lower |

The way round it, from the front: past the tail, the back foot, the shut wing and the face.

## The dragon's movements

`New` gives it asleep. `Play` goes softly from any movement to any other, `Update` moves it on.

| Name | Seconds | What | Then |
|---|---|---|---|
| `sleep` | 24, round | Eight breaths a minute; an ear turns, a back foot twitches | |
| `sleep_open` | 16, round | Still asleep, the head and the arm drawn aside: the egg and the fire show | |
| `stir` | 5, round | A worried dream: the breath stops, the brow folds | |
| `hum` | 7.5 | It hums in its sleep, and the brow goes smooth | `sleep` |
| `pat` | 6.4 | A paw comes down softly, twice, on the head at `PatAt` | `sleep_open` |
| `look_up` | 6.2 | It wakes, an ear first, and lifts its head | `idle` |
| `idle` | 18, round | Awake: it looks at you, away, and down at the egg | |
| `hide_face` | 9.4 | Both paws over its eyes, then one eye looks out | `idle` |

For quest 24: step 5 `sleep`, step 6 `stir` and, when the song is played, `hum`; step 7 `sleep_open`; step 11
`pat`, then `sleep`. It never wakes in that quest: `look_up`, `idle` and `hide_face` are for later.

## The egg's movements

The egg is speckled gold, in blankets with one enormous button. Its top is 4.4 blocks above the floor.
`Egg.Loose` lets the corner of a blanket hang, for step 11.

| Name | Seconds | What |
|---|---|---|
| `rest` | round | Still, with a slow glow |
| `wobble` | 2.4 | It rocks, and comes to rest |
| `tap` | 0.45 | One knock from inside. Three taps are three calls |
| `happy` | 4.8, round | A small, wrong, happy knocking, for the music box |

## Pictures

```
go run ./cmd/dragontool -out d.png                               all sides, asleep, then the reveal and awake
go run ./cmd/dragontool -out d.png -all                          every movement, a row each
go run ./cmd/dragontool -out d.png -move hide_face -at 3,5.9     moments of one
go run ./cmd/dragontool -out d.png -egg tap -loose               the egg's
go run ./cmd/dragontool -count                                   how many faces there are
```

`-view` is front, face, keeper, above, left, right, back or egg, and `-coarse` draws the voxels of a slow computer. The
fire in these pictures stands in for the scene's.

## What it costs

It is about 151,000 faces (59,000 coarse) in 30 draw calls, and the egg 8,000 in 3. Making the voxels takes a second or
two: `newDragonView` does it beside the game, so make the view before the scene opens. Each frame until it is all there
puts one part on the graphics card.
