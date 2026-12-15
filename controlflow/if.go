package controlflow

import (
	"errors"
	"fmt"
)

func thisIsAnError() error {
	return errors.New("this is an error")
}

func If() {
	fmt.Println("\nIf:")

	note := 75

	if note >= 90 {
		fmt.Println("Approved with bonus!")
	} else if note >= 70 {
		fmt.Println("Approved!")
	} else {
		fmt.Println("Failed")
	}

	if err := thisIsAnError(); err != nil {
		fmt.Println(err.Error())
	}

	players := map[string]int{
		"pedro": 26,
	}

	if value, ok := players["pedro"]; ok {
		fmt.Println(value, ok)
	}
}
