# 3. Do Not Burn the Soup

| | |
|---|---|
| Id | `burn_the_soup` |
| Chapter, giver | Pip's Lessons, Pip |
| Needs | Nothing |
| Place | The lesson ground (a scene) |
| Time | 3 minutes |
| Teaches | Lantern Bolt, Burning Ground, choosing where fire goes |
| Gives | **Fire Staff**, 1 Memory |

**The idea.** Light the fires under the pots. There is one rule on the recipe: do not burn the soup.

**The turn.** The soup burns whatever you do. Pip calls it "smoky". Everybody eats it anyway.

## Props

The staff on a rack; three small pots over cold wood; one bucket as big as a cart, over a wide ring of cold wood; a recipe card on a post, with pictures; three mire newts with towels; spoons.

## Steps

### 1. Pick up the staff

- **Kind:** `use` · **Icon:** `fire_staff` · **Where:** the rack, (0, -5)
- **Objective:** Take the Fire Staff.

> **Pip:** Today we cook! I have a recipe and no hands.
> **Pip:** It says, "Do not burn the soup." How hard can it be?

**Tell me more**
> **Pip:** It is the Cook's own recipe. It feeds one giant, or a town with good manners.

- **Hint 1:** "The staff has a crystal on top. It is right there."
- **Hint 2:** "Walk to the rack and press the key." The rack glows.

### 2. Light the small pots

- **Kind:** `use` · **Icon:** `pot_small` · **Where:** (-6, 3), (0, 5), (6, 3)
- **Objective:** Shoot fire under 3 small pots.
- **What happens:** a Lantern Bolt lights the wood. Each pot starts to bubble and hum a note. Three pots make a chord.

> **Pip:** Aim low. Under the pot, not at the pot, and not at me.

- **Hint 1:** "Look at the wood under a pot, then click."
- **Hint 2:** "Put the mark on the glowing wood and click." One stack of wood at a time glows.

### 3. The newts' bath

- **Kind:** `protect` · **Icon:** `newt_towel` · **Where:** the pots
- **Objective:** Keep 3 newts out of the soup.
- **What happens:** three mire newts arrive with towels. They think it is a bath. A Lantern Bolt near a newt makes it hop back and put its towel on again. Each needs two. If one gets in, it sits, says
  "aah", and gets out. That counts too, and the soup is now newt soup.

> **Pip:** It is not a bath, it is lunch! Put that towel down!
> **Pip:** They have gone to find a real bath. They left one towel, and a very bad review.

- **Hint 1:** "Shoot at the ground in front of a newt."
- **Hint 2:** "Look at the newt with the glow and click." The newts stand still to test the water with a toe.

### 4. The big one

- **Kind:** `use` · **Icon:** `burning_ground` · **Where:** the big bucket, (0, 9)
- **Objective:** Put fire under the giant bucket.
- **What happens:** the key cap **1** shows. A Burning Ground placed on the ring lights all of it at once.

> **Pip:** This one needs a lot of fire, and I am busy being in charge. Press one, and pick a spot.
> **Pip:** It should be a saucepan. Somebody borrowed the big one and never brought it back.
> **Pip:** Did you hear a bloop? I am sure that is a good bloop.

- **Hint 1:** "Press one, look at the ring of wood, then click."
- **Hint 2:** "Put the gold circle under the bucket and click." The circle snaps to the ring.

### 5. Taste it

- **Kind:** `choose` · **Icon:** `spoon_soup` · **Where:** the big bucket
- **Objective:** Taste the soup.
- **What happens:** the bucket goes *bloop*. The soup turns black. One smoke ring comes up in the shape of a sad spoon. Then everyone gets a spoon, the newts too.

> **Pip:** It is not burnt. It is smoky.
> **You:** "It is crunchy." / "It is very smoky." / "May I have more?"
> **Pip** *(crunchy)*: That is the soup telling you it is finished.
> **Pip** *(very smoky)*: Thank you. I put a lot of myself into it.
> **Pip** *(more)*: You are the best liar I have ever met. Here is a big bowl.
> **Pip:** The recipe only had one rule. We broke it, and nobody minded.

- **Hint 1:** "Be brave! It is only soup."
- **Hint 2:** "Walk to the bucket and press the key. Any answer is kind." The spoon glows.

## Rewards

- **Fire Staff**, unlocked for good, with a first one at half your level (at least 1).
- **Memory, "The Missing Saucepan":** *Somebody borrowed the biggest saucepan in the Keep. It was not for soup.*

## For a party

Each friend lights at least one fire. Any friend may turn back a newt. Everybody tastes, and each sees their own answers.

## Notes for the builder

- The soup burns at the same moment however fast the keeper is. It is never the keeper's fault, and Pip says so.
- The missing saucepan is the first planting of the Smith's clue in quest 8. The recipe is the Cook's from quest 13, who keeps five minutes from being finished.

## As built

`data/quests/burn_the_soup.json` (#467). Where it differs from the steps above, this is what the game does.

| Step | Kind | Objective | Icon |
|---|---|---|---|
| `take_staff` | `use` | Take the Fire Staff. | `fire_staff` |
| `pots` | `use` | Shoot fire under 3 small pots. | `pot_small` |
| `newts` | `defeat` | Keep 3 newts out of the soup. | `newt_towel` |
| `big_fire` | `use` | Put fire under the giant bucket. | `burning_ground` |
| `taste` | `use` | Taste the soup. | `spoon_soup` |
| `tell_pip` | `choose` | Tell Pip how it was. | `pip` |

- The newts of step 3 are Bath Newts that are calmed by fire, as in any fight. They do not get into the pot.
- Step 5 is two: take the spoon, then tell Pip how it was.
