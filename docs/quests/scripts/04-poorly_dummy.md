# 4. The Dummy Is Not Feeling Well

| | |
|---|---|
| Id | `poorly_dummy` |
| Chapter, giver | Pip's Lessons, Pip |
| Needs | Nothing |
| Place | The lesson ground (a scene) |
| Time | 3 minutes |
| Teaches | Ring of Embers, Hearth-Mend, standing in a friend's ring |
| Gives | **Ember Censer**, 1 Memory |

**The idea.** The training dummy has had a hard life. Make it feel better.

**The turn.** It never complained, because nobody ever asked it.

## Props

The censer on a hook; the straw dummy in bed, with a thermometer, a bandage and a hot-water bottle; two more straw dummies on chairs in a waiting room, one reading a very old magazine; dust
puffs; a "Get Well Soon" card signed with one straw.

## Steps

### 1. Pick up the warm lantern

- **Kind:** `use` · **Icon:** `ember_censer` · **Where:** the hook, (0, -5)
- **Objective:** Take the Ember Censer.

> **Pip:** Shh. The dummy is not feeling well.
> **Pip:** It has been hit by everybody who ever learned to hit. It never said a word.
> **You:** "Poor dummy." / "Dummies cannot talk."
> **Pip** *(poor dummy)*: Exactly. You be the doctor, and I will be the one who says "hmm".
> **Pip** *(cannot talk)*: That is what makes it such a good patient.

- **Hint 1:** "The warm lantern on the hook. Mind the smoke."
- **Hint 2:** "Walk to the hook and press the key." The hook glows.

### 2. A warm ring

- **Kind:** `use` · **Icon:** `ring_of_embers` · **Where:** the bed, (0, 0)
- **Objective:** Put a warm ring round the dummy.
- **What happens:** the key cap **1** shows. A Ring of Embers over the bed. Blue plus signs rise. The dummy's straw stands up, and so does the dummy.

> **Pip:** I asked how much it hurts, from one to ten. It said four, but it always says four.

- **Hint 1:** "Press one, look at the bed, then click."
- **Hint 2:** "Put the blue circle on the bed and click." The circle snaps to the bed.

### 3. Aaah-choo

- **Kind:** `defeat` · **Icon:** `dust_puff` · **Where:** round the bed
- **Objective:** Blow away 4 dust puffs.
- **What happens:** the dummy sneezes four grey puffs with sleepy faces. A wave of embers (a click) sends each one tumbling over the wall. They do nothing but float and get up noses.

> **Pip:** That is three hundred years of dust, and some of it has names. Click, and send a warm wave.

- **Hint 1:** "Turn to a puff and click."
- **Hint 2:** "Look at the glowing puff and click." The puffs come closer.

### 4. The waiting room

- **Kind:** `use` · **Icon:** `dummies_two` · **Where:** two chairs, (6, 3) and (6, 6)
- **Objective:** Warm both dummies with one ring.
- **What happens:** the chairs are close together. A ring between them covers both. One puts down its magazine. The page is about this year's swords, from a very different year.

> **Pip:** Two more! They have been waiting since spring, and I do not know which spring.

- **Hint 1:** "Put the ring in the middle, between the chairs."
- **Hint 2:** "Put the blue circle on the glowing spot and click." The spot between the chairs glows. One dummy at a time counts as well.

### 5. You too

- **Kind:** `go` · **Icon:** `keeper_in_ring` · **Where:** any ring of your own
- **Objective:** Stand in your own warm ring.

> **Pip:** Now put one down for you, and stand in it. Doctors forget that part.
> **Pip:** Look, its arm fell off. That is how it laughs.

- **Hint 1:** "Press one, put the ring at your feet, and stay in."
- **Hint 2:** "Look at the ground by your boots and click." The ring stays longer. Standing in Pip's own warm patch counts.

### 6. Say something nice

- **Kind:** `choose` · **Icon:** `dummy_smile` · **Where:** the dummy
- **Objective:** Say something kind to the dummy.
- **What happens:** the dummy thinks. It lifts one thumb. The arm falls off. It puts it back on, and waves with it.

> **Pip:** Nobody ever says anything nice to it. You could be the first.
> **You:** "Thank you for helping us learn." / "I will be gentle." / "You look very well."
> **Pip** *(thank you)*: Nobody ever said that before! Look, it is standing up straight.
> **Pip** *(gentle)*: It says you need not be. It likes to be useful.
> **Pip** *(very well)*: It says you look well too. It has not seen you, but it means it.
> **Pip:** I went to get it a blanket. There is not one blanket in the whole Keep!

**Tell me more**
> **Pip:** Forty hooks, forty labels and no blankets. That is either a mystery, or washing day.

- **Hint 1:** "Anything kind will do."
- **Hint 2:** "Say thank you! Click the first one." The first answer glows.

## Rewards

- **Ember Censer**, unlocked for good, with a first one at half your level (at least 1).
- **Memory, "Forty Empty Hooks":** *Every blanket in the Keep has gone. Nobody has asked who was cold.*

## For a party

Each friend places one ring. In step 5 a friend's ring counts, so two keepers can warm each other. That is the lesson.

## Notes for the builder

- Mending is sky blue with a plus, always. The puffs are grey and cream, never orange.
- The dummy in the real training grounds is not changed. After this lesson it may wear the bandage, for this keeper only, if that is cheap.
- The forty hooks return in quest 21.

## As built

`data/quests/poorly_dummy.json` (#467). Where it differs from the steps above, this is what the game does.

| Step | Kind | Objective | Icon |
|---|---|---|---|
| `take_censer` | `use` | Take the Ember Censer. | `ember_censer` |
| `warm_ring` | `use` | Put a warm ring round the dummy. | `ring_of_embers` |
| `dust` | `use` | Blow away 4 dust puffs. | `dust_puff` |
| `waiting` | `use` | Warm both dummies with one ring. | `dummies_two` |
| `own_ring` | `use` | Put a warm ring at your feet. | `keeper_in_ring` |
| `say_kind` | `choose` | Say a kind word to the dummy. | `dummy_smile` |

- Step 5 puts a ring on a mat at the keeper's feet: standing in a ring cannot be counted. A friend's ring on the mat counts.
- The dummy's arm stays on. Pip says what the script has for it.
