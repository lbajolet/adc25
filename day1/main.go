package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type direction int

const (
	Left direction = iota
	Right
)

type coord struct {
	direction direction
	total     int
}

func readInput(file string) []coord {
	conts, err := os.ReadFile(file)
	if err != nil {
		panic(fmt.Sprintf("failed to read input: %s\n", err))
	}

	coords := []coord{}

	lines := strings.Split(string(conts), "\n")
	for _, line := range lines {
		if line == "" {
			continue
		}
		dir := line[:1]
		total := line[1:]
		var direct direction
		switch dir {
		case "L":
			direct = Left
		case "R":
			direct = Right
		default:
			panic(fmt.Sprintf("unsupported direction %q\n", dir))
		}
		t, err := strconv.Atoi(total)
		if err != nil {
			panic(fmt.Sprintf("failed to convert total %q: %s", total, err))
		}

		coords = append(coords, coord{
			direction: direct,
			total:     t,
		})
	}

	return coords
}

type state struct {
	hadZero int
	currPos int
}

func (s *state) apply1(c coord) {
	switch c.direction {
	case Left:
		s.currPos -= c.total
	case Right:
		s.currPos += c.total
	default:
		panic("apply: Unsupported direction")
	}
	for s.currPos < 0 {
		s.currPos += 100
	}
	if s.currPos >= 100 {
		s.currPos %= 100
	}

	if s.currPos == 0 {
		s.hadZero++
	}
}

func (s *state) apply2(c coord) {
	for i := 0; i < c.total; i++ {
		switch c.direction {
		case Left:
			s.currPos--
		case Right:
			s.currPos++
		}

		if s.currPos < 0 {
			s.currPos += 100
		}

		if s.currPos >= 100 {
			s.currPos -= 100
		}

		if s.currPos == 0 {
			s.hadZero++
		}
	}
}

func main() {
	coords := readInput(os.Args[1])
	state1 := &state{
		hadZero: 0,
		currPos: 50,
	}

	for _, coord := range coords {
		state1.apply1(coord)
	}

	fmt.Printf("apply 1 - found 0 %d times\n", state1.hadZero)

	state2 := &state{
		hadZero: 0,
		currPos: 50,
	}

	for _, coord := range coords {
		state2.apply2(coord)
	}

	fmt.Printf("apply 2 - found 0 %d times\n", state2.hadZero)
}
