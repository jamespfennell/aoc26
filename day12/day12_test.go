package day12

import (
	"testing"
)

func TestProblem1(t *testing.T) {
	input := `Room "T":
	
	92tt9
	2929t
	TTt2T
	ttt29
	99t9t
	
	##.##
	##..#
	..#..
	#...#
	##.##
	
	
	Room "t":
	
	t9tt9
	9t2tt
	t9t9t
	tt22t
	9tt29
	
	##.##
	##..#
	..#..
	#..##
	##.##
	
	
	Room "9":
	
	92229
	ttt9t
	t2ttt
	t9t29
	9tt9t
	
	##.##
	###.#
	..#..
	#.###
	##.##
	
	
	Room "2":
	
	92299
	222t2
	222t2
	9t222
	29229
	
	##.##
	#..##
	..#..
	##..#
	##.##`
	wantProblem1 := 19472200
	t.Run("problem1", func(t *testing.T) {
		if got, want := problem1(input), wantProblem1; got != want {
			t.Errorf("got = %d != want = %d", got, want)
		}
	})
	return
	wantProblem2 := 40
	t.Run("problem2", func(t *testing.T) {
		if got, want := problem2(input), wantProblem2; got != want {
			t.Errorf("got = %d != want = %d", got, want)
		}
	})
}
