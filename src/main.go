package main

import (
	"fmt"
	"nand2tetris/src/gates"
)

func main() {

	// Create an instance of LogicGates
	lg := &gates.LogicGates{}

	// Define some Bit values
	in := gates.Bit(true)
	sel := [2]gates.Bit{gates.Bit(false), gates.Bit(true)}

	fmt.Println(lg.DMux4Way(in, sel))

}
