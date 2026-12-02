package tasks

import (
	"fmt"
	"math/rand"
	"time"
)

func Task3() {
	numbers := make(chan int)
	parity := make(chan string)

	go func() {
		for i := 0; i < 10; i++ {
			numbers <- rand.Intn(100)
			time.Sleep(100 * time.Millisecond)
		}
		close(numbers)
	}()

	go func() {
		for num := range numbers {
			if num%2 == 0 {
				parity <- fmt.Sprintf("%d — чётное", num)
			} else {
				parity <- fmt.Sprintf("%d — нечётное", num)
			}
			time.Sleep(50 * time.Millisecond)
		}
		close(parity)
	}()

	fmt.Println(" Демонстрация select:")
	for {
		select {
		case msg, ok := <-parity:
			if !ok {
				fmt.Println(" Все сообщения получены")
				return
			}
			fmt.Printf("   %s\n", msg)
		case <-time.After(500 * time.Millisecond):
			fmt.Println("    Таймаут — данных нет")
		}
	}
}
