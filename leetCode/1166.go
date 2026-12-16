// https://leetcode.com/problems/design-file-system/
// N is the length of the passed path
// P is the length of all created paths
// time complexity is O(N) for CreatePath and O(1) for Get
// space complexity is O(P)

package main

type FileSystem struct {
	paths map[string]int
}

func Constructor1166() FileSystem {
	return FileSystem{paths: map[string]int{"": -1}}
}

func (this *FileSystem) CreatePath(path string, value int) bool {
	if path == "" || path == "/" {
		return false
	}
	if _, ok := this.paths[path]; ok {
		return false
	}
	parent := parent(path)
	if _, ok := this.paths[parent]; ok {
		this.paths[path] = value
		return true
	}
	return false
}

func (this *FileSystem) Get(path string) int {
	val, ok := this.paths[path]
	if !ok {
		return -1
	}
	return val
}

func parent(s string) string {
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == '/' {
			return s[:i]
		}
	}
	return ""
}
