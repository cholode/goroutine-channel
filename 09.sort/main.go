package main

import (
	"cmp"
	"fmt"
	"slices"
	"sort"
)

func Exp1() {
	s := []int{5, 4, 3, 2, 1}
	sort.Ints(s) // [1 2 3 4 5]
	fmt.Println(s)
}

type Person struct {
	Name string
	Age  int
}

func Exp2() {
	people := []Person{
		{"Alice", 30},
		{"Bob", 25},
		{"Charlie", 35},
	}

	// 1. 按年龄升序
	slices.SortFunc(people, func(a, b Person) int {
		return cmp.Compare(a.Age, b.Age)
	})
	fmt.Println("按年龄升序:", people) // [{Bob 25} {Alice 30} {Charlie 35}]

	// 2. 按年龄降序，年龄相同按姓名升序
	slices.SortFunc(people, func(a, b Person) int {
		if a.Age != b.Age {
			return cmp.Compare(b.Age, a.Age) // 交换ab的位置即可降序
		}
		return cmp.Compare(a.Name, b.Name)
	})
	fmt.Println("年龄降序 & 姓名升序:", people) // [{Charlie 35} {Alice 30} {Bob 25}]
}
func main() {
	Exp2()
}
