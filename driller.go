package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"math"
	"math/rand"
	"time"
)

var mathTypeName string = ""
var firstDigitCount int = 0
var secondDigitCount int = 0

var mathType = problemType{}

type problemType struct {
	name string
	firstDigits int
	secondDigits int
	printString string
	answerCalc func(int, int) int
}

func readInput() string {
	reader := bufio.NewReader(os.Stdin) // aliases terminal input to 'reader'
	input, _ := reader.ReadString('\n') // ignores newlines from input (?)
	input = strings.TrimSpace(input)
	return input
}

func printMainMenu() {
	fmt.Println("Welcome to Driller. Pick your poison.")
	fmt.Println("1. Addition")
	fmt.Println("2. Subtraction")
	fmt.Println("3. Multiplication")
	fmt.Println("4. Division")
	fmt.Print("> ")

	choice, err := strconv.Atoi(readInput())
	if err != nil || choice < 1 || choice > 4 {// CHANGE THIS AS ARITHMETIC OPTIONS ARE ADDED!!!!
		fmt.Println("Invalid choice! Stick to the list, dork!")
		return
	}

	switch choice {
	case 1:
		mathType = problemType{
			name: "Addition",
			firstDigits: 0,
			secondDigits: 0,
			printString: "%d + %d = ",
			answerCalc: func(a, b int) int {
				return a + b
			},
		}
	case 2:
		mathType = problemType{
			name: "Subtraction",
			firstDigits: 0,
			secondDigits: 0,
			printString: "%d - %d = ",
			answerCalc: func(a, b int) int {
				return a - b
			},
		}
	case 3:
		mathType = problemType{
			name: "Multiplication",
			firstDigits: 0,
			secondDigits: 0,
			printString: "%d * %d = ",
			answerCalc: func(a, b int) int {
				return a * b
			},
		}
	case 4:
		mathType = problemType{
			name: "Division",
			firstDigits: 0,
			secondDigits: 0,
			printString: "%d / %d = ",
			answerCalc: func(a, b int) int {
				return a / b
			},
		}
	}

	fmt.Printf("%s it is.\n", mathType.name)
	return
}

func printMathMenu() {
	fmt.Println("How many digits for the first number?")
	fmt.Print("> ")
	choice1, err := strconv.Atoi(readInput())
	if err != nil || choice1 < 0 {
		fmt.Println("Invalid choice! Just type a positive number, chief.")
		return
	}
	mathType.firstDigits = choice1

	fmt.Println("And for the second number?")
	fmt.Print("> ")
	choice2, err := strconv.Atoi(readInput())
	if err != nil || choice2 < 0 {
		fmt.Println("How did you get the first one right and muck up the second one? Back to the lobby with you.")
		return
	}
	mathType.secondDigits = choice2
	
	return
}

func powInt(x, y int) int {
	return int(math.Pow(float64(x), float64(y)))
}

func printProblem() {
	
	number1 := rand.Intn(powInt(10, mathType.firstDigits))
	number2 := rand.Intn(powInt(10, mathType.secondDigits))
	fmt.Printf(mathType.printString, number1, number2)
	answer, err := strconv.Atoi(readInput())
	if err != nil {
		fmt.Println("Incorrect. Must be a number.")
		return
	}
	solution := mathType.answerCalc(number1, number2)
	if solution == answer {
		fmt.Println("Correct!")
	} else {
		fmt.Println("Incorrect.")
	}

	printProblem()
}

func main() {
	rand.Seed(time.Now().UnixNano())
	printMainMenu()
	printMathMenu()
	printProblem()

	println("")
}
