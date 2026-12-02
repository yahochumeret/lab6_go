package tasks

import (
	"fmt"
	"sync"
)

func Task4() {
	fmt.Println(" БЕЗ мьютекса (гонка данных) ")
	runCounter(false)

	fmt.Println("\n С мьютексом (корректно) ")
	runCounter(true)
}

func runCounter(useMutex bool) {
	var counter int
	var mu sync.Mutex
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if useMutex {
				mu.Lock()
				counter++
				mu.Unlock()
			} else {
				counter++
			}
		}()
	}
	wg.Wait()

	fmt.Printf("Итоговое значение: %d\n", counter)
	if !useMutex {
		fmt.Println(" Ожидалось 1000, но результат может быть меньше!")
	}
}
