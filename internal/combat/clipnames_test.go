package combat

import (
	"strings"
	"testing"
)

// The message for an unknown clip names every clip a skill may play, those
// of the Fire Staff's own file and the Ember Censer's too (#478).
func TestTheClipMessageNamesEveryClip(t *testing.T) {
	t.Parallel()
	names := ", " + clipNames() + ","
	for _, clip := range []string{"cast", "bow-leap", "staff-ring", "staff-line", "staff-fireball", "staff-meteor",
		"censer-hug", "censer-spin", "censer-blow", "censer-set"} {
		if !strings.Contains(names, ", "+clip+",") {
			t.Errorf("the message does not name %q: %s", clip, clipNames())
		}
	}
}
