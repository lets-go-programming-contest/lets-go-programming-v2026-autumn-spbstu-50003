package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func calculate(a, b float64, op string) (float64, error) {
	switch op {
	case "+":
		return a + b, nil
	case "-":
		return a - b, nil
	case "*":
		return a * b, nil
	case "/":
		if b == 0 {
			return 0, fmt.Errorf("деление на ноль невозможно")
		}
		return a / b, nil
	default:
		return 0, fmt.Errorf("неизвестная операция: %q", op)
	}
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Простой калькулятор.")
	fmt.Println("Введите выражение в формате: число операция число")
	fmt.Println("Например: 2 + 3 или 10 / 4")

	for {
		fmt.Print("> ")

		line, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Ошибка чтения ввода:", err)
			return
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		parts := strings.Fields(line)
		if len(parts) != 3 {
			fmt.Println("Ожидались три части: число, операция (+ - * /), число")
			continue
		}

		a, err := strconv.ParseFloat(parts[0], 64)
		if err != nil {
			fmt.Println("Первый аргумент — не число:", parts[0])
			continue
		}

		b, err := strconv.ParseFloat(parts[1+1], 64)
		if err != nil {
			fmt.Println("Второй аргумент — не число:", parts[2])
			continue
		}

		result, calcErr := calculate(a, b, parts[1])
		if calcErr != nil {
			fmt.Println("Ошибка:", calcErr)
			continue
		}

		fmt.Printf("Результат: %g\n", result)
	}
}