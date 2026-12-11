/*
543. Diameter of Binary Tree
Difficulty: Easy
https://leetcode.com/problems/diameter-of-binary-tree/

Given the root of a binary tree, return the length of the diameter of the tree.
The diameter of a binary tree is the length of the longest path between any two nodes in a tree.
This path may or may not pass through the root.
The length of a path between two nodes is represented by the number of edges between them.
*/
package golang

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func diameterOfBinaryTree(root *TreeNode) int {
	best := 0

	search(root, &best)

	return best
}

func search(node *TreeNode, best *int) int {
	left := 0
	right := 0

	if node == nil {
		return 0
	}

	left = left + search(node.Left, best)
	right = right + search(node.Right, best)

	if left+right > *best {
		*best = left + right
	}

	ret := 0
	if left > right {
		ret = left
	} else {
		ret = right
	}

	return ret + 1
}
