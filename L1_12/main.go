package main

import "fmt"

func main() {
	data := []string{"cat", "cat", "dog", "cat", "tree"}

	mp := make(map[string]struct{}, len(data))

	for _, v := range data {
		mp[v] = struct{}{}
	}

	res := make([]string, 0, len(mp))

	for k := range mp {
		res = append(res, k)
	}
	fmt.Println(res)

}
