package dice

import "math/rand/v2"

type Roller struct {
	rng *rand.Rand
}

// New returns a Roller with a random seed
func New() *Roller {
	return NewSeeded(rand.Uint64(), rand.Uint64())
}

// NewSeeded returns a Roller that produces the same roll for the same seed
func NewSeeded(seed1, seed2 uint64) *Roller {
	return &Roller{rng: rand.New(rand.NewPCG(seed1, seed2))}
}

func (r *Roller) Roll(n, sides int) int {
	total := 0
	for range n {
		total += r.rng.IntN(sides) + 1
	}
	return total
}
