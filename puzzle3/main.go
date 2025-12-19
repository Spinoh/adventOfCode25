package main

import (
	"fmt"
	"math/big"
	"path/filepath"
	"strings"

	"adventOfCode25/shared"
)

func main() {
	path := filepath.Clean("./puzzle3/input")

	lines, err := shared.LoadFile(path)
	if err != nil {
		panic(err)
	}

	result := solve(lines, 2)
	fmt.Printf("\nTotal output joltage: %d\n", result)

	result2 := solve(lines, 12)
	fmt.Printf("\nTotal output joltage (12 digits): %d\n", result2)
}

func maxJoltageForBank(bank string, numDigits int) string {
	n := len(bank)
	numToRemove := n - numDigits

	if numToRemove <= 0 {
		return bank
	}

	stack := []byte{}

	for i := 0; i < n; i++ {
		digit := bank[i]

		for len(stack) > 0 && numToRemove > 0 && stack[len(stack)-1] < digit {
			stack = stack[:len(stack)-1]
			numToRemove--
		}

		stack = append(stack, digit)
	}

	stack = stack[:len(stack)-numToRemove]

	return string(stack)
}

func solve(lines []string, numDigits int) *big.Int {
	total := big.NewInt(0)

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		maxJoltage := maxJoltageForBank(line, numDigits)
		fmt.Printf("%s -> %s\n", line, maxJoltage)

		joltageNum := new(big.Int)
		joltageNum.SetString(maxJoltage, 10)
		total.Add(total, joltageNum)
	}

	return total
}
