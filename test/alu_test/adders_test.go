package main

import (
	"nand2tetris/src/alu"
	"nand2tetris/src/gates"
	"testing"
)

func TestHalfAdder(t *testing.T) {
	alu := &alu.ALU{}

	// Test case 1: in1 = false, in2 = false
	in1 := gates.Bit(false)
	in2 := gates.Bit(false)
	expectedSum := gates.Bit(false)
	expectedCarry := gates.Bit(false)
	actualSum, actualCarry := alu.HalfAdder(in1, in2)
	if actualSum != expectedSum || actualCarry != expectedCarry {
		t.Errorf("Expected HalfAdder(%v, %v) = sum: %v, carry: %v; got sum: %v, carry: %v",
			in1, in2, expectedSum, expectedCarry, actualSum, actualCarry)
	}

	// Test case 2: in1 = false, in2 = true
	in1 = gates.Bit(false)
	in2 = gates.Bit(true)
	expectedSum = gates.Bit(true)
	expectedCarry = gates.Bit(false)
	actualSum, actualCarry = alu.HalfAdder(in1, in2)
	if actualSum != expectedSum || actualCarry != expectedCarry {
		t.Errorf("Expected HalfAdder(%v, %v) = sum: %v, carry: %v; got sum: %v, carry: %v",
			in1, in2, expectedSum, expectedCarry, actualSum, actualCarry)
	}

	// Test case 3: in1 = true, in2 = false
	in1 = gates.Bit(true)
	in2 = gates.Bit(false)
	expectedSum = gates.Bit(true)
	expectedCarry = gates.Bit(false)
	actualSum, actualCarry = alu.HalfAdder(in1, in2)
	if actualSum != expectedSum || actualCarry != expectedCarry {
		t.Errorf("Expected HalfAdder(%v, %v) = sum: %v, carry: %v; got sum: %v, carry: %v",
			in1, in2, expectedSum, expectedCarry, actualSum, actualCarry)
	}

	// Test case 4: in1 = true, in2 = true
	in1 = gates.Bit(true)
	in2 = gates.Bit(true)
	expectedSum = gates.Bit(false)
	expectedCarry = gates.Bit(true)
	actualSum, actualCarry = alu.HalfAdder(in1, in2)
	if actualSum != expectedSum || actualCarry != expectedCarry {
		t.Errorf("Expected HalfAdder(%v, %v) = sum: %v, carry: %v; got sum: %v, carry: %v",
			in1, in2, expectedSum, expectedCarry, actualSum, actualCarry)
	}
}
