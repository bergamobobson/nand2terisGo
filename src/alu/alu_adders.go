package alu

import (
	"nand2tetris/src/gates"
)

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

func (al *ALU) Add16(in1, in2 [16]gates.Bit) [16]gates.Bit {
	out := [16]gates.Bit{}

	sum0, carry := al.HalfAdder(in1[15], in2[15])
	out[15] = sum0

	for i := 14; i >= 0; i-- {
		sumi, ci := al.FullAdder(in1[i], in2[i], carry)
		out[i] = sumi
		carry = ci
	}
	return out
}

func (al *ALU) Inc16(in [16]gates.Bit) [16]gates.Bit {
	one := [16]gates.Bit{15: gates.Bit(true)}
	return al.Add16(in, one)
}
