// https://leetcode.com/problems/subtree-of-another-tree/
// N is the nodes in root and M is the nodes in subRoot
// time complexity is O(N * M)
// space complexity is O(H) where H is the height of root

package main

import "strconv"

// recursive which is accepted for most interviews
func isSubtree(root *TreeNode, subRoot *TreeNode) bool {
	if root == nil {
		return false
	}
	return equal(root, subRoot) || isSubtree(root.Left, subRoot) ||
		isSubtree(root.Right, subRoot)
}

func equal(n1, n2 *TreeNode) bool {
	if n1 == nil && n2 == nil {
		return true
	} else if n1 == nil || n2 == nil || n1.Val != n2.Val {
		return false
	}
	return equal(n1.Left, n2.Left) && equal(n1.Right, n2.Right)
}

// iteration aka serialization
func isSubtreeSerial(root *TreeNode, subRoot *TreeNode) bool {
	r := serialize(root)
	s := serialize(subRoot)

	for i := 0; i < len(r); i++ {
		p1 := i
		var p2 int
		for r[p1] == s[p2] {
			p1++
			p2++
			if p2 == len(s) {
				return true
			}
			if p1 == len(r) {
				return false
			}
		}
	}
	return false
}

func serialize(n *TreeNode) string {
	if n == nil {
		return "N"
	}
	return "(" + serialize(n.Left) + "," + strconv.Itoa(n.Val) + "," + serialize(n.Right) + ")"
}
