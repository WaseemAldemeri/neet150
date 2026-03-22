package goodnodes

// Count Good Nodes in Binary Tree [Medium]
// https://neetcode.io/problems/count-good-nodes-in-binary-tree
//
// Given a binary tree root, a node X in the tree is named good if in the path
// from root to X there are no nodes with a value greater than X. Return the
// number of good nodes in the binary tree.
//
// Recommended Time:  O(n)
// Recommended Space: O(n)

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func goodNodes(root *TreeNode) int {
	// TODO: implement
	return 0
}
