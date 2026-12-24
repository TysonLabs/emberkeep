package figure

import "testing"

// Each thing of the kitchen loads, has its name, and is of a size to fly
// round a keeper.
func TestTheKitchenLoads(t *testing.T) {
	names := map[string]bool{}
	for k := range KitchenThings {
		it := KitchenItem(k, false)
		if it == nil || it.Name == "" || names[it.Name] {
			t.Fatalf("thing %d: %+v", k, it)
		}
		names[it.Name] = true
		for i := range it.Hi {
			if size := it.Hi[i] - it.Lo[i]; size <= 0 || size > 2.4 {
				t.Errorf("%s is %.2f blocks along axis %d", it.Name, size, i)
			}
		}
	}
	if KitchenItem(KitchenThings, false) != nil {
		t.Error("there is one more")
	}
}
