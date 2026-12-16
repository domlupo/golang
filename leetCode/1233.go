// https://leetcode.com/problems/remove-sub-folders-from-the-filesystem/
// N is the number of folders, L is the max length of a folder path
// time complexity is O(N * L)
// space complexity is O(N * L)

package main

import "strings"

type dir struct {
	next map[string]*dir
	path string
}

func removeSubfolders(folder []string) []string {
	root := &dir{next: make(map[string]*dir)}

	// build dirs
	for _, f := range folder {
		curr := root
		for _, s := range strings.Split(f, "/")[1:] {
			n := curr.next[s]
			if n == nil {
				n = &dir{next: make(map[string]*dir)}
				curr.next[s] = n
			}
			curr = n
		}
		curr.path = f
	}

	// remove sub folders via bfs
	var ans []string
	q := []*dir{root}
	for len(q) > 0 {
		d := q[0]
		q = q[1:]
		for _, n := range d.next {
			if n.path != "" {
				ans = append(ans, n.path)
			} else {
				q = append(q, n)
			}
		}
	}
	return ans
}
