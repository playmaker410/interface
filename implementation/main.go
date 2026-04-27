package main

import "fmt"

type Calculator interface {
	add(a, b int) int
	minus(a, b int) int
}

type simpcalc struct {
	age   int
	score int
}

func (s simpcalc) add(a, b int) int {
	return a + b
}

func (s simpcalc) minus(a, b int) int {
	return a - b
}

func main() {
	var c Calculator = simpcalc{}
	fmt.Println(c.add(5, 3))   // 8
	fmt.Println(c.minus(5, 3)) // 2
}
