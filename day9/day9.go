package day9

import (
	"fmt"
	"os"
	"strings"
)

func Run() error {
	content, err := os.ReadFile("inputs/day_9.txt")
	if err != nil {
		return err
	}

	p1 := problem1(string(content))
	fmt.Println("problem 1", p1)

	p2 := problem2(string(content))
	fmt.Println("problem 2", p2)

	return nil
}

func parseInput(s string) [][]byte {
	var res [][]byte
	for line := range strings.Lines(s) {
		line = strings.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		res = append(res, []byte(line))
	}
	return res
}

func problem1(s string) int {
	grid := parseInput(s)

	needsRun := true
	for needsRun {
		needsRun = false
		for i, line := range grid {
			for j := range line {
				needsRun = needsRun || tryUpdatePosition(grid, i, j)
			}
		}
	}

	var total int
	for i, line := range grid {
		// fmt.Println(string(line))
		for j, c := range line {
			m := microseconds(c)
			total += (1 + i + 1000*j) * m
		}
	}
	return total
}

// If there is a single possibility for the grid position,
// updates it accordingly. Returns a boolean denoting whether
// the position was updated.
func tryUpdatePosition(grid [][]byte, i, j int) bool {
	if grid[i][j] != '.' {
		return false
	}
	// Number of adjacent squares that are blocked: we can't connect
	// to this square.
	var numBlocked int
	// ID of the blocked set
	var blockedSet int
	// Number of adjacent squares that are required: we must connect
	// to this square
	var numRequired int
	// ID of the required set
	var requiredSet int

	// down
	{
		iAdj, jAdj := i+1, j

		adj := getPosition(grid, iAdj, jAdj)
		switch adj {
		case 'L', 'J', '|':
			numRequired += 1
			requiredSet += 1
		case 'F', '7', '-', '#':
			numBlocked += 1
			blockedSet += 1
		}
	}

	// right
	{
		iAdj, jAdj := i, j+1

		adj := getPosition(grid, iAdj, jAdj)
		switch adj {
		case 'J', '7', '-':
			numRequired += 1
			requiredSet += 2
		case 'L', 'F', '|', '#':
			numBlocked += 1
			blockedSet += 2
		}
	}

	// up
	{
		iAdj, jAdj := i-1, j

		adj := getPosition(grid, iAdj, jAdj)
		switch adj {
		case 'F', '7', '|':
			numRequired += 1
			requiredSet += 4
		case 'L', 'J', '-', '#':
			numBlocked += 1
			blockedSet += 4
		}
	}

	// left
	{
		iAdj, jAdj := i, j-1

		adj := getPosition(grid, iAdj, jAdj)
		switch adj {
		case 'F', 'L', '-':
			numRequired += 1
			requiredSet += 8
		case '7', 'J', '|', '#':
			numBlocked += 1
			blockedSet += 8
		}
	}

	// There are two cases in which we can update the square.
	// Case 1: there are 2 blocked squares: we must connect the other two.
	// Case 2: there are 2 required squares: we must connect these.
	var new byte
	if numBlocked == 2 {
		requiredSet = 1 + 2 + 4 + 8 - blockedSet
	} else if numRequired != 2 {
		return false
	}
	switch requiredSet {
	case 1 + 2:
		// down + right
		new = 'F'
	case 1 + 4:
		// down + up
		new = '|'
	case 1 + 8:
		// down + left
		new = '7'
	case 2 + 4:
		// right + up
		new = 'L'
	case 2 + 8:
		// right + left
		new = '-'
	case 4 + 8:
		// up + left
		new = 'J'
	default:
		panic(fmt.Sprintf("unexpected required set %d", requiredSet))
	}
	grid[i][j] = new
	return true
}

func getPosition(grid [][]byte, i, j int) byte {
	if i < 0 || i >= len(grid) || j < 0 || j >= len(grid) {
		// If  square is actually outside the grid it is
		// functionally a block
		return '#'
	} else {
		return grid[i][j]
	}
}

func microseconds(trace byte) int {
	switch trace {
	case '|':
		return 2
	case '-':
		return 3
	case 'F':
		return 5
	case '7':
		return 7
	case 'L':
		return 11
	case 'J':
		return 13
	default:
		return 0
	}
}
func problem2(s string) int {
	return 0
}
