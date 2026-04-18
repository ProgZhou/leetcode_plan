package main

import "fmt"

func main() {
	grid := [][]byte{
		{1, 1, 0, 0, 0}, //"1","1","0","0","0"
		{1, 1, 0, 0, 0}, //"1","1","0","0","0"
		{0, 0, 1, 0, 0}, //"0","0","1","0","0"
		{0, 0, 0, 1, 1}, //"0","0","0","1","1"
	}
	fmt.Println(numIslands(grid))
}

//var count int

func numIslands(grid [][]byte) int {
	c := 0
	visited := make([][]bool, len(grid))
	for i := 0; i < len(grid); i++ {
		visited[i] = make([]bool, len(grid[i]))
	}
	for i := 0; i < len(grid); i++ {
		for j := 0; j < len(grid[i]); j++ {
			if countIsland(grid, i, j, visited) {
				c++
			}
		}
	}
	return c
}

func countIsland(grid [][]byte, x, y int, visited [][]bool) bool {
	if x < 0 || y < 0 || x >= len(grid) || y >= len(grid[0]) || visited[x][y] {
		return false
	}
	if grid[x][y] == 0 {
		return false
	}

	visited[x][y] = true

	countIsland(grid, x+1, y, visited)
	countIsland(grid, x, y+1, visited)
	countIsland(grid, x-1, y, visited)
	countIsland(grid, x, y-1, visited)

	return true
}
