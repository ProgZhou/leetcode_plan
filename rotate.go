package main

import "fmt"

func main() {
	matrix := [][]int{
		{1, 2, 3, 4},
		{5, 6, 7, 8},
		{9, 10, 11, 12},
		{13, 14, 15, 16},
	}
	rotate(matrix)
	fmt.Println(matrix)
}

/*
 1, 2, 3, 4
 5, 6, 7, 8
 9,10,11,12
 13,14,15,16

 1 5 9 13
 2 6 10 14
 3 7 11 15
 4 8 12 16

 13 9 5 1
 14 10 6 2
 15 11 7 3
 16 12 8 4
*/

func rotate(matrix [][]int) {
	//先根据对角线交换
	for i := 0; i < len(matrix); i++ {
		for j := 0; j < i; j++ {
			temp := matrix[i][j]
			matrix[i][j] = matrix[j][i]
			matrix[j][i] = temp
		}
	}
	//再以列两两交换
	for i := 0; i < len(matrix); i++ {
		for j := 0; j < len(matrix[0])/2; j++ {
			temp := matrix[i][j]
			matrix[i][j] = matrix[i][len(matrix[0])-j-1]
			matrix[i][len(matrix[0])-j-1] = temp
		}
	}
}
