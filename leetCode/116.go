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
	for leftmost := root; leftmost != nil && leftmost.Left != nil; leftmost = leftmost.Left {
		for n := leftmost; n != nil; n = n.Next {
			n.Left.Next = n.Right
			if n.Next != nil {
				n.Right.Next = n.Next.Left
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
	connectRec(root.Right)
	return root
}
