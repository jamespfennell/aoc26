package day9

import (
	"fmt"
	"os"
	"slices"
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

func parseInput(s string) Grid {
	var res [][]byte
	for line := range strings.Lines(s) {
		line = strings.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		res = append(res, []byte(line))
	}
	grid := Grid{
		r:       res,
		pids:    make([][]int, len(res)),
		pidToCs: map[int][]C{},
		nextPid: 1,
	}
	for i := range res {
		grid.pids[i] = make([]int, len(res))
	}
	for i, line := range grid.r {
		for j := range line {
			pid := grid.newPid()
			stack := []C{C{i, j}}
			for len(stack) > 0 {
				c := stack[len(stack)-1]
				stack = stack[0 : len(stack)-1]
				elem := grid.get(c)
				if elem == '.' || elem == '#' {
					continue
				}
				if grid.pids[c.i][c.j] != 0 {
					// Partition already assigned
					continue
				}
				grid.pids[c.i][c.j] = pid
				grid.pidToCs[pid] = append(grid.pidToCs[pid], c)
				switch elem {
				case 'F':
					stack = append(stack, c.down(), c.right())
				case '7':
					stack = append(stack, c.down(), c.left())
				case 'L':
					stack = append(stack, c.up(), c.right())
				case 'J':
					stack = append(stack, c.up(), c.left())
				case '-':
					stack = append(stack, c.left(), c.right())
				case '|':
					stack = append(stack, c.up(), c.down())
				}
			}
		}
	}
	return grid
}

func problem1(s string) int {
	grid := parseInput(s)

	for i, line := range grid.r {
		for j := range line {
			grid.tryUpdate(C{i, j})
		}
	}

	return grid.cost()
}

type Grid struct {
	r [][]byte
	// partition IDs
	pids    [][]int
	pidToCs map[int][]C
	nextPid int
}

func (grid *Grid) newPid() int {
	n := grid.nextPid
	grid.nextPid += 1
	return n
}

func (grid *Grid) clone() Grid {
	var result Grid
	for _, e := range grid.r {
		result.r = append(result.r, slices.Clone(e))
	}
	for _, e := range grid.pids {
		result.pids = append(result.pids, slices.Clone(e))
	}
	result.pidToCs = map[int][]C{}
	for k, v := range grid.pidToCs {
		result.pidToCs[k] = slices.Clone(v)
	}
	result.nextPid = grid.nextPid
	return result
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

func (grid *Grid) print() {
	for _, line := range grid.r {
		for _, c := range line {
			fmt.Printf("%c", boxChar(c))
		}
		fmt.Printf(" ")
		//for j := range line[40:60] {
		//	fmt.Printf("%4d ", grid.pids[i+20][j+40])
		//}
		fmt.Println("")
	}
}

func boxChar(c byte) rune {
	switch c {
	case 'L':
		return 0x2514
	case '7':
		return 0x2510
	case 'J':
		return 0x2518
	case 'F':
		return 0x250C
	case '-':
		return 0x2500
	case '|':
		return 0x2502
	case '#':
		return '█'
	default:
		return rune(c)
	}
}

// If there is a single possibility for the grid position,
// updates it accordingly. Returns a boolean if the current grid is legal
func (grid *Grid) tryUpdate(c C) bool {
	stack := []C{c}
	for len(stack) > 0 {
		c := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		values := grid.possibleValues(c)
		if len(values) == 1 {
			if !grid.set(c, values[0]) {
				return false
			}
			stack = append(stack, c.down(), c.right(), c.left(), c.up())
		}
	}
	return true
}

// returns false if setting would create a closed loop
func (grid *Grid) set(c C, v byte) bool {
	var a C
	var b C
	switch v {
	case 'F':
		a, b = c.down(), c.right()
	case '7':
		a, b = c.down(), c.left()
	case 'L':
		a, b = c.up(), c.right()
	case 'J':
		a, b = c.up(), c.left()
	case '-':
		a, b = c.left(), c.right()
	case '|':
		a, b = c.up(), c.down()
	default:
		panic("setting to invalid value")
	}
	aPid := grid.pids[a.i][a.j]
	bPid := grid.pids[b.i][b.j]
	var pid int
	if aPid == 0 && bPid == 0 {
		pid = grid.newPid()
	} else if aPid == 0 || bPid == 0 {
		pid = aPid + bPid
	} else {
		if aPid == bPid && len(grid.pidToCs) != 1 {
			// Don't set: not allowed to have closed curves
			// exception: if this is the last one!!
			return false
		}
		grid.pidToCs[aPid] = append(grid.pidToCs[aPid], grid.pidToCs[bPid]...)
		for _, bElem := range grid.pidToCs[bPid] {
			grid.pids[bElem.i][bElem.j] = aPid
		}
		delete(grid.pidToCs, bPid)
		pid = aPid
	}
	grid.pids[c.i][c.j] = pid
	grid.pidToCs[pid] = append(grid.pidToCs[pid], c)
	grid.r[c.i][c.j] = v
	return true
}

func (grid *Grid) cost() int {
	var total int
	for i, line := range grid.r {
		for j, c := range line {
			m := microseconds(c)
			total += (1 + i + 1000*j) * m
		}
	}
	return total
}

func (grid *Grid) possibleValues(c C) []byte {
	if grid.get(c) != '.' {
		return nil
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
		adj := grid.get(c.down())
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
		adj := grid.get(c.right())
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
		adj := grid.get(c.up())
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
		adj := grid.get(c.left())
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
		numRequired = 2
		requiredSet = 1 + 2 + 4 + 8 - blockedSet
	}
	if numRequired != 2 {
		// blocked, required < 2
		// so 4 possibilities
		// 1 blocked, 1 required: 2 values for the square
		// We don't need to consider this in full generality:
		// just find the top left '.' and then try the two possibilities
		return nil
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
	return []byte{new}
}

func (grid *Grid) get(c C) byte {
	i, j := c.i, c.j
	if i < 0 || i >= len(grid.r) || j < 0 || j >= len(grid.r) {
		// If the square is actually outside the grid it is
		// functionally a block
		return '#'
	} else {
		return grid.r[i][j]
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
	grid := parseInput(s)

	for i, line := range grid.r {
		for j := range line {
			grid.tryUpdate(C{i, j})
		}
	}

	seen := map[C]bool{}
	var regions [][]C
	for i := range grid.r {
		for j := range grid.r {
			c := C{i, j}
			if grid.get(c) != '.' || seen[c] {
				continue
			}
			var m []C
			stack := []C{c}
			for len(stack) > 0 {
				c := stack[len(stack)-1]
				stack = stack[0 : len(stack)-1]
				if grid.get(c) != '.' || seen[c] {
					continue
				}
				m = append(m, c)
				seen[c] = true
				stack = append(stack, c.down(), c.left(), c.right(), c.up())
			}
			slices.SortFunc(m, func(a, b C) int {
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
			regions = append(regions, m)
		}
	}

	for range 4 {
		for _, region := range regions {
			grids := []Grid{grid.clone()}
			for _, c := range region {
				var newGrids []Grid
				for _, grid := range grids {
					/*
							}
						}
						//outer:
						for i := range grid.r {
							for j := range grid.r {
								c := C{i, j}
					*/
					if grid.get(c) != '.' {
						newGrids = append(newGrids, grid)
						continue
					}
					// The up and left positions can't be . (otherwise we would have seen them)
					// They can't be both blocked, otherwise this position would be determined.
					// Can't both be required, same reason
					// So there are 1 required, 1 blocked
					var a, b byte
					switch grid.get(c.up()) {
					case '#', 'L', 'J', '-':
						// top is blocked
						a, b = '-', '7'
					case '|', '7', 'F':
						// top is required
						a, b = '|', 'L'
					}

					grid1 := grid.clone()
					grid1.set(c, a)
					grid1Legal := grid1.tryUpdate(c.right()) && grid1.tryUpdate(c.down())

					grid2 := grid.clone()
					grid2.set(c, b)
					grid2Legal := grid2.tryUpdate(c.right()) && grid2.tryUpdate(c.down())

					if grid1Legal {
						newGrids = append(newGrids, grid1)
						// grid = grid1
					}
					if grid2Legal {
						newGrids = append(newGrids, grid2)
						// grid = grid2
					}

					if !grid1Legal && !grid2Legal {
						// fmt.Printf("no legal solution (%c or %c)\n", a, b)
					}
					if grid1Legal && grid2Legal {
						// fmt.Printf("two solutions %c %c\n", a, b)
					}
					// break outer
					// find the two possibilities
					// clone the grid and then to tryUpdate on the right and down
					// if it works then we're good
				}
				grids = newGrids
			}
			if len(grids) == 1 {
				grid = grids[0]
			}
		}
	}

	grids := []Grid{grid}
	for _, region := range regions {
		for _, c := range region {
			var newGrids []Grid
			for _, grid := range grids {
				/*
						}
					}
					//outer:
					for i := range grid.r {
						for j := range grid.r {
							c := C{i, j}
				*/
				if grid.get(c) != '.' {
					newGrids = append(newGrids, grid)
					continue
				}
				// The up and left positions can't be . (otherwise we would have seen them)
				// They can't be both blocked, otherwise this position would be determined.
				// Can't both be required, same reason
				// So there are 1 required, 1 blocked
				var a, b byte
				switch grid.get(c.up()) {
				case '#', 'L', 'J', '-':
					// top is blocked
					a, b = '-', '7'
				case '|', '7', 'F':
					// top is required
					a, b = '|', 'L'
				}

				grid1 := grid.clone()
				grid1.set(c, a)
				grid1Legal := grid1.tryUpdate(c.right()) && grid1.tryUpdate(c.down())

				grid2 := grid.clone()
				grid2.set(c, b)
				grid2Legal := grid2.tryUpdate(c.right()) && grid2.tryUpdate(c.down())

				if grid1Legal {
					newGrids = append(newGrids, grid1)
					// grid = grid1
				}
				if grid2Legal {
					newGrids = append(newGrids, grid2)
					// grid = grid2
				}

				if !grid1Legal && !grid2Legal {
					// fmt.Printf("no legal solution (%c or %c)\n", a, b)
				}
				if grid1Legal && grid2Legal {
					// fmt.Printf("two solutions %c %c\n", a, b)
				}
				// break outer
				// find the two possibilities
				// clone the grid and then to tryUpdate on the right and down
				// if it works then we're good
			}
			grids = newGrids
		}
	}
	for _, grid := range grids {
		if grid.valid() {
			return grid.cost()
		}

	}
	panic("no solution")
}

func (grid *Grid) valid() bool {
	if len(grid.pidToCs) != 1 {
		return false
	}
	for i := range grid.r {
		for j := range grid.r {
			c := C{i, j}
			if grid.r[i][j] == '.' {
				return false
			}
			var connectsD bool
			var connectsL bool
			var connectsU bool
			var connectsR bool
			switch grid.get(c) {
			case '#':
				continue
			case '|':
				connectsU = true
				connectsD = true
			case '-':
				connectsL = true
				connectsR = true
			case 'L':
				connectsU = true
				connectsR = true
			case '7':
				connectsL = true
				connectsD = true
			case 'F':
				connectsD = true
				connectsR = true
			case 'J':
				connectsL = true
				connectsU = true
			}
			{
				d := grid.get(c.down())
				dConnectsUp := d == '|' || d == 'L' || d == 'J'
				if connectsD && !dConnectsUp {
					return false
				}
			}
			{
				r := grid.get(c.right())
				rConnectsLeft := r == '-' || r == '7' || r == 'J'
				if connectsR && !rConnectsLeft {
					return false
				}
			}
			{
				l := grid.get(c.left())
				lConnectsRight := l == '-' || l == 'L' || l == 'F'
				if connectsL && !lConnectsRight {
					return false
				}
			}
			{
				u := grid.get(c.up())
				uConnectsDown := u == '|' || u == 'F' || u == '7'
				if connectsU && !uConnectsDown {
					return false
				}
			}
		}
	}

	return true
}
