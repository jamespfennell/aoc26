package day4

import (
	"fmt"
	"os"
	"strings"
)

func Run() error {
	content, err := os.ReadFile("inputs/day_4.txt")
	if err != nil {
		return err
	}

	p1 := problem1(string(content))
	fmt.Println("problem 1", p1)

	p2 := problem2(string(content))
	fmt.Println("problem 2", p2)

	return nil
}

func parseInput(s string) []string {
	var r []string
	for line := range strings.Lines(s) {
		line = strings.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		r = append(r, line)
	}
	return r
}

func checkLenPossible(line string, l int) bool {
	for p := 0; p < l; p++ {
		c := byte('?')
		for i := p; i < len(line); i += l {
			if line[i] == '?' {
				// doesn't constrain
				continue
			}
			if c == '?' {
				// first constraint
				c = line[i]
				continue
			}
			if line[i] == c {
				// two compatible constraints
				continue
			}
			// two incompatible constraints
			return false
		}
	}
	return true
}

func problem1(s string) int {
	var total int
	lines := parseInput(s)
	for _, line := range lines {
		for l := 1; l <= len(line); l++ {
			if checkLenPossible(line, l) {
				total += l
				break
			}
		}
	}
	return total
}

func mergeLines(s string) string {
	var r strings.Builder
	for line := range strings.Lines(s) {
		line = strings.TrimSpace(line)
		r.WriteString(line)
	}
	return r.String()
}

func problem2(s string) int {
	s = mergeLines(s)
	return problem1(s)
}
