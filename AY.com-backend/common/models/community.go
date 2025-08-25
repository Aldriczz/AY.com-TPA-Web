package models

import (
	"time"
)

type Community struct {
	ID              string           `gorm:"primaryKey;column:community_id" json:"id"`
	Name            string           `gorm:"not null" json:"name"`
	Description     string           `gorm:"not null" json:"description"`
	LogoURL         string           `json:"logo_url"`
	BannerURL       string           `json:"banner_url"`
	CreatorID       string           `gorm:"not null" json:"creator_id"`
	Status          string           `gorm:"not null" json:"status"`
	CategoryID      string           `gorm:"type:uuid" json:"category_id"`
	CategoryInfo    CommunityCategory `gorm:"foreignKey:CategoryID" json:"category_info,omitempty"`
	RuleDescription string           `json:"rule_description"`
	CreatedAt       time.Time        `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time        `gorm:"autoUpdateTime" json:"updated_at"`
}

type CommunityCategory struct {
	CommunityCategoryID          string       `gorm:"primaryKey;column:category_id" json:"id"`
	Name        string       `gorm:"not null;unique" json:"name"`
	CreatedAt   time.Time    `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time    `gorm:"autoUpdateTime" json:"updated_at"`
	Communities []Community  `gorm:"foreignKey:CategoryID" json:"communities,omitempty"`
}

type CommunityMember struct {
	ComunityMemberID          string    `gorm:"primaryKey;column:member_id" json:"id"`
	CommunityID string    `gorm:"not null" json:"community_id"`
	UserID      string    `gorm:"not null" json:"user_id"`
	Role        string    `gorm:"not null" json:"role"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

type JoinRequest struct {
	JoinRequestID          string    `gorm:"primaryKey;column:request_id" json:"id"`
	CommunityID string    `gorm:"not null" json:"community_id"`
	UserID      string    `gorm:"not null" json:"user_id"`
	Status      string    `gorm:"not null" json:"status"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

type CreateCommunityRequest struct {
	Name         string     `form:"communityName"`
	Description     string       `form:"communityDescription"`
	CategoryID     string `form:"categoryId"`
	RuleDescription string     `form:"ruleDescription"`
}