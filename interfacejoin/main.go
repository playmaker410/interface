package main

import "fmt"

type Printer interface {
	Print()
}

type Scanner interface {
	Scan()
}

type ScanPrint interface {
	Printer
	Scanner
}

type Printing struct {
}

func (p Printing) Print() {
	fmt.Println("Printing.........")
}

func (p Printing) Scan() {
	fmt.Println("scannning..........")
}

func main() {
	p := Printing{}
	PrintandScan(p)
}

func PrintandScan(ps ScanPrint) {
	ps.Scan()
	ps.Print()
}
