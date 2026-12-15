package day1

import (
	"cmp"
	"slices"
)

func Execute(input []int) [2]int {
	mapOfSequence := make(map[int]int, len(input)/2)
	for _, number := range input {
		amount, ok := mapOfSequence[number]
		if !ok {
			mapOfSequence[number] = 1
		} else {
			mapOfSequence[number] = amount + 1
		}
	}

	valuesOrdered := make([][]int, 0, len(mapOfSequence))
	for v, k := range mapOfSequence {
		valuesOrdered = append(valuesOrdered, []int{v, k})
	}

	slices.SortFunc(valuesOrdered, func(a, b []int) int {
		return cmp.Compare(a[1], b[1])
	})

	maxMultiple := valuesOrdered[len(valuesOrdered)-1][0] * valuesOrdered[len(valuesOrdered)-2][0] * valuesOrdered[len(valuesOrdered)-3][0]
	minMultiple := valuesOrdered[0][0] * valuesOrdered[1][0] * valuesOrdered[2][0]
	return [2]int{maxMultiple, minMultiple}
}
