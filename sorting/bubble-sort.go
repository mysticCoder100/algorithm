package sorting

func BubbleSort(list []int) {
	readTill := len(list) - 1
	swapped := true

	for swapped {
		swapped = false
		for i := 0; i < readTill; i++ {
			if list[i] > list[i+1] {
				temp := list[i]
				list[i] = list[i+1]
				list[i+1] = temp
				swapped = true
			}
		}
		readTill--
	}
}
