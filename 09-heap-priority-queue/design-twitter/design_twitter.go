package designtwitter

// Design Twitter [Medium]
// https://neetcode.io/problems/design-twitter-feed
//
// Design a simplified version of Twitter where users can post tweets,
// follow/unfollow other users, and view the 10 most recent tweets in
// their news feed.
//
// Recommended Time:  O(n log k) for GetNewsFeed, O(1) for other ops
// Recommended Space: O(n)

type Twitter struct {
}

func Constructor() Twitter {
	// TODO: implement
	return Twitter{}
}

func (this *Twitter) PostTweet(userId int, tweetId int) {
	// TODO: implement
}

func (this *Twitter) GetNewsFeed(userId int) []int {
	// TODO: implement
	return nil
}

func (this *Twitter) Follow(followerId int, followeeId int) {
	// TODO: implement
}

func (this *Twitter) Unfollow(followerId int, followeeId int) {
	// TODO: implement
}
