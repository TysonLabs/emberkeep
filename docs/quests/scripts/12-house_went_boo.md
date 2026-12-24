# 12. The House That Went Boo

| | |
|---|---|
| Id | `house_went_boo` |
| Chapter, giver | Odd Jobs, a very nervous ghost |
| Needs | Quest 5, or "I know all this!" |
| Place | The lamplighter's house in the Hearthyard (levels 1 to 3), inside as a scene |
| Time | 25 minutes |
| Main activity | A small haunted house, with doors that play tricks |
| Gives | **Twin Daggers**, **Borrowed Boo**, 1 Memory |

**The idea.** A house in the yard bangs and moans at night. A ghost lives there. The ghost is terrified, because the house is haunted.

**The turn.** It is haunted by a burglar, who got locked in long ago and has been too embarrassed to say so. Each has been scaring the other ever since.

**The tie to the story.** The burglar came for blankets. Somebody very large and very tidy had already been.

**Spooky in shape, never frightening.** Every shadow turns out to be something soft. Nothing jumps at the keeper. Nothing is louder than a biscuit tin. Each room is lit, and Pip is always in view.

## Places

| Name | Where | Checked |
|---|---|---|
| The lamplighter's house | Its door is on the north side, (-81, 168), height 0 | Walked, and it can be entered: (-81, 180) |
| The inside | A scene of its own, much larger than the house. "It is bigger inside. That is what makes it haunted." | New |

The house in the yard is not changed. The lamplighter lives there and works at night (`internal/detail/dress/life_window.go`), so he has never noticed a thing.

## Props

Five portraits whose eyes move; a stair that goes the wrong way; a bookcase with one book sticking out; three levers with a door carved on each; a lampshade; a wardrobe; a kitchen table for three; a teapot; a jar marked with
coins, almost full.

## Steps

### 1. The noisy house

- **Kind:** `go` · **Icon:** `house_wobbly` · **Where:** (-81, 168)
- **Objective:** Go to the house that goes bump.
- **What happens:** the house goes *bump*, then *creak*, then a small voice says "boo?", as if asking.

> **Pip:** The lamplighter lives here. He works nights, so he thinks it is a quiet house.

- **Hint 1:** "Near the big gate, on the west side. Listen for the bump."
- **Hint 2:** "That one! The house that is wobbling." The marker stands on its door.

### 2. The front door

- **Kind:** `use` · **Icon:** `door_knock` · **Where:** the front door
- **Objective:** Knock on the door.
- **What happens:** knock, and it opens by itself, very slowly, with a long creak. The creak is the mat, which is a cat. The cat leaves.

> **Pip:** Doors that open by themselves are either haunted or helpful.
> **You:** "I am a bit scared." / "I am not scared at all."
> **Pip** *(a bit scared)*: Me too! Stand close, and we can be brave in turns.
> **Pip** *(not scared)*: Good. You go first, and I will be brave from behind.

- **Hint 1:** "Be polite. Knock first."
- **Hint 2:** "Press the key at the door." The knocker shines.

### 3. The pictures

- **Kind:** `follow` · **Icon:** `portrait_eyes` · **Where:** the hall of pictures
- **Objective:** Go where the pictures are looking.
- **What happens:** three doors and five portraits. All ten eyes turn to look at one door. Go through it, and you are in the same hall again, but the eyes look at another door. Three times. A wrong door leads back to the hall, and a
  portrait sighs.

> **Pip:** They are staring at me. Is it my hair?

- **Hint 1:** "Look at their eyes. Where do the eyes go?"
- **Hint 2:** "All of them look at that door! Try it." The right door glows.

### 4. The wrong stair

- **Kind:** `go` · **Icon:** `stair_wrong` · **Where:** the crooked stair
- **Objective:** Walk down the stairs to go up.
- **What happens:** climb the stair, and you come out in the cellar. Go down it, and you come out in the attic. The cellar has one tin of biscuits, for anyone who tries it the wrong way first.

> **Pip:** That stair is upside down. Or we are, and nobody has liked to say.

- **Hint 1:** "It goes the wrong way. So should we."
- **Hint 2:** "Down the stairs! Down is up." Embers lead down.

### 5. The bookcase

- **Kind:** `use` · **Icon:** `book_sticks_out` · **Where:** the landing
- **Objective:** Pull the book that sticks out.
- **What happens:** the bookcase swings open. The book is called *Not a Door*.

> **Pip:** It is always a book. Nobody ever hides a door behind a turnip.

- **Hint 1:** "One of those books is not standing in line."
- **Hint 2:** "That one! Give it a tug." The book glows.

### 6. The three doors

- **Kind:** `order` · **Icon:** `lever_door` · **Where:** a round room
- **Objective:** Open all 3 doors with the levers.
- **What happens:** three levers, three doors: a **round** one, a **square** one and a **pointed** one. Each lever opens the door carved on it, and one pulled out of turn shuts the door beside it, the one opened last. Going round the room to the right opens them all. After any two wrong
  tries, one door gets tired and stays open.

> **Pip:** Open one, and another one shuts. This house was built by a cat.

- **Hint 1:** "Look at the little door on each lever."
- **Hint 2:** "Start here, then go round this way." Pip sits on the right lever each time.

### 7. Boo

- **Kind:** `talk` · **Icon:** `ghost_small` · **Where:** the attic, under a lampshade
- **Objective:** Look under the shaky lamp.
- **What happens:** the lampshade shakes. Under it is the smallest ghost in the world, holding a saucepan lid as a shield.

> **The Ghost:** Oh no, oh no! Are you here to haunt me?
> **You:** "No, I am a keeper." / "You are a ghost!"
> **The Ghost** *(a keeper)*: Then you must help! This house is haunted!
> **The Ghost** *(a ghost)*: Where? Oh, me, yes, but there is a real one downstairs.
> **The Ghost:** It walks about at night, on tiptoe. It bumps into things, and then it says sorry!

**Tell me more**
> **The Ghost:** I say boo so that it knows I am here. It says "bless you".

- **Hint 1:** "That lampshade is shivering."
- **Hint 2:** "Press the key at the lampshade. Gently." The lampshade squeaks.

### 8. The other one

- **Kind:** `find` · **Icon:** `wardrobe` · **Where:** a bedroom on the floor below
- **Objective:** Look inside the wardrobe.
- **What happens:** inside, between two coats, is a person in a striped jumper and a small mask, holding a coat hanger in front of his face as if that helped.

> **The Polite Burglar:** Good evening. I am a coat.
> **You:** "You are a burglar!" / "Hello, coat."
> **The Polite Burglar** *(a burglar)*: I was. I broke in, and then somebody locked the door.
> **The Polite Burglar** *(hello, coat)*: You are very kind. I am a burglar, and I am stuck.
> **The Polite Burglar:** That was years ago, and I have not liked to mention it. I leave rent in the jar.
> **The Polite Burglar:** But I must warn you, this house is haunted. It says "boo", in a tiny, awful voice!

**Tell me more**
> **The Polite Burglar:** I only came for a blanket, and there were none left. Somebody large had been before me, and tidied up.

- **Hint 1:** "Somebody just sneezed in the wardrobe."
- **Hint 2:** "Open the big cupboard with the mirror." The wardrobe door rattles.

### 9. Meet in the kitchen

- **Kind:** `follow` · **Icon:** `two_shy` · **Where:** from the attic to the kitchen
- **Objective:** Lead them both to the kitchen.
- **What happens:** the ghost holds one of your sleeves, and the burglar the other. Neither looks up, so neither sees the other. Lights come on as you go. In the kitchen they both look up.

> **The Ghost:** AAAH!
> **The Polite Burglar:** AAAAH! Oh, I do beg your pardon.
> **The Ghost:** Are you the one who does the washing-up?
> **The Polite Burglar:** Are you the one who folds my socks?

- **Hint 1:** "Walk slowly, so that they can keep up."
- **Hint 2:** "The kitchen is that way. Follow the smell of toast." Embers show the way.

### 10. Tea for three

- **Kind:** `choose` · **Icon:** `teapot` · **Where:** the kitchen table
- **Objective:** Help them make friends.

> **Pip:** They are both looking at you. Say something kind, or at least something about biscuits.
> **You:** "You could share the house." / "Nobody here is scary." / "Who wants tea?"
> **The Ghost** *(share)*: Could we? I could do the nights, and you could do the shopping!
> **The Ghost** *(nobody scary)*: I am a little bit scary. On Thursdays.
> **The Ghost** *(tea)*: Yes, please! It goes straight through me, but I like the cup.
> **The Polite Burglar:** I should like to stop burgling. I was never any good, I kept leaving things.

The front door opens. The lamplighter comes home, hangs up his hat, sees nothing and yawns.

> **The Lamplighter:** Ah. Lovely quiet house, this.

- **Hint 1:** "Say something kind. They are both shy."
- **Hint 2:** "Tell them to share the house! Click the first one." The first answer glows.

### 11. Two presents

- **Kind:** `talk` · **Icon:** `twin_daggers` · **Where:** the kitchen
- **Objective:** Talk to the ghost and the burglar.

> **The Polite Burglar:** Take my little dagger. It is mostly for opening doors, and I have a key now.
> **The Ghost:** And take mine. It is shy, so be nice to it.
> **The Ghost:** You can borrow my boo, too. It is not very good, but it is my only one.

- **Hint 1:** "They have something for you."
- **Hint 2:** "Walk to the table and press the key." Two small parcels shine.

## Rewards

- **Twin Daggers**, unlocked for good, with a first pair at half your level (at least 1).
- **Borrowed Boo** (keepsake): an emote. A small, unconvincing ghost.
- **Memory, "Both of Them Were Shy":** *Two people were scared of each other for years. They only had to say hello.*
- At night the house in the yard has two small shadows at one window, for this keeper.

## For a party

Friends walk through together. In step 3 all of them look, and any of them may choose the door. In step 9 one friend can lead the ghost and one the burglar, and they arrive by two doors at the same time.

## Notes for the builder

- The Memory says the epic's theme again, in a joke. Do not connect it to the dragon.
- The ghost's voice must be made again, because it is too like Pip's ([Spoken lines](../../speech.md), "Known limits").
- "AAAH!" is small and funny. It must not be the loudest sound of the quest. The kettle is.
- It plays at any hour. Its windows show evening always.
