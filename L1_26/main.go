package main

import (
	"fmt"
	"strings"
)

func main() {
	sl := []string{"Hello World", "abcd", "abCdefAaf", "aabcd", "пвапук", "фывапр"}
	for _, v := range sl {
		res := checkDuplicateChar(v)
		fmt.Printf("%s -> %v\n", v, res)
	}
}

func checkDuplicateChar(data string) bool {
	data = strings.ToLower(data)
	runeData := []rune(data)
	mp := make(map[rune]struct{})
	for i := 0; i < len(runeData); i++ {
		if _, ok := mp[runeData[i]]; ok {
			return false
		}
		mp[runeData[i]] = struct{}{}
	}
	return true
}
