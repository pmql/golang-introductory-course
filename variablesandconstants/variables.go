package variablesandconstants

import "fmt"

func Variables() {
	var text string = "Golang"
	fmt.Println(text)

	text = "C#"
	fmt.Println(text)

	var myAge = 24
	fmt.Println(myAge)

	var isActive bool // Implicit initilization.
	fmt.Println(isActive)

	var randomicNumber int
	fmt.Println(randomicNumber)

	randomicString := "Pedro"
	randomicString += " Miquelin"
	fmt.Println(randomicString)
}
