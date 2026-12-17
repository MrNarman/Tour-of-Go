package main

import (
	// "fmt"
	"practice"
)

func main() {
	// S
	// fmt.Print(practice.RecursiveFactorialFunction(5))

	// var numberToFactor int

	// fmt.Print("Enter number: ")
	// fmt.Scan(&numberToFactor)
	// fmt.Print(factorial(numberToFactor))

	// practice.StructureTrial()
	practice.MapsTrial()

	person1 := practice.Individual{Name: "James", Age: 23}

	person1.DisplayDetails()

}

// func factorial(factorialNumber int) int {
// 	if factorialNumber <= 1 {
// 		return 1
// 	}

// 	return factorialNumber * factorial(factorialNumber-1)
// }
