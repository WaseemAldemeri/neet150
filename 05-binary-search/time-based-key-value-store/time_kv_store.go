package timekvstore

// Time Based Key-Value Store [Medium]
// https://neetcode.io/problems/time-based-key-value-store
//
// Design a time-based key-value data structure that can store multiple values
// for the same key at different timestamps and retrieve the key's value at a
// certain timestamp. Implement the TimeMap class.
//
// Recommended Time:  O(log n) for Get, O(1) for Set
// Recommended Space: O(n)

type TimeMap struct {
}

func Constructor() TimeMap {
	// TODO: implement
	return TimeMap{}
}

func (this *TimeMap) Set(key string, value string, timestamp int) {
	// TODO: implement
}

func (this *TimeMap) Get(key string, timestamp int) string {
	// TODO: implement
	return ""
}
