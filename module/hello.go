package main

import (
	"fmt"

	"rsc.io/quote"

	"hello/greetings"
)

func main() {
	fmt.Println(quote.Go())
	fmt.Println("Hello, World!")
	msg := greetings.Hello("Dgseo")
	fmt.Println(msg)
}
