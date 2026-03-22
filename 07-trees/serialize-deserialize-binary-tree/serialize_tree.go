package serializetree

// Serialize and Deserialize Binary Tree [Hard]
// https://neetcode.io/problems/serialize-and-deserialize-binary-tree
//
// Design an algorithm to serialize and deserialize a binary tree. Serialization
// converts a tree to a string. Deserialization converts the string back to the
// tree. Implement the serialize and deserialize functions.
//
// Recommended Time:  O(n)
// Recommended Space: O(n)

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

type Codec struct {
}

func Constructor() Codec {
	// TODO: implement
	return Codec{}
}

func (this *Codec) serialize(root *TreeNode) string {
	// TODO: implement
	return ""
}

func (this *Codec) deserialize(data string) *TreeNode {
	// TODO: implement
	return nil
}
