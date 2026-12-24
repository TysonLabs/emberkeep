# The quest scripts: read me first

These are the words and steps of the 25 quests of #460, one file each. Quests 1 to 17 are in the
game: "As built" at the end of a script, where there is one, says how. Quests 18 to 25 are data files that wait for
[what the engine lacks](../needs-2.5.md). If a script and the code disagree, change the script in the same branch.

| # | Script | Giver | Gives |
|---|---|---|---|
| | **Pip's Lessons** (#467) | | |
| 1 | [A Very Small Fire](01-small_fire.md) | Pip | Sword & Shield |
| 2 | [Hats Off](02-hats_off.md) | Pip | Bow |
| 3 | [Do Not Burn the Soup](03-burn_the_soup.md) | Pip | Fire Staff |
| 4 | [The Dummy Is Not Feeling Well](04-poorly_dummy.md) | Pip | Ember Censer |
| 5 | [Better Together](05-better_together.md) | Pip | A party banner |
| | **The Household Wakes** (#468, #470) | | |
| 6 | [The Very Polite Weeds](06-polite_weeds.md) | Pip | Herb Satchel, Gardener's Boots |
| 7 | [Slightly Overdue](07-slightly_overdue.md) | The Librarian | Frost Staff |
| 8 | [Hit It Until It's a Spoon](08-until_a_spoon.md) | The Smith | Great Axe |
| 9 | [Nobody Said Stop](09-nobody_said_stop.md) | The Captain | War Drum, Captain's Whistle |
| 10 | [Hide and Seek Champion](10-hide_and_seek.md) | The Giant Child | Sling, Night-Light |
| 11 | [The Bell That Forgot Its Song](11-forgotten_song.md) | The Bell-Ringer | Warding Bell, a small house bell |
| | **Odd Jobs** (#471) | | |
| 12 | [The House That Went Boo](12-house_went_boo.md) | A very nervous ghost | Twin Daggers, Borrowed Boo |
| 13 | [Soup of the Century](13-soup_of_the_century.md) | The Cook | Throwing Axes |
| 14 | [One Boot](14-one_boot.md) | The Quartermaster | Crossbow |
| 15 | [The Last Brick](15-last_brick.md) | The Mason | Stone Wand |
| 16 | [Somebody Moved the Moon](16-moved_the_moon.md) | The Stargazer | Storm Rod, a star map |
| 17 | [The Statue Who Blinked](17-statue_blinked.md) | A gate guardian | Spear |
| | **Room for One More** (#472) | | |
| 18 | [A Playhouse, Please](18-playhouse_please.md) | The Giant Child | Toy decorations; the Child visits |
| 19 | [Window Box Wars](19-window_box_wars.md) | The Gardener | Giant flowers |
| 20 | [A Chair for Someone Large](20-large_chair.md) | The Captain | A trophy stand |
| | **The Warm Thing Under the Mountain** (#473) | | |
| 21 | [Who Took the Blankets?](21-who_took_blankets.md) | The Quartermaster | Blanket cape look |
| 22 | [The Careful Scratches](22-careful_scratches.md) | The Librarian | A shortcut in the Keep |
| 23 | [The Lullaby](23-the_lullaby.md) | The Bell-Ringer | The Lullaby charm |
| 24 | [The Warm Thing Under the Mountain](24-the_warm_thing.md) | Everyone | Egg-Warmer, the true Codex page |
| 25 | [A Seat at the Table](25-seat_at_the_table.md) | The Cook | The feast; your own seat |

The part of a file name after the number is the quest's id: `data/quests/small_fire.json`.

## How to read a step

- **Kind** is one of the step kinds of #461: `talk`, `go`, `find`, `carry`, `use`, `order`, `match`, `defeat`, `protect`,
  `follow`, `chase`, `wear_or_hold`, `build`, `choose`, `scene`.
- **Icon** is a picture to draw, named by what it shows. A child who cannot read finishes the quest from the icon and the marker.
- **Objective** is at most 8 plain words. A count such as "2 of 3" and the key cap are drawn beside it, not written in it.
- One line that starts with a name is **one bubble**: at most two short sentences and 160 characters. **You** lines are answer buttons.
  No answer is wrong. After an answer the talk goes on with the bubble marked for it, then joins up again.
- **Tell me more** is behind its button. Nobody needs it to finish.
- **Hint 1** comes after 90 seconds without progress, **Hint 2** after 3 minutes. Hint 2 always shows the answer. Hints are said by Pip,
  who hops beside the keeper on every quest.
- **Places** are blocks from the Keep's middle, `(x east, z south)`, height over the Crag's top. Places marked *walked* were
  reached by a walking test on the plan in `data/keep/keep.json`, with one-block steps and no jump, on 23 December 2026.
- **Props** are seen by the keeper on the step, and by friends on the same step. They never change a block.
- Talk has no digits and no player's name, so it can be recorded as it is ([Spoken lines](../../speech.md)).

## Rules that hold in every script

1. A fight here is never a killing. A beaten creature says "eep", drops what it took, and runs home.
2. Nothing can be failed or lost. A thing dropped goes back where it was. A closed game keeps the step.
3. Giants glow cream and gold. Danger shapes are orange, and only danger is.
4. **Giants talk only where no creature can walk.** Every giver's brazier stands outside the wards of `data/keep/wards.json`.
5. A choice changes the next bubble, never the quest.
6. In a party each friend reads at their own speed. Counts are shared, and each friend gets their own reward.
7. Every quest has one odd thing for the child and one for the grown-up who is reading aloud.

## The whole story, in order

The keeper finds this out in pieces. **Writers must not give a later piece early.** The player first hears: "A dragon stole our fire."

1. Every evening the Bell-Ringer rang the Evening Song on the Spire's bell. Everything that could hear it slept well, for miles.
2. A dragon had an egg. It was a bitter winter, and the egg was cold. The dragon was very large and **very shy**.
3. It wanted to ask for help. It wrote "Dear Giants" eleven times. It borrowed a book about eggs, and signed the card "D."
4. It pushed an order for one egg-sized saucepan under the Smith's door. The Smith only makes spoons, so the Smith left out the Cook's saucepan
   and told nobody. It borrowed forty blankets. It meant to give everything back.
5. That night, just after supper was laid, it came. It said sorry to the Captain. It shut every door behind it. It played one game of
   hide and seek with the Child, badly, because it kept looking at its tummy, where the egg was.
6. It went down under the mountain and curled round the Heartfire. It took nothing away. **It only sat down.** But a fire with a dragon round it
   gives no light upstairs.
7. Each giant saw the fire go low. Each took a lamp and went down to help. Each said to the same person: **"Keep a light on. I will only be
   a minute."** Nobody told anybody else.
8. That person was the Old Keeper. He kept a light on. It has been three hundred years.
9. The giants found the dragon, and saw it needed something from further down. Their footprints go on past it. They are not back **yet**.

What a keeper meets above are **memories** kept in the embers. Each one stops at the moment that giant took a lamp and went down. They know they
are memories, and do not mind. "The real me? Downstairs, being useful, I expect."

**Why nobody worked it out:** each giant had one clue and never told the others. The grown-up joke of the whole story is that three hundred years
of trouble could have been one short meeting. The child's version is: *they could have asked, but they were shy.* Quest 1 plays that story in
small with a sproutling, and quest 24 plays it again in large.

**Not settled here:** the dragon's name, what lies further down, and how the fire comes back. Those are the dragon epic's (roadmap 12).

### Who knows what

| Giant | Their clue | Quest | Their candle that night |
|---|---|---|---|
| The Captain | The guard log: "Dragon came. Said sorry." | 9 | 1, the tallest |
| The Smith | An order for one saucepan, egg-sized, for a very large egg | 8 | 2 |
| The Gardener | The best blanket went missing | 6 | 3 |
| The Librarian | A book on egg care, borrowed by "D.", returned very slightly burnt | 7 | 4 |
| The Giant Child | It played hide and seek and kept looking at its tummy | 10 | 5 |
| The Bell-Ringer | The song is a lullaby. Somebody asked for it, very quietly | 11 | 6, the shortest |

### What the last chapter gives away, and when

| Quest | The keeper learns | Not yet |
|---|---|---|
| 21 | Whoever took the blankets was shy and sorry. They were for somebody else | Who, and for whom |
| 22 | It was the dragon, and it had good manners. Its marks only go down | Why |
| 23 | It asked for the lullaby, and knows the last line best | Who is being sung to |
| 24 | The egg. The fire was never taken. The giants went further down | What for |
| 25 | Who kept the light on | |

The 25 quests give 37 Memories.

### The Evening Song

Quest 11 finds its three notes. Quest 23 finds its words. Each giant has the line that fits what they were doing. Nobody can remember the last
line. In quest 23 something far below hums it. Quest 24 shows what it means.

> Shut the gate, the day is done. *(the Captain)*
> Let the fire burn low and deep. *(the Smith)*
> Close the flowers, one by one. *(the Gardener)*
> Close the book now. Not a peep. *(the Librarian)*
> Ready, steady, here I come. *(the Giant Child)*
> Ring the bell. It's time for sleep. *(the Bell-Ringer)*
> Something small is yours to keep. *(the last line)*

The three notes are low, middle and high. Each is also a colour and a shape: low is a **blue square**, middle is a **white circle**, high is a
**gold star**. They are rung low, middle, high.

## The cast, in one line and one habit

| Who | How they talk | Running joke |
|---|---|---|
| **Pip** | Fast, sure and wrong. Short words | Explains what the Old Keeper meant. Has never been wrong, "only early" |
| **The Old Keeper** | One short sentence, at most once a quest. Never explains | The light he keeps on |
| **The Gardener** | Whispers | Plants are gossips |
| **The Librarian** | Hushed, exact, dry | Files everything, including you |
| **The Smith** | Loud, happy | It is meant to be a spoon |
| **The Captain** | Slow and formal | Is on duty. Is always on duty |
| **The Giant Child** | One breath, no stops | Has won. Would quite like to stop winning |
| **The Bell-Ringer** | Calm, kind, slightly deaf | Answers the question next to yours |
| **The Cook** | Every problem is a soup problem | "It needs five more minutes" |
| **The Quartermaster** | Counts everything, twice | Is never out by more than one |
| **The Mason** | Sighs like a builder | "Who built this?" It was the Mason |
| **The Stargazer** | Dreamy and very certain | The moon has moved |
| **The Ghost** | Tiny, jumpy | Is scared of ghosts |
| **The Polite Burglar** | Good manners, bad job | Has not liked to say |
| **The Gate Guardian** | Does not move the lips | Is a statue. Officially |

**The Old Keeper has at most one line a quest.** After it, Pip explains it wrongly. A child soon learns to work out the true meaning before Pip
speaks. That is the game. The game is broken three times, on purpose:
in quest 6 Pip is right, in quest 24 Pip says nothing, and in quest 25 Pip starts, and stops.

**He, she, they.** The Old Keeper, the Quartermaster, the lamplighter, the burglar and the guardian with the beard are "he". Every other giant is only called by name, so the voice
worker is free to choose.

**The line to plant.** Each of the six household giants says, near the end: "I asked somebody to keep a light on." No one asks who. In quest 25 all
of them look at the Old Keeper.

## Places every script shares

| Place | Where | Checked |
|---|---|---|
| Pip | In the keeper's own hearth | `docs/design.md`; a new keeper's land has one |
| Lesson ground | A copy of the training grounds, as a scene. Sand 26 wide, wall 20 out. Places are from its middle | `internal/server/grounds.go` |
| The stair lantern | At the foot of the great stair (-16, 131), height 0, across from the quest board | Walked. The lantern itself is a new prop |
| The Hall at supper | The Great Hall as a **scene**: the same room, with this keeper's giants in their seats and no creatures | The hall is walked, height 64 |
| The Old Keeper | By the Hall's west fireplace, (-40, -34) | Walked |

**Why the Hall is a scene.** Today the Great Hall is inside the Spire Court ward, levels 8 to 10, and the way up crosses the Middle Ward, levels 5
to 8. A new keeper cannot walk there. So the stair lantern takes a keeper to the Hall at supper and back, at any level. Nothing in the wards has to
change. Friends who touch it together go together.

**A seat is taken.** Each household quest and each Odd Job with a giant ends with this short scene (about 12 seconds, can be skipped): a brazier
in the Hall lights, the giant sits down with a long happy sigh, the Old Keeper says his one line, and Pip explains it. The keeper is then back where
they stood.

**If a giant is still asleep.** The Quartermaster (21) and the Cook (25) have Odd Jobs that a keeper may not have done. Those two scripts begin with an
extra step, "Light the cold brazier.", which is left out when the giant is already awake.
