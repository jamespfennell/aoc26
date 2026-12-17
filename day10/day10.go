package day10

import (
	"fmt"
	"os"
	"strings"
)

func Run() error {
	content, err := os.ReadFile("inputs/day_10.txt")
	if err != nil {
		return err
	}

	p1 := problem1(string(content))
	fmt.Println("problem 1", p1)

	p2 := problem2(string(content))
	fmt.Println("problem 2", p2)

	return nil
}

type C struct {
	i int
	j int
}

type Graph struct {
	edges    map[C][]C
	robots   map[C]bool
	shelters map[C]bool
}

func parseGraph(raw [][]byte) Graph {
	g := Graph{
		edges:    map[C][]C{},
		robots:   map[C]bool{},
		shelters: map[C]bool{},
	}
	get := func(i, j int) byte {
		if i < 0 || i > len(raw) || j < 0 || j > len(raw[0]) {
			return '#'
		}
		return raw[i][j]
	}
	for i, line := range raw {
		for j, char := range line {
			c := C{i: i, j: j}
			switch char {
			case '#':
				continue
			case '@':
				g.robots[c] = true
			case 'S':
				g.shelters[c] = true
			case '.':
			// handled later
			default:
				panic(fmt.Sprintf("invalid character in input: %c", char))
			}
			for _, c2 := range []C{
				// up
				{i: i - 1, j: j},
				// down
				{i: i + 1, j: j},
				// left
				{i: i, j: j - 1},
				// right
				{i: i, j: j + 1},
			} {
				char2 := get(c2.i, c2.j)
				if char2 != '#' {
					g.edges[c] = append(g.edges[c], c2)
				}
			}

		}
	}
	return g
}

func parseInput(s string) []Graph {
	var rawGraph [][]byte
	var gs []Graph

	for line := range strings.Lines(s) {
		line = strings.TrimSpace(line)
		if len(line) == 0 {
			if len(rawGraph) > 0 {
				gs = append(gs, parseGraph(rawGraph))
				rawGraph = nil
			}
			continue
		}
		rawGraph = append(rawGraph, []byte(line))
	}
	if len(rawGraph) > 0 {
		gs = append(gs, parseGraph(rawGraph))
		rawGraph = nil
	}
	return gs
}

func problem1(s string) int {
	gs := parseInput(s)

	product := 1
	for _, g := range gs {
		var sum int
		for robot := range g.robots {
			seen := map[C]bool{}
			next := []C{robot}
			d := 0
		loop:
			for {
				current := next
				next = nil
				for _, node := range current {
					if seen[node] {
						continue
					}
					seen[node] = true
					if g.shelters[node] {
						sum += d
						break loop
					}
					next = append(next, g.edges[node]...)
				}
				d += 1
			}
		}
		product = product * sum
	}
	return product
}

func problem2(s string) int {
	return 0
}
