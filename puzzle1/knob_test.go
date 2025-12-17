package main

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTurnLeft(t *testing.T) {
	testNameFmt := "starting at %d to turn %d left expecting %d"

	tests := []struct {
		startPosition int
		turnValue     int
		expectedPos   int
	}{
		{
			startPosition: 50,
			turnValue:     30,
			expectedPos:   20,
		},
		{
			startPosition: 50,
			turnValue:     120,
			expectedPos:   30,
		},
	}

	for _, test := range tests {
		t.Run(
			fmt.Sprintf(testNameFmt, test.startPosition, test.turnValue, test.expectedPos), func(t *testing.T) {
				knob := NewKnob()

				knob.TurnLeft(test.turnValue)

				assert.Equal(t, test.expectedPos, knob.CurrentValue())
			},
		)
	}
}

func TestTurnRight(t *testing.T) {
	testNameFmt := "starting at %d to turn %d left expecting %d"

	tests := []struct {
		startPosition int
		turnValue     int
		expectedPos   int
	}{
		{
			startPosition: 50,
			turnValue:     30,
			expectedPos:   80,
		},
		{
			startPosition: 50,
			turnValue:     120,
			expectedPos:   70,
		},
	}

	for _, test := range tests {
		t.Run(
			fmt.Sprintf(testNameFmt, test.startPosition, test.turnValue, test.expectedPos), func(t *testing.T) {
				knob := NewKnob()

				knob.TurnRight(test.turnValue)

				assert.Equal(t, test.expectedPos, knob.CurrentValue())
			},
		)
	}
}

func TestPuzzle(t *testing.T) {
	testNameFmt := "starting at %d with instruction %s expecting %d"

	tests := []struct {
		instruction   string
		startPosition int
		expectedPos   int
	}{
		{startPosition: 50, instruction: "L68", expectedPos: 82},
		{startPosition: 82, instruction: "L30", expectedPos: 52},
		{startPosition: 52, instruction: "R48", expectedPos: 0},
		{startPosition: 0, instruction: "L5", expectedPos: 95},
		{startPosition: 95, instruction: "R60", expectedPos: 55},
		{startPosition: 55, instruction: "L55", expectedPos: 0},
		{startPosition: 0, instruction: "L1", expectedPos: 99},
		{startPosition: 99, instruction: "L99", expectedPos: 0},
		{startPosition: 0, instruction: "R14", expectedPos: 14},
		{startPosition: 14, instruction: "L82", expectedPos: 32},
	}

	for _, test := range tests {
		t.Run(
			fmt.Sprintf(testNameFmt, test.startPosition, test.instruction, test.expectedPos), func(t *testing.T) {
				knob := NewKnobWithInitialPosition(test.startPosition)

				err := knob.TurnInstruction(test.instruction)
				assert.NoError(t, err)

				assert.Equal(t, test.expectedPos, knob.CurrentValue())
			},
		)
	}
}

func TestPuzzlePart2(t *testing.T) {
	testNameFmt := "starting at %d with instruction %s expecting %d zeros pass by"

	tests := []struct {
		instruction   string
		startPosition int
		expectedZeros int
	}{
		{startPosition: 50, instruction: "L68", expectedZeros: 1},
		{startPosition: 82, instruction: "L30", expectedZeros: 0},
		{startPosition: 52, instruction: "R48", expectedZeros: 1},
		{startPosition: 0, instruction: "L5", expectedZeros: 0},
		{startPosition: 95, instruction: "R60", expectedZeros: 1},
		{startPosition: 55, instruction: "L55", expectedZeros: 1},
		{startPosition: 0, instruction: "L1", expectedZeros: 0},
		{startPosition: 99, instruction: "L99", expectedZeros: 1},
		{startPosition: 0, instruction: "R14", expectedZeros: 0},
		{startPosition: 14, instruction: "L82", expectedZeros: 1},
	}

	for _, test := range tests {
		t.Run(
			fmt.Sprintf(testNameFmt, test.startPosition, test.instruction, test.expectedZeros), func(t *testing.T) {
				knob := NewKnobWithInitialPosition(test.startPosition)

				err := knob.TurnInstruction(test.instruction)
				assert.NoError(t, err)

				assert.Equal(t, test.expectedZeros, knob.timesPassingZero)
			},
		)
	}
}

func TestPassingZeroEdgeCases(t *testing.T) {
	testNameFmt := "start=%d, %s -> pos=%d, zeros=%d"

	tests := []struct {
		instruction   string
		startPosition int
		expectedPos   int
		expectedZeros int
	}{
		// Starting at 0, turning left multiple rotations (the bug we fixed)
		{startPosition: 0, instruction: "L100", expectedPos: 0, expectedZeros: 1},
		{startPosition: 0, instruction: "L200", expectedPos: 0, expectedZeros: 2},
		{startPosition: 0, instruction: "L300", expectedPos: 0, expectedZeros: 3},
		{startPosition: 0, instruction: "L150", expectedPos: 50, expectedZeros: 1},

		// Starting at 0, turning right multiple rotations
		{startPosition: 0, instruction: "R100", expectedPos: 0, expectedZeros: 1},
		{startPosition: 0, instruction: "R200", expectedPos: 0, expectedZeros: 2},
		{startPosition: 0, instruction: "R300", expectedPos: 0, expectedZeros: 3},
		{startPosition: 0, instruction: "R150", expectedPos: 50, expectedZeros: 1},

		// Large turns from middle position
		{startPosition: 40, instruction: "L300", expectedPos: 40, expectedZeros: 3},
		{startPosition: 50, instruction: "L200", expectedPos: 50, expectedZeros: 2},
		{startPosition: 50, instruction: "R200", expectedPos: 50, expectedZeros: 2},

		// Boundary positions
		{startPosition: 99, instruction: "R1", expectedPos: 0, expectedZeros: 1},
		{startPosition: 99, instruction: "R2", expectedPos: 1, expectedZeros: 1},
		{startPosition: 1, instruction: "L1", expectedPos: 0, expectedZeros: 1},
		{startPosition: 1, instruction: "L2", expectedPos: 99, expectedZeros: 1},

		// No wrap cases
		{startPosition: 50, instruction: "L10", expectedPos: 40, expectedZeros: 0},
		{startPosition: 50, instruction: "R10", expectedPos: 60, expectedZeros: 0},
		{startPosition: 50, instruction: "L50", expectedPos: 0, expectedZeros: 1},
		{startPosition: 50, instruction: "R50", expectedPos: 0, expectedZeros: 1},
	}

	for _, test := range tests {
		t.Run(
			fmt.Sprintf(testNameFmt, test.startPosition, test.instruction, test.expectedPos, test.expectedZeros), func(t *testing.T) {
				knob := NewKnobWithInitialPosition(test.startPosition)

				err := knob.TurnInstruction(test.instruction)
				assert.NoError(t, err)

				assert.Equal(t, test.expectedPos, knob.CurrentValue(), "position mismatch")
				assert.Equal(t, test.expectedZeros, knob.timesPassingZero, "zeros mismatch")
			},
		)
	}
}
