package main

import (
	"fmt"
	"os"
)

func main() {
	var a, b int
	var op string

	if _, err := fmt.Scan(&a); err != nil {
		fmt.Println("Invalid first operand")
		os.Exit(1)
	}

	if _, err := fmt.Scan(&b); err != nil {
		fmt.Println("Invalid second operand")
		os.Exit(1)
	}

	if _, err := fmt.Scan(&op); err != nil {
		fmt.Println("Invalid operation")
		os.Exit(1)
	}

	var result int
	switch op {
	case "+":
		result = a + b
	case "-":
		result = a - b
	case "*":
		result = a * b
	case "/":
		if b == 0 {
			fmt.Println("Division by zero")
			os.Exit(1)
		}
		result = a / b
	default:
		fmt.Println("Invalid operation")
		os.Exit(1)
	}

	fmt.Println(result)
}
