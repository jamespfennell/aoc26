package day11

import (
	"testing"
)

func TestProblem1(t *testing.T) {
	input := `acc = acc + 48 if acc < 460
			acc = 1538 - acc
			acc = 2109 - acc if acc > 1055
			acc = acc + 513
			acc = acc + -8 if acc > 1554
			acc = 3937 - acc
			acc = 4773 - acc if acc > 2385
			acc = acc + 1 if acc > 2380
			acc = 4765 - acc if acc < 2382
			acc = acc + -1 if acc < 2384
			acc = 4769 - acc if acc < 2385
			acc = acc + -359`
	wantProblem1 := 3545
	t.Run("problem1", func(t *testing.T) {
		if got, want := problem1(input), wantProblem1; got != want {
			t.Errorf("got = %d != want = %d", got, want)
		}
	})
	wantProblem2 := 40
	t.Run("problem1", func(t *testing.T) {
		return
		if got, want := problem2(input), wantProblem2; got != want {
			t.Errorf("got = %d != want = %d", got, want)
		}
	})
}
