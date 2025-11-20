package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("=== Simple CLI Calculator ===")
	fmt.Println("Operations: +, -, *, /")
	fmt.Println("Type 'exit' to quit")
	fmt.Println()

	for {
		fmt.Print("Enter first number: ")
		num1Str, _ := reader.ReadString('\n')
		num1Str = strings.TrimSpace(num1Str)

		if num1Str == "exit" {
			fmt.Println("Goodbye!")
			break
		}

		num1, err := strconv.ParseFloat(num1Str, 64)
		if err != nil {
			fmt.Println("Error: Invalid number. Please try again.")
			continue
		}

		fmt.Print("Enter operator (+, -, *, /): ")
		operator, _ := reader.ReadString('\n')
		operator = strings.TrimSpace(operator)

		if operator == "exit" {
			fmt.Println("Goodbye!")
			break
		}

		fmt.Print("Enter second number: ")
		num2Str, _ := reader.ReadString('\n')
		num2Str = strings.TrimSpace(num2Str)

		if num2Str == "exit" {
			fmt.Println("Goodbye!")
			break
		}

		num2, err := strconv.ParseFloat(num2Str, 64)
		if err != nil {
			fmt.Println("Error: Invalid number. Please try again.")
			continue
		}

		result, err := calculate(num1, num2, operator)
		if err != nil {
			fmt.Printf("Error: %v\n\n", err)
			continue
		}

		fmt.Printf("Result: %.2f %s %.2f = %.2f\n\n", num1, operator, num2, result)
	}
}

func calculate(num1, num2 float64, operator string) (float64, error) {
	switch operator {
	case "+":
		return add(num1, num2), nil
	case "-":
		return subtract(num1, num2), nil
	case "*":
		return multiply(num1, num2), nil
	case "/":
		return divide(num1, num2)
	default:
		return 0, fmt.Errorf("invalid operator '%s'. Use +, -, *, or /", operator)
	}
}

func add(a, b float64) float64 {
	return a + b
}

func subtract(a, b float64) float64 {
	return a - b
}

func multiply(a, b float64) float64 {
	return a * b
}

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("cannot divide by zero")
	}
	return a / b, nil
}
