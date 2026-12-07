package main

import (
	"fmt"

	exercise_recursion "github.com/mysticcoder100/algorithm/recursion/exercise"
	"github.com/mysticcoder100/algorithm/tree"
	// "github.com/mysticcoder100/algorithm/sorting"
)

func main() {
	tree.Run()
}

func prac() {
	data := []string{"ab", "c", "def", "ghij"}
	fmt.Println(exercise_recursion.ReturnTotalCharNumbers(data))

	data2 := []int{1, 2, 3, 4, 6}

	fmt.Println(exercise_recursion.ReturnEvenNumbers(data2))

	fmt.Println(exercise_recursion.TriangularNumber(4))
}
