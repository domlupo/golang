// https://leetcode.com/problems/course-schedule-ii/
// M is the number of courses, N is the number of prerequisites
// time complexity is O(M + N)
// space complexity is O(M + N)

package main

func findOrder(numCourses int, prerequisites [][]int) []int {
	degrees := make([]int, numCourses)
	nexts := make(map[int][]int)

	for _, c := range prerequisites {
		degrees[c[0]]++
		nexts[c[1]] = append(nexts[c[1]], c[0])
	}

	var q []int
	for i, degree := range degrees {
		if degree == 0 {
			q = append(q, i)
		}
	}

	var ans []int
	for len(q) > 0 {
		c := q[0]
		q = q[1:]
		ans = append(ans, c)
		for _, next := range nexts[c] {
			degrees[next]--
			if degrees[next] == 0 {
				q = append(q, next)
			}
		}
	}

	if len(ans) != numCourses {
		return []int{}
	} else {
		return ans
	}
}
