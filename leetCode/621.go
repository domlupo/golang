// https://leetcode.com/problems/task-scheduler/
// N is the number of tasks
// time complexity is O(N)
// space complexity is O(1)

package main

func leastInterval(tasks []byte, n int) int {
	var counts [26]int
	var maxCount, tasksAtMaxCount int
	for _, t := range tasks {
		i := t - 'A'
		counts[i]++
		if counts[i] == maxCount {
			tasksAtMaxCount++
		} else if counts[i] > maxCount {
			tasksAtMaxCount = 1
			maxCount = counts[i]
		}
	}

	idled := ((maxCount - 1) * (n + 1)) + tasksAtMaxCount
	return max(idled, len(tasks))
}
