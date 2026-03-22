package reorderlist

// Reorder List [Medium]
// https://neetcode.io/problems/reorder-linked-list
//
// Given the head of a singly linked list, reorder the list to be:
// L0 -> Ln -> L1 -> Ln-1 -> L2 -> Ln-2 -> ... You may not modify the
// values in the list's nodes, only nodes themselves may be changed.
//
// Recommended Time:  O(n)
// Recommended Space: O(1)

type ListNode struct {
	Val  int
	Next *ListNode
}

func reorderList(head *ListNode) {
	// TODO: implement
}
