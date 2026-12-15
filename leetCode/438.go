// https://leetcode.com/problems/find-all-anagrams-in-a-string/
// N is the length of s
// time complexity is O(s)
// space complexity is O(1)

package main

func findAnagrams(s string, p string) []int {
	var anagram, count [26]int
	for _, c := range p {
		anagram[c-'a']++
	}

	var ans []int
	for i := 0; i < len(s); i++ {
		count[s[i]-'a']++
		if i >= len(p) {
			count[s[i-len(p)]-'a']--
		}
		if count == anagram {
			ans = append(ans, i-len(p)+1)
		}
	}
	return ans
}
