// https://leetcode.com/problems/longest-univalue-path/
// N is the length of nums
// time complexity is O(N)
// space complexity is O(H)
// O(H) is O(N) for skewed tree or O(log(N)) for balanced tree

package main

func longestUnivaluePath(root *TreeNode) int {
	var ans int
	maxChain(root, &ans)
	return ans
}

func maxChain(n *TreeNode, ans *int) int {
	if n == nil {
		return 0
	}
	l := maxChain(n.Left, ans)
	r := maxChain(n.Right, ans)
	var la, ra int
	if n.Left != nil && n.Left.Val == n.Val {
		la = l + 1
	}
	if n.Right != nil && n.Right.Val == n.Val {
		ra = r + 1
	}
	*ans = max(*ans, la+ra)
	return max(la, ra)
}
