package constructtree

// Construct Binary Tree from Preorder and Inorder Traversal [Medium]
// https://neetcode.io/problems/binary-tree-from-preorder-and-inorder-traversal
//
// Given two integer arrays preorder and inorder where preorder is the preorder
// traversal and inorder is the inorder traversal of a binary tree, construct
// and return the binary tree.
//
// Recommended Time:  O(n)
// Recommended Space: O(n)

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func buildTree(preorder []int, inorder []int) *TreeNode {
	// TODO: implement
	return nil
}
