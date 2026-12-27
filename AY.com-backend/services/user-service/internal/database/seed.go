package database

import (
	"time"

	"gitHub.com/Aldriczz/AY.com-backend/common/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const defaultPassword = "123456"

func Seed(db *gorm.DB) {
	hashedDefaultPassword, _ := bcrypt.GenerateFromPassword([]byte(defaultPassword), 14)
	adminPass, _ := bcrypt.GenerateFromPassword([]byte("admin"), 14)

	// The images are served by the web client from public/demo.
	var users = []models.User{
		{ID: "User1", Username: "alice", Name: "Alice Demo", Email: "alice@example.com", 
		Password: string(hashedDefaultPassword), Gender: "female", 
		ProfilePictureURL: "/demo/alice.svg", IsPrivate: false, IsPremium: false, IsVerified: false, IsBanned: false, IsDeactivated: false, 
		SecurityQuestion: "What is the name of your pet?", SecurityAnswer: "Biscuit", IsAdmin: false, CreatedAt: time.Now(), UpdatedAt: time.Now(),
		BannerURL: "/demo/banner.svg",
		Bio: "Trying out the demo.",},
		{ID: "User2", Username: "bob", Name: "Bob Demo", Email: "bob@example.com", 
		Password: string(hashedDefaultPassword), Gender: "male", 
		ProfilePictureURL: "/demo/bob.svg", IsPrivate: false, IsPremium: false, IsVerified: false, IsBanned: false, IsDeactivated: false, 
		SecurityQuestion: "What is the name of your pet?", SecurityAnswer: "Biscuit", IsAdmin: false, CreatedAt: time.Now(), UpdatedAt: time.Now(),
		BannerURL: "/demo/banner.svg",
		Bio: "Here for the threads.",},
		{ID: "User3", Username: "admin", Name: "Site Admin", Email: "admin@example.com", 
		Password: string(adminPass), Gender: "female", 
		ProfilePictureURL: "/demo/admin.svg", IsPrivate: false, IsPremium: true, IsVerified: true, IsBanned: false, IsDeactivated: false, 
		SecurityQuestion: "What is the name of your pet?", SecurityAnswer: "Biscuit", IsAdmin: true, CreatedAt: time.Now(), UpdatedAt: time.Now(),
		BannerURL: "/demo/banner.svg",
		Bio: "Looks after the demo site.",},
	}

	for _, element := range users {
		db.Create(&element)
	}

}