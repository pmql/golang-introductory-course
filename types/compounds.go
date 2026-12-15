package types

import (
	"fmt"
	"strings"
)

func Compounds() {
	fmt.Println("\nArray:")

	var myLanguagesPrograming [6]string
	myLanguagesPrograming[0] = "Swift"
	myLanguagesPrograming[1] = "Golang"
	myLanguagesPrograming[2] = "Ruby"
	myLanguagesPrograming[3] = "C#"
	myLanguagesPrograming[4] = "JavaScript"
	myLanguagesPrograming[5] = "TypeScript"

	fmt.Println(myLanguagesPrograming)
	fmt.Println(strings.Join(myLanguagesPrograming[:], "-"))
	fmt.Println(myLanguagesPrograming[1])
	fmt.Println(myLanguagesPrograming[:4])
	fmt.Println(myLanguagesPrograming[2:6])
	fmt.Println(len(myLanguagesPrograming))

	fmt.Println("\nSlice:")

	var folder []string
	folder = append(folder, "photos", "files", "folder")

	fmt.Println(folder)
	fmt.Println(len(folder))
	fmt.Println(folder[1])
	fmt.Println(folder[len(folder)-1])
	fmt.Println(folder[1:2])

	folder = folder[:2]
	fmt.Println(folder)

	fmt.Println("\nMap:")

	var friends = map[string]int{}
	friends["Pedro"] = 24
	friends["Pâmela"] = 28

	fmt.Println(friends)
	fmt.Println(friends["Pedro"])
	fmt.Println(friends["Messi"])

	if idade, ok := friends["Pedro"]; ok {
		fmt.Println("Is my friend!", idade, ok)
	} else {
		fmt.Println("Is not my friend!")
	}

	delete(friends, "Pâmela")
	fmt.Println(friends)
}
