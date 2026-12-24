package main

import (
	"testing"
	"time"
)

// With the budget spent, the kind whose turn it is may still do one piece
// of work, and no other may: a frame is bounded and nothing waits for ever.
func TestTheFramesWorkIsBoundedAndNoneStarves(t *testing.T) {
	w := &frameWork{}
	var had [workKinds]int
	for range 2 * int(workKinds) {
		w.begin()
		for k := range workKinds {
			if !w.may(k) {
				t.Fatalf("a fresh frame lets %s do nothing", workNames[k])
			}
		}
		w.did1(workDetail, time.Now().Add(-frameWorkMost))
		for k := range workKinds {
			for w.may(k) {
				had[k]++
				w.did1(k, time.Now())
				if had[k] > 2 {
					t.Fatalf("%s goes on with the budget spent", workNames[k])
				}
			}
		}
	}
	for k := range workKinds {
		if k != workDetail && had[k] != 2 { // detail had already done some
			t.Errorf("%s had %d turns in two rounds", workNames[k], had[k])
		}
	}
	if !(*frameWork)(nil).may(workLife) {
		t.Error("no budget must let everything be made")
	}
}
