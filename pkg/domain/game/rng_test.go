package game_test

import (
	"testing"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
)

// TestRNG is a deterministic RNG for testing purposes.
type TestRNG struct {
	values []int
	index  int
}

// NewTestRNG creates a new TestRNG with the given sequence of values.
func NewTestRNG(values ...int) *TestRNG {
	return &TestRNG{values: values}
}

// Intn returns the next value in the sequence.
func (r *TestRNG) Intn(n int) int {
	if r.index >= len(r.values) {
		// Loop back or panic, depending on desired behavior for exhaustion
		// For now, just loop back to avoid panic in tests if more values are needed than provided.
		r.index = 0
	}
	val := r.values[r.index]
	r.index++
	return val % n // Ensure value is within [0, n)
}

func TestRealRNG(t *testing.T) {
	t.Run("returns random numbers within range", func(t *testing.T) {
		rng := game.NewRealRNG()
		n := 100
		for i := 0; i < 100; i++ {
			val := rng.Intn(n)
			if val < 0 || val >= n {
				t.Errorf("Expected value between 0 and %d, got %d", n-1, val)
			}
		}
	})
}

func TestTestRNG(t *testing.T) {
	t.Run("returns values in sequence", func(t *testing.T) {
		rng := NewTestRNG(1, 5, 2, 8)

		if rng.Intn(10) != 1 {
			t.Errorf("Expected 1, got %d", rng.Intn(10))
		}
		if rng.Intn(10) != 5 {
			t.Errorf("Expected 5, got %d", rng.Intn(10))
		}
		if rng.Intn(10) != 2 {
			t.Errorf("Expected 2, got %d", rng.Intn(10))
		}
		if rng.Intn(10) != 8 {
			t.Errorf("Expected 8, got %d", rng.Intn(10))
		}
	})

	t.Run("loops back when values are exhausted", func(t *testing.T) {
		rng := NewTestRNG(1, 2)

		if rng.Intn(10) != 1 {
			t.Errorf("Expected 1, got %d", rng.Intn(10))
		}
		if rng.Intn(10) != 2 {
			t.Errorf("Expected 2, got %d", rng.Intn(10))
		}
		if rng.Intn(10) != 1 {
			t.Errorf("Expected 1, got %d", rng.Intn(10))
		}
	})
}
