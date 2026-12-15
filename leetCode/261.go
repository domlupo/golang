// https://leetcode.com/problems/graph-valid-tree/
// N is the number of nodes, E is the number of edges
// time complexity is O(N+E)
// space complexity is O(N+E)
// since we know that len(edges) == n-1 after the first check
// time complexity is O(N)
// space complexity is O(N)

package main

func validTree(n int, edges [][]int) bool {
	if len(edges) != n-1 {
		return false
	}

	seen := make([]bool, n)
	neighbors := make([][]int, n)
	for _, e := range edges {
		neighbors[e[1]] = append(neighbors[e[1]], e[0])
		neighbors[e[0]] = append(neighbors[e[0]], e[1])
	}

	var count int
	q := []int{0}
	for len(q) > 0 {
		node := q[0]
		q = q[1:]
		if seen[node] {
			continue
		}
		seen[node] = true
		count++
		for _, neighbor := range neighbors[node] {
			q = append(q, neighbor)
		}
	}
	return count == n
}
