package main

import (
	"fmt"
	"golab6/tasks"
)

func main() {
	fmt.Println(" Лабораторная работа №6: Параллелизм ")

	fmt.Println("\n Задание 1: Горутины ")
	tasks.Task1()

	fmt.Println("\n Задание 2: Каналы (Фибоначчи) ")
	tasks.Task2()

	fmt.Println("\n Задание 3: select (чётность) ")
	tasks.Task3()

	fmt.Println("\n Задание 4: Мьютексы ")
	tasks.Task4()

	fmt.Println("\n Задание 5: Калькулятор ")
	tasks.Task5()

	fmt.Println("\n Задание 6: Пул воркеров ")
	tasks.Task6()
}
