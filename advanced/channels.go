package advanced

import (
	"fmt"
	"time"
)

func Channels() {
	fmt.Println("\nChannels:")

	ch := make(chan int, 3)

	go func() {
		/* ch <- 1
		ch <- 2
		ch <- 3 */

		for i := 0; i < 5; i++ {
			ch <- i
		}

		close(ch)

		fmt.Println("Finished")
	}()

	time.Sleep(time.Second * 1)

	/* value := <- ch
	fmt.Printf("Channel's value: %d\n", value) */

	for value := range ch {
		fmt.Printf("Read: %d\n", value)
	}
}
