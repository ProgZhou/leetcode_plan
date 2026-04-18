package main

import "fmt"

func main() {
	tripleInOne := Constructor(2)
	tripleInOne.Push(0, 1)
	tripleInOne.Push(0, 2)
	tripleInOne.Push(0, 3)
	fmt.Println(tripleInOne.Pop(0))
	fmt.Println(tripleInOne.Pop(0))
	fmt.Println(tripleInOne.Pop(0))

}

type TripleInOne struct {
	stack [][]int
	index []int //每个栈待插入的下标
}

func Constructor(stackSize int) TripleInOne {
	triple := &TripleInOne{}
	stack := make([][]int, 3)
	for i := 0; i < len(stack); i++ {
		stack[i] = make([]int, stackSize)
	}
	triple.stack = stack
	triple.index = make([]int, 3)
	return *triple
}

func (this *TripleInOne) Push(stackNum int, value int) {
	currentStack := this.stack[stackNum]
	currentIndex := this.index[stackNum]
	if currentIndex < len(currentStack) {
		currentStack[currentIndex] = value
		this.index[stackNum]++
	}
}

func (this *TripleInOne) Pop(stackNum int) int {
	curStack := this.stack[stackNum]
	if this.index[stackNum] > 0 {
		val := curStack[this.index[stackNum]-1]
		this.index[stackNum]--
		return val
	} else {
		return -1
	}
}

func (this *TripleInOne) Peek(stackNum int) int {
	curStack := this.stack[stackNum]
	if this.index[stackNum] > 0 {
		return curStack[this.index[stackNum]-1]
	} else {
		return -1
	}
}

func (this *TripleInOne) IsEmpty(stackNum int) bool {
	if this.index[stackNum] == 0 {
		return true
	}
	return false
}
