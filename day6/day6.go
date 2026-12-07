package day6

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func Run() error {
	content, err := os.ReadFile("inputs/day_6.txt")
	if err != nil {
		return err
	}

	p1 := problem1(string(content))
	fmt.Println("problem 1", p1)

	p2 := problem2(string(content))
	fmt.Println("problem 2", p2)

	return nil
}

func parseInput(s string) map[int][]int {
	m := map[int][]int{}
	for line := range strings.Lines(s) {
		line = strings.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		pieces := strings.Split(line, "-")
		head, _ := strconv.Atoi(pieces[0])
		for tail := range strings.SplitSeq(pieces[1], ",") {
			n, _ := strconv.Atoi(tail)
			m[head] = append(m[head], n)
		}
	}
	for k, vs := range m {
		for _, v := range vs {
			if slices.Contains(m[v], k) {
				continue
			}
			m[v] = append(m[v], k)
		}
	}
	return m
}

func problem1(s string) int {
	m := parseInput(s)
	width := sqrt(len(m))

	var corners []int
	grid := make([][]int, width)
	for i := 0; i < width; i++ {
		grid[i] = make([]int, width)
	}

	edges := map[int]bool{}
	for k, v := range m {
		if len(v) == 2 {
			corners = append(corners, k)
		}
		if len(v) == 3 {
			edges[k] = true
		}
	}
	// Make the grid deterministic
	slices.Sort(corners)
	slices.Sort(m[corners[0]])

	grid[0][0] = corners[0]
	seen := map[int]bool{}
	seen[corners[0]] = true

	next := m[corners[0]][0]
	for i := 1; i < width; i++ {
		grid[0][i] = next
		seen[next] = true
		for _, candNext := range m[next] {
			if !edges[candNext] && !slices.Contains(corners, candNext) {
				// top row: only want edges or corners
				continue
			}
			if seen[candNext] {
				// we've already passed this one
				continue
			}
			next = candNext
			break
		}
	}
	for j := 1; j < width; j++ {
		for i := 0; i < width; i++ {
			// calculate grid[j][i]
			above := grid[j-1][i]
			var next int
			for _, candNext := range m[above] {
				if seen[candNext] {
					continue
				}
				next = candNext
				break
			}
			grid[j][i] = next
			seen[next] = true
		}
	}

	return grid[width/2][width/2]
}

func sqrt(n int) int {
	j := 0
	for j*j < n {
		j += 1
	}
	return j
}

func problem2(s string) int {
	return 0
}
