package main

import "fmt"

func Example_variables() {
	a := 10
	a = a + 2
	fmt.Println(a)
	// Output: 12
}

func Example_types() {
	var count int = -1
	var size uint = 2
	ratio := 0.5
	ready := true
	name := "Go"
	fmt.Printf("%T %T %T %T %T\n", count, size, ratio, ready, name)
	// Output: int uint float64 bool string
}

func Example_operators() {
	a, b := 7, 2
	fmt.Println(a+b, a-b, a*b, a/b, a%b)
	fmt.Println(float64(a) / float64(b))
	fmt.Println(a&b, a|b, !(a < b))
	a++
	b--
	fmt.Println(a, b)
	// Output:
	// 9 5 14 3 1
	// 3.5
	// 2 7 true
	// 8 1
}

func Example_conditions() {
	if a := 10; a > 0 {
		fmt.Println(a, "is positive")
	} else {
		fmt.Println(a, "is not positive")
	}

	n := 20
	switch n {
	case 10:
		fmt.Println("ten")
	case 20:
		fmt.Println("twenty")
	default:
		fmt.Println("other")
	}
	// Output:
	// 10 is positive
	// twenty
}

func Example_loops() {
	total := 0
	for i := 1; i <= 5; i++ {
		total += i
	}
	fmt.Println(total)
	// Output: 15
}

func sum(a, b int) int {
	return a + b
}

func swap(a, b int) (int, int) {
	return b, a
}

func transformSum(a, b int, transform func(int) int) int {
	return transform(sum(a, b))
}

func Example_functions() {
	fmt.Println(sum(10, 20))
	x, y := swap(10, 20)
	fmt.Println(x, y)
	double := func(n int) int { return n * 2 }
	fmt.Println(transformSum(10, 20, double))
	// Output:
	// 30
	// 20 10
	// 60
}

func Example_arrays() {
	arr := [3]int{1, 2, 3}
	values := arr[:2]
	values[0] = 9
	fmt.Println(arr, values)
	other := make([]int, 0, 3)
	other = append(other, 4, 5)
	fmt.Println(len(other), cap(other), other)
	// Output:
	// [9 2 3] [9 2]
	// 2 3 [4 5]
}

func Example_maps() {
	scores := map[string]int{"Alice": 0}
	value, ok := scores["Alice"]
	fmt.Println(value, ok)
	value, ok = scores["Bob"]
	fmt.Println(value, ok)
	scores["Bob"] = 2
	fmt.Println(scores["Bob"])
	// Output:
	// 0 true
	// 0 false
	// 2
}

type Person struct {
	name string
	age  int
}

func Example_structs() {
	p := Person{name: "Alice", age: 20}
	fmt.Println(p.name, p.age)
	// Output: Alice 20
}

func Example_pointers() {
	main()
	// Output:
	// 3
	// 3
}

func (p *Person) sayHello() {
	fmt.Println("Hello, my name is", p.name)
}

func Example_methods() {
	p := Person{name: "Alice", age: 20}
	p.sayHello()
	// Output: Hello, my name is Alice
}
