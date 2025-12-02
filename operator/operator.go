package main

import "fmt"

func main() {
	a := 10
	b := 20
	c := (a + b) / 5
	fmt.Println(c)

	fmt.Println(a > b)
	fmt.Println(a < b)
	fmt.Println(a == b)
	fmt.Println(a != b)
	fmt.Println(a >= b)
	fmt.Println(a <= b)
	fmt.Println(a & b)
	fmt.Println(a | b)
	fmt.Println(a ^ b)
	fmt.Println(a &^ b)
	fmt.Println(a << b)
	fmt.Println(a >> b)
	fmt.Println(a &^ b)
	fmt.Println(a<<b, a>>b)

	v := 10
	p := &v
	fmt.Println(p, *p)
}
