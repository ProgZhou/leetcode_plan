package main

import "math"

func main() {
	minStack := Constructor()
	minStack.Push(2147483646)
	minStack.Push(2147483646)
	minStack.Push(2147483647)
	println(minStack.Top())
	minStack.Pop()
	println(minStack.GetMin())
	minStack.Pop()
	println(minStack.GetMin())
	minStack.Pop()
	minStack.Push(2147483647)
	println(minStack.Top())
	println(minStack.GetMin())
	minStack.Push(-2147483648)
	println(minStack.Top())
	println(minStack.GetMin())
	minStack.Pop()
	println(minStack.GetMin())
	println(math.MaxInt)
}

type MinStack struct {
	stack    []int
	minStack []int //维护最小元素
	index    int
	minEle   int
}

/** initialize your data structure here. */
func Constructor() MinStack {
	minStack := &MinStack{
		stack:    make([]int, 0),
		minStack: make([]int, 0),
		index:    0,
		minEle:   math.MaxInt,
	}
	return *minStack
}

func (this *MinStack) Push(x int) {
	if x < this.minEle {
		this.minEle = x
	}
	if len(this.stack) != 0 && this.index < len(this.stack) {
		this.stack[this.index] = x
		this.minStack[this.index] = this.minEle
	} else {
		this.stack = append(this.stack, x)
		this.minStack = append(this.minStack, this.minEle)
	}
	this.index++
}

func (this *MinStack) Pop() {
	if this.index == 0 {
		return
	}
	this.index--
	if this.index == 0 {
		this.minEle = math.MaxInt
	} else {
		this.minEle = this.Peek()
	}
}

func (this *MinStack) Top() int {
	return this.stack[this.index-1]
}

func (this *MinStack) GetMin() int {
	return this.minEle
}

func (this *MinStack) Peek() int {
	return this.minStack[this.index-1]
}
