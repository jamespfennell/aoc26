package day8

import (
	"testing"
)

func TestProblem1(t *testing.T) {
	input := `Seed: abcde
	Password start: 60
	Password length: 8
`

	if got, want := problem1(input), "dceacbed"; got != want {
		t.Errorf("got = %s != want = %s", got, want)
	}
}

/*
func TestProblem2(t *testing.T) {
	input := `Seed: abcde
	Password start: 60
	Password length: 8
`

	if got, want := problem2(input), "edebcaac"; got != want {
		t.Errorf("got = %s != want = %s", got, want)
	}
}
*/
