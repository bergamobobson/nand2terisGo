package alu

import "nand2tetris/src/gates"

type Adders interface {
	HalfAdder(in1, in2 gates.Bit) (gates.Bit, gates.Bit)
	FullAdder(in1, in2, carry gates.Bit) (gates.Bit, gates.Bit)
	Add16(in1, in2 [16]gates.Bit) [16]gates.Bit
	Inc16(in [16]gates.Bit) [16]gates.Bit
	ALUChip(x, y [16]gates.Bit, zx, nx, zy, ny, f, no gates.Bit) ([16]gates.Bit, gates.Bit, gates.Bit)
}
