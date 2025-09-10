package main

import "fmt"

func main() {
	result := Solve([]int{1, -1, 2, -2, 3})
	fmt.Println(result)
}

func Solve(arr []int) int {
	set := make(map[int]bool)
	for _, n := range arr {
		set[n] = true
	}
	for _, n := range arr {
		if !set[-n] {
			return n
		}
	}
	return 0
}
