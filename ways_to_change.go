package main

import "fmt"

func main() {
	change := waysToChange(10)
	fmt.Println(change)
}

var count int

func waysToChange(n int) int {
	//count = 0
	//if n == 0 {
	//	return count
	//}
	//nums := []int{1, 5, 10, 25}
	//backtrace(n, 0, nums)
	//return count

	//动态规划  dp[i]表示凑成总金额i的组合总数
	//地推公式：dp[i] = dp[i] + dp[i - nums[j]]   0 <= j < 4
	nums := []int{1, 5, 10, 25}
	dp := make([]int, n+1)
	dp[0] = 1
	for i := 0; i < len(nums); i++ {
		for j := nums[i]; j <= n; j++ {
			dp[j] += dp[j-nums[i]]
		}
	}

	return dp[n]
}

//回溯法
func backtrace(n, begin int, nums []int) {
	if n == 0 {
		count++
		return
	}
	if n < 0 {
		return
	}

	for i := begin; i < len(nums); i++ {
		if n-nums[i] < 0 {
			continue
		}
		n = n - nums[i]
		backtrace(n, i, nums)
		n = n + nums[i]
	}
}
