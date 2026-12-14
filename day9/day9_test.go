package day9

import (
	"fmt"
	"testing"
)

func TestProblem1(t *testing.T) {
	for n, tc := range []struct {
		input string
		want  int
	}{
		{
			`F-7
			|#|
			L-J`,
			50104,
		},
		{
			`..........
			.|.F..|...
			..|....-..
			...L.F-..J
			L...#...-.
			.....-...|
			..7#L..|..
			|.........
			..||..-.-.
			..........`,
			1853455,
		},
	} {
		t.Run(fmt.Sprintf("case_%d", n), func(t *testing.T) {
			if got, want := problem1(tc.input), tc.want; got != want {
				t.Errorf("got = %d != want = %d", got, want)
			}
		})
	}
}

func TestProblem2(t *testing.T) {
	for n, tc := range []struct {
		input string
		want  int
	}{
		{
			`F-7#F7
			L.....
			F..JF.
			L..7..
			F.....
			L-J#LJ`,
			662985,
		},
		{
			`..........
			.|.F..|...
			..|....-..
			...L.F-..J
			L...#...-.
			.....-...|
			..7#L..|..
			|.........
			..||..-.-.
			..........`,
			2663193,
		},
	} {
		t.Run(fmt.Sprintf("case_%d", n), func(t *testing.T) {
			if got, want := problem2(tc.input), tc.want; got != want {
				t.Errorf("got = %d != want = %d", got, want)
			}
		})
	}
}
