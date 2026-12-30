package rules

import "testing"

const dt = 1.0 / 60

// Staying on the side without the spike, you can run forever and collect stars
func TestAlwaysAvoidable(t *testing.T) {
	for seed := range uint64(20) {
		w := New(seed)
		for range 60 * 120 {
			for _, it := range w.Items {
				if it.Spike && it.At > w.At-hit {
					if it.Inside == w.Inside {
						w.Flip()
					}
					break
				}
			}
			if w.Step(dt) == Missed {
				t.Fatalf("seed %d: hit a spike at score %d", seed, w.Score)
			}
		}
		if w.Score < 100 {
			t.Errorf("seed %d: score %d", seed, w.Score)
		}
	}
}

// If you do nothing, you hit a spike sooner or later
func TestSpikeEndsTheRun(t *testing.T) {
	w := New(1)
	for range 60 * 60 {
		if w.Step(dt) == Missed {
			return
		}
	}
	t.Error("never hit a spike")
}
