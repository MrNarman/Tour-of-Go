package practice

import "fmt"

func HelloWorld() {
	/*fmt.Println("Hello world")

	var firstName string = "Godrick"
	secondName := "Narman"
	fmt.Printf("Welcome %v %v \n", firstName, secondName)

	var (
		age           int    = 23
		favouriteWord string = "Niaje"
		country       string = "kenya"
	)

	fmt.Printf("Details: \n\t %v \n\t %v \n\t %v \n", age, favouriteWord, country)

	const PI = 3.142
	const SHORTERPI float32 = 3.1
	fmt.Printf("mathematical PI: %v \n", PI)
	fmt.Printf("shorter PI: %v \n", SHORTERPI)

	var a, b string = "mjini", "nairobi"
	fmt.Print(a, "\n", b, " ni kuzuri mno ", "\n")

	fmt.Printf("Go format %#v", a)
	fmt.Printf("\n Normal format %v", b)

	var myFirstArray = [3]int{1, 2, 3}
	var mySecondArray = [...]int{4, 5, 6}

	for _, valueInt := range myFirstArray {
		fmt.Println(valueInt)
	}

	for _, valueInt := range mySecondArray {
		fmt.Println(valueInt)
	}

	fmt.Println(myFirstArray)
	fmt.Println(mySecondArray)

	fmt.Print(myFirstArray[2])

	names := [3]string{"james", "john", "jack"}

	fmt.Print(names[0])
	fmt.Println()
	names[0] = "Mary"
	fmt.Print(names[0])
	fmt.Println()

	array1 := [5]int{1, 2}
	array2 := [5]int{1: 22, 3: 34}
	fmt.Println(array1)
	fmt.Println(array2)

	fmt.Println(len(array1))

	array3 := [...]int{1: 23, 2: 45, 6}
	fmt.Println(array3)
	fmt.Print(len(array3)) */

	//trial push after configuring git on vs code
	/*
		var myTrialArray = [...]int{9, 8, 7, 6, 5, 4, 3, 2, 1}

		firstSlice := []int{1, 2, 3, 4}
		fmt.Print(firstSlice)
		firstSlice[0] = 34
		fmt.Print(firstSlice)

		//slice from an array
		myArraySlice := myTrialArray[2:4]

		fmt.Print("\nArrary from slice: ", myArraySlice)
		fmt.Println()
		fmt.Printf("len slice: %d", len(myArraySlice))
		fmt.Println()
		fmt.Printf("Capacity slice: %d", cap(myArraySlice))
		fmt.Print("===============================================================\n")

		sliceUsingMake := make([]int, 5)
		fmt.Print("Slice  using make: ", sliceUsingMake)
		fmt.Print("===============================================================\n\n")
		secondSlice := []int{21, 22, 23}
		secondSlice = append(secondSlice, 24, 25)

		fmt.Print(secondSlice)
		fmt.Println()
		thirdSlice := []int{33, 34, 35}
		fourthSlice := append(secondSlice, thirdSlice...)

		fmt.Print("4th slice: ", fourthSlice)

		fmt.Println("====================================================")
		numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}

		neededNumbers := numbers[:len(numbers)-10]
		numbersCopy := make([]int, len(neededNumbers))

		//copy(destination, source)
		copy(numbersCopy, neededNumbers)

		fmt.Printf("numbers copy: %v", numbersCopy)

		fmt.Println() */

	day1 := 9

	switch day1 {
	case 1:
		fmt.Print("Monday")
	case 2:
		fmt.Print("Tuesday")
	case 3:
		fmt.Print("Wednesday")
	case 4:
		fmt.Print("Thursday")
	case 5:
		fmt.Print("Friday")
	case 6:
		fmt.Print("Satuday")
	case 7:
		fmt.Print("Sunday")
	default:
		fmt.Print("Not a day of the week")
	}

	fmt.Println()

	day := 7

	switch day {
	case 1, 3, 5:
		fmt.Println("Odd weekday")
	case 2, 4:
		fmt.Println("Even weekday")
	case 6, 7:
		fmt.Println("Weekend")
	default:
		fmt.Println("Invalid day of day number")
	}

	numberArray := [...]int{111, 222, 333}

	for _, element := range numberArray {
		fmt.Printf("%v\n", element)
	}

	fmt.Println()

	fmt.Println(myFunction(3, "hello"))
	_, b := myFunction(4, "Big")
	fmt.Println(b)
}

func myFunction(x int, y string) (result int, txt1 string) {

	result = x + x
	txt1 = y + " world"

	return
}
