package main

import (
	"fmt"
	"nand2tetris/src/gates"
)

func main() {

	// Create an instance of LogicGates
	lg := &gates.LogicGates{}

	// Define some Bit values
	in1 := gates.Bit(true)
	in2 := gates.Bit(true)

	fmt.Println(lg.And(in1, in2).ToInt())

}
