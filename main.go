package main

import (
	"bufio"
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Vacancy struct {
	companyName string
	grade string
	salary int
}

func PrintVacancies(list []Vacancy) {
	for i, v := range list {
		fmt.Printf("%d. Компания: %s, Позиция: %s, Зарплата: %d\n", i+1, v.companyName, v.grade, v.salary)
	}
}


func main() {
	vacancies := make([]Vacancy, 0, 10)
	
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("\nПриветствую в трекере вакансий!")
	fmt.Println("Используй команду help для отображения доступных команд.\n")
	for {
		fmt.Print("> ")

		if !scanner.Scan() {
			break
		}

		input := strings.TrimSpace(scanner.Text())

		if input == "" {
			continue
		}

		parts := strings.Fields(input)

		command := parts[0]
		args := parts[1:]

		switch command {
			case "add":
				if len(args) < 3 {
					fmt.Println("Ошибка: Укажите 3 аргумента (название, компания, зарплата)")
					continue
				}
				salary, err := strconv.Atoi(args[2])
				if err != nil || salary < 0 {
					fmt.Println("Ошибка: Используйте положительное число для указания зарплаты")
					continue
				}
				vacancy := Vacancy{companyName: args[0], grade: args[1], salary: salary}
				vacancies = append(vacancies, vacancy)
				fmt.Println("Вакансия добавлена.")

			case "list":
				if len(args) > 0 {
					fmt.Println("Ошибка: Команда не принимает аргументы")
					continue
				}
				fmt.Println("Список вакансий:")
				PrintVacancies(vacancies)

			case "top":
				if len(args) == 0 {
					fmt.Println("Ошибка: Укажите количество вакансий")
					continue
				}

				count, err := strconv.Atoi(args[0])
				if err != nil || count < 0 {
					fmt.Println("Ошибка: Используйте положительное число для указания количества вакансий")
					continue
				}

				if count > len(vacancies) {
					fmt.Println("Ошибка: Указанное число выше общего числа вакансий")
					continue
				}

				sortedBySalary := slices.Clone(vacancies)
				slices.SortFunc(sortedBySalary, func (a Vacancy, b Vacancy) int {
					return cmp.Compare(b.salary, a.salary)
				})
				sortedBySalary = sortedBySalary[:count]
				PrintVacancies(sortedBySalary)

			case "help":
				fmt.Println("\nДоступные команды:")
				fmt.Println("add <компания> <грейд> <зп> – добавить вакансию")
				fmt.Println("list – отобразить доступные вакансии")
				fmt.Println("top <n> – отобразить топ n вакансий по зарплате\n")
				
			default: 
				fmt.Printf("Неизвестная команда: %s. Введите help для отображения команд.\n", command)
				continue

		}
	}

	err := scanner.Err()

	if err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка чтения ввода:", err)
	}
}