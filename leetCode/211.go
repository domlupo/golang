// https://leetcode.com/problems/design-add-and-search-words-data-structure/
// N is the length of word
// time complexity is O(N)
// space complexity is O(N)
// O(N) because wildcards are limited to 2.
// If wildcards were not limited, time and space complexity would be 26^N.

package main

type WordDictionary struct {
	next [26]*WordDictionary
	end  bool
}

func Constructor211() WordDictionary {
	return WordDictionary{}
}

func (this *WordDictionary) AddWord(word string) {
	curr := this
	for _, c := range word {
		next := curr.next[c-'a']
		if next == nil {
			next = &WordDictionary{}
			curr.next[c-'a'] = next
		}
		curr = next
	}
	curr.end = true
}

func (this *WordDictionary) Search(word string) bool {
	if this == nil {
		return false
	}
	if word == "" {
		return this.end
	}
	if word[0] == '.' {
		for _, n := range this.next {
			if n.Search(word[1:]) {
				return true
			}
		}
		return false
	}
	return this.next[word[0]-'a'].Search(word[1:])
}
