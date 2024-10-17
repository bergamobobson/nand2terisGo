package main

import (
	"fmt"
	"nand2tetris/src/gates"
)

func main() {

	// Create an instance of LogicGates
	lg := &gates.LogicGates{}

	// Define some Bit values
	in1 := [16]gates.Bit{false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false}
	in2 := [16]gates.Bit{true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true}
	in3 := [16]gates.Bit{false, false, true, true, false, false, true, true, false, false, true, true, false, false, true, true}
	in4 := [16]gates.Bit{true, true, false, false, true, true, false, false, true, true, false, false, true, true, false, false}
	in5 := [16]gates.Bit{true, false, true, false, true, false, true, false, true, false, true, false, true, false, true, false}
	in6 := [16]gates.Bit{false, true, false, true, false, true, false, true, false, true, false, true, false, true, false, true}
	in7 := [16]gates.Bit{true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true}
	in8 := [16]gates.Bit{false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false}
	sel := [3]gates.Bit{false, false, false}
	fmt.Println(lg.Mux8Way16(in1, in2, in3, in4, in5, in6, in7, in8, sel))

}
