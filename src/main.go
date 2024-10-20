package main

import (
	"fmt"
	"nand2tetris/src/alu"
	"nand2tetris/src/gates"
)

func main() {

	// Create an instance of LogicGates
	// Test case 4: Adding maximum possible value with 1
	x := [16]gates.Bit{}
	y := [16]gates.Bit{0: gates.Bit(true), 1: gates.Bit(true), 2: gates.Bit(true), 3: gates.Bit(true), 4: gates.Bit(true), 5: gates.Bit(true), 6: gates.Bit(true), 7: gates.Bit(true), 8: gates.Bit(true), 9: gates.Bit(true), 10: gates.Bit(true), 11: gates.Bit(true), 12: gates.Bit(true), 13: gates.Bit(true), 14: gates.Bit(true), 15: gates.Bit(true)} // y = 1111111111111111
	zx, nx, zy, ny, f, no := gates.Bit(true), gates.Bit(false), gates.Bit(true), gates.Bit(false), gates.Bit(true), gates.Bit(false)
	alu := &alu.ALU{}
	fmt.Println(alu.ALUChip(x, y, zx, nx, zy, ny, f, no))

}
