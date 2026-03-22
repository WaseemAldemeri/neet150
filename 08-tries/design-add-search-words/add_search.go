package addsearch

// Design Add and Search Words Data Structure [Medium]
// https://neetcode.io/problems/design-word-search-data-structure
//
// Design a data structure that supports adding new words and searching for
// words. Search can contain dots '.' which can match any letter. Implement
// WordDictionary with AddWord and Search methods.
//
// Recommended Time:  O(n) for AddWord, O(26^n) worst case for Search
// Recommended Space: O(t)

type TrieNode struct {
	children map[byte]*TrieNode
	word     bool
}

type WordDictionary struct {
	root *TrieNode
}

func Constructor() WordDictionary {
	// TODO: implement
	return WordDictionary{}
}

func (this *WordDictionary) AddWord(word string) {
	// TODO: implement
}

func (this *WordDictionary) Search(word string) bool {
	// TODO: implement
	return false
}
