package main

import "fmt"

type Viewer interface {
	View()
}

type Names struct {
	name    string
	age     int
	address string
}

func (n Names) View() {
	fmt.Println(n.name)
	fmt.Println(n.age)
	fmt.Println(n.address)
}

func main() {
	n := Names{"Playmaker", 19, "No2 onuagu strt Umuchigbo iji nike"}
	Viewall(n)

}

func Viewall(V Viewer) {
	V.View()

}
