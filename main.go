package main

import (
	"fmt"

	"github.com/mequelim/golang-introductory-course/advanced"
	controlFlow "github.com/mequelim/golang-introductory-course/controlflow"
	"github.com/mequelim/golang-introductory-course/meet"
	"github.com/mequelim/golang-introductory-course/structures"
	goTypes "github.com/mequelim/golang-introductory-course/types"
	"github.com/mequelim/golang-introductory-course/variablesandconstants"
)

func main() {
	fmt.Println("Hello, World!")

	//? meet module:
	fmt.Println("\nMeet module:")
	meet.Say("Hello, Go!")

	fmt.Println(meet.X)

	//? variablesandconstants module:
	fmt.Println("\nvariablesandconstants module:")

	variablesandconstants.Variables()
	variablesandconstants.Constants()

	//? types module:
	fmt.Println("\ntypes:")

	goTypes.BasicTypes()
	goTypes.Compounds()

	//? fluxcontrol module:
	fmt.Println("\nControl flux:")

	controlFlow.If()
	controlFlow.SwitchCase()
	controlFlow.For()
	controlFlow.Range()

	//? structures:
	structures.Structs()
	structures.Functions()
	structures.Methods()

	//? advanced:
	advanced.Pointers()
	advanced.Goroutines()
	advanced.Channels()
}
