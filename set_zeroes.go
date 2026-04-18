package main

import "fmt"

func main() {
	matrix := [][]int{
		{0, 1, 2, 0},
		{3, 4, 5, 2},
		{1, 3, 1, 5},
	}
	setZeroes(matrix)
	for i := 0; i < len(matrix); i++ {
		fmt.Println(matrix[i])
	}
}
func setZeroes(matrix [][]int) {
	hashX := make(map[int]bool)
	hashY := make(map[int]bool)

	for i := 0; i < len(matrix); i++ {
		for j := 0; j < len(matrix[0]); j++ {
			if matrix[i][j] == 0 {
				hashX[i] = true
				hashY[j] = true
			}
		}
	}

	for k, _ := range hashX {
		matrix[k] = make([]int, len(matrix[0]))
	}

	for k, _ := range hashY {
		for i := 0; i < len(matrix); i++ {
			matrix[i][k] = 0
		}
	}
}
