package main

import (
	"log"

	"github.com/jamespfennell/aoc26/day1"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	return day1.Run()
}
