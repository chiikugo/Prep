package main

import (
	"fmt"
	"math"
)

const word string = "constant"

func main() {

	fmt.Println(word)

	const o = 1300

	const d = o / 556

	fmt.Println(d)

	fmt.Println(int64(d))

	fmt.Println(math.Sin(d))

}
