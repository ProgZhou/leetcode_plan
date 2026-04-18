package main

import (
	"fmt"
)

func main() {
	gas, cost := []int{5, 8, 2, 8}, []int{6, 5, 6, 6}
	fmt.Printf("result = %d\n", canCompleteCircuit(gas, cost))
}

func canCompleteCircuit(gas []int, cost []int) int {
	sum := 0
	for i := 0; i < len(gas); i++ {
		gas[i] = gas[i] - cost[i]
		sum += gas[i]
	}
	if sum < 0 {
		return -1
	}
	curSum, pos := 0, 0
	for i := 0; i < len(gas); i++ {
		curSum += gas[i]
		if curSum < 0 {
			curSum = 0
			pos = i + 1
		}
	}

	return pos

}
