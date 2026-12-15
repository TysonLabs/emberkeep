package identity

import (
	"crypto/ed25519"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestAPlayerProvesWhoTheyAre(t *testing.T) {
	ann, _ := New()
	bob, _ := New()
	if ann.Key() == bob.Key() || ann.Key() == [32]byte{} {
		t.Fatal("two new players have the same key, or none")
	}
	nonce, other := [32]byte{1, 2, 3}, [32]byte{1, 2, 4}
	sig := ann.Sign(nonce)
	if !Verify(ann.Key(), nonce, sig) {
		t.Fatal("her own signature was refused")
	}
	changed := sig
	changed[10] ^= 1
	if Verify(bob.Key(), nonce, sig) || Verify(ann.Key(), other, sig) || Verify(ann.Key(), nonce, changed) || Verify(ann.Key(), nonce, [64]byte{}) || Verify([32]byte{}, nonce, sig) {
		t.Error("a signature was taken that is not hers for this number")
	}
	// A signature of the bare number, with no context, is not one to join.
	bare := [64]byte{}
	copy(bare[:], ed25519Sign(ann, nonce[:]))
	if Verify(ann.Key(), nonce, bare) {
		t.Error("a signature made for something else was taken")
	}
}

func TestAPasswordIsProvedNotSent(t *testing.T) {
	n1, n2 := [32]byte{1}, [32]byte{2}
	s1, s2 := [32]byte{3}, [32]byte{4}
	if !SameProof(Proof("hearth", n1, s1), Proof("hearth", n1, s1)) {
		t.Fatal("the same password gave two proofs")
	}
	if SameProof(Proof("hearth", n1, s1), Proof("Hearth", n1, s1)) || SameProof(Proof("hearth", n1, s1), Proof("hearth", n2, s1)) || SameProof(Proof("hearth", n1, s1), Proof("hearth", n1, s2)) || SameProof(Proof("", n1, s1), Proof("x", n1, s1)) {
		t.Error("a proof was taken for another password, number or private exchange")
	}
	// The public halves cross the wire, but the proof needs the shared
	// secret, which a recorder cannot derive from them.
	a, _ := NewExchange()
	b, _ := NewExchange()
	aSecret, errA := a.Shared(b.Public())
	bSecret, errB := b.Shared(a.Public())
	if errA != nil || errB != nil || aSecret != bSecret || aSecret == ([32]byte{}) {
		t.Fatalf("the two sides did not make one secret: %v, %v", errA, errB)
	}
}

func TestTheKeyFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Emberkeep", "player.key")
	if _, err := Load(path); err == nil {
		t.Fatal("a file that is not there was read")
	}
	first, err := LoadOrCreate(path)
	if err != nil {
		t.Fatal(err)
	}
	again, err := LoadOrCreate(path)
	if err != nil || again.Key() != first.Key() {
		t.Fatalf("the second start is another player: %v", err)
	}
	if info, _ := os.Stat(path); runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Errorf("the key file can be read by others: %v", info.Mode().Perm())
	}
	// A signature by the loaded key is the first one's.
	if !Verify(first.Key(), [32]byte{9}, again.Sign([32]byte{9})) {
		t.Error("the loaded key does not sign as the first")
	}
	// A file that is not a key is an error, and is not written over.
	for _, bad := range []string{"", "hello", fileHead + "\n", fileHead + "\nnot base64!\n", fileHead + "\nc2hvcnQ=\n", "another head\n" + "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=\n"} {
		os.WriteFile(path, []byte(bad), 0o600)
		if _, err := LoadOrCreate(path); err == nil {
			t.Errorf("%q was read as a key", bad)
		}
		if now, _ := os.ReadFile(path); string(now) != bad {
			t.Errorf("a file that is not a key was written over: %q", bad)
		}
	}
	if p, err := DefaultPath(); err != nil || filepath.Base(p) != "player.key" {
		t.Errorf("the default path: %s, %v", p, err)
	}
}

func ed25519Sign(i *Identity, msg []byte) []byte { return ed25519.Sign(i.key, msg) }
