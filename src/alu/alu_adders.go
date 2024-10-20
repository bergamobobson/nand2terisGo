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

func (al *ALU) ALUChip(x, y [16]gates.Bit, zx, nx, zy, ny, f, no gates.Bit) ([16]gates.Bit, gates.Bit, gates.Bit) {

	// if (zx == 1) sets x = 0 // 16-bit constant
	b := [16]gates.Bit{}
	ZX := lg.Mux16(x, b, zx)

	// if (nx == 1) sets x = !x // bitwise not
	notZX := lg.Not16(ZX)
	notX := lg.Mux16(ZX, notZX, nx)

	// if (zy == 1) sets y = 0 // 16-bit constant
	ZY := lg.Mux16(y, b, zy)

	// if (ny == 1) sets y = !y // bitwise not
	notZY := lg.Not16(ZY)
	notY := lg.Mux16(ZY, notZY, ny)

	// if (f == 1)  sets out = x + y  // integer 2's complement addition
	// if (f == 0)  sets out = x & y  // bitwise and
	addXY := al.Add16(notX, notY)
	andXY := lg.And16(notX, notY)
	outF := lg.Mux16(andXY, addXY, f)

	// if (no == 1) sets out = !out   // bitwise not
	notOutF := lg.Not16(outF)
	out := lg.Mux16(outF, notOutF, no)

	// if (out == 0) equals 1, else 0
	out1 := [8]gates.Bit{out[0], out[1], out[2], out[3], out[4], out[5], out[6], out[7]}
	out2 := [8]gates.Bit{out[8], out[9], out[10], out[11], out[12], out[13], out[14], out[15]}
	zr1 := lg.Or8Way(out1)
	zr2 := lg.Or8Way(out2)
	zr3 := lg.Or(zr1, zr2)
	zr := lg.Mux(false, true, zr3)

	// if (out < 0)  equals 1, else 0
	ng := lg.Mux(false, true, out[15]) // Fixed to use out[15]

	// Return the final output, zero flag, and negative flag
	return out, zr, ng
}
