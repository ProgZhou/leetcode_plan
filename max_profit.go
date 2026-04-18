package main

import (
	"Golang/go-leetcode/function"
	"fmt"
)

func main() {
	prices := []int{7, 1, 5, 3, 6, 4}
	fmt.Printf("result = %d\n", maxProfit(prices))
}

func maxProfit(prices []int) int {

	dp := make([][]int, 2)
	dp[0] = make([]int, len(prices)) //表示当天无股票
	dp[1] = make([]int, len(prices)) //表示当前有股票
	dp[0][0] = 0
	dp[1][0] = -prices[0]
	for i := 1; i < len(prices); i++ {
		dp[0][i] = function.Max(dp[0][i-1], dp[1][i-1]+prices[i])
		dp[1][i] = function.Max(dp[1][i-1], dp[0][i-1]-prices[i])
	}

	return function.Max(dp[1][len(prices)-1], dp[0][len(prices)-1])
}
