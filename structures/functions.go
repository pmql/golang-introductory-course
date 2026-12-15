package structures

import "fmt"

func sum(x int, y int) int {
	return x + y
}

func Functions() {
	fmt.Println("\nFunctions")

	var result = sum(10, 40)
	fmt.Println(result)

	var multiply = func(x float64, y float64) float64 {
		return x * y
	}
	fmt.Println(multiply(10, 10))
}
