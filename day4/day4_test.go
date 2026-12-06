package day4

import (
	"testing"
)

func TestProblem1(t *testing.T) {
	input := `rgbrgbrgbr
	?rv
	o??v???y
	??bg?v??
	??b?????
	???`
	if got, want := problem1(input), 16; got != want {
		t.Errorf("got = %d != want = %d", got, want)
	}
}

func TestProblem2(t *testing.T) {
}
