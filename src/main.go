package main

import (
	"fmt"
	"nand2tetris/src/gates"
)

func main() {

	// Create an instance of LogicGates
	lg := &gates.LogicGates{}

	// Define some Bit values
	in1 := [16]gates.Bit{1: gates.Bit(true)}
	in2 := [16]gates.Bit{2: gates.Bit(true)}
	in3 := [16]gates.Bit{3: gates.Bit(true)}
	in4 := [16]gates.Bit{4: gates.Bit(true)}
	sel := [2]gates.Bit{gates.Bit(false), gates.Bit(false)}
	fmt.Println(lg.Mux4Way16(in1, in2, in3, in4, sel))

}
