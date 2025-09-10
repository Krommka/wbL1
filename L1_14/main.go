package main

import "fmt"

func main() {
	sl := make([]interface{}, 0)
	a := 10
	b := "01"
	c := true
	d := make(chan int)
	x := 10.0
	sl = append(sl, a)
	sl = append(sl, b)
	sl = append(sl, c)
	sl = append(sl, d)
	sl = append(sl, x)

	for i := 0; i < len(sl); i++ {
		fmt.Println(getType(sl[i]))
	}

}

func getType(input interface{}) string {
	switch v := input.(type) {
	case int:
		return fmt.Sprintf("Type %T, value: %v", v, v)
	case string:
		return fmt.Sprintf("Type %T, value: %v", v, v)
	case bool:
		return fmt.Sprintf("Type %T, value: %v", v, v)
	case chan interface{}, chan int, chan string, chan bool:
		return fmt.Sprintf("Type %T", v)
	default:
		return fmt.Sprintf("Unsupport type: %T", v)

	}
}
