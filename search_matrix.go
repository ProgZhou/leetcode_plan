package main

import "fmt"

func main() {
	maxtrix := [][]int{
		{1, 4, 7, 11, 15},
		{2, 5, 8, 12, 19},
		{3, 6, 9, 16, 22},
		{10, 13, 14, 17, 24},
		{18, 21, 23, 26, 30},
	}

	fmt.Printf("result = %v\n", searchMatrix(maxtrix, 25))
}

func searchMatrix(matrix [][]int, target int) bool {
	x, y := len(matrix)-1, len(matrix[0])-1
	if matrix[0][0] > target {
		return false
	}
	if matrix[x][y] < target {
		return false
	}

	i, j := 0, y
	for i <= x && j >= 0 {
		if matrix[i][j] == target {
			return true
		}

		if matrix[i][j] > target {
			j--
		} else {
			i++
		}
	}

	return false
}
