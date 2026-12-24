# 17. The Statue Who Blinked

| | |
|---|---|
| Id | `statue_blinked` |
| Chapter, giver | Odd Jobs, a gate guardian |
| Needs | Quest 6, keeper level 7 |
| Place | The Causeway, between the two giant guardians |
| Time | 15 minutes |
| Main activity | Three silly ways to make somebody blink |
| Gives | **Spear**, 1 Memory |

**The idea.** Two giant statues have had a staring contest for three hundred years. One of them asks you, without moving its lips, to make the other one blink.

**The turn.** Both of them have their eyes shut. Neither of them knows.

**The tie to the story.** The dragon walked between them that night. Each of them saw it. They agreed not to look.

## Places

| Name | Where | Checked |
|---|---|---|
| The middle of the Causeway | (0, 288), height -97 | Walked, from the great gate or from the Rim Road. No ward is near |
| The west guardian | (-28, 288), 86 blocks tall, with a red and white **scarf** | In the plan (`statues`); the scarf is in `docs/detail-keep-exterior.md` |
| The east guardian | (28, 288), 86 blocks tall, with a **beard** | The same |
| The two stone lamps | At the Causeway's foot, near (0, 310) | `docs/roads.md` |
| The lower gate terrace | (0, 256), height -88 | Walked |

**The real statues never move.** Their eyes are carved shut, in a smile, as they are today. The talking is done by the memory inside each: a warm glow in the hood, and a voice that comes out of a closed mouth.

## Props

A glow in each hood; a flagstone with a painted star, half way between the two; a bag of bread; a flock of twelve small birds, seen only by this keeper; a feather as long as a keeper.

## Steps

### 1. The lamp at the bottom

- **Kind:** `use` · **Icon:** `lamp_stone` · **Where:** the stone lamp by the Causeway's foot, (-8, 310)
- **Objective:** Light the stone lamp by the bridge.

> **Pip:** They are only statues. You could say anything you like in front of them.
> **The Guardian with the Scarf:** Psst.

- **Hint 1:** "Out of the great gate and down the long road. All the way down."
- **Hint 2:** "The stone lamp, where the bridge starts. Use the ember." The lamp shines at its rim.

### 2. Psst

- **Kind:** `talk` · **Icon:** `guardian_scarf` · **Where:** the painted star, (0, 288)
- **Objective:** Talk to the statue with the scarf.
- **What happens:** the camera looks up, and up. The hood glows. The mouth does not move.

> **The Guardian with the Scarf:** Do not look at me. I am a statue.
> **You:** "You are talking." / "Sorry, statue."
> **The Guardian with the Scarf** *(talking)*: No, that is the wind. The wind would like to ask you a favour.
> **The Guardian with the Scarf** *(sorry)*: Quite all right. I get it all the time, from birds.
> **The Guardian with the Scarf:** We are having a staring contest, him and me. It has been three hundred years.
> **The Guardian with the Scarf:** Make him blink. I would do it, but I am busy winning.

**Tell me more**
> **The Guardian with the Scarf:** You get a prize if you win. Nobody has thought about what it is.

- **Hint 1:** "Stand on the star on the bridge. Look up."
- **Hint 2:** "Go to the painted star and press the key." The star glows.

### 3. Way one: a dance

- **Kind:** `go` · **Icon:** `silly_dance` · **Where:** the star, facing the beard
- **Objective:** Jump 5 times in front of the beard.
- **What happens:** each jump makes your keeper do a sillier pose. After the fifth, a very small pebble falls out of the beard. That is all.

> **The Guardian with the Beard:** I have seen better knees.

- **Hint 1:** "Jump, jump, jump! Do something with your arms!"
- **Hint 2:** "Stand on the star and jump. Any jump will do." Pip jumps with you, and Pip's jumps count.

### 4. Way two: the birds

- **Kind:** `use` · **Icon:** `bird_nose` · **Where:** a ledge of the east guardian's stone, seen from the bridge at (4, 292)
- **Objective:** Throw bread to the birds, 3 times.
- **What happens:** throw, and four birds come. Throw, and four more. Throw, and all twelve sit down in a row on the guardian's nose. One of them is on tiptoe. A feather floats down, and lands on the upper lip.

> **The Guardian with the Beard:** Ah, ah, ah!
> **The Guardian with the Beard:** No, it has gone.

- **Hint 1:** "The bread is in the bag, on the wall of the bridge."
- **Hint 2:** "Press the key at the bag. Three times!" The bag shines.

### 5. Way three: a joke

- **Kind:** `choose` · **Icon:** `joke` · **Where:** the star
- **Objective:** Tell the beard a joke.

> **Pip:** Quick, a joke! The worse, the better.
> **You:** "Why did the giant wear a hat?" / "What did the wall say to the wall?" / "Knock, knock."
> **The Guardian with the Beard** *(hat)*: Because his house was too small for a roof! I told that to the man who made me.
> **The Guardian with the Beard** *(wall)*: "Meet you at the corner." My own feet told me that one.
> **The Guardian with the Beard** *(knock)*: We are a gate. We have heard them all.

- **Hint 1:** "Any joke. The worse, the better."
- **Hint 2:** "Do the knock-knock one! Click it." One joke glows.

### 6. The noise below

- **Kind:** `scene` · **Icon:** `cinderhound_bark` · **Where:** the lower gate terrace, as a scene
- **Objective:** Chase away 5 barking cinderhounds.
- **What happens:** five cinderhounds have come to bark at the statues, because the statues never throw anything. Neither guardian can think. The Scarf lends you the **Spear**. *Straight Through* (the key cap **1**) goes along the whole line of
  them. They come two and then three, in a line in front of the keeper, and only bark for the first seconds, so there is time to read. They run off with their tails up. They have had a lovely time.

> **The Guardian with the Scarf:** Would you? I have one spare spear, by my foot.

- **Hint 1:** "Press one when two of them are in a line."
- **Hint 2:** "That one! It is barking at a wall." The next one glows.

### 7. The truth

- **Kind:** `talk` · **Icon:** `eyes_closed` · **Where:** the star
- **Objective:** Look at both statues' eyes.
- **What happens:** the camera goes up to one hood, and then to the other. Carved smiles. Eyes, shut. Both of them.

> **Pip:** Their eyes are shut! Both of them have been staring at the inside of their own heads!
> **You:** "Your eyes are closed." / "Who is winning?"
> **The Guardian with the Scarf** *(closed)*: They are not. It has been dark for a while, that is all.
> **The Guardian with the Scarf** *(who is winning)*: I am. He is so frightened that he has not moved.
> **The Guardian with the Beard:** I closed mine for a moment, in the first week. Do not tell him.

- **Hint 1:** "Look at their faces. Look closely."
- **Hint 2:** "Press the key on the star, and look up." The camera goes up by itself.

### 8. Now you

- **Kind:** `go` · **Icon:** `eye_open` · **Where:** the star
- **Objective:** Stand still on the star and stare.
- **What happens:** the guardians want to see how it is done. Stand still. Ten little lights go out, one a second. On the ninth, the screen goes dark for a blink. Everybody shouts.

> **The Guardian with the Scarf:** YOU BLINKED!
> **The Guardian with the Beard:** THE SMALL ONE BLINKED! We both win!
> **Pip:** Three hundred years, and it is a draw. I am so proud, and so tired.

- **Hint 1:** "Do not press anything. This is the hard part."
- **Hint 2:** "Stand on the star. Hands off!" The lights keep their place if you move.

### 9. What they agreed not to see

- **Kind:** `talk` · **Icon:** `guardian_scarf` · **Where:** the star
- **Objective:** Talk to the statue with the scarf.

> **The Guardian with the Scarf:** Keep the spear. I put a small face on it, so you are never short of company.
> **The Guardian with the Beard:** We have not had such a night since the dragon came.
> **You:** "You saw the dragon?" / "Did you stop it?"
> **The Guardian with the Beard** *(you saw)*: It went between us on its toes. It said "excuse me", to our feet.
> **The Guardian with the Beard** *(stop it)*: It looked so worried about being seen. So we agreed not to look.
> **The Guardian with the Scarf:** Best of three?

- **Hint 1:** "The scarf wants to give you something."
- **Hint 2:** "Press the key on the star." The spear shines.

## Rewards

- **Spear**, unlocked for good, with a first one at half your level (at least 1). Its small stone face blinks before a strike.
- **Memory, "They Agreed Not to Look":** *A dragon went by on its toes. It was so worried about being seen that nobody mentioned it.*
- After this, a small wind says "psst" when this keeper crosses the Causeway.

## For a party

Any friend's jumps and bread count, and five in all are enough. Everyone tells a joke. In step 8 all friends stare together, and the first to move does not lose: the blink always comes at nine.

## Notes for the builder

- No giant takes a seat here. The two guardians cannot leave, and it is not sad: they have each other. In quest 25 their two small stone faces are on the wall by the Hall's door.
- The statues are carved with closed eyes in a smile. The issue had them staring. This makes the joke, and nothing carved has to change.
- "Not to look" is kind, not careless. The dragon was shy, and they let it be shy.
- The Causeway is over the Chasm. Every step here is on the bridge between its parapets, and no step asks a keeper to go near the edge.
