// https://leetcode.com/problems/encode-and-decode-strings/
// N is the number of characters in passed strs, K is the number of strings
// time complexity is O(N+K)
// space complexity is O(N+K) due to adding prefix

package main

import "strconv"

type Codec struct {
}

// Encodes a list of strings to a single string.
func (codec *Codec) Encode(strs []string) string {
	var bytes []byte
	for _, str := range strs {
		s := strconv.Itoa(len(str))
		bytes = append(bytes, s...)
		bytes = append(bytes, '#')
		bytes = append(bytes, str...)
	}
	return string(bytes)
}

// Decodes a single string to a list of strings.
func (codec *Codec) Decode(strs string) []string {
	var ans []string
	for i := 0; i < len(strs); {
		e := i
		for strs[e] != '#' {
			e++
		}
		n, _ := strconv.Atoi(strs[i:e])
		ans = append(ans, strs[e+1:e+1+n])
		i = e + 1 + n
	}
	return ans
}
