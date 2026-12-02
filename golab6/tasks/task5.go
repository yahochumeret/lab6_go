package tasks

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Operation struct {
	A, B   int
	Op     string
	Result chan int
}

func Task5() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println(" Многопоточный калькулятор")
	fmt.Println("Введите примеры через запятую или по одному на строку.")
	fmt.Println("Когда закончите, введите 'done' (или оставьте строку пустой).")
	fmt.Println("---------------------------------------------------------")

	var inputRequests []string

	// 1. Сбор всех задач от пользователя
	for {
		fmt.Print("> ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if strings.ToLower(input) == "done" || input == "" {
			break
		}

		// Если ввели через запятую — разбиваем
		parts := strings.Split(input, ",")
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if p != "" {
				inputRequests = append(inputRequests, p)
			}
		}
	}

	if len(inputRequests) == 0 {
		fmt.Println(" Вы не ввели ни одного примера!")
		return
	}

	fmt.Printf("\nНачинаю параллельную обработку %d примеров...\n\n", len(inputRequests))

	// 2. Подготовка каналов и воркеров
	operations := make(chan Operation, len(inputRequests))
	var wg sync.WaitGroup

	// Запускаем 3 воркера
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for op := range operations {
				var result int
				var isError bool

				// Вычисление
				switch op.Op {
				case "+":
					result = op.A + op.B
				case "-":
					result = op.A - op.B
				case "*":
					result = op.A * op.B
				case "/":
					if op.B == 0 {
						fmt.Printf(" Воркер %d:  Ошибка: Деление на ноль в примере %d / 0\n", workerID, op.A)
						isError = true
					} else {
						result = op.A / op.B
					}
				default:
					fmt.Printf(" Воркер %d:  Ошибка: Неизвестная операция '%s'\n", workerID, op.Op)
					isError = true
				}

				// Имитация сложного вычисления (чтобы было видно параллельность)
				time.Sleep(300 * time.Millisecond)

				if !isError {
					fmt.Printf(" Воркер %d: %d %s %d = %d\n", workerID, op.A, op.Op, op.B, result)
				}
				op.Result <- result
			}
		}(i)
	}

	// 3. Отправка всех задач в канал разом
	for _, req := range inputRequests {
		// Парсинг строки вида "10 + 5"
		parts := strings.Fields(req)
		if len(parts) != 3 {
			fmt.Printf(" Пропущен неверный формат: '%s' (нужно: число операция число)\n", req)
			continue
		}

		a, err1 := strconv.Atoi(parts[0])
		b, err2 := strconv.Atoi(parts[2])
		op := parts[1]

		if err1 != nil || err2 != nil {
			fmt.Printf(" Пропущены нечисловые аргументы в '%s'\n", req)
			continue
		}

		operations <- Operation{
			A:      a,
			B:      b,
			Op:     op,
			Result: make(chan int, 1), // Канал для результата (не блокирует воркер)
		}
	}

	close(operations)
	wg.Wait() // Ждем, пока все воркеры разберут очередь
	fmt.Println("\n Все вычисления завершены.")
}
