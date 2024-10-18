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

func TestFullAdder(t *testing.T) {
	al := &alu.ALU{}

	// Test case 1: in1 = false, in2 = false, carry = false
	in1 := gates.Bit(false)
	in2 := gates.Bit(false)
	carry := gates.Bit(false)
	expectedSum := gates.Bit(false)
	expectedCarry := gates.Bit(false)
	actualSum, actualCarry := al.FullAdder(in1, in2, carry)
	if actualSum != expectedSum || actualCarry != expectedCarry {
		t.Errorf("Expected FullAdder(%v, %v, %v) = sum: %v, carry: %v; got sum: %v, carry: %v",
			in1, in2, carry, expectedSum, expectedCarry, actualSum, actualCarry)
	}

	// Test case 2: in1 = false, in2 = true, carry = false
	in1 = gates.Bit(false)
	in2 = gates.Bit(true)
	carry = gates.Bit(false)
	expectedSum = gates.Bit(true)
	expectedCarry = gates.Bit(false)
	actualSum, actualCarry = al.FullAdder(in1, in2, carry)
	if actualSum != expectedSum || actualCarry != expectedCarry {
		t.Errorf("Expected FullAdder(%v, %v, %v) = sum: %v, carry: %v; got sum: %v, carry: %v",
			in1, in2, carry, expectedSum, expectedCarry, actualSum, actualCarry)
	}

	// Test case 3: in1 = true, in2 = false, carry = true
	in1 = gates.Bit(true)
	in2 = gates.Bit(false)
	carry = gates.Bit(true)
	expectedSum = gates.Bit(false)
	expectedCarry = gates.Bit(true)
	actualSum, actualCarry = al.FullAdder(in1, in2, carry)
	if actualSum != expectedSum || actualCarry != expectedCarry {
		t.Errorf("Expected FullAdder(%v, %v, %v) = sum: %v, carry: %v; got sum: %v, carry: %v",
			in1, in2, carry, expectedSum, expectedCarry, actualSum, actualCarry)
	}

	// Test case 4: in1 = true, in2 = true, carry = true
	in1 = gates.Bit(true)
	in2 = gates.Bit(true)
	carry = gates.Bit(true)
	expectedSum = gates.Bit(true)
	expectedCarry = gates.Bit(true)
	actualSum, actualCarry = al.FullAdder(in1, in2, carry)
	if actualSum != expectedSum || actualCarry != expectedCarry {
		t.Errorf("Expected FullAdder(%v, %v, %v) = sum: %v, carry: %v; got sum: %v, carry: %v",
			in1, in2, carry, expectedSum, expectedCarry, actualSum, actualCarry)
	}
}
