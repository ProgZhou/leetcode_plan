package main

import "fmt"

func main() {
	A := []int{1, 3, 4, 5, 8, 0, 0, 0, 0}
	B := []int{2, 4, 6, 7}
	merge(A, 5, B, 4)
	fmt.Printf("%v\n", A)
}

/*
	1 3 4 5 8 [5] [6] [7] [8]
    2 4 6 7
*/
func merge(A []int, m int, B []int, n int) {
	if m == 0 {
		for i := 0; i < n; i++ {
			A[i] = B[i]
		}
		return
	}
	pa, pb := m-1, n-1
	pe := m + n - 1
	//从后往前遍历
	for pa >= 0 && pb >= 0 {
		if A[pa] >= B[pb] {
			A[pe] = A[pa]
			pa--
		} else {
			A[pe] = B[pb]
			pb--
		}
		pe--
	}
	for pa >= 0 {
		A[pe] = A[pa]
		pa--
		pe--
	}
	for pb >= 0 {
		A[pe] = B[pb]
		pb--
		pe--
	}
}
