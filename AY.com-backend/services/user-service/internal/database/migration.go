package database

import (
	"gitHub.com/Aldriczz/AY.com-backend/common/models"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) {	db.Migrator().DropTable(&models.User{})
	db.Migrator().DropTable(&models.NotificationPreference{})
	db.Migrator().DropTable(&models.UserPreference{})
	db.Migrator().DropTable(&models.BlockedUser{})
	db.Migrator().DropTable(&models.NewsletterSubscription{})
	db.Migrator().DropTable(&models.PremiumRequest{})
	db.Migrator().DropTable(&models.FollowRelationship{})
	db.Migrator().DropTable(&models.UserReport{})
	db.AutoMigrate(
		&models.User{},
		&models.NotificationPreference{},
		&models.UserPreference{},
		&models.BlockedUser{},
		&models.NewsletterSubscription{},
		&models.PremiumRequest{},
		&models.FollowRelationship{},
		&models.UserReport{},
	)
	
	db.Exec(`
		ALTER TABLE blocked_users 
		ADD CONSTRAINT fk_blocked_users_blocker
		FOREIGN KEY (blocker_user_id) REFERENCES users(id) ON DELETE CASCADE,
		ADD CONSTRAINT fk_blocked_users_blocked
		FOREIGN KEY (blocked_user_id) REFERENCES users(id) ON DELETE CASCADE
	`)

	db.Exec(`
		ALTER TABLE notification_preferences
		ADD CONSTRAINT fk_notification_preferences_user
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	`)
	
	db.Exec(`
		ALTER TABLE user_preferences
		ADD CONSTRAINT fk_user_preferences_user
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	`)

	db.Exec(`
		ALTER TABLE newsletter_subscriptions
		ADD CONSTRAINT fk_newsletter_subscriptions_user
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	`)

	db.Exec(`
		ALTER TABLE premium_requests
		ADD CONSTRAINT fk_premium_requests_user
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	`)
	
	db.Exec(`
		ALTER TABLE follow_relationships
		ADD CONSTRAINT fk_follow_relationships_follower
		FOREIGN KEY (follower_id) REFERENCES users(id) ON DELETE CASCADE,
		ADD CONSTRAINT fk_follow_relationships_following
		FOREIGN KEY (following_id) REFERENCES users(id) ON DELETE CASCADE
	`)
	
	db.Exec(`
		ALTER TABLE user_reports
		ADD CONSTRAINT fk_user_reports_reporter
		FOREIGN KEY (reporter_id) REFERENCES users(id) ON DELETE CASCADE,
		ADD CONSTRAINT fk_user_reports_reported
		FOREIGN KEY (reported_user_id) REFERENCES users(id) ON DELETE CASCADE
	`)
}