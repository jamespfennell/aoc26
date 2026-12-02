package day2

import (
	"fmt"
	"os"
)

type Color int

const (
	Red Color = iota
	Orange
	Yellow
	Green
	Blue
	Violet
)

func Run() error {
	// Read the entire file into a []byte
	content, err := os.ReadFile("inputs/day_2.txt")
	if err != nil {
		return err
	}
	d := 0
	color := Red
	m := map[Color]int{}
	m[color] = 1
colors:
	for _, c := range string(content) {
		var next Color
		switch c {
		case 'r':
			next = Red
		case 'o':
			next = Orange
		case 'y':
			next = Yellow
		case 'g':
			next = Green
		case 'b':
			next = Blue
		case 'v':
			next = Violet
		case '\n':
			break colors
		default:
			return fmt.Errorf("unexpected character in input: %c", c)
		}
		m[next] = m[next] + 1
		diff := int(next - color)
		// fmt.Printf("%c diff %d\n", c, diff)
		if diff > 0 {
			d += diff
		} else {
			d += 6 + diff
		}
		color = next
	}
	fmt.Println("problem 1", d)

	d2 := 0
	d2 += (m[Red] - 1) * 6
	prev := Red
	for _, next := range []Color{
		Violet,
		Blue,
		Green,
		Yellow,
		Orange,
	} {
		if m[next] == 0 {
			continue
		}
		diff := int(next - prev)
		if diff > 0 {
			d2 += diff
		} else {
			d2 += 6 + diff
		}
		d2 += (m[next] - 1) * 6
		prev = next
	}
	fmt.Println("problem 2", d2)
	return nil
}
