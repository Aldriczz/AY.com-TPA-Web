package models

import "time"

type ReportStatusRequest struct {
	ReportID string `json:"report_id"`
	Status   string `json:"status"`
}

type PremiumRequestStatusRequest struct {
	RequestID string `json:"request_id"`
	Status    string `json:"status"`
}

type CreateUserRequest struct {
	Name             string    `form:"name"`
	Username         string    `form:"username" `
	Email            string    `form:"email" `
	Password         string    `form:"password"`
	ConfirmPassword  string    `form:"confirmPassword" `
	Gender           string    `form:"gender"`
	Dob              time.Time `form:"dob" `
	SecurityQuestion string    `form:"securityQuestion"`
	SecurityAnswer   string    `form:"securityAnswer"`
}

type UpdateUserRequest struct {
	Id       string    `form:"id"`
	Name     string    `form:"name"`
	Username string    `form:"username" `
	Email    string    `form:"email" `
	Password string    `form:"password"`
	Gender   string    `form:"gender"`
	Dob      time.Time `form:"dob" `
	Bio      string    `form:"bio"`
}

type BlockUserRequest struct {
	UserID        string `json:"user_id"`
	BlockedUserID string `json:"blocked_user_id"`
}

type BanUserRequest struct {
	UserID      string `json:"user_id"`
	RequesterID string `json:"requester_id"`
}

type UnbanUserRequest struct {
	UserID      string `json:"user_id"`
	RequesterID string `json:"requester_id"`
}

type ReportUserRequest struct {
	ReporterID     string `json:"reporter_id"`
	ReportedUserID string `json:"reported_user_id"`
	Reason         string `json:"reason"`
	Details        string `json:"details,omitempty"`
}

type PremiumRequestRequest struct {
	UserID string `form:"userId"`
	Reason string `form:"reason"`
	IdentityCardNumber string `form:"identityCardNumber"`
}