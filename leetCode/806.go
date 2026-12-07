// https://leetcode.com/problems/number-of-lines-to-write-string/
// N is the length of s
// time complexity is O(N)
// space complexity is O(1)

package main

func numberOfLines(widths []int, s string) []int {
	lines, pixels := 1, 0
	for _, r := range s {
		w := widths[r-'a']
		if pixels+w > 100 {
			lines++
			pixels = 0
		}
		pixels += w
	}
	return []int{lines, pixels}
}
