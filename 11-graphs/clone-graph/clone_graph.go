package clonegraph

// Clone Graph [Medium]
// https://neetcode.io/problems/clone-graph
//
// Given a reference of a node in a connected undirected graph, return a
// deep copy of the graph. Each node contains a value and a list of its
// neighbors.
//
// Recommended Time:  O(V + E)
// Recommended Space: O(V)

type Node struct {
	Val       int
	Neighbors []*Node
}

func cloneGraph(node *Node) *Node {
	// TODO: implement
	return nil
}
