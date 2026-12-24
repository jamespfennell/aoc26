package day12

import (
	"fmt"
	"os"
	"strings"
)

func Run() error {
	content, err := os.ReadFile("inputs/day_12.txt")
	if err != nil {
		return err
	}

	p1 := problem1(string(content))
	fmt.Println("problem 1", p1)

	p2 := problem2(string(content))
	fmt.Println("problem 2", p2)

	return nil
}

type room struct {
	recursive [][]byte
	mundane   [][]bool
}

func parseInput(s string) map[byte]room {
	rooms := map[byte]room{}

	iter := strings.Lines(s)
	parseRoom := func() room {
		parsingMundane := false
		var room room
		for line := range iter {
			line = strings.TrimSpace(line)
			if len(line) == 0 {
				if len(room.recursive) == 0 {
					// initial lines in the input
					continue
				} else if len(room.mundane) == 0 {
					parsingMundane = true
					continue
				} else {
					break
				}
			}
			if parsingMundane {
				var m []bool
				for _, b := range line {
					m = append(m, b == '.')
				}
				room.mundane = append(room.mundane, m)
			} else {
				room.recursive = append(room.recursive, []byte(line))
			}
		}
		return room
	}
	for line := range iter {
		line = strings.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		s := strings.TrimPrefix(line, "Room \"")
		if len(s) == len(line) {
			panic(fmt.Sprintf("unexpected line in input: %s", line))
		}
		id := s[0]
		rooms[id] = parseRoom()
	}
	return rooms
}

type direction int

const (
	up    direction = 0
	right direction = 1
	down  direction = 2
	left  direction = 3
)

func allDirections() [4]direction {
	return [4]direction{
		up,
		down,
		right,
		left,
	}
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

func (c C) move(d direction) C {
	switch d {
	case up:
		return c.up()
	case right:
		return c.right()
	case down:
		return c.down()
	case left:
		return c.left()
	default:
		panic("unknown direction")
	}
}

func processMundane(r room) block {
	var m block
	directionToC := func(d direction) C {
		var startC C
		switch d {
		case up:
			startC.i = 0
			startC.j = len(r.mundane) / 2
		case down:
			startC.i = len(r.mundane) - 1
			startC.j = len(r.mundane) / 2
		case left:
			startC.i = len(r.mundane) / 2
			startC.j = 0
		case right:
			startC.i = len(r.mundane) / 2
			startC.j = len(r.mundane) - 1
		}
		return startC
	}
	isAllowed := func(i, j int) bool {
		if i < 0 || j < 0 || i >= len(r.mundane) || j >= len(r.mundane) {
			return false
		}
		return r.mundane[i][j]
	}
	for _, start := range allDirections() {
		dists := map[C]int{}
		next := []C{directionToC(start)}
		var d int
		for len(next) > 0 {
			current := next
			next = nil
			for _, c := range current {
				dists[c] = d
				for _, c := range []C{c.down(), c.left(), c.right(), c.up()} {
					if _, ok := dists[c]; ok {
						continue
					}
					if !isAllowed(c.i, c.j) {
						continue
					}
					next = append(next, c)
				}
			}
			d += 1
		}
		node := node{
			id: nodeID{
				direction: start,
				index:     0,
			},
			out: map[nodeID]int{},
		}
		for _, end := range allDirections() {
			if start == end {
				continue
			}
			dist := dists[directionToC(end)]
			if dist == 0 {
				continue
			}
			node.out[nodeID{
				direction: end,
				index:     0,
			}] = dist + 1
		}
		if len(node.out) != 0 {
			m.border[start] = append(m.border[start], node)
		}
	}
	return m
}

type block struct {
	// indexed by direction
	border [4][]node
}

type node struct {
	id  nodeID
	out map[nodeID]int
}

type nodeID struct {
	direction direction
	index     int
}

// internal node
type iNode struct {
	id  iNodeID
	out map[iNodeID]int
}

// internal node ID
type iNodeID struct {
	horizontal bool
	offset     int
	index      int
}

func (in iNodeID) toBNode(gridWidth int) (nodeID, bool) {
	if in.offset != 0 && in.offset != gridWidth {
		return nodeID{}, false
	}
	out := nodeID{
		index: in.index,
	}
	if in.horizontal {
		if in.offset == 0 {
			out.direction = up
		} else {
			out.direction = down
		}
	} else {
		if in.offset == 0 {
			out.direction = left
		} else {
			out.direction = right
		}
	}
	return out, true
}

func recurseAll(blocks map[byte]block, rooms map[byte]room, recursionNum int) map[byte]block {
	m := map[byte]block{}
	for id, room := range rooms {
		m[id] = recurseRoom(blocks, room, recursionNum)
	}
	return m
}

func recurseRoom(blocks map[byte]block, room room, recursionNum int) block {
	graph := map[iNodeID]map[iNodeID]int{}

	base := 1
	for range recursionNum - 1 {
		base *= len(room.recursive)
	}

	for i := 0; i < len(room.recursive); i++ {
		for j := 0; j < len(room.recursive); j++ {
			newINodeID := func(nodeID nodeID) iNodeID {
				switch nodeID.direction {
				case up:
					return iNodeID{
						horizontal: true,
						offset:     i,
						index:      j*base + nodeID.index,
					}
				case down:
					return iNodeID{
						horizontal: true,
						offset:     i + 1,
						index:      j*base + nodeID.index,
					}
				case left:
					return iNodeID{
						horizontal: false,
						offset:     j,
						index:      i*base + nodeID.index,
					}
				case right:
					return iNodeID{
						horizontal: false,
						offset:     j + 1,
						index:      i*base + nodeID.index,
					}
				default:
					panic("invalid direction")
				}
			}
			id := room.recursive[i][j]
			block := blocks[id]
			for _, nodes := range block.border {
				for _, start := range nodes {
					out, ok := graph[newINodeID(start.id)]
					if !ok {
						out = map[iNodeID]int{}
					}
					for end, cost := range start.out {
						out[newINodeID(end)] = cost
					}
					graph[newINodeID(start.id)] = out
				}
			}
		}
	}
	var b block
	for n := range graph {
		start, ok := n.toBNode(len(room.recursive))
		if !ok {
			continue
		}
		node := node{
			id:  start,
			out: map[nodeID]int{},
		}
		for m, cost := range calculateDistances(graph, n) {
			end, ok := m.toBNode(len(room.recursive))
			if !ok {
				continue
			}
			node.out[end] = cost
		}
		if len(node.out) == 0 {
			continue
		}
		b.border[node.id.direction] = append(b.border[node.id.direction], node)
	}
	return b
}

func calculateDistances(graph map[iNodeID]map[iNodeID]int, start iNodeID) map[iNodeID]int {

	m := map[iNodeID]int{}
	type edge struct {
		start iNodeID
		end   iNodeID
		cost  int
	}
	edges := map[edge]bool{}
	addNode := func(id iNodeID, totalCost int) {
		m[id] = totalCost
		for end, cost := range graph[id] {
			edge := edge{
				start: id,
				end:   end,
				cost:  cost,
			}
			edges[edge] = true
		}
	}
	addNode(start, 0)
	for {
		d := 0
		var newINodeID iNodeID
		for edge := range edges {
			if _, ok := m[edge.end]; ok {
				delete(edges, edge)
				continue
			}
			cost := m[edge.start] + edge.cost
			if d == 0 || cost < d {
				d = cost
				newINodeID = edge.end
			}
		}
		if d == 0 {
			break
		}
		addNode(newINodeID, d)
	}
	delete(m, start)
	return m
}

func problem1(s string) int {
	rooms := parseInput(s)
	blocks := map[byte]block{}
	for id, room := range rooms {
		blocks[id] = processMundane(room)
	}
	for i := range 9 {
		blocks = recurseAll(blocks, rooms, i)
	}

	var result int
	for _, left := range blocks['T'].border[left] {
		for maybeRight, cost := range left.out {
			if maybeRight.direction != right {
				continue
			}
			if result == 0 || cost < result {
				result = cost
			}
		}
	}
	return result - 1
}

func problem2(s string) int {
	return 0
}
