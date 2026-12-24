# 11. The Bell That Forgot Its Song

| | |
|---|---|
| Id | `forgotten_song` |
| Chapter, giver | The Household Wakes, the Bell-Ringer |
| Needs | Quests 7, 8 and 10, keeper level 8 |
| Place | The north court under the Spire, the bell-ringers' tower, and the Spire as a scene |
| Time | 35 minutes |
| Main activity | Finding three notes, then a climb and a bell song |
| Gives | **Warding Bell**, a small bell for your house, 2 Memories |

**The idea.** The Spire's bell swings every morning and every evening, and makes no sound.

**The turn.** Somebody put a sock on it. It was the Bell-Ringer.

**The clue.** The song is a lullaby. Who was it for?

## Places

| Name | Where | Checked |
|---|---|---|
| The Bell-Ringer's cold brazier | (10, -184), in the north court, by the Bell-Ringer's Hideaway | Walked. Outside every ward; the way there goes through the Library Ward or the Forge Ward |
| The Librarian and the low note | (-140, -98) | Walked |
| The lost toy | The ringers' beds, third room of the south-east tower, (118, 206), height 40 | Walked. A tower in the safe yard |
| The Giant Child and the high note | (-73, -158), height 32 | Walked |
| The Smith and the middle note | (150, -92) | Open ground |
| The Spire's inside | A scene. Today the Spire has floors but no stair, so nobody can climb it in the world | `data/keep/keep.json`: the tower "spire" has no `stair` |

## Props

Three notes, each a sound, a colour **and** a shape: **low, a blue square**; **middle, a white circle**; **high, a gold star**; a card with three empty shapes that hangs in the corner of the screen; a rag mouse; the
Spire's great bell with a knitted sock on its clapper; three bell ropes, each with its shape.

## Steps

### 1. The last cold brazier

- **Kind:** `use` · **Icon:** `brazier_cold` · **Where:** the Bell-Ringer's brazier
- **Objective:** Light the cold brazier behind the Keep.

> **Pip:** Look up. That is the bell, at the top, not ringing as loudly as it can.

- **Hint 1:** "Go past the library and keep to the outside wall."
- **Hint 2:** "Put the ember in the bowl. Then speak up." The rim shines.

### 2. Slightly deaf

- **Kind:** `talk` · **Icon:** `bell_ringer` · **Where:** the brazier
- **Objective:** Talk to the Bell-Ringer.

> **You:** "Hello!" / "What happened to the bell?"
> **The Bell-Ringer** *(hello)*: Yellow? No, dear, the bell is bronze.
> **The Bell-Ringer** *(what happened)*: Yes, I am very well. It is the bell I worry about.
> **The Bell-Ringer:** It swings, and nothing comes out. For years I thought it was my ears.
> **The Bell-Ringer:** Three notes make the song. I gave them to friends, so I would not lose them.
> **Pip:** That is so clever that I nearly understood it. Who has them?
> **The Bell-Ringer:** Half past four.

The card with three shapes appears: a blue square, a white circle, a gold star. Each shape has a small face beside it: the Librarian, the Smith, the Child.

**Tell me more**
> **The Bell-Ringer:** You must listen with your whole face, small one. Ears are only the handles.

- **Hint 1:** "The kind one, with the wool in both ears."
- **Hint 2:** "Walk over and press the key." The Bell-Ringer cups a hand to one ear.

### 3. The low note

- **Kind:** `find` · **Icon:** `note_square_blue` · **Where:** the Librarian
- **Objective:** Ask the Librarian for the blue note.
- **What happens:** the Librarian opens a very flat book. The note has been pressed between the pages, like a flower. It peels off, hums low, and goes on to the card.

> **The Librarian:** I kept it flat. It is the only quiet way to keep a note.
> **The Librarian:** This is a loan. I know where you are filed.

- **Hint 1:** "Blue square. That is the tall one with the books."
- **Hint 2:** "Go to the Librarian and press the key." The marker stands there.

### 4. The lost toy

- **Kind:** `find` · **Icon:** `rag_mouse` · **Where:** the ringers' beds, south-east tower
- **Objective:** Find the rag mouse in the bell tower.
- **What happens:** this step starts by itself, because the Child calls down from the wall as you pass. The mouse is asleep in a hammock on the third floor, under a very small blanket made of a sock.

> **The Giant Child:** I will swap my note for Mister Cheese! I left him with the ringers!
> **Pip:** He has a bed, a blanket and no job. I would like to be Mister Cheese.

- **Hint 1:** "Look in the round tower with the bell on its badge."
- **Hint 2:** "Climb to the hammocks. Mister Cheese is in the middle one." Embers lie on the steps.

### 5. The high note

- **Kind:** `carry` · **Icon:** `note_star_gold` · **Where:** the Giant Child
- **Objective:** Bring the mouse to the Giant Child.

> **The Giant Child:** MISTER CHEESE! Here is your note, I kept it in my cheek!
> **Pip:** It is a bit damp. It is still a very good note.

- **Hint 1:** "Up the great stair, to the toy room."
- **Hint 2:** "Go to the Child and press the key." The Child bounces, and the marker with it.

### 6. The middle note

- **Kind:** `use` · **Icon:** `note_circle_white` · **Where:** the great anvil
- **Objective:** Hit the anvil for the white note.
- **What happens:** the third note *is* the anvil. One good clang, and a white circle jumps out of it on to the card.

> **The Smith:** I DID NOT LOSE IT! I HIT IT EVERY DAY SO IT WOULD NOT GET LONELY!

- **Hint 1:** "White circle. It is somewhere very, very loud."
- **Hint 2:** "Press the key at the big anvil. Clang!" The anvil shines.

### 7. The Spire

- **Kind:** `scene` · **Icon:** `spire_climb` · **Where:** from the Bell-Ringer's brazier, into the Spire
- **Objective:** Calm all 7 beasts on the way up.
- **What happens:** the Bell-Ringer lifts you to a small door. Inside, a stair winds up round a rope as thick as a tree. Three landings. On each, creatures have hung up a small sign with a sleeping
  face. They have had three hundred quiet years and would like some more. They throw pillows first, and then themselves. Beaten, they go downstairs, dragging a blanket corner.
  They have put boards round the foot of the next stair, too. The boards are gone as the last of a landing goes, so nobody runs past them.

> **Pip:** They live next to a bell that never rings. It is the best flat in the Keep.

- **Hint 1:** "The stair opens when this floor is calm."
- **Hint 2:** "They are up there! Calm them, then climb on." The mark is on the landing of those who are left.

### 8. The sock

- **Kind:** `use` · **Icon:** `bell_sock` · **Where:** the great bell
- **Objective:** Pull the sock off the bell.
- **What happens:** Pip gives the rope a swing first. *Fwump.* There is a knitted sock as big as a cart on the clapper. Pull. It comes off, and covers Pip.

> **Pip:** Somebody has put a sock on it! Who would do that, and where is the other one?
> **The Bell-Ringer:** Oh, that was me! I did not want to wake somebody.
> **The Bell-Ringer:** I forget who.

- **Hint 1:** "Look up inside the bell. What is that woolly thing?"
- **Hint 2:** "Hold the key to pull the sock." The sock wobbles.

### 9. The song

- **Kind:** `order` · **Icon:** `three_ropes` · **Where:** three ropes under the bell
- **Objective:** Ring blue, then white, then gold.
- **What happens:** three ropes, each with its shape: square, circle, star. The card shows the order. Between notes, two or three sleepy creatures come up and hold on to a rope. One hit, and they let go. A wrong rope makes a
  nice sound too, and the card starts the song again from there, not from the beginning.

> **The Bell-Ringer:** Low, then middle, then high. Like going upstairs to bed.

- **Hint 1:** "Look at the card. Which shape is next?"
- **Hint 2:** "That rope! Pull!" The next rope glows, and no more creatures come.

### 10. The bell rings

- **Kind:** `scene` · **Icon:** `bell_ringing` · **Where:** the bell chamber, then a view of the whole land
- **Objective:** Listen to the bell.
- **What happens:** three notes. A ring of gold light goes out from the Spire over every plot. Every bird in the Keep goes up. **Every keeper on the server** sees the light and hears the song, with the line "The
  Spire's bell has its song back." Every ember in the caverns glows once, very softly. Nobody mentions it.

> **The Bell-Ringer:** There it is. I would know it anywhere, if I could hear it.

- **Hint 1:** "Shh. Listen."
- **Hint 2:** The scene plays by itself.

### 11. Who was it for?

- **Kind:** `talk` · **Icon:** `bell_ringer` · **Where:** the brazier
- **Objective:** Talk to the Bell-Ringer.

> **The Bell-Ringer:** It is a lullaby, of course. It is for sending somebody small to sleep.
> **You:** "Who was it for?" / "It is beautiful."
> **The Bell-Ringer** *(who)*: Somebody asked me for it that night, at the window. Very large, and very, very quiet.
> **The Bell-Ringer** *(beautiful)*: Thank you, I knitted it myself. Somebody asked me for the song that night, very quietly.
> **The Bell-Ringer:** I said, "Speak up!" They only got quieter.
> **The Bell-Ringer:** Then the fire went low. I took a lamp down, and asked somebody to keep a light on.
> **The Bell-Ringer:** Take this little bell. I left its sock on, in case.

**Tell me more**
> **Pip:** Have you ever seen an otter?
> **The Bell-Ringer:** Every evening at six, dear. It is very loud.

- **Hint 1:** "The Bell-Ringer has a present for you."
- **Hint 2:** "Walk over and press the key." The small bell shines.

### 12. A seat is taken

- **Kind:** `scene` · **Icon:** `seat_taken` · **Where:** the Hall at supper
- **Objective:** See who comes to the table.
- **What happens:** the Bell-Ringer sits by the Child, who shows Mister Cheese. Five seats are full, or six when the Captain has come. The whole table hums the three notes without noticing.

> **The Old Keeper:** I could hear that from here.
> **Pip:** He means turn it down.

When the humming stops, the Old Keeper goes on for one note more, as if the song were longer. Then he stops too.

- **Hint 1:** "Look at all those chairs! It is nearly a party."
- **Hint 2:** The scene plays by itself.

## Rewards

- **Warding Bell**, unlocked for good, with a first one at half your level (at least 1). Its clapper wears a small sock.
- **A small bell for your house**, a decoration that rings the three notes.
- **Memory, "A Sock on the Bell":** *The Bell-Ringer did not want to wake somebody. The Bell-Ringer forgets who.*
- **Memory, "Somebody at the Window":** *A very large somebody asked for a lullaby, very quietly.*
- The Bell-Ringer has a seat in the Great Hall. The log says "Something is still missing", and opens quest 21.

## For a party

Friends may split up for the notes within the party's reach, and one friend's note counts for all who are near. On the Spire there are three ropes: three friends can ring one each. The bell's light over the land is sent once for each party.

## Notes for the builder

- **Nothing here needs hearing.** Every note is a sound, a colour and a shape, and the card always shows what is next.
- Until this quest is done by somebody on the server, the great bell swings and only the birds hear it. That is how the Keep is today. If the sound release gives the Spire's bell a voice at dawn and dusk before this quest is built, let it say *fwump*.
- "Any song but one note more" in step 12 is the missing last line. Quest 23 needs it.
- The Bell-Ringer mishears in every answer. The mistakes are always gentle, and never about the child who is playing.
