package day10

import (
	"fmt"
	"os"
	"slices"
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

func (c C) down() C {
	return C{
		i: c.i + 1,
		j: c.j,
	}
}

func (c C) right() C {
	return C{
		i: c.i,
		j: c.j + 1,
	}
}

func (c C) up() C {
	return C{
		i: c.i - 1,
		j: c.j,
	}
}

func (c C) left() C {
	return C{
		i: c.i,
		j: c.j - 1,
	}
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
				c.up(),
				c.down(),
				c.left(),
				c.right(),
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
		m := calculateDistances(g)
		var sum int
		for robot := range g.robots {
			sum += m[robot]
		}
		product = product * sum
	}
	return product
}

// For each reachable node in the graph, calculates its distance to
// the shelter. The solution to problem 1 is to lookup each robot
// and multiply the values.
func calculateDistances(g Graph) map[C]int {
	m := map[C]int{}
	for shelter := range g.shelters {
		seen := map[C]bool{}
		next := []C{shelter}
		d := 0
		for len(next) > 0 {
			current := next
			next = nil
			for _, node := range current {
				if seen[node] {
					continue
				}
				seen[node] = true
				m[node] = d
				next = append(next, g.edges[node]...)
			}
			d += 1
		}
	}
	return m
}

func makeNode(m map[C]bool) node {
	var cs []C
	for c := range m {
		cs = append(cs, c)
	}
	// We need to sort the slice so that each robot is assigned to the
	// correct shelter.
	slices.SortFunc(cs, func(a, b C) int {
		if a.i < b.i {
			return -1
		}
		if a.i > b.i {
			return +1
		}
		if a.j < b.j {
			return -1
		}
		if a.j > b.j {
			return +1
		}
		return 0
	})
	var n node
	if len(cs) > 12 {
		panic(fmt.Sprintf("we don't support this many robots (%d)", len(cs)))
	}
	for i, c := range cs {
		n[i] = c
	}
	for i := len(cs); i < 12; i++ {
		n[i] = C{i: -1, j: -1}
	}
	return n
}

// currently we do a breath first search, even if we're going down some wrong paths
// what if we score each node by how far it is from the solution
// we can calculate this using the solution from problem 1
// sum of the distances from the solution
type node [12]C

type nextSetNode struct {
	n        node
	dist     int
	minToEnd int
}

type nextSet struct {
	s    [][]nextSetNode
	ds   map[C]int
	seen map[node]int
}

func newNextSet(g Graph) nextSet {
	ds := calculateDistances(g)
	return nextSet{
		ds:   ds,
		seen: map[node]int{},
	}
}

func (n *nextSet) add(nd node, dist int) {
	if seen, ok := n.seen[nd]; ok {
		if dist >= seen {
			return
		}
	}
	n.seen[nd] = dist
	var minToEnd int
	for i := range 12 {
		if nd[i].i < 0 {
			break
		}
		distRobotI := n.ds[nd[i]]
		if minToEnd < distRobotI {
			minToEnd = distRobotI
		}
	}
	cost := minToEnd + dist
	if len(n.s) <= cost {
		n.s = append(n.s, make([][]nextSetNode, 1+cost-len(n.s))...)
	}
	n.s[cost] = append(n.s[cost], nextSetNode{
		n:        nd,
		dist:     dist,
		minToEnd: minToEnd,
	})
}

func (n *nextSet) pop() (node, int, bool) {
	for i := range n.s {
		if d := len(n.s[i]); d > 0 {
			node := n.s[i][d-1]
			n.s[i] = n.s[i][:d-1]
			return node.n, node.dist, true
		}
	}
	return node{}, 0, false
}

func (n *nextSet) bestRemaining() int {
	var b int
	for _, nds := range n.s {
		for _, nd := range nds {
			// we are this far away from the start
			fromStart := nd.dist
			// we need at least this many more steps
			minToEnd := nd.minToEnd

			if b == 0 || fromStart+minToEnd < b {
				b = fromStart + minToEnd
			}
		}
	}
	return b
}

func problem2(s string) int {
	gs := parseInput(s)

	product := 1
	for _, g := range gs {
		// A new graph where each node is the position of all robots (so a slice)
		// Nodes are connected if we can send an instruction that moves from one node
		// to the other.
		// We do a breath first search on this graph until we get to the vertex that
		// is all shelters.
		start := makeNode(g.robots)
		end := makeNode(g.shelters)

		next := newNextSet(g)
		next.add(start, 0)
		var d int
	loop:
		for {
			n, dist, ok := next.pop()
			if !ok {
				break
			}
			if n == end {
				if d == 0 || dist < d {
					d = dist
				}
				if next.bestRemaining() >= d {
					break loop
				}
			}
			// For each direction
			for _, f := range []func(c C) C{
				func(c C) C {
					return c.up()
				},
				func(c C) C {
					return c.down()
				},
				func(c C) C {
					return c.left()
				},
				func(c C) C {
					return c.right()
				},
			} {
				transform := func(c C) C {
					cNull := C{i: -1, j: -1}
					if c == cNull {
						return cNull
					}
					moved := f(c)
					if slices.Contains(g.edges[c], moved) {
						return moved
					}
					return c
				}
				t := node{
					transform(n[0]),
					transform(n[1]),
					transform(n[2]),
					transform(n[3]),
					transform(n[4]),
					transform(n[5]),
					transform(n[6]),
					transform(n[7]),
					transform(n[8]),
					transform(n[9]),
					transform(n[10]),
					transform(n[11]),
				}
				next.add(t, dist+1)
			}
		}
		product *= d
	}
	return product
}
