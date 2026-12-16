// https://leetcode.com/problems/remove-sub-folders-from-the-filesystem/
// N is the number of folders, L is the max length of a folder path
// time complexity is O(N * L)
// space complexity is O(N * L)

package main

import "strings"

type dir struct {
	children map[string]*dir
	path     string
}

func removeSubfolders(folder []string) []string {
	root := &dir{children: make(map[string]*dir)}

	for _, f := range folder {
		strs := strings.Split(f[1:], "/")
		curr := root
		for _, s := range strs {
			n := curr.children[s]
			if n == nil {
				n = &dir{children: make(map[string]*dir)}
				curr.children[s] = n
			}
			curr = n
		}
		curr.path = f
	}

	var ans []string
	q := []*dir{root}
	for len(q) > 0 {
		d := q[0]
		q = q[1:]
		if d.path != "" {
			ans = append(ans, d.path)
			continue
		}
		for _, child := range d.children {
			q = append(q, child)
		}
	}

	return ans
}
