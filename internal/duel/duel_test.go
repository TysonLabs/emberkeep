package duel

import (
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
)

func TestTheFileIsStrict(t *testing.T) {
	Built()
	b, err := data.Duel.ReadFile(File)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ old, new, says string }{
		{`"round_s": 90`, `"round_s": 0`, "round_s 0"},
		{`"share": 0.55`, `"share": 0`, "slow.share 0"},
		{`"most_s": 1.2`, `"most_s": 9`, "slow.most_s 9"},
		{`"rest_s": 3`, `"rest_s": 0`, "slow.rest_s 0"},
		{`"harm_share"`, `"harm_shares"`, "harm_share"},
	} {
		if strings.Count(string(b), c.old) != 1 {
			t.Fatalf("%s is not once in the file", c.old)
		}
		if _, err := Read(File, []byte(strings.Replace(string(b), c.old, c.new, 1))); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: got %v, want %q", c.new, err, c.says)
		}
	}
}
