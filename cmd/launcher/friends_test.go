package main

import (
	"strings"
	"testing"
	"time"

	"github.com/TysonLabs/emberkeep/internal/client"
)

func TestTheKitFieldsKeepWhatIsTypedWhereItWasKept(t *testing.T) {
	u := readyUI(t, false)
	u.addr.text, u.joinPass.text, u.hostPass.text = "192.168.1.20", "pw", "hp"
	u.syncIn()
	if u.ff.addr.Text != "192.168.1.20" || u.ff.joinPass.Text != "pw" || u.ff.hostPass.Text != "hp" || !u.ff.joinPass.Secret || !u.ff.hostPass.Secret {
		t.Fatalf("in: %+v", u.ff)
	}
	if u.ff.addr.Max != addrMax || u.ff.joinPass.Max != passMax {
		t.Error("the kit fields hold more than the fields of before")
	}
	u.ff.addr.Text, u.ff.joinPass.Text, u.ff.hostPass.Text = "10.0.0.12", "", "new"
	u.syncOut()
	if u.addr.text != "10.0.0.12" || u.joinPass.text != "" || u.hostPass.text != "new" {
		t.Errorf("out: %q %q %q", u.addr.text, u.joinPass.text, u.hostPass.text)
	}
}

func TestJoinIsOnlyForAnAddressThatCanBeJoined(t *testing.T) {
	u := readyUI(t, false)
	s := u.f.status()
	for addr, want := range map[string]bool{"": false, "192.168.1.20": true, "192.168.1.20:27400": true} {
		u.addr.text = addr
		if got := u.canJoin(s); got != want {
			t.Errorf("%q: can join %v", addr, got)
		}
	}
	u.addr.text = "192.168.1.20"
	u.game = &proc{}
	if u.canJoin(s) {
		t.Error("a second game could be started")
	}
	u.game, u.name.text = nil, ""
	if u.canJoin(s) {
		t.Error("joined with no allowed name")
	}
}

func TestAGameIsKnownByItsName(t *testing.T) {
	u := readyUI(t, false)
	u.openGrown()
	u.addr.text, u.ff.name.Text = " 192.168.1.20 ", "Dad's game"
	u.keepGame()
	if u.ff.grown || len(u.recent) != 1 {
		t.Fatalf("after SAVE: open %v, games %v", u.ff.grown, u.recent)
	}
	now := time.Now()
	if g := u.familyGames(now)[0]; g.name != "Dad's game" || g.line != "Not joined yet" || g.addr != "192.168.1.20" {
		t.Errorf("the card is %+v", g)
	}
	// Joining it keeps the name, and so does a launcher started again.
	u.recent = addRecent(u.recent, "192.168.1.20", now)
	if err := u.save(); err != nil {
		t.Fatal(err)
	}
	again := newUI(u.f, u.dir)
	if g := again.familyGames(now)[0]; g.name != "Dad's game" || g.line != "Last joined "+ago(now.Unix(), now) {
		t.Errorf("after joining, the card is %+v", g)
	}
	// A second name for the same address is a new name, not a second game.
	if got := keepRecent(again.recent, "192.168.1.20", "Home"); len(got) != 1 || got[0].Name != "Home" || got[0].At == 0 {
		t.Errorf("renamed: %+v", got)
	}
}

func TestACardNeverShowsAnAddress(t *testing.T) {
	u := readyUI(t, false)
	u.recent = []recent{{Addr: "192.168.1.31:27400", At: 1}, {Addr: "family.example"}}
	for i, g := range u.familyGames(time.Now()) {
		if strings.Contains(g.name+g.line, u.recent[i].Addr) || g.name == "" {
			t.Errorf("the card says %q, %q", g.name, g.line)
		}
	}
}

func TestTheAddressAFamilyTypes(t *testing.T) {
	for addr, want := range map[string]string{
		"192.168.1.20:27400":   "192.168.1.20",
		"192.168.1.20:27401":   "192.168.1.20:27401",
		"[fe80::1]:27400":      "[fe80::1]:27400",
		"family.example:27400": "family.example:27400",
	} {
		got := shortAddress(addr)
		if got != want {
			t.Errorf("%s is shown as %s, want %s", addr, got, want)
		}
		was, err1 := client.Address(addr)
		now, err2 := client.Address(got)
		if err1 != nil || err2 != nil || was != now {
			t.Errorf("%s joins %s (%v), but %s joins %s (%v)", got, now, err2, addr, was, err1)
		}
	}
}

func TestEscClosesTheAddressFirst(t *testing.T) {
	u := readyUI(t, false)
	u.show(atJoin)
	u.openGrown()
	u.escape()
	if u.ff.grown || u.at != atJoin {
		t.Fatalf("Esc: open %v, screen %d", u.ff.grown, u.at)
	}
	u.escape()
	if u.at != atHome {
		t.Errorf("a second Esc went to screen %d", u.at)
	}
}

func TestTheStopQuestionIsPutAway(t *testing.T) {
	u := readyUI(t, false)
	u.srv = &proc{}
	u.show(atHosting)
	u.ff.stopAsk = true
	u.escape()
	if u.ff.stopAsk || u.at != atHosting || u.srv == nil {
		t.Fatalf("Esc on the question: asked %v, screen %d", u.ff.stopAsk, u.at)
	}
	u.ff.stopAsk = true
	u.goTo(spotWorlds)
	if u.ff.stopAsk || u.srv == nil {
		t.Error("going to another place left the question, or stopped the server")
	}
	u.srv = nil
}

func TestFriendsAndHostingAreWhereFriendsAre(t *testing.T) {
	for _, at := range []screen{atJoin, atHost, atHosting} {
		if spotOf(at) != spotFriends {
			t.Errorf("screen %d is not under Friends", at)
		}
	}
}
