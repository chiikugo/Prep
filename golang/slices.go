package main

import "fmt"

func main() {

	s := []string{"1", "2", "3", "4", "5"}
	var k []string

	fmt.Println("unint:", s, k == nil, len(s) == 0)

	s = make([]string, 3)
	s[0] = "1"
	s[1] = "2"
	s[2] = "3"

	fmt.Println("Stuff:", s, "len", len(s), "cap", cap(s))

}
