package models

import (
	"time"
)

type Thread struct {
	ThreadID        string     `gorm:"type:uuid;primaryKey;column:thread_id" json:"thread_id"`
	UserID          string     `gorm:"not null;column:user_id" json:"user_id"`
	Content         string     `gorm:"type:text;column:content" json:"content"`
	IsScheduled     bool       `gorm:"default:false;column:is_scheduled" json:"is_scheduled"`
	ScheduledAt     *time.Time `gorm:"column:scheduled_at" json:"scheduled_at"`
	ReplyPermission string     `gorm:"type:varchar(50);column:reply_permission" json:"reply_permission"`
	IsPinned        bool       `gorm:"default:false;column:is_pinned" json:"is_pinned"`
	ParentThreadID  *string    `gorm:"type:uuid;column:parent_thread_id" json:"parent_thread_id"`
	CommunityID     *string    `gorm:"type:uuid;column:community_id" json:"community_id"`
	IsAdvertisement bool       `gorm:"default:false;column:is_advertisement" json:"is_advertisement"`
	LikesCount      int        `gorm:"default:0;column:likes_count" json:"likes_count"`
	RetweetsCount   int        `gorm:"default:0;column:retweets_count" json:"retweets_count"`
	RepliesCount    int        `gorm:"default:0;column:replies_count" json:"replies_count"`
	ViewsCount      int        `gorm:"default:0;column:views_count" json:"views_count"`
	CreatedAt       time.Time  `gorm:"autoCreateTime;column:created_at" json:"created_at"`
	UpdatedAt       time.Time  `gorm:"autoUpdateTime;column:updated_at" json:"updated_at"`

	ThreadMedias    []ThreadMedia    `gorm:"foreignKey:ThreadID;references:ThreadID" json:"thread_medias"`
	ThreadCategories []ThreadCategory `gorm:"foreignKey:ThreadID;references:ThreadID" json:"thread_categories"`
	Categories      []Category       `gorm:"many2many:thread_categories;foreignKey:ThreadID;joinForeignKey:ThreadID;References:CategoryID;joinReferences:CategoryID" json:"categories"`
	Likes           []Like           `gorm:"foreignKey:ThreadID;references:ThreadID" json:"likes"`
	Retweets        []Retweet        `gorm:"foreignKey:ThreadID;references:ThreadID" json:"retweets"`

	tableName struct{} `gorm:"threads"`
}

type ThreadMedia struct {
	MediaID   string    `gorm:"type:uuid;primaryKey;column:media_id" json:"media_id"`
	ThreadID  string    `gorm:"type:uuid;not null;column:thread_id" json:"thread_id"`
	MediaURL  string    `gorm:"type:text;column:media_url" json:"media_url"`
	MediaType string    `gorm:"type:varchar(20);column:media_type" json:"media_type"`
	CreatedAt time.Time `gorm:"autoCreateTime;column:created_at" json:"created_at"`

	tableName struct{} `gorm:"thread_media"`
}

type Category struct {
	CategoryID string    `gorm:"type:uuid;primaryKey;column:category_id" json:"category_id"`
	Name       string    `gorm:"type:varchar(100);column:name" json:"name"`
	CreatedAt  time.Time `gorm:"autoCreateTime;column:created_at" json:"created_at"`
	UpdatedAt  time.Time `gorm:"autoUpdateTime;column:updated_at" json:"updated_at"`

	tableName struct{} `gorm:"categories"`
}

type Poll struct {
	PollID    string     `gorm:"type:uuid;primaryKey;column:poll_id" json:"poll_id"`
	ThreadID  string     `gorm:"type:uuid;not null;column:thread_id" json:"thread_id"`
	Question  string     `gorm:"type:text;column:question" json:"question"`
	EndsAt    *time.Time `gorm:"column:ends_at" json:"ends_at"`
	CreatedAt time.Time  `gorm:"autoCreateTime;column:created_at" json:"created_at"`

	tableName struct{} `gorm:"polls"`
}

type PollOption struct {
	OptionID   string    `gorm:"type:uuid;primaryKey;column:option_id" json:"option_id"`
	PollID     string    `gorm:"type:uuid;not null;column:poll_id" json:"poll_id"`
	OptionText string    `gorm:"type:text;column:option_text" json:"option_text"`
	CreatedAt  time.Time `gorm:"autoCreateTime;column:created_at" json:"created_at"`

	tableName struct{} `gorm:"poll_options"`
}

type PollVote struct {
	VoteID    string    `gorm:"type:uuid;primaryKey;column:vote_id" json:"vote_id"`
	PollID    string    `gorm:"type:uuid;not null;column:poll_id" json:"poll_id"`
	OptionID  string    `gorm:"type:uuid;not null;column:option_id" json:"option_id"`
	UserID    string    `gorm:"not null;column:user_id" json:"user_id"`
	CreatedAt time.Time `gorm:"autoCreateTime;column:created_at" json:"created_at"`

	tableName struct{} `gorm:"poll_votes"`
}

type Like struct {
	LikeID    string    `gorm:"type:uuid;primaryKey;column:like_id" json:"like_id"`
	UserID    string    `gorm:"not null;column:user_id" json:"user_id"`
	ThreadID  string    `gorm:"type:uuid;not null;column:thread_id" json:"thread_id"`
	CreatedAt time.Time `gorm:"autoCreateTime;column:created_at" json:"created_at"`

	tableName struct{} `gorm:"likes"`
}

type Retweet struct {
	RetweetID string    `gorm:"type:uuid;primaryKey;column:retweet_id" json:"retweet_id"`
	UserID    string    `gorm:"not null;column:user_id" json:"user_id"`
	ThreadID  string    `gorm:"type:uuid;not null;column:thread_id" json:"thread_id"`
	CreatedAt time.Time `gorm:"autoCreateTime;column:created_at" json:"created_at"`

	tableName struct{} `gorm:"retweets"`
}

type Bookmark struct {
	BookmarkID string    `gorm:"type:uuid;primaryKey;column:bookmark_id" json:"bookmark_id"`
	UserID     string    `gorm:"not null;column:user_id" json:"user_id"`
	ThreadID   string    `gorm:"type:uuid;not null;column:thread_id" json:"thread_id"`
	CreatedAt  time.Time `gorm:"autoCreateTime;column:created_at" json:"created_at"`

	tableName struct{} `gorm:"bookmarks"`
}

type ThreadHashtag struct {
	ThreadHashtagID string    `gorm:"type:uuid;primaryKey;column:thread_hashtag_id" json:"thread_hashtag_id"`
	ThreadID        string    `gorm:"type:uuid;not null;column:thread_id" json:"thread_id"`
	HashtagID       string    `gorm:"type:uuid;not null;column:hashtag_id" json:"hashtag_id"`
	CreatedAt       time.Time `gorm:"autoCreateTime;column:created_at" json:"created_at"`

	tableName struct{} `gorm:"thread_hashtags"`
}

type Hashtag struct {
	HashtagID   string    `gorm:"type:uuid;primaryKey;column:hashtag_id" json:"hashtag_id"`
	Name        string    `gorm:"type:varchar(100);unique;column:name" json:"name"`
	ThreadCount int64     `gorm:"default:0;column:thread_count" json:"thread_count"`
	CreatedAt   time.Time `gorm:"autoCreateTime;column:created_at" json:"created_at"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime;column:updated_at" json:"updated_at"`

	tableName struct{} `gorm:"hashtags"`
}

type ThreadMention struct {
	MentionID string    `gorm:"type:uuid;primaryKey;column:mention_id" json:"mention_id"`
	ThreadID  string    `gorm:"type:uuid;not null;column:thread_id" json:"thread_id"`
	UserID    string    `gorm:"not null;column:user_id" json:"user_id"`
	CreatedAt time.Time `gorm:"autoCreateTime;column:created_at" json:"created_at"`

	tableName struct{} `gorm:"thread_mentions"`
}

type ThreadCategory struct {
	ID         string    `gorm:"type:uuid;primaryKey;column:id" json:"id"`
	ThreadID   string    `gorm:"type:uuid;not null;column:thread_id" json:"thread_id"`
	CategoryID string    `gorm:"type:uuid;not null;column:category_id" json:"category_id"`
	CreatedAt  time.Time `gorm:"autoCreateTime;column:created_at" json:"created_at"`
	
	Thread   Thread   `gorm:"foreignKey:ThreadID"`
	Category Category `gorm:"foreignKey:CategoryID"`

	tableName struct{} `gorm:"thread_categories"`
}

type CreateThreadRequest struct {
	UserId          string     `form:"userId"`
	Content         string     `form:"content"`
	IsScheduled     bool       `form:"isScheduled"`
	ScheduledAt     *time.Time `form:"scheduledAt"`
	ReplyPermission string     `form:"replyPermission"`
	ParentThreadId  *string    `form:"parentThreadId"`
	CommunityId     *string    `form:"communityId"`
	IsAdvertisement bool       `form:"isAdvertisement"`
	CategoryIds     []string   `form:"categoryIds"`
}