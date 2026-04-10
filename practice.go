package main

import "fmt"

func awesomeProject() {
	var first int = 2
	var second int = 10
	fmt.Println(first + second)
	fmt.Println(first * second)
	fmt.Println(first / second)
	fmt.Println(first % second)
	fmt.Println(first - second)

	result := first == second
	fmt.Println(result)

	result1 := first > second
	fmt.Println(result1)
}
