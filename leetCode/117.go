// https://leetcode.com/problems/populating-next-right-pointers-in-each-node-ii/
// N is the number of nodes in the tree
// time complexity is O(N)
// space complexity is O(1)

package main

type Node117 struct {
	Val   int
	Left  *Node117
	Right *Node117
	Next  *Node117
}

func connect117(root *Node117) *Node117 {
	for level := root; level != nil; {
		dummy := &Node117{}
		curr := dummy
		for n := level; n != nil; n = n.Next {
			if n.Left != nil {
				curr.Next = n.Left
				curr = curr.Next
			}
			if n.Right != nil {
				curr.Next = n.Right
				curr = curr.Next
			}
		}
		level = dummy.Next
	}
	return root
}
