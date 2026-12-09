package main

import (
	"fmt"

	"github.com/mysticcoder100/algorithm/graph"
	exercise_recursion "github.com/mysticcoder100/algorithm/recursion/exercise"
	"github.com/mysticcoder100/algorithm/tree"
	// "github.com/mysticcoder100/algorithm/sorting"
)

func main() {
	alice := graph.MakeVertex("alice")
	bob := graph.MakeVertex("bob")
	cynthia := graph.MakeVertex("cynthia")

	alice.AddVertex(bob)
	alice.AddVertex(cynthia)
	bob.AddVertex(cynthia)

	// alice.Search(make(map[string]struct{}))

	graph.BFS(alice)
}

func prac() {
	data := []string{"ab", "c", "def", "ghij"}
	fmt.Println(exercise_recursion.ReturnTotalCharNumbers(data))

	data2 := []int{1, 2, 3, 4, 6}

	fmt.Println(exercise_recursion.ReturnEvenNumbers(data2))

	fmt.Println(exercise_recursion.TriangularNumber(4))

	tree.Run()
}
