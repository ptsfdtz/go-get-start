package main

import "fmt"

func main() {
	p := 1
	q := &p
	*q = 3
	fmt.Println(*q)
	fmt.Println(p)
}
