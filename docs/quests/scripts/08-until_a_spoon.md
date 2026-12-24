# 8. Hit It Until It's a Spoon

| | |
|---|---|
| Id | `until_a_spoon` |
| Chapter, giver | The Household Wakes, the Smith |
| Needs | Quest 7, keeper level 4 |
| Place | The Forge Ward (levels 4 to 7), the Cold Furnace Room, the Smith's Vault |
| Time | 25 minutes |
| Main activity | Lighting furnaces, and striking an anvil in time |
| Gives | **Great Axe**, 2 Memories |

**The idea.** The Smith can make anything, as long as it is a spoon.

**The turn.** The third spoon is sharp at both ends. The Smith is a little disappointed.

**The clue.** An order for one saucepan, egg-sized, for a very large egg.

## Places

| Name | Where | Checked |
|---|---|---|
| The Librarian's Key | On its pale stone in the Library Ward, (-150, -125) | In the plan; a test walks to it |
| The Smith's cold brazier | (140, -98), between the Barracks Ward and the Forge Ward | Walked. 20 blocks outside both wards |
| Furnaces 1 and 2 | Props in the Forge Ward, (130, -140) and (112, -156) | Walked |
| Furnace 3 | The Cold Furnace Room; its lever is at (160, -107) and its door is seen from (152, -100) | Walked. A lever door |
| The Smith's Vault | Bars with a gold lock, seen from (115, -172) | Walked. Opens with the Librarian's Key |
| The great anvil | A prop beside the brazier, (150, -92) | Open ground |

## Props

Three cold furnaces; the great anvil with a small stair for keepers; a hammer on a rope (one key swings it); a lump of iron on a sledge; spoon one (as long as a door), spoon two (as long as a boat), spoon three;
a spike full of old order slips; a water trough that says *tsss*.

## Steps

### 1. The next key

- **Kind:** `find` · **Icon:** `key_gold` · **Where:** (-150, -125)
- **Objective:** Take the gold key in the library ward.

> **The Librarian:** My key opens the Smith's Vault. I locked it because of the noise.

- **Hint 1:** "Another gold shine, near the tall one's books."
- **Hint 2:** "It is on the pale stone. Take it!" The stone glows. A keeper who has it skips this step.

### 2. The cold brazier

- **Kind:** `use` · **Icon:** `brazier_cold` · **Where:** the Smith's brazier
- **Objective:** Light the cold brazier near the forge.
- **What happens:** the light runs up into two enormous arms. The rest of the Smith arrives a moment later.

- **Hint 1:** "The forge is on the other side of the Keep. Follow my embers."
- **Hint 2:** "Put the ember in the bowl and cover your ears." The rim shines.

### 3. Hello

- **Kind:** `talk` · **Icon:** `smith` · **Where:** the brazier
- **Objective:** Talk to the Smith.
- **What happens:** everything the Smith says is in larger letters, and shakes a little dust off the wall.

> **The Smith:** HELLO! WOULD YOU LIKE A SPOON?
> **You:** "Can you make an axe?" / "Yes, please, a spoon."
> **The Smith** *(an axe)*: I CAN MAKE ANYTHING! WHAT SIZE OF SPOON?
> **The Smith** *(a spoon)*: I LIKE YOU! SMALL PEOPLE KNOW WHAT THEY WANT!
> **The Smith:** MY FIRES WENT OUT! LIGHT ALL THREE, AND STAND BACK!
> **Pip:** Is it always this loud?
> **The Smith:** NO! THIS IS MY INSIDE VOICE!

**Tell me more**
> **The Smith:** I HAVE HEARD ONLY HAMMERS FOR THREE HUNDRED YEARS! THE HAMMERS SAY HELLO!

- **Hint 1:** "The one with the arms. You can hear where."
- **Hint 2:** "Walk to the Smith and press the key." The Smith waves with both arms, which makes a wind.

### 4. The two warm beds

- **Kind:** `defeat` · **Icon:** `cinderhound_asleep` · **Where:** furnaces 1 and 2
- **Objective:** Chase 4 cinderhounds out of the furnaces.
- **What happens:** two cinderhounds are curled up in each cold furnace, like dogs in a bed that is not theirs. They wake up cross. Beaten, each one yawns, picks up its bone and goes to find another bed.

> **Pip:** They are asleep in the oven. That is brave, and also a bad plan.

- **Hint 1:** "Look inside the furnaces. Mind the paws."
- **Hint 2:** "There is one! It is snoring smoke." The next one glows.

### 5. Three fires

- **Kind:** `use` · **Icon:** `furnace_lit` · **Where:** furnaces 1, 2 and 3
- **Objective:** Light the 3 cold furnaces.
- **What happens:** two stand in the ward. The third is behind a plain stone door that breathes mist. A lever close by opens it. Each fire lights a pipe that runs to the great anvil, so a child sees how many are left.

> **Pip:** I am helping. I am being warm near it.

- **Hint 1:** "Follow the pipe that is still dark."
- **Hint 2:** "Pull the lever by the misty wall. The last one is inside." The lever glows, then the furnace.

### 6. Spoon one

- **Kind:** `use` · **Icon:** `anvil_glow` · **Where:** the great anvil
- **Objective:** Hit the anvil when it glows.
- **What happens:** the metal fades up from grey to bright gold, slowly, and a ring closes on it. Press when they meet: CLANG. Three good hits make a spoon. A press at the wrong moment goes *clonk* and costs
  nothing. After three clonks the glow waits for you.

> **The Smith:** WAIT FOR IT, WAIT FOR IT!
> **The Smith:** NOW!
> **The Smith** *(three hits)*: A TEASPOON! LOOK AT ITS LITTLE FACE!

It is as long as a door.

- **Hint 1:** "Wait until it is bright. Then press!"
- **Hint 2:** "I will count. One, two, now!" The metal stays bright until you press.

### 7. A bigger lump

- **Kind:** `carry` · **Icon:** `iron_sledge` · **Where:** the Smith's Vault to the anvil
- **Objective:** Bring the big iron from the vault.
- **What happens:** the Librarian's Key opens the bars. The lump is on a sledge, and it slides after you by its rope. On the wall is a spike full of old orders. The top slip falls off and sticks to the iron.

> **The Smith:** THAT SPOON IS TOO SMALL! FETCH THE BIG IRON!

- **Hint 1:** "Gold key, gold lock. In the big round tower."
- **Hint 2:** "Open the bars, take the rope, and walk back to the anvil." Each part glows in turn.

### 8. Spoon two, spoon three

- **Kind:** `use` · **Icon:** `anvil_glow_big` · **Where:** the great anvil
- **Objective:** Hit the anvil 6 times when it glows.
- **What happens:** three hits make a spoon as long as a boat. "BIGGER!" Three more, and the metal squeals, bends, and comes out with two sharp edges. It goes into the trough: *tsssss*. When the steam clears, the Smith looks at it for a long time.

> **The Smith** *(spoon two)*: A SOUP SPOON! ONE MORE, AND BIGGER!
> **The Smith** *(spoon three)*: It is sharp. Both sides are sharp.

This is the only time the Smith is quiet.

- **Hint 1:** "Same as before. Bright, then bang!"
- **Hint 2:** "I will count again. One, two, now!" The metal stays bright until you press.

### 9. It is an axe

- **Kind:** `choose` · **Icon:** `great_axe` · **Where:** the anvil
- **Objective:** Tell the Smith what you think.

> **You:** "It is a very good axe." / "Best spoon I ever saw." / "I could stir something with it."
> **The Smith** *(good axe)*: AN AXE! WELL, WE ALL MAKE MISTAKES!
> **The Smith** *(best spoon)*: DO YOU MEAN IT? I NEVER THOUGHT IT HAD THE HIPS!
> **The Smith** *(stir something)*: THAT IS WHAT I TOLD IT!

- **Hint 1:** "Say something nice. Those arms look sad."
- **Hint 2:** "Say it is a good axe! Click the first one." The first answer glows.

### 10. The old order

- **Kind:** `talk` · **Icon:** `order_slip` · **Where:** the Smith
- **Objective:** Show the old order to the Smith.
- **What happens:** the slip has pictures, for a Smith who does not like reading: one pan, one egg, and the egg is bigger than the pan. At the bottom is a claw print, pressed very lightly.

> **Pip:** "Please may I have one saucepan, egg-sized."
> **Pip:** "It is a very large egg. So sorry to bother you."
> **The Smith:** I REMEMBER! I ONLY DO SPOONS, SO I LEFT OUT THE COOK'S BIG SAUCEPAN!
> **You:** "Did you tell the Cook?" / "Who wanted it?"
> **The Smith** *(tell the Cook)*: NO!
> **The Smith** *(tell the Cook)*: SHOULD I HAVE?
> **The Smith** *(who wanted it)*: SOMEBODY SHY! THEY KNOCKED WITH ONE CLAW!
> **The Smith:** MY FIRE WENT LOW, SO I TOOK A LAMP TO SEE! I ASKED SOMEBODY TO KEEP A LIGHT ON!

**Tell me more**
> **Pip:** Have you seen any otters?
> **The Smith:** NO, BUT I CAN MAKE YOU ONE! IT WILL HAVE A HANDLE!

- **Hint 1:** "There is a bit of paper stuck to the iron. Show it!"
- **Hint 2:** "Walk to the Smith and press the key." The slip flaps.

### 11. A seat is taken

- **Kind:** `scene` · **Icon:** `seat_taken` · **Where:** the Hall at supper
- **Objective:** See who comes to the table.
- **What happens:** the Smith sits. Every plate jumps, and lands. The Smith picks up a spoon, looks at who made it, and kisses it.

> **The Old Keeper:** Gently.
> **Pip:** He means louder! He is old, he cannot hear you!

- **Hint 1:** "Hold on to the table."
- **Hint 2:** The scene plays by itself.

## Rewards

- **Great Axe**, unlocked for good, with a first one at half your level (at least 1). It still has a little bowl between the blades.
- **Memory, "Third Try":** *It was meant to be a spoon. It is still trying.*
- **Memory, "One Saucepan, Egg-Sized":** *Somebody needed a pan for a very large egg. They said sorry for asking.*
- The Smith has a seat in the Great Hall.
- The Smith's Key is now marked on the map: it opens the Captain's Strongroom.

## For a party

There are four hammer ropes at the anvil, and any friend's good press counts. One more cinderhound waits for each friend. Alone or together, the number of hits is the same.

## Notes for the builder

- The timing step must work with the sound off: the ring and the glow both show it. It must also work for a small child who only mashes the key: "clonk" costs nothing, and the glow learns to wait.
- Leave a pause of two seconds before "SHOULD I HAVE?" It is where the grown-up laughs.
- Capital letters are for the screen. The spoken line is written the same.
- The Cook hears about the saucepan in quest 13.
