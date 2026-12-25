package main

import "testing"

func TestEveryAvatarHasItsPictureAndIsKept(t *testing.T) {
	for _, id := range avatars {
		if id == justName {
			continue
		}
		if _, err := readArt("keepers/" + id + ".png"); err != nil {
			t.Errorf("%s: %v", id, err)
		}
	}
	u := readyUI(t, false)
	if avatarOf(u.avatar) != avatars[0] {
		t.Errorf("a new player starts with %q", u.avatar)
	}
	u.firstRun = false
	// A picture chosen on the name card is kept with SAVE, not with CANCEL.
	u.openName()
	u.nameOpened = false
	u.cardAvatar = justName
	u.nameAction(true, false)
	if avatarOf(u.avatar) != avatars[0] {
		t.Errorf("CANCEL kept the picture %q", u.avatar)
	}
	u.openName()
	u.nameOpened = false
	u.cardAvatar = "ironbound"
	u.nameAction(false, true)
	if again := newUI(u.f, u.dir); again.avatar != "ironbound" {
		t.Errorf("after SAVE the next start has %q", again.avatar)
	}
	if avatarOf("a-later-launchers") != avatars[0] {
		t.Error("a picture this launcher does not have is not replaced")
	}
}
