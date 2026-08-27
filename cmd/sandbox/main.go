package main

import calc "gatesandbox"

func main() {
	var c calc.Calc
	_ = c.Add(1, 2)
	_ = c.Divide(10, 2)
	_, _ = c.DivideChecked3(10, 2)
	_ = UseDirect()
}

func UseDirect() int {
	return calc.Add(3, 4)
}
