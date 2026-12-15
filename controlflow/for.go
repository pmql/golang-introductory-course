package controlflow

import "fmt"

func For() {
	fmt.Println("\nFor:")

	sum := 0

	for i := 0; i <= 10; i++ {
		fmt.Println(i)
		sum += i
	}

	fmt.Println(sum)

	var nums = []int{1, 2, 3, 4, 5} // Slice

	for i := 0; i <= len(nums); i++ {
		fmt.Println(i)
	}

	var names [3]string
	names[0] = "Pedro"
	names[1] = "Pâmela"
	names[2] = "Maria"

	for i := 0; i < len(names); i++ {
		fmt.Println(names[i])
	}

	// While:
	var myAge int8 = 0

	for myAge < 18 {
		fmt.Println("You are not adult!")
		myAge++ // Only to stop the for loop.
	}
}
