// https://leetcode.com/problems/meeting-rooms-ii/
// N is the length of intervals
// time complexity is O(N*log(N))
// space complexity is O(N)

package main

import "slices"

func minMeetingRooms(intervals [][]int) int {
	n := len(intervals)
	starts := make([]int, n)
	ends := make([]int, n)
	for i := range intervals {
		starts[i] = intervals[i][0]
		ends[i] = intervals[i][1]
	}

	slices.Sort(starts)
	slices.Sort(ends)

	var e int
	for _, s := range starts {
		if s >= ends[e] {
			e++
		}
	}
	return n - e
}
