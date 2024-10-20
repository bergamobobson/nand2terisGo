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

func TestAdd16(t *testing.T) {
	al := &alu.ALU{}

	// Test case 1: Adding two arrays of zeros
	in1 := [16]gates.Bit{}
	in2 := [16]gates.Bit{}
	expected := [16]gates.Bit{}
	actual := al.Add16(in1, in2)
	if actual != expected {
		t.Errorf("Expected Add16(%v, %v) = %v, got %v", in1, in2, expected, actual)
	}

	// Test case 2: Adding two arrays with different bits
	in1 = [16]gates.Bit{0: gates.Bit(true), 2: gates.Bit(true)} // 1010 (binary)
	in2 = [16]gates.Bit{1: gates.Bit(true), 2: gates.Bit(true)} // 0110 (binary)

	expected = [16]gates.Bit{}
	actual = al.Add16(in1, in2)
	if actual != expected {
		t.Errorf("Expected Add16(%v, %v) = %v, got %v", in1, in2, expected, actual)
	}

	// Test case 3: Adding arrays where carry will propagate
	in1 = [16]gates.Bit{0: gates.Bit(true), 1: gates.Bit(true), 2: gates.Bit(true), 3: gates.Bit(true)} // 1111 (binary)
	in2 = [16]gates.Bit{0: gates.Bit(true)}                                                             // 0001 (binary)

	expected = [16]gates.Bit{1: gates.Bit(true), 2: gates.Bit(true), 3: gates.Bit(true)} // 10000 (binary)
	actual = al.Add16(in1, in2)
	if actual != expected {
		t.Errorf("Expected Add16(%v, %v) = %v, got %v", in1, in2, expected, actual)
	}

	// Test case 4: Adding maximum possible value with 1
	in1 = [16]gates.Bit{
		0: gates.Bit(true), 1: gates.Bit(true), 2: gates.Bit(true), 3: gates.Bit(true),
		4: gates.Bit(true), 5: gates.Bit(true), 6: gates.Bit(true), 7: gates.Bit(true),
		8: gates.Bit(true), 9: gates.Bit(true), 10: gates.Bit(true), 11: gates.Bit(true),
		12: gates.Bit(true), 13: gates.Bit(true), 14: gates.Bit(true), 15: gates.Bit(true),
	}
	in2 = [16]gates.Bit{15: gates.Bit(true)} // Adding 1
	expected = [16]gates.Bit{}               // Result should be 0000...0000 (wrap around)
	actual = al.Add16(in1, in2)
	if actual != expected {
		t.Errorf("Expected Add16(%v, %v) = %v, got %v", in1, in2, expected, actual)
	}

}

func TestInc16(t *testing.T) {
	al := &alu.ALU{}

	// Test case 1: Adding two arrays of zeros
	in := [16]gates.Bit{}
	expected := [16]gates.Bit{15: gates.Bit(true)}
	actual := al.Inc16(in)
	if actual != expected {
		t.Errorf("Expected Inc16(%v) = %v, got %v", in, expected, actual)
	}

	// Test case 2: Adding two arrays with different bits
	in = [16]gates.Bit{0: gates.Bit(true), 2: gates.Bit(true)} // 1010 (binary)

	expected = [16]gates.Bit{0: gates.Bit(true), 2: gates.Bit(true), 15: gates.Bit(true)}
	actual = al.Inc16(in)
	if actual != expected {
		t.Errorf("Expected Inc16(%v) = %v, got %v", in, expected, actual)
	}

	// Test case 3: Adding arrays where carry will propagate
	in = [16]gates.Bit{15: gates.Bit(true)}
	expected = [16]gates.Bit{14: gates.Bit(true)}
	actual = al.Inc16(in)
	if actual != expected {
		t.Errorf("Expected Inc16(%v) = %v, got %v", in, expected, actual)
	}

	// Test case 4: Adding maximum possible value with 1
	in = [16]gates.Bit{
		0: gates.Bit(true), 1: gates.Bit(true), 2: gates.Bit(true), 3: gates.Bit(true),
		4: gates.Bit(true), 5: gates.Bit(true), 6: gates.Bit(true), 7: gates.Bit(true),
		8: gates.Bit(true), 9: gates.Bit(true), 10: gates.Bit(true), 11: gates.Bit(true),
		12: gates.Bit(true), 13: gates.Bit(true), 14: gates.Bit(true), 15: gates.Bit(true),
	}
	expected = [16]gates.Bit{} // Result should be 0000...0000 (wrap around)
	actual = al.Inc16(in)
	if actual != expected {
		t.Errorf("Expected Inc16(%v) = %v, got %v", in, expected, actual)
	}

}

func TestALUChip(t *testing.T) {
	al := &alu.ALU{}

	// Test case 1
	x := [16]gates.Bit{}
	y := [16]gates.Bit{0: gates.Bit(true), 1: gates.Bit(true), 2: gates.Bit(true), 3: gates.Bit(true), 4: gates.Bit(true), 5: gates.Bit(true), 6: gates.Bit(true), 7: gates.Bit(true), 8: gates.Bit(true), 9: gates.Bit(true), 10: gates.Bit(true), 11: gates.Bit(true), 12: gates.Bit(true), 13: gates.Bit(true), 14: gates.Bit(true), 15: gates.Bit(true)} // y = 1111111111111111
	zx, nx, zy, ny, f, no := gates.Bit(true), gates.Bit(false), gates.Bit(true), gates.Bit(false), gates.Bit(true), gates.Bit(false)
	expectedOut := [16]gates.Bit{} // Expected output: 0000000000000000
	actualOut, _, _ := al.ALUChip(x, y, zx, nx, zy, ny, f, no)
	if actualOut != expectedOut {
		t.Errorf("Test case 1 failed: Expected ALUChip out = %v, got %v", expectedOut, actualOut)
	}

	// Test case 2
	x = [16]gates.Bit{}
	y = [16]gates.Bit{0: gates.Bit(true), 1: gates.Bit(true), 2: gates.Bit(true), 3: gates.Bit(true), 4: gates.Bit(true), 5: gates.Bit(true), 6: gates.Bit(true), 7: gates.Bit(true), 8: gates.Bit(true), 9: gates.Bit(true), 10: gates.Bit(true), 11: gates.Bit(true), 12: gates.Bit(true), 13: gates.Bit(true), 14: gates.Bit(true), 15: gates.Bit(true)} // y = 1111111111111111
	zx, nx, zy, ny, f, no = gates.Bit(true), gates.Bit(true), gates.Bit(true), gates.Bit(true), gates.Bit(true), gates.Bit(true)
	expectedOut = [16]gates.Bit{15: gates.Bit(true)} // Expected output: 0000000000000001
	actualOut, _, _ = al.ALUChip(x, y, zx, nx, zy, ny, f, no)
	if actualOut != expectedOut {
		t.Errorf("Test case 2 failed: Expected ALUChip out = %v, got %v", expectedOut, actualOut)
	}

	// Test case 3
	x = [16]gates.Bit{}
	y = [16]gates.Bit{0: gates.Bit(true), 1: gates.Bit(true), 2: gates.Bit(true), 3: gates.Bit(true), 4: gates.Bit(true), 5: gates.Bit(true), 6: gates.Bit(true), 7: gates.Bit(true), 8: gates.Bit(true), 9: gates.Bit(true), 10: gates.Bit(true), 11: gates.Bit(true), 12: gates.Bit(true), 13: gates.Bit(true), 14: gates.Bit(true), 15: gates.Bit(true)} // y = 1111111111111111
	zx, nx, zy, ny, f, no = gates.Bit(true), gates.Bit(true), gates.Bit(true), gates.Bit(false), gates.Bit(true), gates.Bit(false)
	expectedOut = [16]gates.Bit{0: gates.Bit(true), 1: gates.Bit(true), 2: gates.Bit(true), 3: gates.Bit(true), 4: gates.Bit(true), 5: gates.Bit(true), 6: gates.Bit(true), 7: gates.Bit(true), 8: gates.Bit(true), 9: gates.Bit(true), 10: gates.Bit(true), 11: gates.Bit(true), 12: gates.Bit(true), 13: gates.Bit(true), 14: gates.Bit(true), 15: gates.Bit(true)} // Expected output: 1111111111111111
	actualOut, _, _ = al.ALUChip(x, y, zx, nx, zy, ny, f, no)
	if actualOut != expectedOut {
		t.Errorf("Test case 3 failed: Expected ALUChip out = %v, got %v", expectedOut, actualOut)
	}

	// Test case 4
	x = [16]gates.Bit{}
	y = [16]gates.Bit{0: gates.Bit(true), 1: gates.Bit(true), 2: gates.Bit(true), 3: gates.Bit(true), 4: gates.Bit(true), 5: gates.Bit(true), 6: gates.Bit(true), 7: gates.Bit(true), 8: gates.Bit(true), 9: gates.Bit(true), 10: gates.Bit(true), 11: gates.Bit(true), 12: gates.Bit(true), 13: gates.Bit(true), 14: gates.Bit(true), 15: gates.Bit(true)} // y = 1111111111111111
	zx, nx, zy, ny, f, no = gates.Bit(false), gates.Bit(false), gates.Bit(true), gates.Bit(true), gates.Bit(false), gates.Bit(false)
	expectedOut = [16]gates.Bit{} // Expected output: 0000000000000000
	actualOut, _, _ = al.ALUChip(x, y, zx, nx, zy, ny, f, no)
	if actualOut != expectedOut {
		t.Errorf("Test case 4 failed: Expected ALUChip out = %v, got %v", expectedOut, actualOut)
	}

	// Test case 5
	x = [16]gates.Bit{}
	y = [16]gates.Bit{0: gates.Bit(true), 1: gates.Bit(true), 2: gates.Bit(true), 3: gates.Bit(true), 4: gates.Bit(true), 5: gates.Bit(true), 6: gates.Bit(true), 7: gates.Bit(true), 8: gates.Bit(true), 9: gates.Bit(true), 10: gates.Bit(true), 11: gates.Bit(true), 12: gates.Bit(true), 13: gates.Bit(true), 14: gates.Bit(true), 15: gates.Bit(true)} // y = 1111111111111111
	zx, nx, zy, ny, f, no = gates.Bit(true), gates.Bit(true), gates.Bit(false), gates.Bit(false), gates.Bit(false), gates.Bit(false)
	expectedOut = [16]gates.Bit{0: gates.Bit(true), 1: gates.Bit(true), 2: gates.Bit(true), 3: gates.Bit(true), 4: gates.Bit(true), 5: gates.Bit(true), 6: gates.Bit(true), 7: gates.Bit(true), 8: gates.Bit(true), 9: gates.Bit(true), 10: gates.Bit(true), 11: gates.Bit(true), 12: gates.Bit(true), 13: gates.Bit(true), 14: gates.Bit(true), 15: gates.Bit(true)} // Expected output: 1111111111111111
	actualOut, _, _ = al.ALUChip(x, y, zx, nx, zy, ny, f, no)
	if actualOut != expectedOut {
		t.Errorf("Test case 5 failed: Expected ALUChip out = %v, got %v", expectedOut, actualOut)
	}

}
