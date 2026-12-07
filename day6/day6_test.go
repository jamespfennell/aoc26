package day6

import (
	"testing"
)

func TestProblem1(t *testing.T) {
	input := `7-8
	6-9,8
	1-4,6
	5-7,6,2
	9-2,4
	3-1
	8-3`

	if got, want := problem1(input), 6; got != want {
		t.Errorf("got = %d != want = %d", got, want)
	}
}

func TestProblem2(t *testing.T) {
}
