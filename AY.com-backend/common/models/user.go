package models

import "time"

type User struct {
	ID               string        `gorm:"primaryKey" json:"userId"`
	Name              string    `gorm:"not null" json:"name"`
	Username          string    `gorm:"unique;not null" json:"username"`
	Email             string    `gorm:"unique;not null" json:"email"`
	Password      string    `gorm:"not null" json:"-"`
	Gender            string    `json:"gender"`
	ProfilePictureURL string    `json:"profilePictureUrl"`
	BannerURL         string    `json:"bannerUrl"`
	DateOfBirth       time.Time `json:"dateOfBirth"`
	IsPrivate         bool      `gorm:"default:false" json:"isPrivate"`
	IsPremium         bool      `gorm:"default:false" json:"isPremium"`
	IsAdmin           bool      `gorm:"default:false" json:"isAdmin"`
	IsVerified        bool      `gorm:"default:false" json:"isVerified"`
	IsBanned          bool      `gorm:"default:false" json:"isBanned"`
	IsDeactivated     bool      `gorm:"default:false" json:"isDeactivated"`
	IsBlocked        bool      `gorm:"default:false" json:"isBlocked"`
	IsReported    bool      `gorm:"default:false" json:"isReported"`
	SecurityQuestion string 	`json:"security_question"`
	SecurityAnswer string 		`json:"security_answer"`
	Bio            string  		`json:"bio"`
	FollowersCount  int64    `gorm:"default:0" json:"followersCount"`
	FollowingCount  int64    `gorm:"default:0" json:"followingCount"`
	CreatedAt         time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt         time.Time `gorm:"autoUpdateTime" json:"updatedAt"`
	
	NotificationPreference NotificationPreference   `gorm:"foreignKey:UserID" json:"notificationPreference"`
	UserPreference         UserPreference           `gorm:"foreignKey:UserID" json:"userPreference"`
	BlockedUsers          []BlockedUser            `gorm:"foreignKey:BlockerUserID" json:"blockedUsers"`
	ReportedUsers         []UserReport             `gorm:"foreignKey:ReporterID" json:"reportedUsers"`
	NewsletterSubscriptions []NewsletterSubscription `gorm:"foreignKey:UserID" json:"newsletterSubscriptions"`
	PremiumRequests       []PremiumRequest         `gorm:"foreignKey:UserID" json:"premiumRequests"`
	Followers             []FollowRelationship     `gorm:"foreignKey:FollowingID" json:"followers"`
	Following             []FollowRelationship     `gorm:"foreignKey:FollowerID" json:"following"`
}

type FollowRelationship struct {
	RelationshipID string    `gorm:"primaryKey;column:relationship_id" json:"relationshipId"`
	FollowerID     string    `gorm:"not null" json:"followerId"`
	FollowingID    string    `gorm:"not null" json:"followingId"`
	CreatedAt      time.Time `gorm:"autoCreateTime" json:"createdAt"`
}

type NotificationPreference struct {
	PreferenceID         string `gorm:"primaryKey;column:preference_id" json:"preferenceId"`
	UserID              string `gorm:"not null;unique" json:"userId"`
	LikeNotifications    bool   `gorm:"default:true" json:"likeNotifications"`
	RepostNotifications  bool   `gorm:"default:true" json:"repostNotifications"`
	FollowNotifications  bool   `gorm:"default:true" json:"followNotifications"`
	MentionNotifications bool   `gorm:"default:true" json:"mentionNotifications"`
	CommunityNotifications bool `gorm:"default:true" json:"communityNotifications"`
}

type BlockedUser struct {
	BlockID        string    `gorm:"primaryKey;column:block_id" json:"blockId"`
	BlockerUserID  string    `gorm:"not null;index:idx_blocker_blocked,unique" json:"blockerUserId"`
	BlockedUserID  string    `gorm:"not null;index:idx_blocker_blocked,unique" json:"blockedUserId"`
	CreatedAt      time.Time `gorm:"autoCreateTime" json:"createdAt"`
	BlockedUser    *User     `gorm:"foreignKey:BlockedUserID" json:"blockedUser,omitempty"`
}

type UserReport struct {
	ReportID       string    `gorm:"primaryKey;column:report_id" json:"reportId"`
	ReporterID     string    `gorm:"not null" json:"reporterId"`
	ReportedUserID string    `gorm:"not null" json:"reportedUserId"`
	Reason         string    `gorm:"not null" json:"reason"`
	Status         string    `gorm:"default:'pending';not null" json:"status"`
	CreatedAt      time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt      time.Time `gorm:"autoUpdateTime" json:"updatedAt"`
	ReportedUser   *User     `gorm:"foreignKey:ReportedUserID" json:"reportedUser,omitempty"`
}

type NewsletterSubscription struct {
	SubscriptionID string    `gorm:"primaryKey;column:subscription_id" json:"subscriptionId"`
	UserID        string    `gorm:"not null;unique" json:"userId"`
	IsSubscribed  bool      `gorm:"default:true" json:"isSubscribed"`
	CreatedAt     time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt     time.Time `gorm:"autoUpdateTime" json:"updatedAt"`
}

type PremiumRequest struct {
	RequestID          string    `gorm:"primaryKey;column:request_id" json:"requestId"`
	UserID            string    `gorm:"not null" json:"userId"`
	IdentityCardNumber string    `gorm:"not null" json:"-"` 
	Reason            string    `json:"reason"`
	FacePictureURL    string    `json:"facePictureUrl"`
	Status            string    `gorm:"default:pending" json:"status"`
	CreatedAt         time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt         time.Time `gorm:"autoUpdateTime" json:"updatedAt"`
	Nonce             string    `gorm:"not null" json:"nonce"`
	User              *User     `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

type UserPreference struct {
	PreferenceID string    `gorm:"primaryKey;column:preference_id" json:"preferenceId"`
	UserID       string    `gorm:"not null;unique;column:user_id" json:"userId"`
	FontSize     string    `gorm:"default:medium;column:font_size" json:"fontSize"`
	FontColor    string    `gorm:"default:default;column:font_color" json:"fontColor"`
	CreatedAt    time.Time `gorm:"autoCreateTime;column:created_at" json:"createdAt"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime;column:updated_at" json:"updatedAt"`
}

type UpdateUserPreferenceRequest struct {
	FontSize  string `json:"font_size" binding:"omitempty"`
	FontColor string `json:"font_color" binding:"omitempty"`
}

func (UserPreference) TableName() string {
	return "user_preferences"
}