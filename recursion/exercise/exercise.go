package exercise_recursion

func ReturnTotalCharNumbers(items []string) int {
	if len(items) == 0 {
		return 0
	}
	return len(items[0]) + ReturnTotalCharNumbers(items[1:])
}

func ReturnEvenNumbers(items []int) []int {
	if len(items) <= 0 {
		return []int{}
	}

	if items[0]%2 == 0 {
		return append([]int{items[0]}, ReturnEvenNumbers(items[1:])...)
	} else {
		return ReturnEvenNumbers(items[1:])
	}
}

func TriangularNumber(step int) int {
	if step <= 1 {
		return 1
	}

	return TriangularNumber(step-1) + step
}
