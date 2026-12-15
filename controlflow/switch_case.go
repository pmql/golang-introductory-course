package controlflow

import (
	"fmt"
	"time"
)

func SwitchCase() {
	fmt.Println("\nSwitch:")

	today := time.Now().Weekday()

	switch time.Saturday {
	case today + 0:
		fmt.Println("Is today")
	case today + 1:
		fmt.Println("Is tomorrow")
	case today + 2:
		fmt.Println("Is in two days")
	default:
		fmt.Println("It is far")
	}
}
