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

	var users = []models.User{
		{ID: "User1", Username: "Aldriczz", Name: "User 1", Email: "aldric@gmail.com", 
		Password: string(hashedDefaultPassword), Gender: "male", 
		ProfilePictureURL: "https://ribocpadbbpontclcays.supabase.co/storage/v1/object/public/profile-pictures//batanghitam_1745799834.png", IsPrivate: false, IsPremium: false, IsVerified: false, IsBanned: false, IsDeactivated: false, 
		SecurityQuestion: "What is the name of your pet?", SecurityAnswer: "Nigawk", IsAdmin: false, CreatedAt: time.Now(), UpdatedAt: time.Now(),
		BannerURL: "https://ribocpadbbpontclcays.supabase.co/storage/v1/object/public/banner//Apaajabisalah_1746173595.png",
		Bio: "Owh Yeah",},
		{ID: "User2", Username: "Dricz", Name: "User 2", Email: "aldrictan105@gmail.com", 
		Password: string(hashedDefaultPassword), Gender: "female", 
		ProfilePictureURL: "https://ribocpadbbpontclcays.supabase.co/storage/v1/object/public/banner//Dricz_1746111839.jpeg", IsPrivate: false, IsPremium: false, IsVerified: false, IsBanned: false, IsDeactivated: false, 
		SecurityQuestion: "What is the name of your pet?", SecurityAnswer: "Nigawk", IsAdmin: false, CreatedAt: time.Now(), UpdatedAt: time.Now(),
		BannerURL: "https://ribocpadbbpontclcays.supabase.co/storage/v1/object/public/banner//Dricz_1746111839.jpeg",
		Bio: "Owh Yeah",},
		{ID: "User3", Username: "Admin", Name: "Admin", Email: "admin@gmail.com", 
		Password: string(adminPass), Gender: "female", 
		ProfilePictureURL: "https://ribocpadbbpontclcays.supabase.co/storage/v1/object/public/profile-pictures//apaajabisalah_1746090544.png", IsPrivate: false, IsPremium: true, IsVerified: true, IsBanned: false, IsDeactivated: false, 
		SecurityQuestion: "What is the name of your pet?", SecurityAnswer: "Nigawk", IsAdmin: true, CreatedAt: time.Now(), UpdatedAt: time.Now(),
		BannerURL: "https://ribocpadbbpontclcays.supabase.co/storage/v1/object/public/profile-pictures//apaajabisalah_1746090544.png",
		Bio: "Owh Yeah",},
	}

	for _, element := range users {
		db.Create(&element)
	}

}