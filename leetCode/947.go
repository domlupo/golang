// https://leetcode.com/problems/most-stones-removed-with-same-row-or-column/
// N is the number of stones
// time complexity is O(N*N)
// space complexity is O(N*N)
// union find is more optimal

package main

func removeStones(stones [][]int) int {
	n := len(stones)

	adj := make([][]int, n)
	for i := range n {
		for j := i + 1; j < n; j++ {
			if stones[i][0] == stones[j][0] || stones[i][1] == stones[j][1] {
				adj[i] = append(adj[i], j)
				adj[j] = append(adj[j], i)
			}
		}
	}

	var groups int
	visited := make([]bool, n)
	for start := range n {
		if visited[start] {
			continue
		}

		groups++
		visited[start] = true
		q := []int{start}
		for len(q) > 0 {
			node := q[0]
			q = q[1:]
			for _, a := range adj[node] {
				if !visited[a] {
					visited[a] = true
					q = append(q, a)
				}
			}
		}

	}

	return n - groups
}
