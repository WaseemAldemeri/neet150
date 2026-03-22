package validatebst

// Validate Binary Search Tree [Medium]
// https://neetcode.io/problems/valid-binary-search-tree
//
// Given the root of a binary tree, determine if it is a valid binary search
// tree (BST). A valid BST has all left subtree values less than the node and
// all right subtree values greater than the node.
//
// Recommended Time:  O(n)
// Recommended Space: O(n)

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func isValidBST(root *TreeNode) bool {
	// TODO: implement
	return false
}
