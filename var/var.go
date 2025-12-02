package main

import "fmt"

func main() {
	var a int = 10
	fmt.Println(a)

	var f float32 = 11.
	fmt.Println(f)

	a = 12
	f = 13.1
	fmt.Println(a, f)

	var i, j, k int = 1, 2, 3
	fmt.Println(i, j, k)

	var idx = 1
	var s = "hi"
	fmt.Println(idx, s)

	const c int = 10
	const str string = "Hello"
	fmt.Println(c, str)

	const (
		apple  = 1
		banana = 2
		cherry = 3
	)
	fmt.Println(apple, banana, cherry)

	sas := "short assignment statement"
	fmt.Println(sas)
}
