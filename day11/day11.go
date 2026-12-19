package day11

import (
	"fmt"
	"os"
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

func problem2(s string) int {
	return 0
}
