// This is an interface containing all the chips that we will build for the hack computer
package gates

type Chips interface {
	Nand(in1 Bit, in2 Bit) Bit
	Not(in Bit) Bit
	And(in1 Bit, in2 Bit) Bit
	Or(in1 Bit, in2 Bit) Bit
	XOr(in1 Bit, in2 Bit) Bit
	Mux(in1 Bit, in2 Bit, sel Bit) Bit
	DMux(in1 Bit, sel Bit) (Bit, Bit)
	Not16(in [16]Bit) [16]Bit
	And16(in1 [16]Bit, in2 [16]Bit) [16]Bit
	Or16(in1 [16]Bit, in2 [16]Bit) [16]Bit
	Mux16(in1 [16]Bit, in2 [16]Bit, sel Bit) [16]Bit
	Or8Way(in [8]Bit) Bit
	Mux4Way16(in1 [16]Bit, in2 [16]Bit, in3 [16]Bit, in4 [16]Bit, sel [2]Bit) [16]Bit
	Mux8Way16(in1, in2, in3, in4, in5, in6, in7, in8 [16]Bit, sel [3]Bit) [16]Bit
	DMux4Way(in Bit, sel [2]Bit) (Bit, Bit, Bit, Bit)
	DMux8Way(in Bit, sel [3]Bit) (Bit, Bit, Bit, Bit, Bit, Bit, Bit, Bit)
}
