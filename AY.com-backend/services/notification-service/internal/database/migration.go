package database

import (
	"gitHub.com/Aldriczz/AY.com-backend/common/models"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) {
	db.Migrator().DropTable(&models.Notification{})

	db.AutoMigrate(
		&models.Notification{},
	)

}