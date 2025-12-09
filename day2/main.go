package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

type interval struct {
	lowerBound  int
	higherBound int
}

func readIntervals(inputFile string) []interval {
	conts, err := os.ReadFile(inputFile)
	if err != nil {
		panic(fmt.Sprintf("failed to read input file: %s", err))
	}

	retIntervals := []interval{}
	intervals := strings.Split(strings.TrimSpace(string(conts)), ",")
	for _, intervalStr := range intervals {
		bounds := strings.Split(intervalStr, "-")
		lowerBound, err := strconv.Atoi(bounds[0])
		if err != nil {
			panic(fmt.Sprintf("failed to convert low bound: %s", err))
		}
		highBound, err := strconv.Atoi(bounds[1])
		if err != nil {
			panic(fmt.Sprintf("failed to convert high bound: %s", err))
		}

		retIntervals = append(retIntervals, interval{
			lowerBound:  lowerBound,
			higherBound: highBound,
		})
	}

	return retIntervals
}

func digitcount(val int) int {
	digits := 0
	for val > 0 {
		val /= 10
		digits++
	}
	return digits
}

func part1(intervals []interval) int {
	sequences := []int{}

	for _, interval := range intervals {
		for i := interval.lowerBound; i <= interval.higherBound; i++ {
			digits := digitcount(i)
			// ignore all even number of digits since they cannot have the sequence
			if digits%2 == 1 {
				continue
			}
			digits /= 2
			poweroften := int(math.Pow(float64(10), float64(digits)))
			lOp := i / poweroften
			rOp := i % poweroften
			if lOp == rOp {
				sequences = append(sequences, i)
			}
		}
	}

	total := 0
	for _, seq := range sequences {
		total += seq
	}

	return total
}

func isSequence(value int, digitCount int, splitDigits int) bool {
	// If we're above the total length of the original value, no
	// need to go further, this is not a valid sequence
	if splitDigits > digitCount {
		return false
	}

	// If we can't evenly split the value in equal length numbers, it cannot be a
	// sequence, so we go one depth lower
	if digitCount%splitDigits != 0 {
		return isSequence(value, digitCount, splitDigits+1)
	}

	splits := []int{}
	poweroften := int(math.Pow(10, float64(splitDigits)))

	originalValue := value

	for value > 0 {
		splits = append(splits, value%poweroften)
		value /= poweroften
	}

	if len(splits) == 1 {
		return false
	}

	for i := 0; i < len(splits)-1; i++ {
		if splits[i] != splits[i+1] {
			return isSequence(originalValue, digitCount, splitDigits+1)
		}
	}

	return true
}

func part2(intervals []interval) int {
	sequences := []int{}

	for _, interval := range intervals {
		for i := interval.lowerBound; i <= interval.higherBound; i++ {
			digits := digitcount(i)

			// Split the number in 1 digit, and go upwards from there
			if isSequence(i, digits, 1) {
				sequences = append(sequences, i)
			}
		}
	}

	total := 0
	for _, seq := range sequences {
		total += seq
	}

	return total
}

func main() {
	intervals := readIntervals(os.Args[1])

	fmt.Printf("Part1 final score: %d\n", part1(intervals))
	fmt.Printf("Part2 final score: %d\n", part2(intervals))
}
