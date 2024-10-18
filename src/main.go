package main

import (
	"fmt"
	"nand2tetris/src/alu"
	"nand2tetris/src/gates"
)

func main() {

	// Create an instance of LogicGates
	in1 := gates.Bit(true)
	in2 := gates.Bit(true)
	carry := gates.Bit(true)

	alu := &alu.ALU{}
	fmt.Println(alu.FullAdder(in1, in2, carry))

}
