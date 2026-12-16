// https://leetcode.com/problems/possible-bipartition/
// N is the passed n, E is the dislikes
// time complexity is O(N + E)
// space complexity is O(N + E)

package main

func possibleBipartition(n int, dislikes [][]int) bool {
	adj := make([][]int, n+1)
	for _, d := range dislikes {
		adj[d[0]] = append(adj[d[0]], d[1])
		adj[d[1]] = append(adj[d[1]], d[0])
	}

	colors := make([]int, n+1)
	for start := 1; start <= n; start++ {
		if colors[start] == 0 {
			colors[start] = 1
			q := []int{start}
			for len(q) > 0 {
				node := q[0]
				q = q[1:]
				for _, a := range adj[node] {
					if colors[a] == 0 {
						colors[a] = -colors[node]
						q = append(q, a)
					} else if colors[a] == colors[node] {
						return false
					}
				}
			}
		}
	}
	return true
}
