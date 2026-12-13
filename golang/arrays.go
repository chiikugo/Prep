package main

import "fmt"

func main() {

	test := [...]string{"chinedu", "nkechi", "obi", "chioma"}

	for i := range test {
		fmt.Println(test[i])
	}
}
