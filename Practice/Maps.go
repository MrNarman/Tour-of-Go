package practice

import "fmt"

func MapsTrial() {

	var vehicle = map[string]string{"brand": "Ford", "model": "Mustang", "Year": "1964"}
	randoms := map[string]int{"Oslo": 1, "Bergen": 2, "Trondheim": 3, "Stavanger": 4}

	fmt.Printf("vehicle \t%v\n", vehicle)
	fmt.Printf("randoms \t%v\n", randoms)

	fmt.Print(vehicle["brand"])

	fmt.Println()

	var a = make(map[string]string)
	b := make(map[string]string)

	fmt.Print(a, b)
	fmt.Println()

	a["name"] = "Godrick Narman"
	a["age"] = "23"

	b["name"] = "Jane Doe"
	b["age"] = "23"

	fmt.Println(a)
	fmt.Println(b)

	b["salary"] = "500, 000"

	fmt.Println(b)

	delete(b, "age")
	fmt.Println(b)
}
