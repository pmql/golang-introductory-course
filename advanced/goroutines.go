package advanced

import (
	"fmt"
	"time"
)

func showMessage(message string) {
	fmt.Printf("Message: %s\n", message)
}

func sayHello() {
	for i := 0; i < 3; i++ {
		fmt.Println("Hello")
		time.Sleep(100 * time.Millisecond)
	}
}

func Goroutines() {
	fmt.Println("\nGoroutines:")

	go showMessage("I am using Golang...")
	time.Sleep(1 * time.Millisecond)

	fmt.Println("Hello, World! I am Golang!")

	go sayHello()
	time.Sleep(1 * time.Second)

	fmt.Println("Finished")
}
