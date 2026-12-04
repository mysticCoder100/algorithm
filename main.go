package main

import (
	"fmt"

	"github.com/mysticcoder100/algorithm/stack"
	// "github.com/mysticcoder100/algorithm/sorting"
)

func main() {
	data := []byte("(var x = {y :[1,2,3]})")
	linter := stack.Linter{}

	fmt.Println(linter.Lint(data))

}
