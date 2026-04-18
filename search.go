package main

import "fmt"

func main() {
	arr := []int{1, 1, 1, 1, 1, 2, 1, 1, 1}
	index := search(arr, 2)
	fmt.Println(index)
}

func search(arr []int, target int) int {
	left, right := 0, len(arr)-1
	for left <= right {
		mid := left + (right-left)/2
		if arr[mid] == target {
			for mid >= 0 && arr[mid] == target {
				mid--
			}
			return mid + 1
		} else if arr[mid] < target {
			//右半段有序
			if target <= arr[right] && arr[mid] <= arr[right] {
				left = mid + 1
			} else {
				right = mid - 1
			}
		} else {
			//左半段有序
			if target >= arr[left] && arr[mid] >= arr[left] {
				right = mid - 1
			} else {
				left = mid + 1
			}
		}
	}
	return -1
}
