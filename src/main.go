package main

import (
	"fmt"
	"nand2tetris/src/gates"
)

func main() {

	// Create an instance of LogicGates
	lg := &gates.LogicGates{}

	// Define some Bit values
	in := [8]gates.Bit{0: gates.Bit(false), 1: gates.Bit(true), 2: gates.Bit(false), 3: gates.Bit(true)}
	fmt.Println(lg.Or8Way(in))

	in = [8]gates.Bit{}
	fmt.Println(lg.Or8Way(in))

}
