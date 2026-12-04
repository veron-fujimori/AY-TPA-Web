package models

import "time"

type CreateThreadApiRequest struct {
	Content        string        `json:"content"`
	MediaUrls      []string      `json:"mediaUrls" validate:"max=4,dive,url"`
	ReplySetting   string        `json:"replySetting" validate:"required,oneof=EVERYONE ACCOUNTS_YOU_FOLLOW VERIFIED_ACCOUNTS"`
	CategoryIds    []string      `json:"categoryIds" validate:"max=3,dive,uuid"`
	Poll           *PollApiInput `json:"poll,omitempty" validate:"omitempty"`
	ScheduledAt    *time.Time    `json:"scheduledAt,omitempty"`
	CommunityId    *string       `json:"communityId,omitempty" validate:"omitempty,uuid"`
	ParentThreadID string        `json:"parentThreadId,omitempty" validate:"omitempty,uuid"`
}

type CreateThreadApiResponse struct {
	ThreadId string `json:"threadId"`
	Message  string `json:"message"`
}

type ThreadAuthorInfo struct {
	ID             string `json:"id"`
	Username       string `json:"username"`
	Name           string `json:"name"`
	ProfilePicture string `json:"profilePicture"`
	IsVerified     bool   `json:"isVerified"`
	FollowerCount  int64  `json:"followerCount"`
}

type ThreadCategoryInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type ThreadUserInfo struct {
	UserID         string `json:"userId"`
	Username       string `json:"username"`
	Name           string `json:"name"`
	ProfilePicture string `json:"profilePicture"`
	IsVerified     bool   `json:"isVerified"`
}

type ThreadCommunityInfo struct {
	ID   string `json:"communityId"`
	Name string `json:"communityName"`
}

type ThreadPollOptionResult struct {
	Option        string `json:"option"`
	Votes         int64  `json:"votes"`
	IsVotedByUser bool   `json:"isVotedByUser,omitempty"`
}

type ThreadPollInfo struct {
	ID                   string                   `json:"id"`
	Question             string                   `json:"question"`
	Options              []ThreadPollOptionResult `json:"options"`
	Status               string                   `json:"status"`
	ExpiresAt            time.Time                `json:"expiresAt"`
	TotalVotes           int64                    `json:"totalVotes"`
	UserVotedOptionIndex *int                     `json:"userVotedOptionIndex,omitempty"`
}
type ThreadFeedItem struct {
	ID              string                 `json:"id"`
	User            ThreadUserInfo         `json:"user"`
	Content         string                 `json:"content"`
	MediaUrls       []string               `json:"mediaUrls"`
	ReplySetting    string                 `json:"replySetting"`
	Categories      []CategoryInfoResponse `json:"categories"`
	PostedAt        time.Time              `json:"postedAt"`
	Community       *ThreadCommunityInfo   `json:"community,omitempty"`
	IsAdvertisement bool                   `json:"isAdvertisement"`
	LikeCount       int32                  `json:"likeCount"`
	ReplyCount      int32                  `json:"replyCount"`
	RepostCount     int32                  `json:"repostCount"`
	BookmarkCount   int32                  `json:"bookmarkCount"`
}

type ThreadFeedResponse struct {
	Threads      []ThreadFeedItem `json:"threads"`
	CurrentPage  int32            `json:"currentPage"`
	TotalPages   int32            `json:"totalPages"`
	TotalThreads int64            `json:"totalThreads"`
}

type ThreadFeedItemApiResponse struct {
	ID               string                     `json:"id"`
	Author           ThreadAuthorInfo           `json:"author"`
	Content          string                     `json:"content"`
	MediaUrls        []string                   `json:"mediaUrls"`
	ReplySetting     string                     `json:"replySetting"`
	Categories       []ThreadCategoryInfo       `json:"categories"`
	CreatedAt        time.Time                  `json:"createdAt"`
	PublishedAt      time.Time                  `json:"publishedAt"`
	Community        *ThreadCommunityInfo       `json:"community,omitempty"`
	Poll             *ThreadPollInfo            `json:"poll,omitempty"`
	LikeCount        int32                      `json:"likeCount"`
	ReplyCount       int32                      `json:"replyCount"`
	RepostCount      int32                      `json:"repostCount"`
	BookmarkCount    int32                      `json:"bookmarkCount"`
	IsLiked          bool                       `json:"isLiked"`
	IsBookmarked     bool                       `json:"isBookmarked"`
	IsReposted       bool                       `json:"isReposted"`
	HasReplied       bool                       `json:"hasReplied"`
	IsPinnedByAuthor bool                       `json:"isPinnedByAuthor,omitempty"`
	IsAdvertisement  bool                       `json:"isAdvertisement"`
	IsRepostType     bool                       `json:"isRepostType,omitempty"`
	Reposter         *ThreadAuthorInfo          `json:"reposter,omitempty"`
	OriginalThread   *ThreadFeedItemApiResponse `json:"originalThread,omitempty"`
	ParentThreadId   string                     `json:"parentThreadId,omitempty"`
}

type ThreadFeedApiResponse struct {
	Threads []ThreadFeedItemApiResponse `json:"threads"`
	HasMore bool                        `json:"hasMore"`
	Total   int64                       `json:"total,omitempty"`
}

type ThreadDetailApiResponse = ThreadFeedItemApiResponse

type HashtagInfo struct {
	Tag         string `json:"tag"`
	ThreadCount int64  `json:"threadCount"`
}

type TrendingHashtagsResponse struct {
	Hashtags []HashtagInfo `json:"hashtags"`
}
