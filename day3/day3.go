package day3

import (
	"fmt"
	"os"
	"strings"
)

type Color int

const (
	Red Color = iota
	Orange
	Yellow
	Green
	Blue
	Violet
)

func Run() error {
	content, err := os.ReadFile("inputs/day_3.txt")
	if err != nil {
		return err
	}

	p1, err := problem1(string(content))
	if err != nil {
		return err
	}
	fmt.Println("problem 1", p1)

	p2, err := problem2(string(content))
	if err != nil {
		return err
	}
	fmt.Println("problem 2", p2)

	return nil
}

func parseInput(s string) (int, int, [][]bool, error) {
	m := -1
	grid := [][]bool{}
	for line := range strings.Lines(s) {
		line = strings.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		parsed := []bool{}
		for _, c := range line {
			switch c {
			case '#':
				parsed = append(parsed, true)
			case '.':
				parsed = append(parsed, false)
			default:
				return 0, 0, nil, fmt.Errorf("unexpected char '%c'", c)
			}
		}
		if m < 0 {
			m = len(parsed)
		} else if m != len(parsed) {
			return 0, 0, nil, fmt.Errorf("grid has rows of len %d and %d", m, len(parsed))
		}
		grid = append(grid, parsed)
	}
	return len(grid), m, grid, nil
}

func problem1(s string) (int, error) {
	m, n, grid, err := parseInput(s)
	if err != nil {
		return 0, err
	}
	res := 0
	for i := 0; i < n-1; i++ {
		for j := 0; j < m-1; j++ {
			if !grid[i][j] {
				// top left doesn't have a tree
				continue
			}
			max_w := min(n-i, m-j)
			for w := 1; w < max_w; w++ {
				if !grid[i][j+w] {
					// top right doesn't have a tree
					continue
				}
				if !grid[i+w][j] {
					// bottom left doesn't have a tree
					continue
				}
				if !grid[i+w][j+w] {
					// bottom right doesn't have a tree
					continue
				}
				res += 1
			}
		}
	}
	return res, nil
}

func isTree(grid [][]bool, i int, j int) bool {
	if i < 0 || i >= len(grid) || j < 0 || j >= len(grid[0]) {
		return false
	}
	return grid[i][j]
}

func problem2(s string) (int, error) {
	m, n, grid, err := parseInput(s)
	if err != nil {
		return 0, err
	}
	res := 0
	for i := 0; i < n-1; i++ {
		for j := 0; j < m-1; j++ {
			if !grid[i][j] {
				// top left doesn't have a tree
				continue
			}
			for i2 := i; i2 < n; i2++ {
				for j2 := j + 1; j2 < m; j2++ {
					if !grid[i2][j2] {
						// top right doesn't have a tree
						continue
					}
					// fmt.Printf("tl = (%d,%d);  tr = (%d,%d)\n", i, j, i2, j2)

					{
						i3 := i + (j2 - j)
						j3 := j - (i2 - i)
						// fmt.Printf("bl = (%d,%d)\n", i3, j3)
						if !isTree(grid, i3, j3) {
							// bottom left doesn't have a tree
							continue
						}
					}

					{
						i4 := i2 + (j2 - j)
						j4 := j2 - (i2 - i)
						// fmt.Printf("br = (%d,%d)\n", i4, j4)
						if !isTree(grid, i4, j4) {
							// bottom right doesn't have a tree
							continue
						}
					}

					res += 1
				}
			}
		}
	}
	return res, nil
}
