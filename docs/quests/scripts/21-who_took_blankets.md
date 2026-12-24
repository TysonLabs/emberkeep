# 21. Who Took the Blankets?

| | |
|---|---|
| Id | `who_took_blankets` |
| Chapter, giver | The Warm Thing Under the Mountain, the Quartermaster |
| Needs | The six giants of quests 6 to 11 |
| Place | The east well and the shore of the great cavern under the Keep |
| Time | 20 minutes |
| Main activity | A mystery, solved by winding up a very long thread |
| Gives | A **blanket cape** look, 2 Memories |

**The idea.** Forty giant blankets are missing. Everybody has an alibi, and each alibi is worse than the last.

**The turn.** The thief left letters. Eleven of them, all beginning "Dear Giants", and none of them sent.

**What the keeper learns.** Whoever took the blankets was shy, sorry, and cold. **Not yet:** that it was for an egg.

## Places

| Name | Where | Checked |
|---|---|---|
| The Quartermaster's brazier | (150, 108), in the safe yard | Walked |
| The stair lantern and the Hall at supper | (-16, 131) | Walked |
| The east well | (146, 84); the thread starts on its rim, (146, 75) | Walked. A stair 3 wide goes down its wall |
| The foot of the well | (150, 60), height -148 | Walked, from the yard |
| Three tangles | (160, 30), (175, 20) and (165, 44), on the shore | Walked |
| The woolly hole | (167.5, 56.5), height -148, in the cavern's wall | Walked. The hole itself is a prop on the wall |

No ward is in the caverns today, so no creature walks there. If one is added, keep it off this shore.

## Props

A red woollen thread that glows a little; a ball of wool that grows; forty labels; three tangles, each with a mire newt in it; a hole lined with wool, as big as a barn door; eleven crumpled letters in a tidy row; the cape.

## Steps

### 1. The cold brazier

Only for a keeper who has not done quest 14.

- **Kind:** `use` · **Icon:** `brazier_cold` · **Where:** the Quartermaster's brazier
- **Objective:** Light the cold brazier near the east well.

> **The Quartermaster:** One keeper! I have been waiting to count one of those.

- **Hint 1:** "East side of the yard, by the boxes in rows."
- **Hint 2:** "Put the ember in the bowl." The rim shines.

### 2. Forty

- **Kind:** `talk` · **Icon:** `blanket_missing` · **Where:** the brazier
- **Objective:** Talk to the Quartermaster.

> **The Quartermaster:** Blankets! There were forty on the hooks, and now there are only hooks.
> **You:** "Maybe somebody was cold." / "Who took them?"
> **The Quartermaster** *(cold)*: Then they should have filled in a form. It is a warm form.
> **The Quartermaster** *(who)*: Everybody says it was not them. That makes everybody very suspicious.
> **Pip:** A mystery! I will be the clever one, and you do the walking.

- **Hint 1:** "The one who counts. He has dropped his pencil."
- **Hint 2:** "Walk to him and press the key." He holds up four fingers, ten times.

### 3. Six alibis

- **Kind:** six `talk` steps, in any order. The icon of each is its giant. In the corner: **Icon:** `suspects` · **Where:** the Hall at supper
- **Objectives:** "Ask the Gardener about the blankets." And so on, one for each giant.
- **What happens:** the lantern takes you up. Every giant has a glow. Ask in any order. Pip has a notebook, and draws a face for each: a tick, a tick, a tick with a moustache.

> **The Gardener:** I was in bed. A flower bed, with eleven witnesses, and they are all daisies.
> **The Librarian:** I was reading a book about blankets. I see now how that looks.
> **The Smith:** IT WAS NOT ME! I MADE A BLANKET ONCE, AND IT WAS A SPOON!
> **The Captain:** I was on guard. I saw a blanket go by, and I saluted it.
> **The Giant Child:** I was hiding under one! Then I was hiding under nothing, and I STILL won!
> **The Bell-Ringer:** Pancakes? No, dear, but thank you for asking.
> **Pip:** So nobody did it. I would like to arrest the hooks.

As the last giant speaks, something red tickles Pip on the nose: a thread. It runs out of the door, and away.

- **Hint 1:** "Who have we not asked? Look for a glow."
- **Hint 2:** "Ask that one! Press the key." The next giant waves.

### 4. The end of the thread

- **Kind:** `find` · **Icon:** `wool_thread` · **Where:** the rim of the east well, (146, 75)
- **Objective:** Find the red thread by the well.
- **What happens:** you are back in the yard. A red thread is caught on the well's stone, and goes over the side, down and round. Pick it up, and a small ball of wool sits on your arm.

> **Pip:** It goes down. Clues always go down, never to a cake shop.

- **Hint 1:** "The big square well on the east side."
- **Hint 2:** "On top of the wall, something red. Press the key!" The thread glows.

### 5. Wind it up

- **Kind:** `follow` · **Icon:** `wool_ball` · **Where:** down the well's stair to (150, 60)
- **Objective:** Follow the thread down the well.
- **What happens:** the wool winds itself up as you walk. The ball grows: an apple, a pumpkin, then as high as your chin. Halfway down it is too big to carry, and it rolls along in front of you like a proud dog. Lamps hang all the way down.

> **Pip:** It is getting bigger, and I think it likes us. Should we give it a name?
> **You:** "Woolly." / "Steve." / "No."
> **Pip** *(Woolly)*: Woolly! It has your eyes, or it will, when we find some buttons.
> **Pip** *(Steve)*: He looks like a Steve. He has the shoulders for it.
> **Pip** *(no)*: You are right. We would only get fond of it.

- **Hint 1:** "Walk down the steps. The ball knows the way."
- **Hint 2:** "Keep going down, next to the wall." The thread glows ahead.

### 6. Three tangles

- **Kind:** `use` · **Icon:** `newt_tangled` · **Where:** (160, 30), (175, 20) and (165, 44)
- **Objective:** Untangle 3 newts from the wool.
- **What happens:** three mire newts found the wool long before you. They have made themselves a jumper, a hat, and something with nine sleeves. Hold the key and turn round them: the wool comes off, and the newt spins like a top, says "wheee", and
  sits down. Now and then one goes round again for fun.

> **Pip:** That is not a crime. That is knitwear.

- **Hint 1:** "Hold the key and walk round the newt."
- **Hint 2:** "That one! Round and round." The newt turns by itself while you hold the key.

### 7. The woolly hole

- **Kind:** `find` · **Icon:** `hole_woolly` · **Where:** (167.5, 56.5)
- **Objective:** Look in the hole at the thread's end.
- **What happens:** a round hole in the rock, as high as a barn door. It is lined with wool from top to bottom, and swept. There are no blankets in it. There is a very large dent in the wool, where somebody lay down and curled up small. Next to it, eleven
  crumpled letters stand in a tidy row.

> **Pip:** It is a nest! Or a very big sock.
> **Pip:** Whoever it was, they slept here first. They were working up to something.

- **Hint 1:** "The ball has stopped. What is it looking at?"
- **Hint 2:** "The big round hole in the wall. Press the key." The wool glows.

### 8. Dear Giants

- **Kind:** `order` · **Icon:** `letters_eleven` · **Where:** the hole
- **Objective:** Open the letters, one by one.
- **What happens:** five of them can be read, and each has a picture. In the first, something very large hides behind a very small rock. In each one it comes out a little further. In the last, it is holding out one claw, and has crossed it out.

> **Pip:** "Dear Giants. You do not know me."
> **Pip:** "Dear Giants. Sorry to bother you at this time of night."
> **Pip:** "Dear Giants. It is not for me, it is for" and then a big smudge.
> **Pip:** "Dear Giants. Is it all right if I."
> **Pip:** That is where it stops.
> **Pip:** "Dear Giants. Never mind."
> **Pip:** And then a D.

**Tell me more**
> **Pip:** The other six are only "Dear Giants". It was very good at that bit.

- **Hint 1:** "Start with the letter at this end."
- **Hint 2:** "That one next!" The next letter unfolds a corner.

### 9. The thief

- **Kind:** `choose` · **Icon:** `question_kind` · **Where:** the hole
- **Objective:** Tell Pip what you think.

> **Pip:** I have a theory, but it is mostly about geese. What do you think?
> **You:** "It was too shy to ask." / "It was cold." / "It was the dragon!"
> **Pip** *(too shy)*: All it had to do was knock! I suppose that is the hard bit.
> **Pip** *(cold)*: It says it was not for itself. So who was cold?
> **Pip** *(the dragon)*: A dragon, with letters and a duster? Dragons do not dust!
> **Pip:** It says D, so it could be Doris. I will write down Doris.

- **Hint 1:** "There is no wrong answer. Doris is wrong, but that was me."
- **Hint 2:** "Say it was shy! Click the first one." The first answer glows.

### 10. The report

- **Kind:** `talk` · **Icon:** `cape_blanket` · **Where:** the Quartermaster
- **Objective:** Tell the Quartermaster what you found.

> **The Quartermaster:** So they were not stolen. They were borrowed, by somebody very bad at asking.
> **The Quartermaster:** That is a different page altogether. I shall need the green pen.
> **You:** "Are you cross?" / "Here is your wool."
> **The Quartermaster** *(cross)*: I was, a bit. Then I counted how many of us have doors, and never said "come in".
> **The Quartermaster** *(your wool)*: That is one blanket's worth. I had better make it into something.
> **The Quartermaster:** There, a cape. Blankets: one, and it is on you.

- **Hint 1:** "He is by his boxes, sharpening a green pencil."
- **Hint 2:** "Up the steps to the yard, then press the key." The marker is on the brazier.

### 11. Warm enough

- **Kind:** `scene` · **Icon:** `old_keeper` · **Where:** the Hall at supper
- **Objective:** Show the Old Keeper your cape.
- **What happens:** the Quartermaster's scene is a short one. The Old Keeper looks at the cape for a long time, and does up its top button.

> **The Old Keeper:** Was it warm enough?
> **Pip:** He means the soup.

- **Hint 1:** "He would like to see it. Give it a twirl."
- **Hint 2:** The scene plays by itself.

## Rewards

- **Blanket cape**, a look for the wardrobe: red wool, one big button, and a label that says "One of forty".
- **Memory, "Dear Giants":** *It tried eleven times to ask. It never sent one letter.*
- **Memory, "Not for Me":** *The blankets were for somebody else. A smudge hides who.*

## For a party

Friends share one ball of wool, and it grows faster. Each untangles a newt. Everyone opens the letters together, and each gives their own answer in step 9. Each friend's cape has a different button.

## Notes for the builder

- **No fight in this quest.** The thing that is chased here is a thought.
- This is where a clever ten-year-old says "it is the dragon". One answer lets them, and Pip is wrong about it, as always. Nothing here says "egg".
- Any child who has never dared to ask for something should find a friend in this hole. Nobody laughs at the letters.
- The Quartermaster's line in step 10, about a door, is the grown-up's turn. Leave a second after it.
- The other bubbles of the letters are read out by Pip, in Pip's voice. Pip does not do a dragon voice: Pip does not know it is one.
