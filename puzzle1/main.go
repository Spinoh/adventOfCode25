package main

import (
	"errors"
	"fmt"
	"path/filepath"
	"strconv"

	"adventOfCode25/shared"
)

var ErrInvalidLine = errors.New("invalid line")

func main() {
	path := filepath.Clean("./puzzle1/input")

	knob := NewKnob()

	lineCh, err := shared.BufferFileReader(path)
	if err != nil {
		panic(err)
	}

	var occurrencesOfZero, linesRead, passedByZero int

	for line := range lineCh {
		linesRead++

		err = knob.TurnInstruction(line)
		if err != nil {
			panic(err)
		}

		if knob.CurrentValue() == 0 {
			occurrencesOfZero++
		}

		passedByZero += knob.PassedByZero()
	}

	fmt.Printf("lines read: %d\n", linesRead)
	fmt.Printf("knob with %d occurrences of zero\n", occurrencesOfZero)
	fmt.Printf("knob with %d passed by zero\n", passedByZero)
}

func parseLine(line string) (int, error) {
	direction := line[0]
	if direction == 'L' {
		val, err := strconv.Atoi(line[1:])
		if err != nil {
			return 0, err
		}

		return -val, nil
	}

	if direction == 'R' {
		val, err := strconv.Atoi(line[1:])
		if err != nil {
			return 0, err
		}

		return val, nil
	}

	return 0, ErrInvalidLine
}

const defaultInitialPosition = 50

type Knob struct {
	currentValue     int
	min              int
	max              int
	timesPassingZero int
}

func NewKnob() *Knob {
	return NewKnobWithInitialPosition(defaultInitialPosition)
}

func NewKnobWithInitialPosition(initialPos int) *Knob {
	return &Knob{currentValue: initialPos, min: 0, max: 100}
}

func (k *Knob) TurnInstruction(instruction string) error {
	value, err := parseLine(instruction)
	if err != nil {
		return err
	}

	if value < 0 {
		k.TurnLeft(value * -1)
	} else {
		k.TurnRight(value)
	}

	return nil
}

func (k *Knob) TurnLeft(count int) {
	pointedAtZero := 0
	newPosition := k.currentValue - count
	startedAtZero := k.currentValue == k.min
	firstIteration := true

	for newPosition < k.min || newPosition > k.max {
		if !firstIteration || !startedAtZero {
			pointedAtZero++
		}
		firstIteration = false

		newPosition += k.max
	}

	if newPosition == k.min {
		pointedAtZero++
	}

	k.currentValue = newPosition
	k.timesPassingZero = pointedAtZero
}

func (k *Knob) TurnRight(count int) {
	pointedAtZero := 0
	newPosition := k.currentValue + count

	for newPosition >= k.max {
		if newPosition != k.max {
			pointedAtZero++
		}

		newPosition -= k.max
	}

	if newPosition == k.min {
		pointedAtZero++
	}

	k.currentValue = newPosition
	k.timesPassingZero = pointedAtZero
}

func (k *Knob) CurrentValue() int {
	return k.currentValue
}

func (k *Knob) PassedByZero() int {
	return k.timesPassingZero
}
