package alu

import "nand2tetris/src/gates"

type ALU struct{}

func (al *ALU) HalfAdder(in1, in2 gates.Bit) (gates.Bit, gates.Bit) {
	lg := &gates.LogicGates{}
	sum := lg.XOr(in1, in2)
	carry := lg.And(in1, in2)
	return sum, carry
}
