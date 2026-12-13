package main

import "fmt"

func main() {

	i := 0

	for i <= 3 {
		fmt.Println(i)
		i = i + 1
	}

	for second := 0; second <= 2; second++ {
		fmt.Println(second)
	}

	for i := range 3 {
		fmt.Println("checking the range ", i, "okay")
	}
}
