// https://leetcode.com/problems/keys-and-rooms/
// N is the number of rooms, K is the number of Keys
// time complexity is O(N + K)
// space complexity is O(N)

package main

func canVisitAllRooms(rooms [][]int) bool {
	visited := make(map[int]bool)
	visited[0] = true
	q := []int{0}
	for len(q) > 0 {
		r := q[0]
		q = q[1:]
		for _, k := range rooms[r] {
			if !visited[k] {
				q = append(q, k)
				visited[k] = true
			}
		}
	}
	return len(visited) == len(rooms)
}
