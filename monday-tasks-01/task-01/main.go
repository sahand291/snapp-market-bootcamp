package main

import "fmt"

func main() {

	fmt.Println("sum result of []int{1, 2, 3, 4, 5}: ", sumNumbers([]int{1, 2, 3, 4, 5}))
	fmt.Println("sum result f []int{-1, 0, 1}: ", sumNumbers([]int{-1, 0, 1}))
	fmt.Println("sum result f  []int{}: ", sumNumbers([]int{-1, 0, 1}))

}

func sumNumbers(numbers []int) int {
	var sum int

	for _, num := range numbers {
		sum += num
	}

	return sum
}
