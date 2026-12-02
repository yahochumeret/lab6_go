package tasks

import "fmt"

func Task2() {
	ch := make(chan int)

	go func() {
		fmt.Println(" Генератор: начинаю отправку")
		a, b := 0, 1
		for i := 0; i < 10; i++ {
			ch <- a
			a, b = b, a+b
		}
		close(ch)
		fmt.Println(" Генератор: канал закрыт")
	}()

	fmt.Println(" Читатель: получаю числа:")
	for num := range ch {
		fmt.Printf("   %d\n", num)
	}
	fmt.Println(" Читатель: канал закрыт, выходим")
}
