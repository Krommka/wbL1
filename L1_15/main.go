package main

import (
	"fmt"
	"strings"
)

//К каким негативным последствиям он может привести и как это исправить.
//justString в исходном коде ссылается на массив v. Поэтому если v большого размера, пока мы используем justString,
//этот массив не будет очищен, даже если сам v уже не используется. Решается копированием строки.
// Также нет защиты от того случая, когда v меньшего размера, чем justString. Решается проверкой длины строки.

var justString string

func someFunc() {
	v := createHugeString(1 << 10)
	justStringLen := 100
	if len(v) < justStringLen {
		justStringLen = len(v)
	}
	buf := make([]byte, justStringLen)
	copy(buf, v)
	justString = string(buf)
	fmt.Printf("justString = %v\n", justString)
}

func main() {
	someFunc()
}

func createHugeString(size int) string {
	res := strings.Repeat("a", size)
	fmt.Printf("res = %q, len= %d\n", res, len(res))
	return res
}
