package main

import (
	"bufio"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Vacancy struct {
	CompanyName string `json:"company_name"`
	Grade string `json:"grade"`
	Salary int `json:"salary"`
}

func PrintVacancies(list []Vacancy) {
	for i, v := range list {
		fmt.Printf("%d. Компания: %s, Позиция: %s, Зарплата: %d\n", i+1, v.CompanyName, v.Grade, v.Salary)
	}
}

func Vacancies() ([]Vacancy, error) {
	fileData, err := os.ReadFile("vacancies.json")
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return make([]Vacancy, 0, 10), nil
		}
		return nil, fmt.Errorf("Ошибка чтения файла: %w", err)
	}

	if len(fileData) == 0 {
		return make([]Vacancy, 0, 10), nil
	}

	var vacancies []Vacancy
	if err := json.Unmarshal(fileData, &vacancies); err != nil {
		return nil, fmt.Errorf("Ошибка парсинга JSON: %w", err)
	}

	return vacancies, nil
}

func SaveVacancies(v *[]Vacancy) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("ошибка сериализации: %w", err)
	}

	data = append(data, '\n')

	if err := os.WriteFile("vacancies.json", data, 0644); err != nil {
		return fmt.Errorf("ошибка записи файла: %w", err)
	}

	return nil
}


func main() {
	vacancies, err := Vacancies()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Не удалось загрузить вакансии: ", err)
	}
	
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
					fmt.Fprintln(os.Stderr, "Ошибка: Укажите 3 аргумента (название, компания, зарплата)")
					continue
				}
				salary, err := strconv.Atoi(args[2])
				if err != nil || salary < 0 {
					fmt.Fprintln(os.Stderr, "Ошибка: Используйте положительное число для указания зарплаты")
					continue
				}
				vacancy := Vacancy{CompanyName: args[0], Grade: args[1], Salary: salary}
				vacancies = append(vacancies, vacancy)
				SaveVacancies(&vacancies)
				err = SaveVacancies(&vacancies)
				fmt.Println("Вакансия добавлена.")

			case "list":
				if len(args) > 0 {
					fmt.Fprintln(os.Stderr, "Ошибка: Команда не принимает аргументы")
					continue
				}
				fmt.Println("Список вакансий:")
				PrintVacancies(vacancies)

			case "top":
				if len(args) == 0 {
					fmt.Fprintln(os.Stderr, "Ошибка: Укажите количество вакансий")
					continue
				}

				count, err := strconv.Atoi(args[0])
				if err != nil || count < 0 {
					fmt.Fprintln(os.Stderr, "Ошибка: Используйте положительное число для указания количества вакансий")
					continue
				}

				if count > len(vacancies) {
					fmt.Fprintln(os.Stderr, "Ошибка: Указанное число выше общего числа вакансий")
					continue
				}

				sortedBySalary := slices.Clone(vacancies)
				slices.SortFunc(sortedBySalary, func (a Vacancy, b Vacancy) int {
					return cmp.Compare(b.Salary, a.Salary)
				})
				sortedBySalary = sortedBySalary[:count]
				PrintVacancies(sortedBySalary)

			case "help":
				fmt.Println("\nДоступные команды:")
				fmt.Println("add <компания> <грейд> <зп> – добавить вакансию")
				fmt.Println("list – отобразить доступные вакансии")
				fmt.Println("top <n> – отобразить топ n вакансий по зарплате\n")
				
			default: 
				fmt.Fprintf(os.Stderr, "Неизвестная команда: %s. Введите help для отображения команд.\n", command)
				continue

		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка чтения ввода:", err)
	}
}