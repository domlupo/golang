// https://leetcode.com/problems/populating-next-right-pointers-in-each-node/
// N is the number of tree nodes
// time complexity is O(N)
// space complexity is O(1)

package main

type Node116 struct {
	Val   int
	Left  *Node116
	Right *Node116
	Next  *Node116
}

func connect(root *Node116) *Node116 {
	for leftmost := root; leftmost != nil; leftmost = leftmost.Left {
		for curr := leftmost; curr != nil && curr.Left != nil; curr = curr.Next {
			curr.Left.Next = curr.Right
			if curr.Next != nil {
				curr.Right.Next = curr.Next.Left
			}
		}
	}
	return root
}

func connectRec(root *Node116) *Node116 {
	if root == nil || root.Left == nil {
		return root
	}
	root.Left.Next = root.Right
	if root.Next != nil {
		root.Right.Next = root.Next.Left
	}
	connectRec(root.Left)
	connect(root.Right)
	return root
}
