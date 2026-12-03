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

	return nil
}

func problem1(s string) (int, error) {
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
				return 0, fmt.Errorf("unexpected char '%c'", c)
			}
		}
		if m < 0 {
			m = len(parsed)
		} else if m != len(parsed) {
			return 0, fmt.Errorf("grid has rows of len %d and %d", m, len(parsed))
		}
		grid = append(grid, parsed)
	}
	res := 0
	n := len(grid)
	for i := 0; i < n-1; i++ {
		for j := 0; j < m-1; j++ {
			if !grid[i][j] {
				// top left doesn't have a tree
				continue
			}
			max_w := m - j
			if n-i < max_w {
				max_w = n - i
			}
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
