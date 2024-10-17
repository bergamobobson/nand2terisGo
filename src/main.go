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
	sel := [3]gates.Bit{gates.Bit(false), gates.Bit(false), gates.Bit(false)}

	fmt.Println(lg.DMux8Way(in, sel))

}
