package alu

import "nand2tetris/src/gates"

type Adders interface {
	HalfAdder(in1, in2 gates.Bit) (gates.Bit, gates.Bit)
	FullAdder(in1, in2, carry gates.Bit) (gates.Bit, gates.Bit)
}
