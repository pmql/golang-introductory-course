package advanced

import "fmt"

type Developer struct {
	Name      string
	Area      []string
	Languages []string
}

func Pointers() {
	fmt.Println("\nPointers:")

	var dev01 Developer = Developer{
		Name: "Pedro",
		Area: []string { "Mobile", "Backend" },
		Languages: []string{
			"JavaScript",
			"TypeScript",
			"React Native",
			"C#",
			".NET",
			"Golang",
		},
	}

	fmt.Println(dev01)
	fmt.Println(dev01.Name)
	fmt.Println(dev01.Area)
	fmt.Println(dev01.Languages)

	var dev02 *Developer = &dev01
	fmt.Println(dev02)
	fmt.Println(dev02.Name)
	fmt.Println(dev02.Area)
	fmt.Println(dev02.Languages)

	fmt.Println(&dev01.Name)
	fmt.Println(&dev02.Name)

	dev02.Languages = append(dev02.Languages, "Node.js")
	dev02.Languages = append(dev02.Languages, "NestJS")

	fmt.Println(dev02.Languages)
	fmt.Println(dev01.Languages)
}
