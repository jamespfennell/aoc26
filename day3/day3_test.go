package day3

import (
	"fmt"
	"testing"
)

func TestProblem1(t *testing.T) {
	for i, tc := range []struct {
		input string
		want  int
	}{
		{
			`#...#
			.....
			.....
			.....
			#...#`,
			1,
		},
		{
			`.#..#
			.....
			.....
			.#..#
			.....`,
			1,
		},
		{
			`.....
			.....
			.##..
			.##..
			.....`,
			1,
		},
		{
			`#.###
			.##.#
			##.##
			.#.#.
			.##.#`,
			1,
		},
		{
			`#..#
			.##.
			.##.
			#..#`,
			2,
		},
		{
			`#...#
			.....
			..#.#
			.....
			#.#.#`,
			2,
		},
		{
			`#...#..
			.......
			..#...#
			.......
			#...#..
			.......
			..#...#`,
			2,
		},
		{
			`.##..
			.##.#
			.....
			#.##.
			..##.`,
			2,
		},
		{
			`#.#.#
			.....
			#.#.#
			.....
			#.#.#`,
			5,
		},
		{
			`#####
			#####
			#####
			#####
			#####`,
			30,
		},
	} {
		t.Run(fmt.Sprintf("case %d", i), func(t *testing.T) {
			got, err := problem1(tc.input)
			if err != nil {
				t.Fatalf("failed to parse input: %v", err)
			}
			if got != tc.want {
				t.Errorf("got=%d != want=%d", got, tc.want)
			}
		})
	}
}

func TestProblem2(t *testing.T) {
	for i, tc := range []struct {
		input string
		want  int
	}{
		{
			`#...#
			.....
			.....
			.....
			#...#`,
			1,
		},
		{
			`.#...
			....#
			.....
			#....
			...#.`,
			1,
		},
		{
			`..#..
			.....
			#...#
			.....
			..#..`,
			1,
		},
		{
			`....#..
			.......
			#......
			.......
			......#
			.......
			..#....`,
			1,
		},
		{
			`#..#..#
			.......
			.......
			#..#..#
			.......
			.......
			#..#..#`,
			6,
		},
		{
			`..#....
			....#..
			.#....#
			...#...
			#....#.
			..#....
			....#..`,
			6,
		},
		{
			`#.###
			.##.#
			##.##
			.#.#.
			.##.#`,
			5,
		},
		{
			`#######
			#######
			#######
			#######
			#######
			#######
			#######`,
			196,
		},
	} {
		t.Run(fmt.Sprintf("case %d", i), func(t *testing.T) {
			got, err := problem2(tc.input)
			if err != nil {
				t.Fatalf("failed to parse input: %v", err)
			}
			if got != tc.want {
				t.Errorf("got=%d != want=%d", got, tc.want)
			}
		})
	}
}
