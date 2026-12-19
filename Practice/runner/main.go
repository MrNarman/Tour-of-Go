package main

import (
	"fmt"
	"practice"
)

// "fmt"

func main() {
	// S
	// fmt.Print(practice.RecursiveFactorialFunction(5))

	// var numberToFactor int

	// fmt.Print("Enter number: ")
	// fmt.Scan(&numberToFactor)
	// fmt.Print(factorial(numberToFactor))

	// practice.StructureTrial()
	// practice.MapsTrial()

	// person1 := practice.Individual{Name: "James", Age: 23}

	// person1.DisplayDetails()

	myRectangle := practice.Rectangle{Width: 5, Height: 4}
	myCircle := practice.Circle{Radius: 3}

	fmt.Printf("Area of a rectangle: %v\n", practice.CalculateArea(myRectangle))
	fmt.Printf("Area of a circle: %v\n", practice.CalculateArea(myCircle))
	fmt.Println()
	fmt.Printf("Perimeter of a rectangle: %v\n", practice.CalculatePerimeter(myRectangle))
	fmt.Printf("Perimeter of a circle: %v\n", practice.CalculatePerimeter(myCircle))

}

// func factorial(factorialNumber int) int {
// 	if factorialNumber <= 1 {
// 		return 1
// 	}

// 	return factorialNumber * factorial(factorialNumber-1)
// }
