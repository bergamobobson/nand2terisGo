package main

import (
	"fmt"
	"nand2tetris/src/gates"
)

func main() {

	// Create an instance of LogicGates
	lg := &gates.LogicGates{}

	// Define some Bit values
	in1 := [16]gates.Bit{1: gates.Bit(true), 10: gates.Bit(true)}
	in2 := [16]gates.Bit{1: gates.Bit(true), 10: gates.Bit(true)}
	fmt.Println(lg.And16(in1, in2))

}
