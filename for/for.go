package main

import "fmt"

func main() {
	sum := 0
	for i := 1; i <= 100; i++ {
		sum += i
	}
	fmt.Println(sum)

	n := 1
	for n < 100 {
		n *= 2
	}
	fmt.Println(n)

	// for {
	// 	fmt.Println("infinite loop")
	// } // infinite loop

	names := []string{"John", "Jane", "Jim", "Jill"}
	for i, name := range names {
		fmt.Println(i, name)
	}

	a := 1
	for a < 15 {
		if a == 5 {
			a += a
			continue
		}

		if a > 10 {
			break
		}
		fmt.Println(a)
		a += 1
	}
	if a == 11 {
		goto END // 지정한 레이블로 이동
	}
END:
	fmt.Println("END")
}
