# 14. One Boot

| | |
|---|---|
| Id | `one_boot` |
| Chapter, giver | Odd Jobs, the Quartermaster |
| Needs | Quest 6, keeper level 3 |
| Place | The Quartermaster's Store, the east side of the Hearthyard, the edge of the Barracks Ward (levels 3 to 5) |
| Time | 20 minutes |
| Main activity | Finding a home that fits a picture |
| Gives | **Crossbow**, 1 Memory |

**The idea.** In three hundred years of counting, one boot is missing. It is three metres long, and somebody is living in it.

**The turn.** You bring the boot back. That very morning the Quartermaster gave up, and made the other one into a crossbow.

**The tie to the story.** "We had forty blankets, and now we have none."

## Places

| Name | Where | Checked |
|---|---|---|
| The Quartermaster's cold brazier | (150, 108), by the Quartermaster's Store | Walked, in the safe yard |
| The Quartermaster's Store | Its cracked wall is seen from (151, 100) | Walked. A push door |
| The boot | (200, 0), by the great east tower, outside the ward | Walked. The way there passes the Barracks Ward |
| House one, the helmet | (170, -30), in the Barracks Ward | Walked |
| House two, the bucket | (137, 84), by the east well | Walked, safe |
| House three, the teapot | (100, 110), in the yard, east of the fountain | Walked, safe |

## Props

A trail of very large footprints, **all of the left foot**; a boot 6 blocks long with a door, a chimney and curtains; a sproutling family of five (father, mother, two children, one very small one with a leaf blanket); a picture on
a string; a giant helmet, a giant bucket, and a cracked giant teapot.

## Steps

### 1. The counter

- **Kind:** `use` · **Icon:** `brazier_cold` · **Where:** the Quartermaster's brazier
- **Objective:** Light the cold brazier near the east well.

- **Hint 1:** "East side of the yard, by the wall. Look for boxes, in rows."
- **Hint 2:** "Put the ember in the bowl. It has been counted." The rim shines.

### 2. One

- **Kind:** `talk` · **Icon:** `quartermaster` · **Where:** the brazier
- **Objective:** Talk to the Quartermaster.

> **The Quartermaster:** One boot, and one boot. That makes one boot.
> **You:** "How many should there be?" / "Did you look under the bed?"
> **The Quartermaster** *(how many)*: Two! People have two feet, on average.
> **The Quartermaster** *(under the bed)*: Four hundred and nine times. The bed is also missing.
> **The Quartermaster:** Find the other boot. It is brown, and three metres long, and it answers to "Left".

**Tell me more**
> **The Quartermaster:** You have come once. If you come again, I will have to start a new page.

- **Hint 1:** "The one counting his own fingers. He is on eleven."
- **Hint 2:** "Walk over and press the key." He counts you.

### 3. The hopping trail

- **Kind:** `follow` · **Icon:** `footprint_left` · **Where:** from the store to (200, 0)
- **Objective:** Follow the giant foot marks.
- **What happens:** huge prints in the grass, twenty blocks apart. Left foot. Left foot. Left foot. Somebody hopped all the way.

> **Pip:** Left, left, left. Somebody came all this way without ever being right.

- **Hint 1:** "There is one! A big foot, over there."
- **Hint 2:** "Keep to the wall and go north. Hop if you like." The next print glows.

### 4. Somebody is home

- **Kind:** `use` · **Icon:** `boot_house` · **Where:** the boot
- **Objective:** Knock on the boot's little door.
- **What happens:** there is smoke from a hole in the toe. There are curtains. The door opens one leaf wide, and five sproutlings look out in order of size.

> **Pip:** It has a doormat. I cannot throw out anybody who has a doormat.
> **You:** "Sorry, this is somebody's boot." / "What a lovely house!"
> **Pip** *(somebody's boot)*: They say they thought it was a small castle that smelled.
> **Pip** *(lovely house)*: They say it is a bit dark at the toe end.
> **Pip:** They will move, if we find them something better. They have drawn a picture, and I am not in it.

- **Hint 1:** "Smoke, curtains, and a very small doorbell."
- **Hint 2:** "Press the key at the little door." The door glows.

### 5. The right house

- **Kind:** `match` · **Icon:** `picture_house` · **Where:** the helmet, the bucket and the teapot
- **Objective:** Find the house in the picture.
- **What happens:** the picture hangs in the corner of the screen. The house in it has a **round roof with a knob**, a **handle for a swing** and a **long window that pours**. Walk to each house and knock. The family comes along in a line
  behind you, and judges.

> **Pip** *(the helmet)*: They say it has a roof, but no swing. Also, there is a snail, and it was here first.
> **Pip** *(the bucket)*: They say it has a swing, but no roof. When it rains, the small one calls it a bath.
> **Pip** *(the teapot)*: A roof, a swing, and a long window! They are measuring for curtains.

- **Hint 1:** "Look at the picture. Which one has a knob on top?"
- **Hint 2:** "The teapot! It is that way." The teapot glows.

### 6. Moving day

- **Kind:** `carry` · **Icon:** `sproutling_boxes` · **Where:** from the boot to the teapot
- **Objective:** Carry the small one to the teapot.
- **What happens:** the family carries the furniture in a line: a thimble, a button, a spoon. You carry the smallest one, who falls asleep on your arm. It has only a leaf for a blanket. The door closes, and the spout puffs.

> **Pip:** It fell asleep on you. You cannot move now, ever, that is the law.

- **Hint 1:** "Walk gently. It is dreaming."
- **Hint 2:** "The teapot is this way. Tiptoe!" Embers lead there.

### 7. Hop home

- **Kind:** `wear_or_hold` · **Icon:** `boot_hop` · **Where:** from the boot to the store
- **Objective:** Hop home in the giant boot.
- **What happens:** climb in, and only your eyes show. Every step is now a hop, and every landing goes *thud*. Any creature you land near bounces. The camera pulls back, so you can see yourself.

> **Pip:** This is our best plan ever! If you tread on a broken cup in there, it was like that.

- **Hint 1:** "Hold the walking key. The boot does the rest."
- **Hint 2:** "Go that way! Big hop!" Hops get longer, and the marker is on the brazier.

### 8. Two

- **Kind:** `talk` · **Icon:** `boots_two` · **Where:** the brazier
- **Objective:** Give the boot to the Quartermaster.

> **The Quartermaster:** Two boots, after three hundred years! Let me see them together.
> **The Quartermaster:** Ah. This morning I gave up hope, and made the first one into a crossbow.
> **You:** "This morning?" / "So now you have one boot."
> **The Quartermaster** *(this morning)*: At about ten. I was so sure.
> **The Quartermaster** *(one boot)*: That leaves one boot. I had better start looking!
> **The Quartermaster:** Take the crossbow. I should miss it if I had nothing to look for.
> **The Quartermaster:** It is a funny Keep for losing things. We had forty blankets, and now we have none.

**Tell me more**
> **The Quartermaster:** The fire went low, so I took one lamp and went to count it. I asked somebody to keep one light on.

- **Hint 1:** "Stop hopping and show him!"
- **Hint 2:** "Go to him and press the key." He is holding up two fingers.

### 9. A seat is taken

- **Kind:** `scene` · **Icon:** `seat_taken` · **Where:** the Hall at supper
- **Objective:** See who comes to the table.
- **What happens:** the Quartermaster sits, with one boot on, and counts the plates. Then again. It comes out one too many, beside the Old Keeper. The Quartermaster frowns at that place, which is small, and says nothing.

> **The Old Keeper:** Mind your toes.
> **Pip:** He means nice socks.

- **Hint 1:** "Thud, tap, thud, tap. Guess who!"
- **Hint 2:** The scene plays by itself.

## Rewards

- **Crossbow**, unlocked for good, with a first one at half your level (at least 1). Its stock is the boot.
- **Memory, "Forty, Then None":** *Every blanket in the Keep went in one night. The count was right both times.*
- The Quartermaster has a seat in the Great Hall.
- The sproutling family lives in the teapot for good, for this keeper, and waves.

## For a party

Any friend may knock at any house. Each friend carries one of the family. In step 7 everybody hops: there is a boot for each keeper, all of them left ones.

## Notes for the builder

- The extra small place at the table in step 9 is the keeper's chair from quest 25. It is the only sign of it before the end.
- The boot's own numbers: 6 blocks long is 3 m, as in the issue. "Three metres" is said once, by the one person who would.
- The hop is a held pose and a longer step of the drawn body. The physics body walks. No new movement is needed.
- "The bed is also missing" and the eleven fingers are for grown-ups. Do not explain them.
