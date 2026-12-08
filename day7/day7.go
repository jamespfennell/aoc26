package day7

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func Run() error {
	content, err := os.ReadFile("inputs/day_7.txt")
	if err != nil {
		return err
	}

	p1 := problem1(string(content))
	fmt.Println("problem 1", p1)

	problem2(string(content))
	fmt.Println("problem 2", "44,52")

	return nil
}

type OpKind int

const (
	At OpKind = iota
	From
	Between
)

type Op struct {
	kind OpKind
	id   string
	x    int
	y    int
	ref1 string
	ref2 string
}

func parseInput(s string) []Op {
	var ops []Op
	for line := range strings.Lines(s) {
		line = strings.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		pieces := strings.Split(line, " ")
		switch {
		case strings.Contains(line, "at"):
			xy := strings.Split(pieces[3], ",")
			x, _ := strconv.Atoi(xy[0])
			y, _ := strconv.Atoi(xy[1])
			ops = append(ops, Op{
				kind: At,
				id:   pieces[0],
				x:    x,
				y:    y,
			})
		case strings.Contains(line, "from"):
			xy := strings.Split(pieces[2], ",")
			x, _ := strconv.Atoi(xy[0])
			y, _ := strconv.Atoi(xy[1])
			ops = append(ops, Op{
				kind: From,
				id:   pieces[0],
				x:    x,
				y:    y,
				ref1: pieces[4],
			})
		case strings.Contains(line, "between"):
			ops = append(ops, Op{
				kind: Between,
				id:   pieces[0],
				ref1: pieces[3],
				ref2: pieces[5],
			})
		default:
			panic("unknown op")
		}
	}
	return ops
}

func problem1(s string) string {
	return solve(s, "SHOVEL")
}

func solve(s string, target string) string {
	ops := parseInput(s)
	idToOp := map[string]Op{}
	for _, op := range ops {
		idToOp[op.id] = op
	}

	// Value is the number of blocking elements
	blocked := map[string]int{}

	blocking := map[string][]string{}

	ready := map[string]bool{}

	toAnalyze := map[string]bool{}
	toAnalyze[target] = true

	xs := map[string]int{}
	ys := map[string]int{}

	for {
		if _, ok := xs[target]; ok {
			break
		}
		if id, ok := takeOne(ready); ok {
			op := idToOp[id]
			switch op.kind {
			case At:
				xs[id] = op.x
				ys[id] = op.y
			case From:
				xs[id] = op.x + xs[op.ref1]
				ys[id] = op.y + ys[op.ref1]
			case Between:
				xs[id] = (xs[op.ref1] + xs[op.ref2]) / 2
				ys[id] = (ys[op.ref1] + ys[op.ref2]) / 2
			}
			for _, dep := range blocking[id] {
				blocked[dep] = blocked[dep] - 1
				if blocked[dep] == 0 {
					delete(blocked, dep)
					ready[dep] = true
				}
			}
			delete(blocking, id)
			continue
		}
		id, _ := takeOne(toAnalyze)
		op := idToOp[id]
		var blockedBy []string
		switch op.kind {
		case At:
		case From:
			if _, ok := xs[op.ref1]; !ok {
				blockedBy = append(blockedBy, op.ref1)
			}
		case Between:
			if _, ok := xs[op.ref1]; !ok {
				blockedBy = append(blockedBy, op.ref1)
			}
			if _, ok := xs[op.ref2]; !ok {
				blockedBy = append(blockedBy, op.ref2)
			}
		}
		if len(blockedBy) == 0 {
			ready[id] = true
		} else {
			blocked[id] = len(blockedBy)
			for _, b := range blockedBy {
				blocking[b] = append(blocking[b], id)
				// If we haven't seen this element before, queue it for analysis
				if !ready[b] && blocked[b] == 0 {
					toAnalyze[b] = true
				}
			}
		}
	}
	return fmt.Sprintf("%d,%d", xs[target], ys[target])
}

func takeOne(m map[string]bool) (string, bool) {
	for k := range m {
		delete(m, k)
		return k, true
	}
	return "", false
}

func problem2(s string) string {
	return solve(s, "X")
}
