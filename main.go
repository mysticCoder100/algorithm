package main

import (
	"fmt"

	"github.com/mysticcoder100/algorithm/sorting"
)

func main() {
	list := []int{4, 3, 1, 5, 7}

	fmt.Println(list)
	sorting.BubbleSort(list)
	fmt.Println(list)
}
