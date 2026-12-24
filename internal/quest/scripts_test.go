package quest

import (
	"os"
	"strings"
	"testing"
)

// Shots go to the place under the reticle (#505): the script of Better
// Together does not say that they fly level.
func TestBetterTogetherAimsUpAtTheBuds(t *testing.T) {
	b, err := os.ReadFile("../../docs/quests/scripts/05-better_together.md")
	if err != nil {
		t.Fatal(err)
	}
	if _, built, ok := strings.Cut(string(b), "## As built"); !ok || strings.Contains(built, "flies level") || !strings.Contains(built, "aims up") {
		t.Error("the as-built part does not say that the player aims up at the buds")
	}
}
