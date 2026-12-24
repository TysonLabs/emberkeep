# 7. Slightly Overdue

| | |
|---|---|
| Id | `slightly_overdue` |
| Chapter, giver | The Household Wakes, the Librarian |
| Needs | Quest 6, keeper level 4 |
| Place | The Library Ward (levels 4 to 7), the Reading Nook, the Locked Stacks |
| Time | 25 minutes |
| Main activity | Catching runaway books, and shelving them by picture |
| Gives | **Frost Staff**, 2 Memories |

**The idea.** A book is three hundred years late, and the fine is one mountain.

**The turn.** One borrower in the whole history of the library brought a book back on time.

**The clue.** A book on keeping eggs warm, borrowed by "D.", returned very slightly burnt.

## Places

| Name | Where | Checked |
|---|---|---|
| The Gardener's Key | On its pale stone by the herbalist's house, (-140, 130) | In the plan (`secrets.keys`); a test walks to it |
| The Librarian's cold brazier | (-140, -98), between the Garden Ward and the Library Ward | Walked. 20 blocks outside both wards |
| The runaway books | The Library Ward, near (-130, -140), (-112, -156) and (-138, -124) | Walked |
| The Reading Nook | Its cracked wall is seen from (-152, -100) | Walked. A push door |
| The shelves | Props behind the brazier, (-150, -98) | Open ground |
| The Locked Stacks | Bars with a gold lock, seen from (-115, -172) | Walked. Opens with the Gardener's Key |

## Props

*Weeding for Beginners*, on the cold brazier; five flapping books with a picture on the spine (**ship, pie, moon, frog, crown**); one book as big as a door, asleep in the Reading Nook, with a **cat** on its spine; six
shelf places with the same six pictures; the glowing book in the Locked Stacks; a date stamp.

## Steps

### 1. The gold key

- **Kind:** `find` · **Icon:** `key_gold` · **Where:** (-140, 130)
- **Objective:** Take the gold key by the herb house.
- **What happens:** the Gardener left it there. A keeper who carries it already skips this step.

> **Pip:** The Gardener says that key is not for the garden. It is for the library, which also has a lot of leaves.
> **Pip:** Every giant keeps the key to somebody else's door. That way, nobody can talk themselves into pudding.

- **Hint 1:** "Something gold is shining, over on the west side."
- **Hint 2:** "It is on the pale stone. Press the key to take the key!" The stone glows.

### 2. The cold brazier

- **Kind:** `use` · **Icon:** `brazier_cold` · **Where:** the Librarian's brazier
- **Objective:** Light the cold brazier near the library.
- **What happens:** there is a book on it, *Weeding for Beginners*. It hops off in time. The light climbs, and a very tall giant unfolds with a stack of books that nearly reaches the clouds.

- **Hint 1:** "Go through the garden and keep going north."
- **Hint 2:** "Put the ember in the bowl. Press the key!" The rim shines.

### 3. The fine

- **Kind:** `talk` · **Icon:** `librarian` · **Where:** the brazier
- **Objective:** Give the book to the Librarian.

> **The Librarian:** This book is three hundred years late. The fine is one mountain.
> **You:** "I do not have a mountain." / "Which mountain?"
> **The Librarian** *(do not have)*: We will take it in small stones. Sit down.
> **The Librarian** *(which mountain)*: Any mountain. We are not fussy, only strict.
> **The Librarian:** I keep the library freezing, so the books do not get ideas. Some of them have got ideas.

Behind the Librarian, a book opens itself, flaps twice, and flies off.

**Tell me more**
> **The Librarian:** You are filed under K, for keeper. Your spark is filed under Fire Risk.
> **Pip:** Finally, some respect.

- **Hint 1:** "The tall one. Mind the books."
- **Hint 2:** "Walk up and press the key to give the book back." The Librarian holds out a hand.

### 4. The runaways

- **Kind:** `chase` · **Icon:** `book_flying` · **Where:** the Library Ward
- **Objective:** Catch 5 flying books.
- **What happens:** each book flies in its own way. The ship book goes furthest. The pie book is slow and heavy. The moon book only comes down when you look away. The frog book hops. The crown book waits to be
  asked, so just walk up to it. Creatures of the ward are about, and any weapon will do.

After the second book:

> **Pip:** It says one of them is a love story. Nobody can catch that one.

- **Hint 1:** "Run under it and press the key when it dips."
- **Hint 2:** "That one is tired. Look, it is walking." The nearest book lands and waits.

### 5. The sleeper

- **Kind:** `find` · **Icon:** `book_asleep` · **Where:** the Reading Nook
- **Objective:** Find the big book behind the cracked wall.
- **What happens:** push the cracked wall. A book as big as a door lies on the cushions next to the cat, snoring through its pages. Pick it up, and it does not wake.

> **Pip:** It fell asleep reading itself.

- **Hint 1:** "I can hear snoring. It is coming out of that wall."
- **Hint 2:** "Push the cracked stones, then pick up the book." The cracks glow.

### 6. The right shelves

- **Kind:** `match` · **Icon:** `book_shelf` · **Where:** the shelves
- **Objective:** Put each book by its own picture.
- **What happens:** six books, six places. The spine has a ship, and so has the shelf. In the wrong place a book shuffles its pages and falls off on purpose.

> **The Librarian:** Look at the back of the book. It will tell you where it lives.
> **The Librarian** *(wrong shelf)*: Interesting. A frog, under Soup.
> **The Librarian** *(all right)*: Every book is home. I may need to be alone for a moment.

- **Hint 1:** "Ship goes with ship. Frog goes with frog."
- **Hint 2:** "That one lives there!" Pip sits on the right place, and it glows.

### 7. The Locked Stacks

- **Kind:** `use` · **Icon:** `lock_gold` · **Where:** the Locked Stacks
- **Objective:** Open the gold lock with your key.

> **The Librarian:** Those are the books I do not lend. They are perfectly safe, they are just rude.

- **Hint 1:** "The iron bars in the big round tower. That is our lock!"
- **Hint 2:** "Stand at the bars and press the key." The lock glows. If the bars are already open, this step is done.

### 8. The book that glows

- **Kind:** `find` · **Icon:** `book_glowing` · **Where:** inside the Locked Stacks
- **Objective:** Look at the book that glows.
- **What happens:** one book stands out from the shelf and glows, as it does today. On its cover is a very large egg in a very small scarf. The corner is black. Open it: a library card, with one name on it. Next
  to the name is a claw print, pressed very lightly, like somebody trying not to make a mark.

> **Pip:** "Keeping Eggs Warm, a book for the worried." It has been read a lot.
> **Pip:** Borrowed by "D." Who is D?
> **Pip:** I do not know a D. I know a B, and it stung.

- **Hint 1:** "One of these books is shining at us."
- **Hint 2:** "Press the key at the shining book." It wobbles on its shelf.

### 9. On time

- **Kind:** `talk` · **Icon:** `librarian` · **Where:** the brazier
- **Objective:** Show the book to the Librarian.

> **The Librarian:** Ah, D. Returned very slightly burnt, and exactly on time.
> **You:** "Who is D?" / "On time? Really?"
> **The Librarian** *(who is D)*: I only saw a shadow at the window. It filled all the windows.
> **The Librarian** *(on time)*: The only one, ever. I nearly wrote to the family.
> **The Librarian:** The fire burned low that night. I took a lamp, and asked somebody to keep a light on.
> **The Librarian:** Take my reading staff. You have paid one small stone of your mountain.

**Tell me more**
> **Pip:** Do you have a book about otters?
> **The Librarian:** It is out. It has been out since you started asking.

- **Hint 1:** "The tall one will want to see that burnt corner."
- **Hint 2:** "Walk back to the tall one and press the key." The marker stands on the brazier.

### 10. A seat is taken

- **Kind:** `scene` · **Icon:** `seat_taken` · **Where:** the Hall at supper
- **Objective:** See who comes to the table.
- **What happens:** the Librarian sits down without a sound, takes out a small sign that says "Shh" (a finger on lips, no letters), and stands it by the bread.

> **The Old Keeper:** You may talk in here.
> **Pip:** He means shh.

- **Hint 1:** "Watch the doors. Quietly."
- **Hint 2:** The scene plays by itself.

## Rewards

- **Frost Staff**, unlocked for good, with a first one at half your level (at least 1).
- **Memory, "Exactly on Time":** *Somebody called D. borrowed a book about eggs, and brought it back.*
- **Memory, "The Shadow at the Window":** *It was large enough to fill every window. It did not tap on one.*
- The Librarian has a seat in the Great Hall.
- The Librarian's Key is now marked on the map: it opens the Smith's door.

## For a party

Books count for everyone near. In step 6 each friend can carry one. The book in step 8 opens for each friend, so nobody has to read over a shoulder.

## Notes for the builder

- Steps 1 and 7 use the real key and the real lock of today. They must accept a key or an open door that the keeper had before the quest.
- The claw print is the first careful scratch. Quest 22 comes back to it.
- The books are never on fire and never harmed. "Slightly burnt" is one brown corner.
