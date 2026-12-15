// https://leetcode.com/problems/insert-delete-getrandom-o1/
// time complexity is O(1)

package main

import "math/rand/v2"

type RandomizedSet struct {
	vals    []int
	indexes map[int]int
}

func Constructor380() RandomizedSet {
	return RandomizedSet{indexes: make(map[int]int)}
}

func (this *RandomizedSet) Insert(val int) bool {
	if _, ok := this.indexes[val]; ok {
		return false
	}
	this.indexes[val] = len(this.vals)
	this.vals = append(this.vals, val)
	return true
}

func (this *RandomizedSet) Remove(val int) bool {
	i, ok := this.indexes[val]
	if !ok {
		return false
	}
	last := this.vals[len(this.vals)-1]
	this.vals[i] = last
	this.indexes[last] = i
	this.vals = this.vals[:len(this.vals)-1]
	delete(this.indexes, val)
	return true
}

func (this *RandomizedSet) GetRandom() int {
	return this.vals[rand.IntN(len(this.vals))]
}
