package main

import "fmt"

func main() {

	test := map[any]any{}

	test["m1"] = 7
	test["m2"] = 8

	var storage int

	for _, k := range test {

		storage = storage + k.(int)

	}

	fmt.Println(storage)

}
