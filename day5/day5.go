package day5

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func Run() error {
	content, err := os.ReadFile("inputs/day_5.txt")
	if err != nil {
		return err
	}

	p1 := problem1(string(content))
	fmt.Println("problem 1", p1)

	p2 := problem2(string(content))
	fmt.Println("problem 2", p2)

	return nil
}

type Op int

const (
	Append Op = iota
	Multiply
	Divide
	Replace
	Octal
	TrimRight
)

func parseOp(e string) (Op, int, int) {
	e = strings.TrimSpace(e)
	e = strings.TrimPrefix(e, "[")
	e = strings.TrimSuffix(e, "]")
	if e == "oct" {
		return Octal, 0, 0
	} else if e == "bksp" {
		return TrimRight, 0, 0
	} else if strings.Contains(e, "->") {
		pieces := strings.Split(e, "->")
		arg1, err := strconv.Atoi(pieces[0])
		if err != nil {
			panic(err)
		}
		arg2, err := strconv.Atoi(pieces[1])
		if err != nil {
			panic(err)
		}
		return Replace, arg1, arg2

	} else if strings.HasPrefix(e, "*") {
		d, err := strconv.Atoi(e[1:])
		if err != nil {
			panic(err)
		}
		return Multiply, d, 0
	} else if strings.HasPrefix(e, "/") {
		d, err := strconv.Atoi(e[1:])
		if err != nil {
			panic(err)
		}
		return Divide, d, 0
	} else {
		d, err := strconv.Atoi(e)
		if err != nil {
			panic(err)
		}
		return Append, d, 0
	}

}

func apply(n int, op Op, arg1 int, arg2 int) int {
	switch op {
	case Append:
		return n*10 + arg1
	case Multiply:
		return n * arg1
	case Divide:
		return n / arg1
	case Replace:
		if n == 0 && arg1 == 0 {
			return arg2
		}
		var m int
		p := 1
		for n != 0 {
			d := n % 10
			if d == arg1 {
				d = arg2
			}
			m += d * p
			p *= 10
			n = n / 10
		}
		return m
	case Octal:
		var m int
		p := 1
		for n != 0 {
			m += (n % 8) * p
			p *= 10
			n = n / 8
		}
		return m
	case TrimRight:
		return n / 10
	default:
		panic("no other cases")
	}
}

func problem1(s string) int {
	var ops []Op
	var arg1s []int
	var arg2s []int
	for _, e := range strings.Split(s, " ") {
		op, arg1, arg2 := parseOp(e)
		ops = append(ops, op)
		arg1s = append(arg1s, arg1)
		arg2s = append(arg2s, arg2)
	}
	possible := map[int]bool{}
	possible[0] = true
	for k := range all(3, len(ops)) {
		n := 0
		for _, i := range k {
			n = apply(n, ops[i], arg1s[i], arg2s[i])
		}
		possible[n] = true
	}
	var total int
	for k := range possible {
		total += k
	}
	return total
}

func problem2(s string) int {
	var ops []Op
	var arg1s []int
	var arg2s []int
	for _, e := range strings.Split(s, " ") {
		op, arg1, arg2 := parseOp(e)
		ops = append(ops, op)
		arg1s = append(arg1s, arg1)
		arg2s = append(arg2s, arg2)
	}
	next := map[int]bool{}
	next[0] = true
	possible := map[int]bool{}
	for len(next) > 0 {
		nextNext := map[int]bool{}
		for n := range next {
			possible[n] = true
			for i, op := range ops {
				m := apply(n, op, arg1s[i], arg2s[i])
				if possible[m] || next[m] {
					continue
				}
				if m >= 10000 {
					continue
				}
				nextNext[m] = true
			}
		}
		next = nextNext
	}
	var total int
	for k := range possible {
		total += k
	}
	return total
}

// Returns an iterator over all slices of length len having
// each element is in [0, max].
func all(len int, max int) func(func([]int) bool) {
	max_i := pow(max+1, len)
	base := max
	res := make([]int, len)
	return func(yield func([]int) bool) {
		for j := 0; j < max_i; j++ {
			if !yield(res) {
				return
			}
			for i := 0; i < len; i++ {
				res[i] += 1
				if res[i] == base {
					res[i] = 0
				} else {
					break
				}
			}
		}
	}
}

func pow(b, e int) int {
	r := 1
	for i := 0; i < e; i++ {
		r *= b
	}
	return r
}
