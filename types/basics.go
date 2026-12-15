package types

import (
	"fmt"
	"math"
	"strings"
)

/*
	- int8: from -128 to 127;
	- int16: from -32768 to 32767;
	- int32: from -2147483648 a 2147483648
	- int64: from -9223372036854775808 to 9223372036854775807
*/

func BasicTypes() {
	fmt.Println("Int:")

	var idade int = 30
	fmt.Println(idade)

	var year int16 = 2026
	fmt.Println(year)

	var result int8 = 1000 / 80
	fmt.Println(result)

	fmt.Println("\nFloat:")

	var floatNumber float32 = 1.2
	const PI float64 = math.Pi
	var ray float64 = 789.09
	var area = PI * math.Pow(ray, 2)

	fmt.Println(floatNumber)
	fmt.Println(PI)
	fmt.Println(ray)
	fmt.Println(area)

	fmt.Println("\nBool:")

	var myBool bool

	fmt.Println(myBool)
	fmt.Println(10 > 5)
	fmt.Println(5 >= 10)
	fmt.Println((5 * 2) >= 10)

	fmt.Println("\nString:")

	input := "My favorite language is"
	const languageProgram string = "Golang!"

	fmt.Println(strings.ToUpper(languageProgram))
	fmt.Println(strings.ToLower(languageProgram))
	fmt.Println(strings.Contains(input, "My"))  // Return a bool.
}
