package main

import (
	"fmt"
	"sort"
)

func Exp1() {
	s := []int{5, 4, 3, 2, 1}
	sort.Ints(s) // [1 2 3 4 5]
	fmt.Println(s)
}

func main() {
	Exp1()
}
