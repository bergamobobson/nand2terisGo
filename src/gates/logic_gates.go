package gates

type LogicGates struct{}

type Bit bool

func (b Bit) ToInt() int {
	if b {
		return 1
	}
	return 0
}

//In the book the direction is <-- n, n-1,....0 the normal hardware posion LSB....MSB (will be important when dealing with array)

func (lg *LogicGates) Nand(in1 Bit, in2 Bit) Bit {
	if in1 && in2 {
		return false
	}
	return true
}

func (lg *LogicGates) Not(in Bit) Bit {
	return lg.Nand(in, in)
}

func (lg *LogicGates) And(in1 Bit, in2 Bit) Bit {
	return lg.Not(lg.Nand(in1, in2))
}

func (lg *LogicGates) Or(in1 Bit, in2 Bit) Bit {
	notIn1 := lg.Not(in1)
	notIn2 := lg.Not(in2)
	temp := lg.And(notIn1, notIn2)
	return lg.Not(temp)
}

func (lg *LogicGates) XOr(in1 Bit, in2 Bit) Bit {
	notIn1 := lg.Not(in1)
	notIn2 := lg.Not(in2)

	temp1 := lg.And(in1, notIn2)
	temp2 := lg.And(notIn1, in2)

	return lg.Or(temp1, temp2)
}

func (lg *LogicGates) Mux(in1 Bit, in2 Bit, sel Bit) Bit {
	notSel := lg.Not(sel)
	temp1 := lg.And(in1, notSel)
	temp2 := lg.And(in2, sel)
	return lg.Or(temp1, temp2)
}

func (lg *LogicGates) DMux(in Bit, sel Bit) (Bit, Bit) {
	notSel := lg.Not(sel)
	temp1 := lg.And(in, notSel)
	temp2 := lg.And(in, sel)
	return temp1, temp2
}

func (lg *LogicGates) Not16(in [16]Bit) [16]Bit {
	out := [16]Bit{}
	for i := 0; i < len(in); i++ {
		out[i] = lg.Not(in[i])
	}
	return out
}

func (lg *LogicGates) And16(in1 [16]Bit, in2 [16]Bit) [16]Bit {
	out := [16]Bit{}
	for i := range in1 {
		out[i] = lg.And(in1[i], in2[i])
	}
	return out
}

func (lg *LogicGates) Or16(in1 [16]Bit, in2 [16]Bit) [16]Bit {
	out := [16]Bit{}
	for i := range in1 {
		out[i] = lg.Or(in1[i], in2[i])
	}
	return out
}

func (lg *LogicGates) Mux16(in1 [16]Bit, in2 [16]Bit, sel Bit) [16]Bit {
	out := [16]Bit{}
	for i := range in1 {
		out[i] = lg.Mux(in1[i], in2[i], sel)
	}
	return out
}

func (lg *LogicGates) Or8Way(in [8]Bit) Bit {
	var temp Bit = lg.Or(in[0], in[1])
	for i := 2; i < len(in); i++ {
		temp = lg.Or(in[i], temp)
	}
	return temp
}

func (lg *LogicGates) Mux4Way16(in1 [16]Bit, in2 [16]Bit, in3 [16]Bit, in4 [16]Bit, sel [2]Bit) [16]Bit {
	temp1 := lg.Mux16(in1, in2, sel[1])
	temp2 := lg.Mux16(in3, in4, sel[1])
	return lg.Mux16(temp1, temp2, sel[0])
}

func (lg *LogicGates) Mux8Way16(in1, in2, in3, in4, in5, in6, in7, in8 [16]Bit, sel [3]Bit) [16]Bit {

	tempSelector := [2]Bit{sel[1], sel[2]} //the order matters
	temp1 := lg.Mux4Way16(in1, in2, in3, in4, tempSelector)
	temp2 := lg.Mux4Way16(in5, in6, in7, in8, tempSelector)
	return lg.Mux16(temp1, temp2, sel[0])
}

func (lg *LogicGates) DMux4Way(in Bit, sel [2]Bit) (Bit, Bit, Bit, Bit) {

	temp1, temp2 := lg.DMux(in, sel[0])

	a, b := lg.DMux(temp1, sel[1])
	c, d := lg.DMux(temp2, sel[1])

	return a, b, c, d

}

func (lg *LogicGates) DMux8Way(in Bit, sel [3]Bit) (Bit, Bit, Bit, Bit, Bit, Bit, Bit, Bit) {

	temp1, temp2 := lg.DMux(in, sel[0])

	tempSelector := [2]Bit{sel[1], sel[2]}
	a, b, c, d := lg.DMux4Way(temp1, tempSelector)
	e, f, g, h := lg.DMux4Way(temp2, tempSelector)

	return a, b, c, d, e, f, g, h

}
