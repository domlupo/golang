// https://leetcode.com/problems/shortest-word-distance/
// N is the length of wordsDict
// time complexity is O(N)
// space complexity is O(1)

package main

func shortestDistance(wordsDict []string, word1 string, word2 string) int {
	ans := len(wordsDict)
	p1, p2 := -1, -1
	for i, w := range wordsDict {
		if w == word1 {
			p1 = i
		} else if w == word2 {
			p2 = i
		}

		if p1 == -1 || p2 == -1 {
			continue
		}

		if p1 > p2 {
			ans = min(ans, p1-p2)
		} else {
			ans = min(ans, p2-p1)
		}
	}
	return ans
}
