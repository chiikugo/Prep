package main

import (
	"fmt"
	"time"
)

func main() {

	i := 3
	fmt.Print("this number", i, "as this")

	switch i {
	case 1:
		fmt.Println("one")
	case 2:
		fmt.Println("two")
	case 3:
		fmt.Println("three")
	}
	k := time.Now().Weekday()
	switch k {

	case time.Saturday, time.Sunday:
		fmt.Println("It's", k, "!")

	}

}
