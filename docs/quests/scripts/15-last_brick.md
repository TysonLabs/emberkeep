# 15. The Last Brick

| | |
|---|---|
| Id | `last_brick` |
| Chapter, giver | Odd Jobs, the Mason |
| Needs | Quest 6, keeper level 5 |
| Place | The middle ward's south wall, over the great stair, height 72 |
| Time | 15 minutes |
| Main activity | A shape puzzle: turn the brick until it fits |
| Gives | **Stone Wand**, 1 Memory |

**The idea.** The Mason is one brick short of finishing the Keep. Every brick fits, and each time something falls down far away.

**The turn.** The last brick was in the Mason's pocket.

**The tie to the story.** There is a claw print in the old mortar. Somebody leaned here, very gently.

## Places

| Name | Where | Checked |
|---|---|---|
| The way up | The middle ward's south-west tower. Its door faces north, near (-73, 60), height 32 | Walked, outside the ward's outline |
| The wall-walk | From that tower's third room, by the east door, height 72, along (-50, 76) to (50, 76) | Walked. It runs from tower to tower over the gate, with the whole yard below |
| The Mason's cold brazier | On the wall-walk, (0, 76), height 72 | Walked, open to the sky |

The keeper crosses about 80 blocks of safe strip from the great stair to the tower, but the Middle Ward (levels 5 to 8) is close by.

## Props

A hole in the parapet, in the shape of a brick with two steps; a pile of three bricks, each a different shape (**a corner, a T, a zigzag**); a wheelbarrow; a mug of cold tea; a plan of the Keep drawn on a biscuit.

## Steps

### 1. Up on the wall

- **Kind:** `use` · **Icon:** `brazier_cold` · **Where:** (0, 76), height 72
- **Objective:** Light the cold brazier on the wall.

> **Pip:** What a view! You can see where we were when we were tired.

- **Hint 1:** "Up the great stair, then into the tower on the left."
- **Hint 2:** "Climb two floors, and go out of the small door." Embers lie on the steps.

### 2. Who built this?

- **Kind:** `talk` · **Icon:** `mason` · **Where:** the brazier
- **Objective:** Talk to the Mason.
- **What happens:** the Mason looks at the wall, breathes in through the teeth, and shakes a slow head.

> **The Mason:** Oh dear, oh dear, oh dear. Who built this?
> **You:** "Did you?" / "It looks very nice."
> **The Mason** *(did you)*: I did. I was young, and I was cheap.
> **The Mason** *(very nice)*: That is what they all say, and then it rains.
> **The Mason:** One brick short of done. It could take a day, or three hundred years.

**Tell me more**
> **The Mason:** You cannot get the stone now. You cannot get the mortar, either, and do not ask me about giants.

- **Hint 1:** "The one with the pencil behind the ear. It is a tree."
- **Hint 2:** "Walk over and press the key." The Mason points at the hole with a trowel.

### 3. The corner brick

- **Kind:** `match` · **Icon:** `brick_corner` · **Where:** the hole
- **Objective:** Turn the brick until it fits.
- **What happens:** you hold the corner brick up to the hole. One key turns it a quarter. The shadow in the hole shows how it would sit. It fits with a lovely *tock*. A pause. Then, far away: **crash, tinkle.**

> **The Mason:** Lovely. That is a lovely job.
> **The Librarian** *(a small voice, from far off)*: That was my nice shelf.
> **The Mason:** Ah. That will be the wrong brick, then.

- **Hint 1:** "Turn it, and look at the shadow."
- **Hint 2:** "One more turn. There!" The brick turns itself the right way.

### 4. The T brick

- **Kind:** `match` · **Icon:** `brick_t` · **Where:** the hole
- **Objective:** Try the next brick.
- **What happens:** the T fits too. *Tock.* A pause. Then, down in the yard, a very long **splash**.

> **The Mason:** That was the fountain, or it was next to the fountain.
> **Pip:** Somebody down there said a word I am not allowed to say.

- **Hint 1:** "This one has two ways up. Turn it and see."
- **Hint 2:** "Turn it so the long bit is on top." The brick turns itself.

### 5. The zigzag brick

- **Kind:** `match` · **Icon:** `brick_zigzag` · **Where:** the hole
- **Objective:** Try the last brick in the pile.
- **What happens:** the zigzag only fits if you flip it as well. *Tock.* A longer pause. Nothing. Pip starts to cheer. Then something enormous rolls, slowly, from one side of the Keep to the other, and stops. A cow says *moo*.

> **Pip:** We do not have a cow.
> **The Mason:** We do now.

- **Hint 1:** "It needs to turn over, like a pancake."
- **Hint 2:** "Flip it! Now it fits." The brick flips itself.

### 6. The print in the wall

- **Kind:** `find` · **Icon:** `claw_print` · **Where:** beside the hole, low down
- **Objective:** Look at the mark in the wall.
- **What happens:** with all the bricks out again, an old mark shows in the mortar: a claw as long as a keeper, and pressed no deeper than a thumb in cake.

> **The Mason:** Somebody leaned there while it was wet. Something very big, being very careful.
> **The Mason:** I could have smoothed it over. But it was such a polite dent.

- **Hint 1:** "There is something behind where the bricks were."
- **Hint 2:** "Low down, on the left. Press the key." The print shines.

### 7. The pocket

- **Kind:** `use` · **Icon:** `mason_pocket` · **Where:** the Mason's apron
- **Objective:** Look in the Mason's pocket.
- **What happens:** the Mason's apron pocket is at your height, and it is square. Inside: a biscuit, a ball of string, and one brick with two steps.

> **Pip:** Try the pocket. It is brick-shaped.
> **The Mason:** I looked there. I looked there first, and then I put my hand in the other one.

- **Hint 1:** "What is that square bump in the apron?"
- **Hint 2:** "The front pocket! Press the key." The pocket shines.

### 8. Finished

- **Kind:** `match` · **Icon:** `brick_last` · **Where:** the hole
- **Objective:** Put in the last brick.
- **What happens:** it goes in with no turning at all. *Tock.* Everybody waits. The birds wait. Nothing falls. The Keep is finished.

> **The Mason:** Well. That is that, then.

The Mason looks at the wall, and then at both empty hands. It goes on for a while. Then one very small pebble drops out of the wall, and rolls to a stop.

> **The Mason:** Oh, good! I will get my tools.
> **You:** "You are not sad that it broke?" / "Will it ever be done?"
> **The Mason** *(sad)*: Finished is for furniture. A house is a thing you keep on with.
> **The Mason** *(ever be done)*: I hope not. I have only just got it how I like it.
> **The Mason:** You are a born builder. Take my wand, and mind the corner, it is loose.

- **Hint 1:** "This one does not even need to turn."
- **Hint 2:** "Press the key at the hole. Hold your breath!" The hole shines.

### 9. A seat is taken

- **Kind:** `scene` · **Icon:** `seat_taken` · **Where:** the Hall at supper
- **Objective:** See who comes to the table.
- **What happens:** the Mason sits, pushes the table with one finger, feels it wobble, and folds a napkin under one leg. The Mason has one leftover brick, and puts it down quietly by the small place beside the Old Keeper.

> **The Old Keeper:** Good wall.
> **Pip:** He means it leans a bit.

- **Hint 1:** "Listen for somebody knocking on the pillars."
- **Hint 2:** The scene plays by itself.

## Rewards

- **Stone Wand**, unlocked for good, with a first one at half your level (at least 1).
- **Memory, "The Polite Dent":** *Something very big leaned on the wall, as softly as it could.*
- The Mason has a seat in the Great Hall.

## For a party

Each friend turns a brick, and the crash comes when the last friend's brick is in. With four, four different things fall down.

## Notes for the builder

- Nothing really falls. The crashes are sounds with a puff of dust on the skyline and a small picture at the edge of the screen (a shelf, a fountain, a cow), so the joke works with the sound off.
- The Mason told the fire story too: the lamp, "I will only be a minute". It is left out here, because this quest already has a quiet moment in step 8. The clue file of quest 24 has it.
- The brick beside the small place becomes the step up to the keeper's chair in quest 25.
- The claw print is one of the marks of quest 22.
