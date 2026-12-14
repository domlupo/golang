// https://leetcode.com/problems/copy-list-with-random-pointer/
// N is the length of list
// time complexity is O(N)
// space complexity is O(1) if you can modify the original list
// space complexity is O(N) if you cannot modify the original list

package main

type Node138 struct {
	Val    int
	Next   *Node138
	Random *Node138
}

func copyRandomList(head *Node138) *Node138 {
	if head == nil {
		return nil
	}

	// create new nodes
	for curr := head; curr != nil; curr = curr.Next.Next {
		clone := &Node138{Val: curr.Val, Next: curr.Next, Random: curr.Random}
		curr.Next = clone
	}

	cloneHead := head.Next

	// update clone Randoms from originals to clones
	for curr := head; curr != nil; curr = curr.Next.Next {
		clone := curr.Next
		if clone.Random != nil {
			clone.Random = clone.Random.Next
		}
	}

	// split original and cloned lists
	for curr := head; curr != nil; curr = curr.Next {
		clone := curr.Next
		curr.Next = curr.Next.Next
		if clone.Next != nil {
			clone.Next = clone.Next.Next
		}
	}

	return cloneHead
}

func copyRandomList2(head *Node138) *Node138 {
	clones := make(map[*Node138]*Node138)

	curr := head
	for curr != nil {
		clone := &Node138{Val: curr.Val}
		clones[curr] = clone
		curr = curr.Next
	}

	curr = head
	for curr != nil {
		clone := clones[curr]
		clone.Next = clones[curr.Next]
		clone.Random = clones[curr.Random]
		curr = curr.Next
	}

	return clones[head]
}
