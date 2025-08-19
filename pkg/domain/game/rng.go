package game

import (
	"math/rand"
	"time"
)

// RNG is an interface for a random number generator.
type RNG interface {
	Intn(n int) int
}

// RealRNG is an implementation of RNG that uses math/rand.
type RealRNG struct {
	r *rand.Rand
}

// NewRealRNG creates a new RealRNG.
func NewRealRNG() *RealRNG {
	return &RealRNG{r: rand.New(rand.NewSource(time.Now().UnixNano()))}
}

// Intn returns a non-negative pseudo-random int from [0,n).
func (r *RealRNG) Intn(n int) int {
	return r.r.Intn(n)
}
