package structures

import "fmt"

type Client struct {
	Id       int
	Name     string
	Address  Address
	Email    string
	IsActive bool
}

type Address struct {
	Street       string
	Num          int8
	Neighborhood string
	City         string
	State        string
}

func Structs() {
	fmt.Println("\nStruct:")

	firstClient := Client{
		Name:     "Pedro",
		IsActive: true,
		Address: Address{
			Street:       "Rua ABC",
			Num:          123,
			Neighborhood: "Centro",
			City:         "Curitiba",
			State:        "PR",
		},
	}

	fmt.Println(firstClient)
	fmt.Println(firstClient.Name)
	fmt.Println(firstClient.Id)
	fmt.Println(firstClient.IsActive)

	if firstClient.IsActive {
		fmt.Println(firstClient.Name)
	}

	firstClient.Name = "Pedro Miquelin"
	fmt.Println(firstClient)
}
