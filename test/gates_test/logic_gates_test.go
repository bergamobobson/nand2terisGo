package gatestest

import (
	"fmt"
	"nand2tetris/src/gates"
	"testing"
)

func TestNand(t *testing.T) {

	lg := &gates.LogicGates{}

	in1 := gates.Bit(false)
	in2 := gates.Bit(false)
	actual := lg.Nand(in1, in2).ToInt()
	if actual != 1 {
		t.Errorf("Expected Nand(%v, %v) to equal %v", in1.ToInt(), in2.ToInt(), actual)
	}

	in1 = gates.Bit(false)
	in2 = gates.Bit(true)
	actual = lg.Nand(in1, in2).ToInt()
	if actual != 1 {
		t.Errorf("Expected Nand(%v, %v) to equal %v", in1.ToInt(), in2.ToInt(), actual)
	}

	in1 = gates.Bit(true)
	in2 = gates.Bit(false)
	actual = lg.Nand(in1, in2).ToInt()
	if actual != 1 {
		t.Errorf("Expected Nand(%v, %v) to equal %v", in1.ToInt(), in2.ToInt(), actual)
	}

	in1 = gates.Bit(true)
	in2 = gates.Bit(true)
	actual = lg.Nand(in1, in2).ToInt()
	if actual != 0 {
		t.Errorf("Expected Nand(%v, %v) to equal %v", in1.ToInt(), in2.ToInt(), actual)
	}
}

func TestNot(t *testing.T) {

	lg := &gates.LogicGates{}

	in := gates.Bit(false)
	actual := lg.Not(in).ToInt()
	if actual != 1 {
		t.Errorf("Expected Not(%v) to equal %v", in.ToInt(), actual)
	}

	in = gates.Bit(true)
	actual = lg.Not(in).ToInt()
	if actual != 0 {
		t.Errorf("Expected Not(%v) to equal %v", in.ToInt(), actual)
	}

}

func TestAnd(t *testing.T) {

	lg := &gates.LogicGates{}

	in1 := gates.Bit(false)
	in2 := gates.Bit(false)
	actual := lg.And(in1, in2).ToInt()
	if actual != 0 {
		t.Errorf("Expected And(%v, %v) to equal %v", in1.ToInt(), in2.ToInt(), actual)
	}

	in1 = gates.Bit(false)
	in2 = gates.Bit(true)
	actual = lg.And(in1, in2).ToInt()
	if actual != 0 {
		t.Errorf("Expected And(%v, %v) to equal %v", in1.ToInt(), in2.ToInt(), actual)
	}

	in1 = gates.Bit(true)
	in2 = gates.Bit(false)
	actual = lg.And(in1, in2).ToInt()
	if actual != 0 {
		t.Errorf("Expected And(%v, %v) to equal %v", in1.ToInt(), in2.ToInt(), actual)
	}

	in1 = gates.Bit(true)
	in2 = gates.Bit(true)
	actual = lg.And(in1, in2).ToInt()
	if actual != 1 {
		t.Errorf("Expected And(%v, %v) to equal %v", in1.ToInt(), in2.ToInt(), actual)
	}
}

func TestOr(t *testing.T) {

	lg := &gates.LogicGates{}

	in1 := gates.Bit(false)
	in2 := gates.Bit(false)
	actual := lg.Or(in1, in2).ToInt()
	if actual != 0 {
		t.Errorf("Expected Or(%v, %v) to equal %v", in1.ToInt(), in2.ToInt(), actual)
	}

	in1 = gates.Bit(false)
	in2 = gates.Bit(true)
	actual = lg.Or(in1, in2).ToInt()
	if actual != 1 {
		t.Errorf("Expected Or(%v, %v) to equal %v", in1.ToInt(), in2.ToInt(), actual)
	}

	in1 = gates.Bit(true)
	in2 = gates.Bit(false)
	actual = lg.Or(in1, in2).ToInt()
	if actual != 1 {
		t.Errorf("Expected Or(%v, %v) to equal %v", in1.ToInt(), in2.ToInt(), actual)
	}

	in1 = gates.Bit(true)
	in2 = gates.Bit(true)
	actual = lg.Or(in1, in2).ToInt()
	if actual != 1 {
		t.Errorf("Expected Or(%v, %v) to equal %v", in1.ToInt(), in2.ToInt(), actual)
	}
}

func TestXOr(t *testing.T) {

	lg := &gates.LogicGates{}

	in1 := gates.Bit(false)
	in2 := gates.Bit(false)
	actual := lg.XOr(in1, in2).ToInt()
	if actual != 0 {
		t.Errorf("Expected XOr(%v, %v) to equal %v", in1.ToInt(), in2.ToInt(), actual)
	}

	in1 = gates.Bit(false)
	in2 = gates.Bit(true)
	actual = lg.XOr(in1, in2).ToInt()
	if actual != 1 {
		t.Errorf("Expected XOr(%v, %v) to equal %v", in1.ToInt(), in2.ToInt(), actual)
	}

	in1 = gates.Bit(true)
	in2 = gates.Bit(false)
	actual = lg.XOr(in1, in2).ToInt()
	if actual != 1 {
		t.Errorf("Expected XOr(%v, %v) to equal %v", in1.ToInt(), in2.ToInt(), actual)
	}

	in1 = gates.Bit(true)
	in2 = gates.Bit(true)
	actual = lg.XOr(in1, in2).ToInt()
	if actual != 0 {
		t.Errorf("Expected XOr(%v, %v) to equal %v", in1.ToInt(), in2.ToInt(), actual)
	}
}

func TestMux(t *testing.T) {

	lg := &gates.LogicGates{}

	in1 := gates.Bit(false)
	in2 := gates.Bit(false)
	sel := gates.Bit(false)
	actual := lg.Mux(in1, in2, sel).ToInt()
	if actual != in1.ToInt() {
		t.Errorf("Expected Mux(%v, %v, %v) to equal %v", in1.ToInt(), in2.ToInt(), sel.ToInt(), actual)
	}

	in1 = gates.Bit(true)
	in2 = gates.Bit(false)
	sel = gates.Bit(false)
	actual = lg.Mux(in1, in2, sel).ToInt()
	if actual != in1.ToInt() {
		t.Errorf("Expected Mux(%v, %v, %v) to equal %v", in1.ToInt(), in2.ToInt(), sel.ToInt(), actual)
	}

	in1 = gates.Bit(false)
	in2 = gates.Bit(true)
	sel = gates.Bit(false)
	actual = lg.Mux(in1, in2, sel).ToInt()
	if actual != in1.ToInt() {
		t.Errorf("Expected Mux(%v, %v, %v) to equal %v", in1.ToInt(), in2.ToInt(), sel.ToInt(), actual)
	}

	in1 = gates.Bit(true)
	in2 = gates.Bit(true)
	sel = gates.Bit(false)
	actual = lg.Mux(in1, in2, sel).ToInt()
	if actual != in1.ToInt() {
		t.Errorf("Expected Mux(%v, %v, %v) to equal %v", in1.ToInt(), in2.ToInt(), sel.ToInt(), actual)
	}

	in1 = gates.Bit(false)
	in2 = gates.Bit(false)
	sel = gates.Bit(true)
	actual = lg.Mux(in1, in2, sel).ToInt()
	if actual != in2.ToInt() {
		t.Errorf("Expected Mux(%v, %v, %v) to equal %v", in1.ToInt(), in2.ToInt(), sel.ToInt(), actual)
	}

	in1 = gates.Bit(false)
	in2 = gates.Bit(true)
	sel = gates.Bit(true)
	actual = lg.Mux(in1, in2, sel).ToInt()
	if actual != in2.ToInt() {
		t.Errorf("Expected Mux(%v, %v, %v) to equal %v", in1.ToInt(), in2.ToInt(), sel.ToInt(), actual)
	}

	in1 = gates.Bit(true)
	in2 = gates.Bit(false)
	sel = gates.Bit(true)
	actual = lg.Mux(in1, in2, sel).ToInt()
	if actual != in2.ToInt() {
		t.Errorf("Expected Mux(%v, %v, %v) to equal %v", in1.ToInt(), in2.ToInt(), sel.ToInt(), actual)
	}

	in1 = gates.Bit(true)
	in2 = gates.Bit(true)
	sel = gates.Bit(true)
	actual = lg.Mux(in1, in2, sel).ToInt()
	if actual != in2.ToInt() {
		t.Errorf("Expected Mux(%v, %v, %v) to equal %v", in1.ToInt(), in2.ToInt(), sel.ToInt(), actual)
	}

}

func TestDMux(t *testing.T) {

	lg := &gates.LogicGates{}

	in := gates.Bit(false)
	sel := gates.Bit(false)
	actual_1, actual_2 := lg.DMux(in, sel)
	fmt.Println(actual_2.ToInt(), "Hi")
	if actual_1 != in || actual_2.ToInt() != 0 {
		t.Errorf("Expected DMux(%v, %v) to equal (%v, %v)", in.ToInt(), sel.ToInt(), actual_1.ToInt(), actual_2.ToInt())
	}

	in = gates.Bit(true)
	sel = gates.Bit(false)
	actual_1, actual_2 = lg.DMux(in, sel)
	fmt.Println(actual_2.ToInt(), "Hi")
	if actual_1 != in || actual_2.ToInt() != 0 {
		t.Errorf("Expected DMux(%v, %v) to equal (%v, %v)", in.ToInt(), sel.ToInt(), actual_1.ToInt(), actual_2.ToInt())
	}

	in = gates.Bit(false)
	sel = gates.Bit(true)
	actual_1, actual_2 = lg.DMux(in, sel)
	fmt.Println(actual_2.ToInt(), "Hi")
	if actual_1.ToInt() != 0 || actual_2 != in {
		t.Errorf("Expected DMux(%v, %v) to equal (%v, %v)", in.ToInt(), sel.ToInt(), actual_1.ToInt(), actual_2.ToInt())
	}

	in = gates.Bit(true)
	sel = gates.Bit(true)
	actual_1, actual_2 = lg.DMux(in, sel)
	fmt.Println(actual_2.ToInt(), "Hi")
	if actual_1.ToInt() != 0 || actual_2 != in {
		t.Errorf("Expected DMux(%v, %v) to equal (%v, %v)", in.ToInt(), sel.ToInt(), actual_1.ToInt(), actual_2.ToInt())
	}
}

func TestNot16(t *testing.T) {
	lg := &gates.LogicGates{}
	in := [16]gates.Bit{}
	expected := [16]gates.Bit{}
	for i := range expected {
		expected[i] = gates.Bit(true)
	}
	actual := lg.Not16(in)
	if actual != expected {
		t.Errorf("Expected Not16(%v) to equal (%v)", in, actual)
	}

	in = [16]gates.Bit{1: gates.Bit(true), 10: gates.Bit(true)}
	expected = [16]gates.Bit{} //this will all be false by default
	for i := range expected {
		if i == 1 || i == 10 {
			continue
		}
		expected[i] = gates.Bit(true)

	}

	actual = lg.Not16(in)
	if actual != expected {
		t.Errorf("Expected Not16(%v) to equal (%v)", in, actual)
	}
}

func TestAnd16(t *testing.T) {
	lg := &gates.LogicGates{}
	in1 := [16]gates.Bit{}
	in2 := [16]gates.Bit{1: gates.Bit(true), 10: gates.Bit(true)}
	expected := [16]gates.Bit{}
	actual := lg.And16(in1, in2)
	if actual != expected {
		t.Errorf("Expected And16(%v, %v) to equal (%v)", in1, in2, actual)
	}

	in1 = [16]gates.Bit{1: gates.Bit(true), 10: gates.Bit(true)}
	in2 = [16]gates.Bit{1: gates.Bit(true), 10: gates.Bit(true)}
	expected = [16]gates.Bit{1: gates.Bit(true), 10: gates.Bit(true)}
	actual = lg.And16(in1, in2)
	if actual != expected {
		t.Errorf("Expected And16(%v, %v) to equal (%v)", in1, in2, actual)
	}
}

func TestOr16(t *testing.T) {
	lg := &gates.LogicGates{}
	in1 := [16]gates.Bit{}
	in2 := [16]gates.Bit{1: gates.Bit(true), 10: gates.Bit(true)}
	expected := [16]gates.Bit{1: gates.Bit(true), 10: gates.Bit(true)}
	actual := lg.Or16(in1, in2)
	if actual != expected {
		t.Errorf("Expected Or16(%v, %v) to equal (%v)", in1, in2, actual)
	}

	in1 = [16]gates.Bit{1: gates.Bit(true), 10: gates.Bit(true)}
	in2 = [16]gates.Bit{1: gates.Bit(true), 10: gates.Bit(true)}
	expected = [16]gates.Bit{1: gates.Bit(true), 10: gates.Bit(true)}
	actual = lg.And16(in1, in2)
	if actual != expected {
		t.Errorf("Expected Or16(%v, %v) to equal (%v)", in1, in2, actual)
	}
}

func TestMux16(t *testing.T) {
	lg := &gates.LogicGates{}

	// Test case 1: Basic Mux with different values
	in1 := [16]gates.Bit{0: gates.Bit(false), 1: gates.Bit(true), 2: gates.Bit(false), 3: gates.Bit(true)}
	in2 := [16]gates.Bit{0: gates.Bit(true), 1: gates.Bit(false), 2: gates.Bit(true), 3: gates.Bit(false)}
	sel := gates.Bit(false) // select input 'in1'
	expected := [16]gates.Bit{0: gates.Bit(false), 1: gates.Bit(true), 2: gates.Bit(false), 3: gates.Bit(true)}
	actual := lg.Mux16(in1, in2, sel)
	if actual != expected {
		t.Errorf("Expected Mux16(%v, %v, %v) to equal (%v), but got (%v)", in1, in2, sel, expected, actual)
	}

	// Test case 2: Selecting input 'in2'
	sel = gates.Bit(true) // select input 'in2'
	expected = [16]gates.Bit{0: gates.Bit(true), 1: gates.Bit(false), 2: gates.Bit(true), 3: gates.Bit(false)}
	actual = lg.Mux16(in1, in2, sel)
	if actual != expected {
		t.Errorf("Expected Mux16(%v, %v, %v) to equal (%v), but got (%v)", in1, in2, sel, expected, actual)
	}

	// Test case 3: All inputs are true
	in1 = [16]gates.Bit{0: gates.Bit(true), 1: gates.Bit(true), 2: gates.Bit(true), 3: gates.Bit(true)}
	in2 = [16]gates.Bit{0: gates.Bit(true), 1: gates.Bit(true), 2: gates.Bit(true), 3: gates.Bit(true)}
	expected = [16]gates.Bit{0: gates.Bit(true), 1: gates.Bit(true), 2: gates.Bit(true), 3: gates.Bit(true)}
	actual = lg.Mux16(in1, in2, sel)
	if actual != expected {
		t.Errorf("Expected Mux16(%v, %v, %v) to equal (%v), but got (%v)", in1, in2, sel, expected, actual)
	}

	// Test case 4: All inputs are false
	in1 = [16]gates.Bit{0: gates.Bit(false), 1: gates.Bit(false), 2: gates.Bit(false), 3: gates.Bit(false)}
	in2 = [16]gates.Bit{0: gates.Bit(false), 1: gates.Bit(false), 2: gates.Bit(false), 3: gates.Bit(false)}
	expected = [16]gates.Bit{0: gates.Bit(false), 1: gates.Bit(false), 2: gates.Bit(false), 3: gates.Bit(false)}
	actual = lg.Mux16(in1, in2, sel)
	if actual != expected {
		t.Errorf("Expected Mux16(%v, %v, %v) to equal (%v), but got (%v)", in1, in2, sel, expected, actual)
	}
}

func TestOr8Way(t *testing.T) {
	lg := &gates.LogicGates{}

	in := [8]gates.Bit{0: gates.Bit(false), 1: gates.Bit(true), 2: gates.Bit(false), 3: gates.Bit(true)}
	expected := gates.Bit(true)
	actual := lg.Or8Way(in)
	if actual != expected {
		t.Errorf("Expected Or8Way(%v) to equal (%v), but got ", in, actual)
	}

	in = [8]gates.Bit{}
	expected = gates.Bit(false)
	actual = lg.Or8Way(in)
	if actual != expected {
		t.Errorf("Expected Or8Way(%v) to equal (%v), but got ", in, actual)
	}

	in = [8]gates.Bit{gates.Bit(true)}
	expected = gates.Bit(true)
	actual = lg.Or8Way(in)
	if actual != expected {
		t.Errorf("Expected Or8Way(%v) to equal (%v), but got ", in, actual)
	}

}

func TestMux4Way16(t *testing.T) {
	lg := &gates.LogicGates{}

	// Test case 1: sel = 00, should select in1
	in1 := [16]gates.Bit{1: gates.Bit(true)}
	in2 := [16]gates.Bit{2: gates.Bit(true)}
	in3 := [16]gates.Bit{3: gates.Bit(true)}
	in4 := [16]gates.Bit{4: gates.Bit(true)}
	sel := [2]gates.Bit{gates.Bit(false), gates.Bit(false)}

	expected := in1
	actual := lg.Mux4Way16(in1, in2, in3, in4, sel)
	if actual != expected {
		t.Errorf("Expected Mux4Way16(%v, %v, %v, %v, %v) to equal %v, got %v", in1, in2, in3, in4, sel, expected, actual)
	}

	// Test case 2: sel = 01, should select in2
	sel = [2]gates.Bit{gates.Bit(false), gates.Bit(true)}
	expected = in2
	actual = lg.Mux4Way16(in1, in2, in3, in4, sel)
	if actual != expected {
		t.Errorf("Expected Mux4Way16(%v, %v, %v, %v, %v) to equal %v, got %v", in1, in2, in3, in4, sel, expected, actual)
	}

	// Test case 3: sel = 10, should select in3
	sel = [2]gates.Bit{gates.Bit(true), gates.Bit(false)}
	expected = in3
	actual = lg.Mux4Way16(in1, in2, in3, in4, sel)
	if actual != expected {
		t.Errorf("Expected Mux4Way16(%v, %v, %v, %v, %v) to equal %v, got %v", in1, in2, in3, in4, sel, expected, actual)
	}

	// Test case 4: sel = 11, should select in4
	sel = [2]gates.Bit{gates.Bit(true), gates.Bit(true)}
	expected = in4
	actual = lg.Mux4Way16(in1, in2, in3, in4, sel)
	if actual != expected {
		t.Errorf("Expected Mux4Way16(%v, %v, %v, %v, %v) to equal %v, got %v", in1, in2, in3, in4, sel, expected, actual)
	}

}

func TestMux8Way16(t *testing.T) {
	lg := &gates.LogicGates{}

	in1 := [16]gates.Bit{}
	in2 := [16]gates.Bit{1: gates.Bit(true)}
	in3 := [16]gates.Bit{2: gates.Bit(true), 3: gates.Bit(true)}
	in4 := [16]gates.Bit{0: gates.Bit(true), 4: gates.Bit(true)}
	in5 := [16]gates.Bit{0: gates.Bit(true), 2: gates.Bit(true), 4: gates.Bit(true), 6: gates.Bit(true)}
	in6 := [16]gates.Bit{1: gates.Bit(true), 3: gates.Bit(true), 5: gates.Bit(true), 7: gates.Bit(true)}
	in7 := [16]gates.Bit{0: gates.Bit(true), 1: gates.Bit(true), 2: gates.Bit(true), 3: gates.Bit(true), 4: gates.Bit(true), 5: gates.Bit(true), 6: gates.Bit(true), 7: gates.Bit(true)}
	in8 := [16]gates.Bit{}

	// Test case 1: sel = 000, should select in1
	sel := [3]gates.Bit{gates.Bit(false), gates.Bit(false), gates.Bit(false)}
	expected := in1
	actual := lg.Mux8Way16(in1, in2, in3, in4, in5, in6, in7, in8, sel)
	if actual != expected {
		t.Errorf("Expected Mux8Way16(%v, %v, %v, %v, %v, %v, %v, %v, %v) to equal %v, got %v", in1, in2, in3, in4, in5, in6, in7, in8, sel, expected, actual)
	}

	// Test case 2: sel = 001, should select in2
	sel = [3]gates.Bit{gates.Bit(false), gates.Bit(false), gates.Bit(true)}
	expected = in2
	actual = lg.Mux8Way16(in1, in2, in3, in4, in5, in6, in7, in8, sel)
	if actual != expected {
		t.Errorf("Expected Mux8Way16(%v, %v, %v, %v, %v, %v, %v, %v, %v) to equal %v, got %v", in1, in2, in3, in4, in5, in6, in7, in8, sel, expected, actual)
	}

	// Test case 3: sel = 010, should select in3
	sel = [3]gates.Bit{gates.Bit(false), gates.Bit(true), gates.Bit(false)}
	expected = in3
	actual = lg.Mux8Way16(in1, in2, in3, in4, in5, in6, in7, in8, sel)
	if actual != expected {
		t.Errorf("Expected Mux8Way16(%v, %v, %v, %v, %v, %v, %v, %v, %v) to equal %v, got %v", in1, in2, in3, in4, in5, in6, in7, in8, sel, expected, actual)
	}

	// Test case 4: sel = 011, should select in4
	sel = [3]gates.Bit{gates.Bit(false), gates.Bit(true), gates.Bit(true)}
	expected = in4
	actual = lg.Mux8Way16(in1, in2, in3, in4, in5, in6, in7, in8, sel)
	if actual != expected {
		t.Errorf("Expected Mux8Way16(%v, %v, %v, %v, %v, %v, %v, %v, %v) to equal %v, got %v", in1, in2, in3, in4, in5, in6, in7, in8, sel, expected, actual)
	}

	// Test case 5: sel = 100, should select in5
	sel = [3]gates.Bit{gates.Bit(true), gates.Bit(false), gates.Bit(false)}
	expected = in5
	actual = lg.Mux8Way16(in1, in2, in3, in4, in5, in6, in7, in8, sel)
	if actual != expected {
		t.Errorf("Expected Mux8Way16(%v, %v, %v, %v, %v, %v, %v, %v, %v) to equal %v, got %v", in1, in2, in3, in4, in5, in6, in7, in8, sel, expected, actual)
	}

	// Test case 6: sel = 101, should select in6
	sel = [3]gates.Bit{gates.Bit(true), gates.Bit(false), gates.Bit(true)}
	expected = in6
	actual = lg.Mux8Way16(in1, in2, in3, in4, in5, in6, in7, in8, sel)
	if actual != expected {
		t.Errorf("Expected Mux8Way16(%v, %v, %v, %v, %v, %v, %v, %v, %v) to equal %v, got %v", in1, in2, in3, in4, in5, in6, in7, in8, sel, expected, actual)
	}

	// Test case 7: sel = 110, should select in7
	sel = [3]gates.Bit{gates.Bit(true), gates.Bit(true), gates.Bit(false)}
	expected = in7
	actual = lg.Mux8Way16(in1, in2, in3, in4, in5, in6, in7, in8, sel)
	if actual != expected {
		t.Errorf("Expected Mux8Way16(%v, %v, %v, %v, %v, %v, %v, %v, %v) to equal %v, got %v", in1, in2, in3, in4, in5, in6, in7, in8, sel, expected, actual)
	}

	// Test case 8: sel = 111, should select in8
	sel = [3]gates.Bit{gates.Bit(true), gates.Bit(true), gates.Bit(true)}
	expected = in8
	actual = lg.Mux8Way16(in1, in2, in3, in4, in5, in6, in7, in8, sel)
	if actual != expected {
		t.Errorf("Expected Mux8Way16(%v, %v, %v, %v, %v, %v, %v, %v, %v) to equal %v, got %v", in1, in2, in3, in4, in5, in6, in7, in8, sel, expected, actual)
	}
}

func TestDMux4Way(t *testing.T) {
	lg := &gates.LogicGates{}

	// Test case 1: sel = 00
	in := gates.Bit(true)
	sel := [2]gates.Bit{gates.Bit(false), gates.Bit(false)}
	expectedA := gates.Bit(true)
	expectedB := gates.Bit(false)
	expectedC := gates.Bit(false)
	expectedD := gates.Bit(false)

	a, b, c, d := lg.DMux4Way(in, sel)
	if a != expectedA || b != expectedB || c != expectedC || d != expectedD {
		t.Errorf("DMux4Way(%v, %v) = %v, %v, %v, %v; want %v, %v, %v, %v",
			in, sel, a, b, c, d, expectedA, expectedB, expectedC, expectedD)
	}

	// Test case 2: sel = 01
	sel = [2]gates.Bit{gates.Bit(false), gates.Bit(true)}
	expectedA = gates.Bit(false)
	expectedB = gates.Bit(true)
	expectedC = gates.Bit(false)
	expectedD = gates.Bit(false)

	a, b, c, d = lg.DMux4Way(in, sel)
	if a != expectedA || b != expectedB || c != expectedC || d != expectedD {
		t.Errorf("DMux4Way(%v, %v) = %v, %v, %v, %v; want %v, %v, %v, %v",
			in, sel, a, b, c, d, expectedA, expectedB, expectedC, expectedD)
	}

	// Test case 3: sel = 10
	sel = [2]gates.Bit{gates.Bit(true), gates.Bit(false)}
	expectedA = gates.Bit(false)
	expectedB = gates.Bit(false)
	expectedC = gates.Bit(true)
	expectedD = gates.Bit(false)

	a, b, c, d = lg.DMux4Way(in, sel)
	if a != expectedA || b != expectedB || c != expectedC || d != expectedD {
		t.Errorf("DMux4Way(%v, %v) = %v, %v, %v, %v; want %v, %v, %v, %v",
			in, sel, a, b, c, d, expectedA, expectedB, expectedC, expectedD)
	}

	// Test case 4: sel = 11
	sel = [2]gates.Bit{gates.Bit(true), gates.Bit(true)}
	expectedA = gates.Bit(false)
	expectedB = gates.Bit(false)
	expectedC = gates.Bit(false)
	expectedD = gates.Bit(true)

	a, b, c, d = lg.DMux4Way(in, sel)
	if a != expectedA || b != expectedB || c != expectedC || d != expectedD {
		t.Errorf("DMux4Way(%v, %v) = %v, %v, %v, %v; want %v, %v, %v, %v",
			in, sel, a, b, c, d, expectedA, expectedB, expectedC, expectedD)
	}
}

func TestDMux8Way(t *testing.T) {
	lg := &gates.LogicGates{}

	// Test case 1: sel = 000, should output (true, false, false, false, false, false, false, false)
	in := gates.Bit(true)
	sel := [3]gates.Bit{gates.Bit(false), gates.Bit(false), gates.Bit(false)}

	a, b, c, d, e, f, g, h := lg.DMux8Way(in, sel)
	if a != gates.Bit(true) || b != gates.Bit(false) || c != gates.Bit(false) ||
		d != gates.Bit(false) || e != gates.Bit(false) || f != gates.Bit(false) ||
		g != gates.Bit(false) || h != gates.Bit(false) {
		t.Errorf("DMux8Way(%v, %v) = %v, %v, %v, %v, %v, %v, %v, %v; want %v, %v, %v, %v, %v, %v, %v, %v",
			in, sel, a, b, c, d, e, f, g, h,
			gates.Bit(true), gates.Bit(false), gates.Bit(false), gates.Bit(false),
			gates.Bit(false), gates.Bit(false), gates.Bit(false), gates.Bit(false))
	}

	// Test case 2: sel = 001, should output (false, true, false, false, false, false, false, false)
	sel = [3]gates.Bit{gates.Bit(false), gates.Bit(false), gates.Bit(true)}

	a, b, c, d, e, f, g, h = lg.DMux8Way(in, sel)
	if a != gates.Bit(false) || b != gates.Bit(true) || c != gates.Bit(false) ||
		d != gates.Bit(false) || e != gates.Bit(false) || f != gates.Bit(false) ||
		g != gates.Bit(false) || h != gates.Bit(false) {
		t.Errorf("DMux8Way(%v, %v) = %v, %v, %v, %v, %v, %v, %v, %v; want %v, %v, %v, %v, %v, %v, %v, %v",
			in, sel, a, b, c, d, e, f, g, h,
			gates.Bit(false), gates.Bit(true), gates.Bit(false), gates.Bit(false),
			gates.Bit(false), gates.Bit(false), gates.Bit(false), gates.Bit(false))
	}

	// Test case 3: sel = 010, should output (false, false, true, false, false, false, false, false)
	sel = [3]gates.Bit{gates.Bit(false), gates.Bit(true), gates.Bit(false)}

	a, b, c, d, e, f, g, h = lg.DMux8Way(in, sel)
	if a != gates.Bit(false) || b != gates.Bit(false) || c != gates.Bit(true) ||
		d != gates.Bit(false) || e != gates.Bit(false) || f != gates.Bit(false) ||
		g != gates.Bit(false) || h != gates.Bit(false) {
		t.Errorf("DMux8Way(%v, %v) = %v, %v, %v, %v, %v, %v, %v, %v; want %v, %v, %v, %v, %v, %v, %v, %v",
			in, sel, a, b, c, d, e, f, g, h,
			gates.Bit(false), gates.Bit(false), gates.Bit(true), gates.Bit(false),
			gates.Bit(false), gates.Bit(false), gates.Bit(false), gates.Bit(false))
	}

	// Test case 4: sel = 011, should output (false, false, false, true, false, false, false, false)
	sel = [3]gates.Bit{gates.Bit(false), gates.Bit(true), gates.Bit(true)}

	a, b, c, d, e, f, g, h = lg.DMux8Way(in, sel)
	if a != gates.Bit(false) || b != gates.Bit(false) || c != gates.Bit(false) ||
		d != gates.Bit(true) || e != gates.Bit(false) || f != gates.Bit(false) ||
		g != gates.Bit(false) || h != gates.Bit(false) {
		t.Errorf("DMux8Way(%v, %v) = %v, %v, %v, %v, %v, %v, %v, %v; want %v, %v, %v, %v, %v, %v, %v, %v",
			in, sel, a, b, c, d, e, f, g, h,
			gates.Bit(false), gates.Bit(false), gates.Bit(false), gates.Bit(true),
			gates.Bit(false), gates.Bit(false), gates.Bit(false), gates.Bit(false))
	}

	// Test case 5: sel = 100, should output (false, false, false, false, true, false, false, false)
	sel = [3]gates.Bit{gates.Bit(true), gates.Bit(false), gates.Bit(false)}

	a, b, c, d, e, f, g, h = lg.DMux8Way(in, sel)
	if a != gates.Bit(false) || b != gates.Bit(false) || c != gates.Bit(false) ||
		d != gates.Bit(false) || e != gates.Bit(true) || f != gates.Bit(false) ||
		g != gates.Bit(false) || h != gates.Bit(false) {
		t.Errorf("DMux8Way(%v, %v) = %v, %v, %v, %v, %v, %v, %v, %v; want %v, %v, %v, %v, %v, %v, %v, %v",
			in, sel, a, b, c, d, e, f, g, h,
			gates.Bit(false), gates.Bit(false), gates.Bit(false), gates.Bit(false),
			gates.Bit(true), gates.Bit(false), gates.Bit(false), gates.Bit(false))
	}

	// Test case 6: sel = 101, should output (false, false, false, false, false, true, false, false)
	sel = [3]gates.Bit{gates.Bit(true), gates.Bit(false), gates.Bit(true)}

	a, b, c, d, e, f, g, h = lg.DMux8Way(in, sel)
	if a != gates.Bit(false) || b != gates.Bit(false) || c != gates.Bit(false) ||
		d != gates.Bit(false) || e != gates.Bit(false) || f != gates.Bit(true) ||
		g != gates.Bit(false) || h != gates.Bit(false) {
		t.Errorf("DMux8Way(%v, %v) = %v, %v, %v, %v, %v, %v, %v, %v; want %v, %v, %v, %v, %v, %v, %v, %v",
			in, sel, a, b, c, d, e, f, g, h,
			gates.Bit(false), gates.Bit(false), gates.Bit(false), gates.Bit(false),
			gates.Bit(false), gates.Bit(true), gates.Bit(false), gates.Bit(false))
	}

	// Test case 7: sel = 110, should output (false, false, false, false, false, false, true, false)
	sel = [3]gates.Bit{gates.Bit(true), gates.Bit(true), gates.Bit(false)}

	a, b, c, d, e, f, g, h = lg.DMux8Way(in, sel)
	if a != gates.Bit(false) || b != gates.Bit(false) || c != gates.Bit(false) ||
		d != gates.Bit(false) || e != gates.Bit(false) || f != gates.Bit(false) ||
		g != gates.Bit(true) || h != gates.Bit(false) {
		t.Errorf("DMux8Way(%v, %v) = %v, %v, %v, %v, %v, %v, %v, %v; want %v, %v, %v, %v, %v, %v, %v, %v",
			in, sel, a, b, c, d, e, f, g, h,
			gates.Bit(false), gates.Bit(false), gates.Bit(false), gates.Bit(false),
			gates.Bit(false), gates.Bit(false), gates.Bit(true), gates.Bit(false))
	}

	// Test case 8: sel = 111, should output (false, false, false, false, false, false, false, true)
	sel = [3]gates.Bit{gates.Bit(true), gates.Bit(true), gates.Bit(true)}

	a, b, c, d, e, f, g, h = lg.DMux8Way(in, sel)
	if a != gates.Bit(false) || b != gates.Bit(false) || c != gates.Bit(false) ||
		d != gates.Bit(false) || e != gates.Bit(false) || f != gates.Bit(false) ||
		g != gates.Bit(false) || h != gates.Bit(true) {
		t.Errorf("DMux8Way(%v, %v) = %v, %v, %v, %v, %v, %v, %v, %v; want %v, %v, %v, %v, %v, %v, %v, %v",
			in, sel, a, b, c, d, e, f, g, h,
			gates.Bit(false), gates.Bit(false), gates.Bit(false), gates.Bit(false),
			gates.Bit(false), gates.Bit(false), gates.Bit(false), gates.Bit(true))
	}
}
