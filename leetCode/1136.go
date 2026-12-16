// https://leetcode.com/problems/parallel-courses/
// N is the number of courses, E is the number of relations
// time complexity is O(N+E)
// space complexity is O(N+E)

package main

func minimumSemesters(n int, relations [][]int) int {
	degrees := make([]int, n+1)
	nexts := make([][]int, n+1)
	for _, r := range relations {
		nexts[r[0]] = append(nexts[r[0]], r[1])
		degrees[r[1]]++
	}

	var q []int
	for c := 1; c < n+1; c++ {
		if degrees[c] == 0 {
			q = append(q, c)
		}
	}

	var taken, semesters int
	for len(q) > 0 {
		semesters++
		var next []int
		for _, c := range q {
			taken++
			for _, nc := range nexts[c] {
				degrees[nc]--
				if degrees[nc] == 0 {
					next = append(next, nc)
				}
			}
		}
		q = next
	}

	if taken == n {
		return semesters
	} else {
		return -1
	}
}
