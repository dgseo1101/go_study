package main

import "fmt"

func main() {
	var a = []int{1, 2, 3}
	a[1] = 10
	fmt.Println(a)

	s := make([]int, 5, 10)
	println(len(s), cap(s))

	var v []int

	if v == nil {
		println("Nil Slice")
	}
	println(v, len(v), cap(v))

	s1 := []int{1, 2, 3, 4, 5}
	s1 = s1[2:5]
	fmt.Println(s1)

	s1 = append(s1, 6)
	fmt.Println(s1)

	s1 = append(s1, 7, 8, 9)
	fmt.Println(s1)

	sliceA := make([]int, 0, 3)

	for i := 1; i <= 15; i++ {
		sliceA = append(sliceA, i)
		fmt.Println(len(sliceA), cap(sliceA))
	}

	fmt.Println(sliceA)

	sliceB := []int{1, 2, 3}
	sliceC := []int{4, 5, 6}

	sliceD := append(sliceB, sliceC...)
	fmt.Println(sliceD)

}
