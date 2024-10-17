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
	sel := gates.Bit(true)

	fmt.Println(lg.DMux(in, sel))

}
