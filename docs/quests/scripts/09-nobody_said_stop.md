# 9. Nobody Said Stop

| | |
|---|---|
| Id | `nobody_said_stop` |
| Chapter, giver | The Household Wakes, the Captain |
| Needs | Quest 7, keeper level 4: with fewer giants awake the note has nobody to go to |
| Place | The east side of the Hearthyard, the Hall at supper, the Barracks Ward as a scene |
| Time | 20 minutes |
| Main activity | Passing a note round, then leading a parade with a drum |
| Gives | **War Drum**, **Captain's Whistle**, 2 Memories |

**The idea.** The Captain has been on guard for three hundred years, because nobody said stop.

**The turn.** Somebody did say stop. The letter came long ago. The Captain does not open post on duty.

**The clue.** The guard log: "Dragon came. Said sorry."

## Places

| Name | Where | Checked |
|---|---|---|
| The Captain's cold brazier | (166, 10), at the end of the yard's east path | Walked. Six blocks outside the Barracks Ward |
| The stair lantern and the Hall at supper | (-16, 131); the hall's tables | Walked |
| The parade ground | The Barracks Ward, from (178, -12) to (147, -72), as a scene | Walked |

## Props

A folded note as big as a door, with two boxes on it, a **tick** and a **cross**; an ink pot; a square drum with a letter tucked under its cords; the guard log on a chain; three little flags for the parade.

## Steps

### 1. The cold brazier

- **Kind:** `use` · **Icon:** `brazier_cold` · **Where:** the Captain's brazier
- **Objective:** Light the cold brazier in the east.
- **What happens:** the light stands up straight and salutes before it has a face.

- **Hint 1:** "Go east from the fountain, right to the end of the path."
- **Hint 2:** "Put the ember in the bowl. Then stand up straight." The rim shines.

### 2. Halt

- **Kind:** `talk` · **Icon:** `captain` · **Where:** the brazier
- **Objective:** Talk to the Captain.

> **The Captain:** Halt. Who goes there?
> **You:** "A friend." / "Only me."
> **The Captain** *(a friend)*: Pass, friend. I have waited a long time to say that.
> **The Captain** *(only me)*: That is what the last one said. It was the wind.
> **The Captain:** I have been on guard for three hundred years. Nobody said stop.
> **The Captain:** I wrote a note to ask. I cannot deliver it, because I am on guard.

The note says, in pictures: *a giant standing. A giant sitting down. A question mark.*

**Tell me more**
> **The Captain:** I sat once. It was a Tuesday, and I have reported myself.

- **Hint 1:** "The one standing very, very still."
- **Hint 2:** "Walk to the Captain and press the key." The Captain looks down without moving anything else.

### 3. To the Hall

- **Kind:** `carry` · **Icon:** `note_tick` · **Where:** the stair lantern
- **Objective:** Take the note to the Great Hall.

> **Pip:** We need somebody in charge. Leave it to me, I have a face for it.

- **Hint 1:** "The lantern by the great stair takes us up."
- **Hint 2:** "Follow my embers to the lantern and press the key." The trail shows.

### 4. Round the table

- **Kind:** `carry` · **Icon:** `note_passing` · **Where:** the long tables, in the Hall at supper
- **Objective:** Take the note to the next giant.
- **What happens:** give the note to the giant with the glow. Each one reads it, adds something, and points to the next. It goes only to giants this keeper has helped, then to the Old Keeper, then to Pip. With only the Gardener
  awake it is three stops, with everyone it is eight. Each addition stays on the note: a leaf, a stamp, a dent, a jam thumb.

> **The Gardener:** Oh, I could not possibly decide. I am only vegetables.
> **The Librarian:** I can stamp it. The stamp says it needs a stamp.
> **The Smith:** I AM NOT IN CHARGE! I ONCE LOST A SPOON FOR A YEAR!
> **The Giant Child:** I am never allowed to be in charge. I would be so good at it.
> **The Bell-Ringer:** Yes, it does look like rain.
> **The Cook:** I would say yes, but only after soup.
> **The Quartermaster:** I count one note. I will count it again when it comes back.
> **The Mason:** Who wrote this? It is standing up all by itself.
> **The Stargazer:** The moon is in charge. That is why it moved.

The Old Keeper reads it for a long time. He looks at the keeper, and gives the note to Pip.

> **Pip:** I am in charge? This is the best day of my life!
> **Pip:** Oh no, what if I am wrong? You do it.

- **Hint 1:** "Who has not had it yet? Look for the glow."
- **Hint 2:** "That one next! Press the key." The next giant leans over with a hand out.

### 5. Somebody in charge

- **Kind:** `choose` · **Icon:** `note_sign` · **Where:** the table, where a small box stands to climb on
- **Objective:** Sign the note.
- **What happens:** nobody was in charge. So it is you. Three ways to sign, and each is drawn big on the note.

> **You:** "Tick: you may stop." / "Tick, and a big smile." / "Tick, and thank you."
> **Pip** *(you may stop)*: That is all it took! Three hundred years, and one tick.
> **Pip** *(a big smile)*: Very official. I would obey that smile.
> **Pip** *(thank you)*: Nobody has ever put that on a form before.

- **Hint 1:** "You are the only one left. Pick a tick!"
- **Hint 2:** "Click the first one. You are good at this." The first tick glows.

### 6. Relieved

- **Kind:** `carry` · **Icon:** `captain` · **Where:** the Captain
- **Objective:** Bring the note back to the Captain.

> **The Captain:** It is signed. It has a leaf on it, so it must be real.
> **The Captain:** I may stop. What do people do, when they stop?
> **You:** "Whatever you like." / "They sit down."
> **The Captain** *(whatever you like)*: I like parades. I have only ever watched them from the side.
> **The Captain** *(sit down)*: That seems sudden. Could we have a parade first?

- **Hint 1:** "The Captain is waiting. As usual."
- **Hint 2:** "Go east to the end of the path and press the key." The marker stands on the Captain.

### 7. The drum

- **Kind:** `use` · **Icon:** `war_drum` · **Where:** the parade ground (a scene)
- **Objective:** Drum when the square meets your feet.
- **What happens:** you are lent the War Drum. A gold square closes in on your feet every four beats. Press as it arrives: BOOM. Each good beat brings one more marcher out of the grass: sproutlings, then a mire newt, then two
  cinderhounds, then a brambleback who takes it very seriously. A press off the beat still goes boom, and still brings one. Eight marchers make a parade.

> **The Captain:** Drum, and they will come. Everybody secretly wants to be in a parade.
After the fifth marcher:

> **Pip:** That one bit me on Monday. Look at it now, it is doing knees!

- **Hint 1:** "Watch the square on the ground. Press when it touches you."
- **Hint 2:** "Press now! And now!" Pip jumps on each beat, and every press counts.

### 8. The last parade

- **Kind:** `go` · **Icon:** `parade_flag` · **Where:** three flags across the parade ground
- **Objective:** Lead the parade past the 3 flags.
- **What happens:** the creatures march behind you, in a line. At the first flag the Captain joins the end. At the last flag the line ends in a bow, and the brambleback rolls over by mistake.

> **The Captain:** Left, right, left. I am not guarding anything, and it is rather nice.

- **Hint 1:** "Walk to the next flag. They will follow you."
- **Hint 2:** "That flag! Go, go, go!" The flag waves, and embers lead to it.

### 9. The guard log

- **Kind:** `talk` · **Icon:** `guard_log` · **Where:** the brazier
- **Objective:** Talk to the Captain.

> **The Captain:** I hand over the drum. And this is the guard log, which must be true.
> **The Captain:** "Night. Dragon came."
> **The Captain:** "Said sorry. Wiped its feet."
> **You:** "It said sorry?" / "You let it in?"
> **The Captain** *(said sorry)*: Twice. Once to me, and once to the door.
> **The Captain** *(let it in)*: It asked if this was a bad time. I said that it was only supper.
> **The Captain:** Then the fire went low. I took a lamp to look, and asked somebody to keep a light on.
> **The Captain:** Strictly speaking, that was a break.

- **Hint 1:** "The Captain is holding out a very big book."
- **Hint 2:** "Walk to the Captain and press the key." The log opens.

### 10. The letter

- **Kind:** `use` · **Icon:** `letter_old` · **Where:** the drum
- **Objective:** Open the letter under the drum's cords.
- **What happens:** a letter is tucked under the cords, still sealed, with three hundred years of dust. In it is a picture: a giant sitting down, a bowl of soup, and a small flame for a name.

> **Pip:** There is a letter in your drum! How long has that been there?
> **The Captain:** A while. One does not open post on duty.
> **Pip:** It says, "You can stop now. Supper is ready."
> **The Captain:** Supper, I see. I may be a little late.

- **Hint 1:** "Something is stuck in the strings of the drum."
- **Hint 2:** "Press the key at the drum to open the letter." The letter glows.

### 11. A seat is taken

- **Kind:** `scene` · **Icon:** `seat_taken` · **Where:** the Hall at supper
- **Objective:** See who comes to the table.
- **What happens:** the Captain marches in, stops at a chair, and does not know how. The Old Keeper pulls the chair out for the Captain.

> **The Captain:** My whistle is yours now. It shows your friends where to go.
> **The Old Keeper:** You are just in time.
> **Pip:** He means three hundred years late.

The Captain sits on the front edge, very straight, with a hand on the bread, guarding it.

- **Hint 1:** "Stand up straight, here comes the Captain!"
- **Hint 2:** The scene plays by itself.

## Rewards

- **War Drum**, unlocked for good, with a first one at half your level (at least 1). The letter stays under its cords.
- **Captain's Whistle** (keepsake): marks a place for your party.
- **Memory, "A Tick":** *Nobody was in charge. Somebody small signed it anyway.*
- **Memory, "Said Sorry":** *Dragon came. Said sorry, and wiped its feet.*
- The Captain has a seat in the Great Hall.

## For a party

Each friend signs their own note, and the Captain reads them all. In the parade each friend has a drum, the marchers come twice as fast, and friends who hit a beat together get a big one.

## Notes for the builder

- The Captain sits on the edge of a chair here, still guarding. **The Captain has not truly sat down.** Quest 20 is that moment, so do not use it up.
- The issue names a chain of giants on foot. The Hall at supper makes it one table: the same joke, without ten minutes of walking.
- The creatures here are a scene's own. The Barracks Ward itself is not changed.
- A keeper who is not allowed to say "stop" to a grown-up very often will enjoy step 5. Give the tick a very good sound.
