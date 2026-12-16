package main

import "testing"

func threeWorlds(t *testing.T) *ui {
	t.Helper()
	u := readyUI(t, false)
	u.worlds = []world{{ID: firstWorld, Name: "Willow Meadow"}, {ID: "w1", Name: "Stonehaven"}, {ID: "w2", Name: "The Deep Delve"}}
	u.world = firstWorld
	u.show(atWorlds)
	return u
}

func TestTheCardsKeepTheirSize(t *testing.T) {
	for w, want := range map[float32]int{976: 4, 1100: 4, 744: 3, 400: 2, 480: 2} {
		if got := worldColumns(w); got != want {
			t.Errorf("worldColumns(%v) = %d, want %d", w, got, want)
		}
	}
	for _, c := range []struct{ sel, fits, cards, want int }{{0, 4, 7, 0}, {3, 4, 7, 1}, {5, 4, 7, 3}, {6, 4, 7, 3}, {1, 4, 3, 0}} {
		if got := listStart(c.sel, c.fits, c.cards); got != c.want {
			t.Errorf("listStart(%d, %d, %d) = %d, want %d", c.sel, c.fits, c.cards, got, c.want)
		}
	}
}

func TestEveryCardCanBeReachedWithThePointer(t *testing.T) {
	const cards = 7
	for fits := 3; fits <= cards; fits++ { // the supported 1024x600 window shows at least three
		selected := 0
		for selected < cards-1 {
			first := listStart(selected, fits, cards)
			next := min(first+fits, cards) - 1 // press the rightmost visible card
			if next <= selected {
				t.Fatalf("%d fit: pointer got stuck at card %d in window %d–%d", fits, selected, first, next)
			}
			selected = next
		}
		for selected > 0 {
			first := listStart(selected, fits, cards)
			if first >= selected {
				t.Fatalf("%d fit: pointer got stuck at card %d in window beginning %d", fits, selected, first)
			}
			selected = first // press the leftmost visible card
		}
	}
}

func TestTheArrowsChooseAWorld(t *testing.T) {
	u := threeWorlds(t)
	u.moveWorld(1)
	if u.world != "w1" || u.onNewWorld {
		t.Fatalf("Right chose %q", u.world)
	}
	u.moveWorld(1)
	u.moveWorld(1)
	if u.world != "w2" || !u.onNewWorld || u.worldFocus() != 3 {
		t.Fatalf("Right past the last world: chosen %q, on New world %v", u.world, u.onNewWorld)
	}
	u.moveWorld(1) // nothing past New world
	if u.worldFocus() != 3 {
		t.Error("the keys went past New world")
	}
	u.moveWorld(-1)
	if u.onNewWorld || u.world != "w2" {
		t.Error("Left from New world did not come back to the last world")
	}
	if again := newUI(u.f, u.dir); again.world != "w2" {
		t.Errorf("the world chosen with the keys was not kept: %q", again.world)
	}
	u.srv = &proc{}
	u.moveWorld(-1)
	if u.world != "w2" {
		t.Error("the keys chose another world while the server has this one open")
	}
	u.srv = nil
}

func TestTheWorldNameScreen(t *testing.T) {
	u := threeWorlds(t)
	u.renameWorld()
	if u.at != atWorldName || !u.renaming || u.worldCard.Text != "Willow Meadow" || len(u.fields()) != 0 {
		t.Fatalf("rename: screen %d, renaming %v, text %q", u.at, u.renaming, u.worldCard.Text)
	}
	u.escape()
	if u.at != atWorlds || u.named(firstWorld) != "Willow Meadow" {
		t.Fatalf("Esc on the name screen: screen %d, name %q", u.at, u.named(firstWorld))
	}
	u.newWorld()
	if u.renaming || u.worldCard.Text != "" {
		t.Fatal("a new world starts with a name")
	}
	u.worldCard.Text = "Ember Hollow"
	u.wname.text = u.worldCard.Text
	u.nameWorld()
	if u.at != atWorlds || u.named(u.world) != "Ember Hollow" || len(u.worlds) != 4 {
		t.Errorf("a new world: screen %d, chosen %q, %d worlds", u.at, u.named(u.world), len(u.worlds))
	}
}
