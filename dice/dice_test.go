package dice

import "testing"

// Every roll must land between n and n * sides
func TestRollInRange(t *testing.T) {
	tests := []struct {
		name     string
		n, sides int
	}{
		{"1d6", 1, 6},
		{"3d6", 3, 6},
		{"1d20", 1, 20},
		{"2d10", 2, 10},
	}
	r := NewSeeded(1, 2)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for range 1000 {
				got := r.Roll(tt.n, tt.sides)
				if got < tt.n || got > tt.n*tt.sides {
					t.Fatalf("Roll(%d, %d) = %d, want %d to %d",
						tt.n, tt.sides, got, tt.n, tt.n*tt.sides)
				}
			}
		})
	}
}

// The same seeds must produce the same sequence of rolls.
func TestSeededIsDeterministic(t *testing.T) {
	a := NewSeeded(42, 99)
	b := NewSeeded(42, 99)
	for i := range 100 {
		ra, rb := a.Roll(2, 6), b.Roll(2, 6)
		if ra != rb {
			t.Fatalf("roll %d: got %d and %d from identical seeds", i, ra, rb)
		}
	}
}
