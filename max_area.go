package main

import "fmt"

func main() {
	height := []int{1, 8, 6, 2, 5, 4, 8, 3, 7}
	fmt.Println(maxArea(height))
}

func maxArea(height []int) int {
	left, right := 0, len(height)-1
	volume := 0
	for left < right {
		temp := min(height[left], height[right]) * (right - left)
		if temp > volume {
			volume = temp
		}
		if height[left] > height[right] {
			right--
		} else {
			left++
		}
	}
	return volume
}

func min(i, j int) int {
	if i > j {
		return j
	}
	return i
}
