package day11

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func Run() error {
	content, err := os.ReadFile("inputs/day_11.txt")
	if err != nil {
		return err
	}

	p1 := problem1(string(content))
	fmt.Println("problem 1", p1)

	p2 := problem2(string(content))
	fmt.Println("problem 2", p2)

	return nil
}

type op struct {
	addition    bool
	arg1        int
	conditional int
	arg2        int
}

func (op op) apply(acc int) int {
	if op.conditional == -1 && acc >= op.arg2 {
		return acc
	}
	if op.conditional == +1 && acc <= op.arg2 {
		return acc
	}
	if op.addition {
		return acc + op.arg1
	} else {
		return op.arg1 - acc
	}
}

func (op op) invert(acc interval) [2]interval {
	// All of transform maps to acc if there is no conditional logic
	var transform interval
	if op.addition {
		transform[0] = acc[0] - op.arg1
		transform[1] = acc[1] - op.arg1
	} else {
		transform[0] = op.arg1 - acc[1] + 1
		transform[1] = op.arg1 - acc[0] + 1
	}
	var identity interval
	switch op.conditional {
	case -1:
		// <
		transform[1] = min(transform[1], op.arg2)
		identity[0] = max(acc[0], op.arg2)
		identity[1] = acc[1]
	case +1:
		// >
		transform[0] = max(transform[0], op.arg2+1)
		identity[0] = acc[0]
		identity[1] = min(acc[1], op.arg2+1)
	default:
		// nothing to do
	}
	validate := func(i interval) {
		i = i.normalize()
		for n := i[0]; n < i[1]; n++ {
			m := op.apply(n)
			if m < acc[0] || m >= acc[1] {
				fmt.Println("    inverse", transform, identity)
				fmt.Println("acc=", acc)
				fmt.Println("n=", n, "m=", m)
				panic("invalid inversion")
			}
		}
	}
	_ = validate
	// validate(transform)
	// validate(identity)
	return [2]interval{transform.normalize(), identity.normalize()}
}

func parseInput(s string) []op {
	var ops []op

	for line := range strings.Lines(s) {
		line = strings.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		parts := strings.Split(line, " ")
		var op op
		op.addition = parts[3] == "+"
		if op.addition {
			op.arg1, _ = strconv.Atoi(parts[4])
		} else {
			op.arg1, _ = strconv.Atoi(parts[2])
		}
		if len(parts) > 5 {
			if parts[7] == "<" {
				op.conditional = -1
			} else {
				op.conditional = +1
			}
			op.arg2, _ = strconv.Atoi(parts[8])
		}
		ops = append(ops, op)
	}
	return ops
}

func problem1(s string) int {
	ops := parseInput(s)
	acc := 2026
	for _, op := range ops {
		acc = op.apply(acc)
	}
	return acc
}

// inclusive lower bound, exclusive upper
// So [interval[0], interval[1])
type interval [2]int

func (i interval) empty() bool {
	return i.len() == 0
}

func (i interval) len() int {
	if i[0] >= i[1] {
		return 0
	}
	return i[1] - i[0]
}

func (i interval) normalize() interval {
	if i[0] >= i[1] {
		i[1] = i[0]
	}
	return i
}

func problem2(s string) int {
	ops := parseInput(s)
	slices.Reverse(ops)
	accs := []interval{
		[2]int{2026, 2027},
	}
	for _, op := range ops {
		var newAccs []interval
		for _, acc := range accs {
			for _, acc := range op.invert(acc) {
				if !acc.empty() {
					newAccs = append(newAccs, acc)
				}
			}
		}
		accs = compact(newAccs)
	}
	return totalLen(accs)
}

func totalLen(in []interval) int {
	var total int
	for _, acc := range in {
		total += acc.len()
	}
	return total
}

func compact(in []interval) []interval {
	slices.SortFunc(in, func(a, b interval) int {
		if a[0] < b[0] {
			return -1
		}
		if a[0] > b[0] {
			return +1
		}
		if a[1] < b[1] {
			return -1
		}
		if a[1] > b[1] {
			return +1
		}
		return 0
	})
	out := []interval{in[0]}
	for i := 1; i < len(in); i++ {
		a := out[len(out)-1]
		b := in[i]
		if b[0] <= a[1] {
			if a[1] < b[1] {
				out[len(out)-1][1] = b[1]
			}
		} else {
			out = append(out, b)
		}
	}
	return out
}
