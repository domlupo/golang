// https://leetcode.com/problems/compare-version-numbers/
// N is the max length of version1 and version 2 strings
// time complexity is O(N)
// space complexity is O(1)

package main

import "strconv"

func compareVersion(version1 string, version2 string) int {
	var p1, p2 int
	for p1 < len(version1) || p2 < len(version2) {
		v1 := getVersion(version1, &p1)
		v2 := getVersion(version2, &p2)

		if v1 < v2 {
			return -1
		} else if v1 > v2 {
			return 1
		}
	}

	return 0
}

func getVersion(s string, i *int) int {
	var v int
	for *i < len(s) && s[*i] != '.' {
		v *= 10
		n, _ := strconv.Atoi(string(s[*i]))
		v += n
		*i++
	}
	*i++
	return v
}
