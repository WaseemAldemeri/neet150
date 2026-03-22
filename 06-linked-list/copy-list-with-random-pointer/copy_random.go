package copyrandom

// Copy List with Random Pointer [Medium]
// https://neetcode.io/problems/copy-linked-list-with-random-pointer
//
// A linked list of length n is given where each node has an additional
// random pointer that could point to any node in the list or null.
// Construct a deep copy of the list.
//
// Recommended Time:  O(n)
// Recommended Space: O(n)

type Node struct {
	Val    int
	Next   *Node
	Random *Node
}

func copyRandomList(head *Node) *Node {
	// TODO: implement
	return nil
}
