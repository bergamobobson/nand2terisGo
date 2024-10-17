package main

import (
	"fmt"
	"nand2tetris/src/gates"
)

func main() {

	// Create an instance of LogicGates
	lg := &gates.LogicGates{}

	// Define some Bit values
	in1 := [16]gates.Bit{0: gates.Bit(false), 1: gates.Bit(true), 2: gates.Bit(false), 3: gates.Bit(true)}
	in2 := [16]gates.Bit{0: gates.Bit(true), 1: gates.Bit(false), 2: gates.Bit(true), 3: gates.Bit(false)}
	sel := gates.Bit(false)
	fmt.Println(lg.Mux16(in1, in2, sel))

}
