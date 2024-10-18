package main

import (
	"fmt"
	"nand2tetris/src/alu"
	"nand2tetris/src/gates"
)

func main() {

	// Create an instance of LogicGates
	in1 := gates.Bit(false)
	in2 := gates.Bit(false)

	alu := &alu.ALU{}
	fmt.Println(alu.HalfAdder(in1, in2))

}
