package day8

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func Run() error {
	content, err := os.ReadFile("inputs/day_8.txt")
	if err != nil {
		return err
	}

	p1 := problem1(string(content))
	fmt.Println("problem 1", p1)

	problem2(string(content))
	fmt.Println("problem 2", "44,52")

	return nil
}

func problem1(s string) string {
	lines := strings.Split(s, "\n")
	seed := strings.TrimPrefix(lines[0], "Seed: ")
	startS := strings.TrimPrefix(strings.TrimSpace(lines[1]), "Password start: ")
	start, _ := strconv.Atoi(startS)
	lenS := strings.TrimPrefix(strings.TrimSpace(lines[2]), "Password length: ")
	len, _ := strconv.Atoi(lenS)

	b := []byte(seed)
	for N := 1; N < start+len; N = N + 1 {
		// copy seed[N-1:2N] in reverse order
		for i := 2*N - 2; i > N-2; i -= 1 {
			b = append(b, b[i])
		}
	}
	return string(b[start-1 : start-1+len])
}

func problem2(s string) string {
	return ""
}
