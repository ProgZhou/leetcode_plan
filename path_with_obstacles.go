package main

import "fmt"

func main() {
	obstacleGrid := [][]int{
		{0},
	}
	obstacles := pathWithObstacles(obstacleGrid)
	fmt.Printf("%v\n", obstacles)
}

var result [][]int = make([][]int, 0)

func pathWithObstacles(obstacleGrid [][]int) [][]int {
	visited := make([][]bool, len(obstacleGrid))
	for i := 0; i < len(obstacleGrid); i++ {
		visited[i] = make([]bool, len(obstacleGrid[i]))
	}

	walk(obstacleGrid, 0, 0, visited, make([][]int, 0))
	return result
}

func walk(obstacleGrid [][]int, px, py int, visited [][]bool, temp [][]int) bool {
	if px < 0 || py < 0 || px >= len(obstacleGrid) || py >= len(obstacleGrid[0]) || obstacleGrid[px][py] == 1 {
		return false
	}
	if visited[px][py] {
		obstacleGrid[px][py] = 1
		return false
	}
	if px == len(obstacleGrid)-1 && py == len(obstacleGrid[0])-1 {
		temp = append(temp, []int{px, py})
		result = append(result, temp...)
		return true
	}
	visited[px][py] = true
	temp = append(temp, []int{px, py})
	if walk(obstacleGrid, px+1, py, visited, temp) {
		return true
	}
	if walk(obstacleGrid, px, py+1, visited, temp) {
		return true
	}
	temp = temp[:len(temp)-1]
	return false
}
