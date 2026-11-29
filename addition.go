package addition

func Add(a, b float64) float64 {
	return a + b
}

func AddThree(a, b, c int) int {
	return a + b + c
}

func AddMultiple(numbers ...int) int {
	total := 0

	for _, number := range numbers {
		total += number
	}

	return total
}

func subtract(a, b int) int {
	return a - b
}

func AddDouble(a, b int) int {
	return (a + b) * 2
}
