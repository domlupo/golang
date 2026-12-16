// https://leetcode.com/problems/maximum-number-of-events-that-can-be-attended/
// N is the number of events, and D is the number of days
// time complexity is O(D + N*log(N))
// space complexity is O(N)

package main

import (
	"container/heap"
	"slices"
)

func maxEvents(events [][]int) int {
	n := len(events)
	var maxDay int

	for _, e := range events {
		maxDay = max(maxDay, e[1])
	}

	// sort by start time increasing
	slices.SortFunc(events, func(i, j []int) int {
		if i[0] < j[0] {
			return -1
		} else {
			return 1
		}
	})

	var ans int
	h := &Heap1353{}
	var j int
	for i := 0; i <= maxDay; i++ {
		// add end times to heap if start date available
		for j < n && events[j][0] <= i {
			heap.Push(h, events[j][1])
			j++
		}
		// trim end times
		for h.Len() > 0 && (*h)[0] < i {
			heap.Pop(h)
		}
		// attend event
		if h.Len() > 0 {
			ans++
			heap.Pop(h)
		}
	}
	return ans
}

type Heap1353 []int

func (h Heap1353) Len() int           { return len(h) }
func (h Heap1353) Less(i, j int) bool { return h[i] < h[j] }
func (h Heap1353) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *Heap1353) Push(x any)        { *h = append(*h, x.(int)) }
func (h *Heap1353) Pop() any {
	old := *h
	n := len(old) - 1
	x := old[n]
	*h = old[:n]
	return x
}
