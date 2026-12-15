package client

import "testing"

func TestTheLineThatSaysAGameIsIn(t *testing.T) {
	line := JoinedLine("192.168.1.20:27400")
	if line != "emberkeep: joined 192.168.1.20:27400; the world is coming" {
		t.Errorf("the line is %q", line) // the game of version 0.1.0 prints this, and a launcher reads it
	}
	if !SaysJoined(line) {
		t.Error("the line is not read as joined")
	}
	for _, other := range []string{"", "emberkeep: the server said: the password is wrong", "joined", "emberkeep: could not reach the server at joined"} {
		if SaysJoined(other) {
			t.Errorf("%q is read as joined", other)
		}
	}
}
