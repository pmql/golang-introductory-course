package structures

import "fmt"

type User struct {
	Name     string
	IsActive bool
}

func (user User) Greet() {
	user.Name = "Neymar Jr."
	fmt.Printf("Is the user %s active? %t", user.Name, user.IsActive)
}

func (user *User) GreetWithPointer() {
	fmt.Printf("Is the user %s active? %t\n", user.Name, user.IsActive)
}

func Methods() {
	fmt.Println("\nMethods:")

	var user = User{Name: "Pedro", IsActive: true}

	fmt.Println(user.Name)

	user.Greet()
	fmt.Print("\n")
	user.GreetWithPointer()
}
