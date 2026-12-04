package hashmaps

import (
	"errors"
)

func ReturnIntersection(arr1, arr2 []int) []int {

	if len(arr1) < len(arr2) {
		arr1, arr2 = arr2, arr1
	}

	var result []int
	lookUp := make(map[int]bool)

	for _, v := range arr1 {
		lookUp[v] = true
	}

	for _, v := range arr2 {
		if _, ok := lookUp[v]; ok {
			result = append(result, v)
		}
	}

	return result
}

func ReturnFirstDuplicate(arr []byte) (byte, error) {
	lookUp := make(map[byte]bool)

	for _, v := range arr {
		if _, ok := lookUp[v]; ok {
			return v, nil
		}

		lookUp[v] = true
	}

	return '0', errors.New("No record found.")
}

func CheckInAlphabet(input []byte) (byte, error) {
	stringLookup := make(map[byte]bool)

	for _, v := range input {
		stringLookup[v] = true
	}

	allLetters := []byte("abcdefghijklmnopqrstuvwxyz")

	for _, v := range allLetters {
		if _, ok := stringLookup[v]; !ok {
			return v, nil
		}
	}

	return '0', errors.New("No duplicate found")

}

func PrintFirstNonDuplicate(input []byte) byte {

	lettersCount := make(map[byte]int)

	for _, v := range input {
		if _, ok := lettersCount[v]; ok {
			lettersCount[v] += 1
		} else {
			lettersCount[v] = 1
		}
	}

	for _, v := range input {
		if count, ok := lettersCount[v]; ok && count == 1 {
			return v
		}
	}

	return '0'

}
