package gatestest

import (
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
		t.Errorf("Expected Nand(%v) to equal %v", in.ToInt(), actual)
	}

}

func TestAnd(t *testing.T) {

	lg := &gates.LogicGates{}

	in1 := gates.Bit(false)
	in2 := gates.Bit(false)
	actual := lg.And(in1, in2).ToInt()
	if actual != 0 {
		t.Errorf("Expected Nand(%v, %v) to equal %v", in1.ToInt(), in2.ToInt(), actual)
	}

	in1 = gates.Bit(false)
	in2 = gates.Bit(true)
	actual = lg.And(in1, in2).ToInt()
	if actual != 0 {
		t.Errorf("Expected Nand(%v, %v) to equal %v", in1.ToInt(), in2.ToInt(), actual)
	}

	in1 = gates.Bit(true)
	in2 = gates.Bit(false)
	actual = lg.And(in1, in2).ToInt()
	if actual != 0 {
		t.Errorf("Expected Nand(%v, %v) to equal %v", in1.ToInt(), in2.ToInt(), actual)
	}

	in1 = gates.Bit(true)
	in2 = gates.Bit(true)
	actual = lg.And(in1, in2).ToInt()
	if actual != 1 {
		t.Errorf("Expected Nand(%v, %v) to equal %v", in1.ToInt(), in2.ToInt(), actual)
	}
}

func TestOr(t *testing.T) {

	lg := &gates.LogicGates{}

	in1 := gates.Bit(false)
	in2 := gates.Bit(false)
	actual := lg.Or(in1, in2).ToInt()
	if actual != 0 {
		t.Errorf("Expected Nand(%v, %v) to equal %v", in1.ToInt(), in2.ToInt(), actual)
	}

	in1 = gates.Bit(false)
	in2 = gates.Bit(true)
	actual = lg.Or(in1, in2).ToInt()
	if actual != 1 {
		t.Errorf("Expected Nand(%v, %v) to equal %v", in1.ToInt(), in2.ToInt(), actual)
	}

	in1 = gates.Bit(true)
	in2 = gates.Bit(false)
	actual = lg.Or(in1, in2).ToInt()
	if actual != 1 {
		t.Errorf("Expected Nand(%v, %v) to equal %v", in1.ToInt(), in2.ToInt(), actual)
	}

	in1 = gates.Bit(true)
	in2 = gates.Bit(true)
	actual = lg.Or(in1, in2).ToInt()
	if actual != 1 {
		t.Errorf("Expected Nand(%v, %v) to equal %v", in1.ToInt(), in2.ToInt(), actual)
	}
}

func TestXOr(t *testing.T) {

	lg := &gates.LogicGates{}

	in1 := gates.Bit(false)
	in2 := gates.Bit(false)
	actual := lg.XOr(in1, in2).ToInt()
	if actual != 0 {
		t.Errorf("Expected Nand(%v, %v) to equal %v", in1.ToInt(), in2.ToInt(), actual)
	}

	in1 = gates.Bit(false)
	in2 = gates.Bit(true)
	actual = lg.XOr(in1, in2).ToInt()
	if actual != 1 {
		t.Errorf("Expected Nand(%v, %v) to equal %v", in1.ToInt(), in2.ToInt(), actual)
	}

	in1 = gates.Bit(true)
	in2 = gates.Bit(false)
	actual = lg.XOr(in1, in2).ToInt()
	if actual != 1 {
		t.Errorf("Expected Nand(%v, %v) to equal %v", in1.ToInt(), in2.ToInt(), actual)
	}

	in1 = gates.Bit(true)
	in2 = gates.Bit(true)
	actual = lg.XOr(in1, in2).ToInt()
	if actual != 0 {
		t.Errorf("Expected Nand(%v, %v) to equal %v", in1.ToInt(), in2.ToInt(), actual)
	}
}
