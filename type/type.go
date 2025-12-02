package main

import "fmt"

func main() {
	rawLiteral := "asd \n qwe \n zxc"
	fmt.Println(rawLiteral)

	plusLiteral := "asd \n qwe \n" + "zxc"
	fmt.Println(plusLiteral)

	i := 100
	u := uint(i)
	f := float32(i)
	fmt.Println(u, f)

	str := "ABC"
	bytes := []byte(str)
	str2 := string(bytes)
	fmt.Println(str, bytes, str2)
}
