package controlflow

import "fmt"

func Range() {
	fmt.Println("\nRange:")

	var names [3]string
	names[0] = "Pedro"
	names[1] = "Pâmela"
	names[2] = "Maria"

	for key, value := range names {
		fmt.Println(key, value)
	}

	for _, value := range names {
		fmt.Println(value)
	}

	for key := range names {
		fmt.Println(key)
	}
}
