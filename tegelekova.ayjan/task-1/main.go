package main

import "fmt"

func main() {
	var firstOperand, secondOperand int

	_, err := fmt.Scan(&firstOperand)
	if err != nil {
		fmt.Println("Недопустимый первый операнд")
		return
	}

	_, err = fmt.Scan(&secondOperand)
	if err != nil {
		fmt.Println("Недопустимый второй операнд")
		return
	}

	var operation string
	_, err = fmt.Scan(&operation)
	if err != nil {
		fmt.Println("Недопустимая операция")
		return
	}

	switch operation {
	case "+":
		fmt.Println(firstOperand + secondOperand)
	case "-":
		fmt.Println(firstOperand - secondOperand)
	case "*":
		fmt.Println(firstOperand * secondOperand)
	case "/":
		if secondOperand == 0 {
			fmt.Println("Деление на ноль")
			return
		}
		fmt.Println(firstOperand / secondOperand)
	default:
		fmt.Println("Недопустимая операция")
	}
}
