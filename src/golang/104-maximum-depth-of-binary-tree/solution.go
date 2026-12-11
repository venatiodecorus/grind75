/*
104. Maximum Depth of Binary Tree
Difficulty: Easy
https://leetcode.com/problems/maximum-depth-of-binary-tree/

Given the root of a binary tree, return its maximum depth.
A binary tree's maximum depth is the number of nodes along the longest path
from the root node down to the farthest leaf node.
*/
package golang

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func maxDepth(root *TreeNode) int {
	maxx := 0

	var search func(node *TreeNode) int
	search = func(node *TreeNode) int {
		if node == nil {
			return 0
		}

		left := search(node.Left)
		right := search(node.Right)

		return max(left, right) + 1
	}

	maxx = search(root)

	return maxx
}
