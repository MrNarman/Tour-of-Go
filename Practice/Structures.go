package practice

import "fmt"

type Person struct {
	name   string
	age    int
	job    string
	salary int
}

func StructureTrial() {
	var person1 Person
	var person2 Person

	//Person 1 details
	person1.name = "Godrick Narman"
	person1.age = 29
	person1.job = "Senior Software Engineer"
	person1.salary = 500_000

	//Person 2 details
	person2.name = "Jane Doe"
	person2.age = 34
	person2.job = "Netowrk engineer"
	person2.salary = 650000

	fmt.Println("Name: ", person1.name)
	fmt.Println("Salary: ", person1.salary)
	fmt.Println("Age: ", person1.age)

	fmt.Println()

	fmt.Printf("%v earns a salary of %v at just %v years old. That's impressive as a %v.  \n", person1.name, person1.salary, person1.age, person1.job)
	fmt.Println()

	printPerson(person1)
}

func printPerson(individual Person) {
	fmt.Println("Name: ", individual.name)
	fmt.Println("Age: ", individual.age)
	fmt.Println("Job: ", individual.job)
	fmt.Println("Salary: ", individual.salary)
}
