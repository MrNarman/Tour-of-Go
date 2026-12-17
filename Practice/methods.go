package practice

import "fmt"

type Individual struct {
	Name        string
	Age         int
	phoneNumber string
	job         string
}

func (details Individual) DisplayDetails() {
	fmt.Println("Name of individual: ", details.Name)
	fmt.Println("Age of individual: ", details.Age)
	fmt.Println("Phone number: ", details.phoneNumber)
	fmt.Println("Job", details.job)
}
