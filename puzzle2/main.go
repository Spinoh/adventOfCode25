package main

import (
	"path/filepath"
	"strconv"
	"strings"

	"adventOfCode25/shared"
)

func main() {
	path := filepath.Clean("./puzzle2/input")

	inputSlice, err := shared.LoadFile(path)
	if err != nil {
		panic(err)
	}

	input := strings.Join(inputSlice, "")

	result := solve(input)
	println("Result:", result)

	result2 := solveV2(input)
	println("Result V2:", result2)
}

func solve(input string) int {
	ranges := strings.Split(input, ",")
	totalSum := 0

	for _, r := range ranges {
		parts := strings.Split(strings.TrimSpace(r), "-")
		start, _ := strconv.Atoi(parts[0])
		end, _ := strconv.Atoi(parts[1])

		totalSum += getSumOfInvalidIDsInRange(start, end, isInvalid)
	}

	return totalSum
}

func solveV2(input string) int {
	ranges := strings.Split(input, ",")
	totalSum := 0

	for _, r := range ranges {
		parts := strings.Split(strings.TrimSpace(r), "-")
		start, _ := strconv.Atoi(parts[0])
		end, _ := strconv.Atoi(parts[1])

		totalSum += getSumOfInvalidIDsInRange(start, end, isInvalidV2)
	}

	return totalSum
}

func getSumOfInvalidIDsInRange(start, end int, validator func(int) bool) int {
	sum := 0

	for i := start; i <= end; i++ {
		if validator(i) {
			sum += i
		}
	}

	return sum
}

func isInvalid(n int) bool {
	s := strconv.Itoa(n)
	length := len(s)

	if length%2 != 0 {
		return false
	}

	half := length / 2
	firstHalf := s[:half]
	secondHalf := s[half:]

	return firstHalf == secondHalf
}

func isInvalidV2(n int) bool {
	s := strconv.Itoa(n)
	length := len(s)

	for patternLen := 1; patternLen <= length/2; patternLen++ {
		if length%patternLen != 0 {
			continue
		}

		pattern := s[:patternLen]

		isRepeated := true
		for i := patternLen; i < length; i += patternLen {
			if s[i:i+patternLen] != pattern {
				isRepeated = false
				break
			}
		}

		if isRepeated {
			return true
		}
	}

	return false
}
