package main

import "fmt"

func main() {
	nums := []int{1, 2, 3, 4, 5}
	res := subsets(nums)
	fmt.Printf("%v\n", res)
	fmt.Printf("size=%d\n", len(res))
}

var (
	result [][]int
	path   []int
)

func subsets(nums []int) [][]int {
	result, path = make([][]int, 0), make([]int, 0)
	subset(nums, 0)
	return result
}

func subset(nums []int, index int) {
	temp := make([]int, len(path))
	copy(temp, path)
	result = append(result, temp)
	for i := index; i < len(nums); i++ {
		path = append(path, nums[i])
		subset(nums, i+1)
		path = path[:len(path)-1]
	}
}

//var (
//	path []int
//	list [][]int
//)
//
//func subsets(nums []int) [][]int {
//	list, path = make([][]int, 0), make([]int, 0, len(nums))
//	backtrace(nums, 0)
//	return list
//}
//
//func backtrace(nums []int, begin int) {
//	tmp := make([]int, len(path))
//	copy(tmp, path)
//	list = append(list, tmp)
//
//	for i := begin; i < len(nums); i++ {
//		path = append(path, nums[i])
//		backtrace(nums, i+1)
//		path = path[:len(path)-1]
//	}
//}
