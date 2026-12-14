// https://leetcode.com/problems/min-stack/
// Push, Pop, Top and GetMin functions are all O(1)
// An optimization when the stack grows large is to keep a separate
// stack of ints to count how many indexes the min occurs for.

package main

type MinStack struct {
	mins, vals []int
}

func Constructor155() MinStack {
	return MinStack{}
}

func (this *MinStack) Push(value int) {
	this.vals = append(this.vals, value)
	minVal := value
	if len(this.mins) > 0 {
		minVal = min(minVal, this.mins[len(this.mins)-1])
	}
	this.mins = append(this.mins, minVal)
}

func (this *MinStack) Pop() {
	this.vals = this.vals[:len(this.vals)-1]
	this.mins = this.mins[:len(this.mins)-1]
}

func (this *MinStack) Top() int {
	return this.vals[len(this.vals)-1]
}

func (this *MinStack) GetMin() int {
	return this.mins[len(this.mins)-1]
}
