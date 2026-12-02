package tasks

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func Task1() {
	var wg sync.WaitGroup
	wg.Add(3)

	go func() {
		defer wg.Done()
		fmt.Println(" [Горутина 1] Расчёт факториала...")
		result := 1
		for i := 1; i <= 10; i++ {
			result *= i
			time.Sleep(100 * time.Millisecond)
		}
		fmt.Printf(" [Горутина 1] 10! = %d\n", result)
	}()

	go func() {
		defer wg.Done()
		fmt.Println(" [Горутина 2] Генерация чисел...")
		sum := 0
		for i := 0; i < 5; i++ {
			sum += rand.Intn(100)
			time.Sleep(150 * time.Millisecond)
		}
		fmt.Printf(" [Горутина 2] Сумма случайных чисел: %d\n", sum)
	}()

	go func() {
		defer wg.Done()
		fmt.Println(" [Горутина 3] Сумма ряда...")
		sum := 0
		for i := 1; i <= 100; i++ {
			sum += i
			time.Sleep(50 * time.Millisecond)
		}
		fmt.Printf(" [Горутина 3] Сумма 1..100 = %d\n", sum)
	}()

	wg.Wait()
	fmt.Println(" Все горутины завершены")
}
