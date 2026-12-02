package tasks

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
)

func Task6() {
	reader := bufio.NewReader(os.Stdin)

	// 1. Спрашиваем количество воркеров
	fmt.Print("Введите количество воркеров (например, 3): ")
	workersInput, _ := reader.ReadString('\n')
	workersInput = strings.TrimSpace(workersInput)

	numWorkers, err := strconv.Atoi(workersInput)
	if err != nil || numWorkers <= 0 {
		fmt.Println(" Некорректное число! Будет запущено 3 воркера по умолчанию.")
		numWorkers = 3
	}

	// 2. Открываем файл с задачами
	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Println(" Ошибка: не удалось открыть файл 'input.txt'")
		fmt.Println("Убедитесь, что файл лежит в корневой папке проекта (рядом с main.go).")
		return
	}
	defer file.Close() // Закроем файл, когда закончим

	// 3. Читаем строки из файла
	var tasksList []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" { // Пропускаем пустые строки
			tasksList = append(tasksList, line)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println(" Ошибка при чтении файла:", err)
		return
	}

	if len(tasksList) == 0 {
		fmt.Println(" Файл 'input.txt' пуст или содержит только пустые строки!")
		return
	}

	fmt.Printf("\nЗапуск %d воркеров. В файле найдено %d строк(и).\n", numWorkers, len(tasksList))

	// 4. Настраиваем каналы
	jobs := make(chan string, len(tasksList))
	results := make(chan string, len(tasksList))
	var wg sync.WaitGroup

	// Запускаем воркеров
	for i := 1; i <= numWorkers; i++ {
		wg.Add(1)
		go worker(i, jobs, results, &wg)
	}

	// 5. Отправляем задачи
	for _, item := range tasksList {
		jobs <- item
	}
	close(jobs) // Задач больше нет

	// 6. Ждем завершения и закрываем результаты
	go func() {
		wg.Wait()
		close(results)
	}()

	// 7. Выводим результаты
	fmt.Println("\nРезультаты реверсирования:")
	for result := range results {
		fmt.Printf("  %s\n", result)
	}

	fmt.Println("\n Пул воркеров завершён")
}

// worker переворачивает строку и отправляет результат
func worker(id int, jobs <-chan string, results chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	for job := range jobs {
		runes := []rune(job)
		for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
			runes[i], runes[j] = runes[j], runes[i]
		}
		reversed := strings.ToUpper(string(runes))
		results <- fmt.Sprintf("Воркер %d: %q → %q", id, job, reversed)
	}
}
