// https://leetcode.com/problems/course-schedule/
// M is prerequisites, N is the numCourses
// time complexity is O(M + N)
// space complexity is O(M + N)

package main

func canFinish(numCourses int, prerequisites [][]int) bool {
	degrees := make([]int, numCourses)
	next := make([][]int, numCourses)

	for _, pr := range prerequisites {
		degrees[pr[0]]++
		next[pr[1]] = append(next[pr[1]], pr[0])
	}

	var q []int
	for k, v := range degrees {
		if v == 0 {
			q = append(q, k)
		}
	}

	var taken int
	for len(q) > 0 {
		course := q[0]
		q = q[1:]
		taken++
		for _, v := range next[course] {
			degrees[v]--
			if degrees[v] == 0 {
				q = append(q, v)
			}
		}
	}

	return taken == numCourses
}
