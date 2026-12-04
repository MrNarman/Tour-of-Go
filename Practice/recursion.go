package practice

func RecursiveFactorialFunction(number int) int {
	if number == 0 {
		return 1
	}

	return number * RecursiveFactorialFunction(number-1)
}
