package main

import "fmt"

func main() {
	x := 10
	if x > 5 {
		fmt.Println("x is greater than 5")
	} else {
		fmt.Println("x is less than 5")
	}

	y := 10
	if y > 5 {
		fmt.Println("y is greater than 5")
	} else if y < 5 {
		fmt.Println("y is less than 5")
	} else {
		fmt.Println("y is equal to 5")
	}

	max := 10
	i := 5
	if val := i * 2; val < max {
		fmt.Println("val is less than max")
	} else {
		fmt.Println("val is greater than max")
	}

	var name string
	var category = 1

	switch category {
	case 1:
		name = "paper"
	case 2:
		name = "plastic"
	default:
		name = "other"
	}
	fmt.Println(name)
}

func grade(score int) {
	switch {
	case score >= 90:
		fmt.Println("A")
	case score >= 80:
		fmt.Println("B")
	case score >= 70:
		fmt.Println("C")
	case score >= 60:
		fmt.Println("D")
	default:
		fmt.Println("F")
	}
}
