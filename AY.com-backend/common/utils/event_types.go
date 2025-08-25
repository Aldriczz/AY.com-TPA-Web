package utils

type EmailEventType string

type NotificationEventType string

const (
	EmailFollowed        EmailEventType = "email.followed"
	EmailLiked           EmailEventType = "email.liked"
	EmailReplied         EmailEventType = "email.replied"
	EmailMentioned       EmailEventType = "email.mentioned"
	EmailWelcome         EmailEventType = "email.welcome"
	EmailResetPassword   EmailEventType = "email.reset_password"
	EmailVerification    EmailEventType = "email.verification"
	EmailPremiumApproved EmailEventType = "email.premium_approved"
	EmailPremiumRejected EmailEventType = "email.premium_rejected"
)

const (
	NotifFollowed  NotificationEventType = "notification.followed"
	NotifLiked     NotificationEventType = "notification.liked"
	NotifReplied   NotificationEventType = "notification.replied"
	NotifMentioned NotificationEventType = "notification.mentioned"
	NotifRetweeted NotificationEventType = "notification.retweeted"
)
