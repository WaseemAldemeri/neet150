package trie

// Implement Trie (Prefix Tree) [Medium]
// https://neetcode.io/problems/implement-prefix-tree
//
// Implement a Trie (prefix tree) with Insert, Search, and StartsWith methods.
// Insert inserts a word, Search returns if the word is in the trie, StartsWith
// returns if there is any word starting with the given prefix.
//
// Recommended Time:  O(n) for each operation where n is word length
// Recommended Space: O(t) where t is total characters

type Trie struct {
	children  [26]*Trie
	endOfWord bool
	root      *Trie
}

func Constructor() Trie {
	// TODO: implement
	return Trie{}
}

func (this *Trie) Insert(word string) {
	// TODO: implement
}

func (this *Trie) Search(word string) bool {
	// TODO: implement
	return false
}

func (this *Trie) StartsWith(prefix string) bool {
	// TODO: implement
	return false
}
