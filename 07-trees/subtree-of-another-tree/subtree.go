package subtree

// Subtree of Another Tree [Easy]
// https://neetcode.io/problems/subtree-of-a-binary-tree
//
// Given the roots of two binary trees root and subRoot, return true if there
// is a subtree of root with the same structure and node values of subRoot,
// and false otherwise.
//
// Recommended Time:  O(m * n)
// Recommended Space: O(m + n)

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func isSubtree(root *TreeNode, subRoot *TreeNode) bool {
	// TODO: implement
	return false
}
