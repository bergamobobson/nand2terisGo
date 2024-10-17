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

	in1 := [16]gates.Bit{false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false}
	in2 := [16]gates.Bit{true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true}
	in3 := [16]gates.Bit{false, false, true, true, false, false, true, true, false, false, true, true, false, false, true, true}
	in4 := [16]gates.Bit{true, true, false, false, true, true, false, false, true, true, false, false, true, true, false, false}
	in5 := [16]gates.Bit{true, false, true, false, true, false, true, false, true, false, true, false, true, false, true, false}
	in6 := [16]gates.Bit{false, true, false, true, false, true, false, true, false, true, false, true, false, true, false, true}
	in7 := [16]gates.Bit{true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true}
	in8 := [16]gates.Bit{false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false}

	tests := []struct {
		sel      [3]gates.Bit
		expected [16]gates.Bit
	}{
		{[3]gates.Bit{false, false, false}, in1}, // Select in1
		{[3]gates.Bit{false, false, true}, in2},  // Select in2
		{[3]gates.Bit{false, true, false}, in3},  // Select in3
		{[3]gates.Bit{false, true, true}, in4},   // Select in4
		{[3]gates.Bit{true, false, false}, in5},  // Select in5
		{[3]gates.Bit{true, false, true}, in6},   // Select in6
		{[3]gates.Bit{true, true, false}, in7},   // Select in7
		{[3]gates.Bit{true, true, true}, in8},    // Select in8
	}

	for _, test := range tests {
		actual := lg.Mux8Way16(in1, in2, in3, in4, in5, in6, in7, in8, test.sel)
		if actual != test.expected {
			t.Errorf("Expected Mux8Way16(%v, %v, %v, %v, %v, %v, %v, %v, %v) to equal %v, got %v",
				in1, in2, in3, in4, in5, in6, in7, in8, test.sel, test.expected, actual)
		}
	}
}
