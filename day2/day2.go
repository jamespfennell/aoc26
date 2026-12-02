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
		diff := int(next - color)
		// fmt.Printf("%c diff %d\n", c, diff)
		if diff > 0 {
			d += diff
		} else {
			d += 6 + diff
		}
		color = next
	}
	// 8729 too big
	// 3187 too small
	fmt.Println("problem 1", d)
	return nil
}
