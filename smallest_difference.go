package main

import (
	"fmt"
	"math"
	"sort"
)

func main() {
	a := []int{1, 2, 11, 15}
	b := []int{4, 12, 19, 23, 127, 11}

	difference := smallestDifference(a, b)
	fmt.Println(difference)
}

func smallestDifference(a []int, b []int) int {
	sort.Slice(a, func(i, j int) bool {
		return a[i] < a[j]
	})
	sort.Slice(b, func(i, j int) bool {
		return b[i] < b[j]
	})

	i, j := 0, 0
	minSub := math.MaxInt
	for i < len(a) && j < len(b) {
		for i < len(a) && j < len(b) && a[i] <= b[j] {
			sub := b[j] - a[i]
			if sub < minSub {
				minSub = sub
			}
			i++
		}
		for i < len(a) && j < len(b) && a[i] > b[j] {
			sub := a[i] - b[j]
			if sub < minSub {
				minSub = sub
			}
			j++
		}
	}
	return minSub
}
