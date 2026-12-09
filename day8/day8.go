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

	p2 := problem2(string(content))
	fmt.Println("problem 2", p2)

	return nil
}

func parseInput(s string) (string, int, int) {
	lines := strings.Split(s, "\n")
	seed := strings.TrimPrefix(lines[0], "Seed: ")
	startS := strings.TrimPrefix(strings.TrimSpace(lines[1]), "Password start: ")
	start, _ := strconv.Atoi(startS)
	lenS := strings.TrimPrefix(strings.TrimSpace(lines[2]), "Password length: ")
	len, _ := strconv.Atoi(lenS)
	return seed, start, len
}

func problem1(s string) string {
	seed, start, l := parseInput(s)

	// use 0 based indexing
	start -= 1

	var b strings.Builder
	for i := start; i < start+l; i += 1 {
		b.WriteByte(calcChar(seed, i))
	}
	return b.String()
}

func solveInefficient(seed string, start int, l int) string {
	b := []byte(seed)
	for N := 1; len(b) < start+l; N = N + 1 {
		// copy seed[N-1:2N] in reverse order
		for i := 2*N - 2; i > N-2; i -= 1 {
			fmt.Printf("b[%d] = b[%d] (N=%d)\n", len(b), i, N)
			b = append(b, b[i])
		}
	}
	return string(b[start-1 : start-1+l])
}

func problem2(s string) string {
	seed, start, l := parseInput(s)
	start += 100000000000000

	// use 0 based indexing
	start -= 1

	var b strings.Builder
	for i := start; i < start+l; i += 1 {
		b.WriteByte(calcChar(seed, i))
	}
	return b.String()
}

func calcChar(seed string, i int) byte {
	nIters := 0
	// The goal is to find b[i]
	// At each iteration we find j such that b[j]=b[i],
	// and eventually j < len(seed) and then b[i]=b[j]=seed[j].
	// Because j = O(sqrt(i)), we can do this fast.
	for i >= len(seed) {
		// write i = len(seed) + offset
		// offset is indexing into the part of b that was generated recursively
		// using the steps.
		offset := i - len(seed)
		// We next find N which is the step at which b[i] was generated
		// it satisfies N(N-1)/2 <= offset < (N+1)N/2
		N := 1
		for ; N*(N+1)/2 <= offset; N += 1 {

		}

		// At step N we populated N values of b in the range
		// [len(seed) + N*(N-1)/2, len(seed) + N*(N+1)/2)
		// The N values were b[N-1],...,b[2N-2] but reversed.
		// We start with N-1 because N usings 1-based indexing.
		// e.g. b[len(seed) + N*(N+1)/2 -1] = b[N-1]
		// e.g. b[len(seed) + N*(N+1)/2 -2] = b[N-1 +1]
		// e.g. b[len(seed) + N*(N+1)/2 -3] = b[N-1 +2]
		// ...
		// e.g. b[len(seed) + N*(N+1)/2 -k-1] = b[N-1 +k]
		//
		// for k=0..N-1.
		//
		// We have i = len(seed) + offset = len(seed) + N*(N+1)/2 -k-1
		// and so k = N*(N+1)/2 - 1 - offset.
		//
		i = N - 1 + (N * (N + 1) / 2) - 1 - offset
		nIters += 1
		if nIters > 20 {
			panic("too many iterations")
		}
	}
	return seed[i]
}
