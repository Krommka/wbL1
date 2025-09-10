package main

import (
	"fmt"
)

func main() {
	inputSlice := []int64{1, 0, -1, -9223372036854775808, 9223372036854775807, 134, 454633}
	testcaseSlice := []struct {
		index int
		value bool
	}{{0, true}, {0, false}, {63, true},
		{63, false}, {5, true}, {5, false}}

	for _, input := range inputSlice {
		fmt.Printf("Binary representation of %d: %064b\n", input, uint64(input))
		for _, testcase := range testcaseSlice {
			result, err := setBit(input, testcase.index, testcase.value)
			if err != nil {
				fmt.Println(err)
				return
			}
			fmt.Printf("Setting bit %d on %v: %064b. Get the number: %d\n",
				testcase.index, testcase.value, uint64(result), result)

		}
		fmt.Println()
	}
}

func setBit(number int64, index int, value bool) (int64, error) {
	if index > 63 || index < 0 {
		return 0, fmt.Errorf("incorrect index")
	}
	mask := int64(1 << uint(index))
	//fmt.Printf("mask = %064b\n", mask)
	if value {
		return number | mask, nil
	} else {
		return number & ^mask, nil
	}
}
