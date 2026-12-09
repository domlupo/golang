// https://leetcode.com/problems/design-circular-queue
// N is the passed k
// time complexity is O(1) for all core operations
// space complexity is O(N)

package main

type MyCircularQueue struct {
	queue      []int
	head, size int
}

func Constructor622(k int) MyCircularQueue {
	return MyCircularQueue{
		queue: make([]int, k),
	}
}

func (this *MyCircularQueue) EnQueue(value int) bool {
	if this.IsFull() {
		return false
	}
	this.queue[(this.head+this.size)%len(this.queue)] = value
	this.size++
	return true
}

func (this *MyCircularQueue) DeQueue() bool {
	if this.IsEmpty() {
		return false
	}
	this.head = (this.head + 1) % len(this.queue)
	this.size--
	return true
}

func (this *MyCircularQueue) Front() int {
	if this.IsEmpty() {
		return -1
	}
	return this.queue[this.head]
}

func (this *MyCircularQueue) Rear() int {
	if this.IsEmpty() {
		return -1
	}
	return this.queue[(this.head+this.size-1)%len(this.queue)]
}

func (this *MyCircularQueue) IsEmpty() bool {
	return this.size == 0
}

func (this *MyCircularQueue) IsFull() bool {
	return this.size == len(this.queue)
}
