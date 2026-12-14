// https://leetcode.com/problems/implement-trie-prefix-tree/
// N is the length of the string
// time complexity is O(N) for Insert, Search and StartsWith
// space complexity is O(N) for Insert and O(1) for Search and StartsWith

package main

type Trie struct {
	next [26]*Trie
	end  bool
}

func Constructor208() Trie {
	return Trie{}
}

func (this *Trie) Insert(word string) {
	curr := this
	for _, b := range word {
		if curr.next[b-'a'] == nil {
			curr.next[b-'a'] = &Trie{}
		}
		curr = curr.next[b-'a']
	}
	curr.end = true
}

func (this *Trie) Search(word string) bool {
	t := this.walk(word)
	return t != nil && t.end
}

func (this *Trie) StartsWith(prefix string) bool {
	return this.walk(prefix) != nil
}

func (this *Trie) walk(s string) *Trie {
	curr := this
	for _, b := range s {
		if curr.next[b-'a'] == nil {
			return nil
		}
		curr = curr.next[b-'a']
	}
	return curr
}
