// https://leetcode.com/problems/cheapest-flights-within-k-stops/
// N is the passed N, K is the passed k, E is the length of flights.
// time complexity is O(K * (N + E))
// space complexity is O(N)

package main

import (
	"math"
	"slices"
)

func findCheapestPrice(n int, flights [][]int, src int, dst int, k int) int {
	cheapest := make([]int, n)
	for i := range cheapest {
		cheapest[i] = math.MaxInt
	}
	cheapest[src] = 0

	for range k + 1 {
		next := slices.Clone(cheapest)
		for _, f := range flights {
			from, to, cost := f[0], f[1], f[2]
			if cheapest[from] != math.MaxInt {
				next[to] = min(next[to], cheapest[from]+cost)
			}
		}
		cheapest = next
	}

	if cheapest[dst] == math.MaxInt {
		return -1
	}
	return cheapest[dst]
}
