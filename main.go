package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	// Read the entire file into a []byte
	content, err := os.ReadFile("input_day_1.txt")
	if err != nil {
		return err
	}
	m := map[int]int{}
	for line := range strings.Lines(string(content)) {
		num, err := strconv.Atoi(strings.TrimSpace(line))
		if err != nil {
			return err
		}
		m[num] = m[num] + 1
	}
	hist := [][]int{}
	for k, v := range m {
		for len(hist) <= v {
			hist = append(hist, []int{})
		}
		hist[v] = append(hist[v], k)
	}
	ans1 := hist[7][0] * hist[6][0] * hist[6][1]
	fmt.Println(ans1)
	ans2 := hist[1][0] * hist[1][1] * hist[2][0]
	fmt.Println(ans2)
	return nil
}
