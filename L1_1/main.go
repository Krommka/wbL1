package main

import (
	"fmt"
	"wb_l1/L1_1/action"
	"wb_l1/L1_1/human"
)

func main() {
	h := human.NewHuman("Ivan", "Petrov", 18)
	a := action.NewAction(h)
	a.DoAction()
	fmt.Println("ID:", a.HumanID())
}
