package main

import (
	"fmt"
	"log"

	"github.com/jamespfennell/aoc26/day1"
	"github.com/jamespfennell/aoc26/day10"
	"github.com/jamespfennell/aoc26/day11"
	"github.com/jamespfennell/aoc26/day12"
	"github.com/jamespfennell/aoc26/day2"
	"github.com/jamespfennell/aoc26/day3"
	"github.com/jamespfennell/aoc26/day4"
	"github.com/jamespfennell/aoc26/day5"
	"github.com/jamespfennell/aoc26/day6"
	"github.com/jamespfennell/aoc26/day7"
	"github.com/jamespfennell/aoc26/day8"
	"github.com/jamespfennell/aoc26/day9"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	for i, run := range []func() error{
		day1.Run,
		day2.Run,
		day3.Run,
		day4.Run,
		day5.Run,
		day6.Run,
		day7.Run,
		day8.Run,
		day9.Run,
		day10.Run,
		day11.Run,
		day12.Run,
	} {
		fmt.Println("Day", i+1)
		if err := run(); err != nil {
			return err
		}
	}
	return nil
}
