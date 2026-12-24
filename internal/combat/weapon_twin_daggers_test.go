package combat

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/progress"
)

func TestTwinDaggersEmptyCoatSpendsItsWaitAtOnce(t *testing.T) {
	k := Of(progress.TwinDaggers).Pick(2) // Slip Away
	if got := k.SpentAt(); got != 0 {
		t.Fatalf("the coat is spent at %.3f s, want at once", got)
	}
}
