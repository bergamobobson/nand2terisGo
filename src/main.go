package main

import (
	"fmt"
	"nand2tetris/src/gates"
)

func main() {

	// Create an instance of LogicGates
	lg := &gates.LogicGates{}

	// Define some Bit values
	in1 := gates.Bit(false)
	in2 := gates.Bit(true)
	sel := gates.Bit(true)

	fmt.Println(lg.Mux(in1, in2, sel).ToInt())

}
