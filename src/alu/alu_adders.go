package alu

import "nand2tetris/src/gates"

type ALU struct{}

var lg = &gates.LogicGates{}

func (al *ALU) HalfAdder(in1, in2 gates.Bit) (gates.Bit, gates.Bit) {
	sum := lg.XOr(in1, in2)
	carry := lg.And(in1, in2)
	return sum, carry
}

func (al *ALU) FullAdder(in1, in2, carry gates.Bit) (gates.Bit, gates.Bit) {
	sum1, carry1 := al.HalfAdder(in1, in2)
	sum, carry2 := al.HalfAdder(sum1, carry)
	final_carry := lg.Or(carry1, carry2)

	return sum, final_carry
}
