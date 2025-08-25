package database

import (
	"fmt"
	"time"

	"gitHub.com/Aldriczz/AY.com-backend/common/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func Seed(db *gorm.DB) error {
	fmt.Println("Starting database seeding...")

	var categoryCount int64
	if err := db.Model(&models.Category{}).Count(&categoryCount).Error; err != nil {
		return fmt.Errorf("failed to check category count: %w", err)
	}

	if categoryCount == 0 {
		fmt.Println("Seeding categories...")
		categories := []models.Category{
			{
				CategoryID: uuid.New().String(),
				Name:       "Technology",
				CreatedAt:  time.Now(),
				UpdatedAt:  time.Now(),
			},
			{
				CategoryID: uuid.New().String(),
				Name:       "Science",
				CreatedAt:  time.Now(),
				UpdatedAt:  time.Now(),
			},
			{
				CategoryID: uuid.New().String(),
				Name:       "Health",
				CreatedAt:  time.Now(),
				UpdatedAt:  time.Now(),
			},
			{
				CategoryID: uuid.New().String(),
				Name:       "Business",
				CreatedAt:  time.Now(),
				UpdatedAt:  time.Now(),
			},
			{
				CategoryID: uuid.New().String(),
				Name:       "Entertainment",
				CreatedAt:  time.Now(),
				UpdatedAt:  time.Now(),
			},
			{
				CategoryID: uuid.New().String(),
				Name:       "Sports",
				CreatedAt:  time.Now(),
				UpdatedAt:  time.Now(),
			},
			{
				CategoryID: uuid.New().String(),
				Name:       "Politics",
				CreatedAt:  time.Now(),
				UpdatedAt:  time.Now(),
			},
		}

		if result := db.Create(&categories); result.Error != nil {
			return fmt.Errorf("failed to seed categories: %w", result.Error)
		}
		fmt.Printf("Successfully seeded %d categories\n", len(categories))
	} else {
		fmt.Println("Categories table already has data, skipping seeding")
	}

	var threadCount int64
	if err := db.Model(&models.Thread{}).Count(&threadCount).Error; err != nil {
		return fmt.Errorf("failed to check thread count: %w", err)
	}

	if threadCount == 0 {
		fmt.Println("Seeding sample threads with categories...")
		
		var categories []models.Category
		if err := db.Find(&categories).Error; err != nil {
			return fmt.Errorf("failed to fetch categories for thread seeding: %w", err)
		}

		if len(categories) == 0 {
			fmt.Println("No categories found, skipping thread seeding")
			return nil
		}

		parentThreadID := uuid.New().String()
		parentThread := models.Thread{
			ThreadID:        parentThreadID,
			UserID:          "User1",
			Content:         "This is a parent thread with multiple categories",
			ReplyPermission: "everyone",
			CreatedAt:       time.Now(),
			UpdatedAt:       time.Now(),
			IsAdvertisement: false,
			RepliesCount: 1,
		}

		if err := db.Create(&parentThread).Error; err != nil {
			return fmt.Errorf("failed to create parent thread: %w", err)
		}

		threadCategories := []models.ThreadCategory{
			{
				ID:         uuid.New().String(),
				ThreadID:   parentThreadID,
				CategoryID: categories[0].CategoryID,
				CreatedAt:  time.Now(),
			},
			{
				ID:         uuid.New().String(),
				ThreadID:   parentThreadID,
				CategoryID: categories[1].CategoryID,
				CreatedAt:  time.Now(),
			},
		}

		if err := db.Create(&threadCategories).Error; err != nil {
			return fmt.Errorf("failed to add categories to parent thread: %w", err)
		}

		childThreadID := uuid.New().String()
		childThread := models.Thread{
			ThreadID:       childThreadID,
			UserID:         "User2",
			Content:        "This is a reply to the parent thread with one category",
			ParentThreadID: &parentThreadID,
			ReplyPermission: "everyone",
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
			IsAdvertisement: false,
			RepliesCount:   0,
		}

		if err := db.Create(&childThread).Error; err != nil {
			return fmt.Errorf("failed to create child thread: %w", err)
		}

		childThreadCategory := models.ThreadCategory{
			ID:         uuid.New().String(),
			ThreadID:   childThreadID,
			CategoryID: categories[0].CategoryID,
			CreatedAt:  time.Now(),
		}

		if err := db.Create(&childThreadCategory).Error; err != nil {
			return fmt.Errorf("failed to add category to child thread: %w", err)
		}

		anotherThreadID := uuid.New().String()
		anotherThread := models.Thread{
			ThreadID:        anotherThreadID,
			UserID:          "User3",
			Content:         "This is another thread with different categories",
			ReplyPermission: "everyone",
			CreatedAt:       time.Now(),
			UpdatedAt:       time.Now(),
			IsAdvertisement: true,
		}

		if err := db.Create(&anotherThread).Error; err != nil {
			return fmt.Errorf("failed to create second thread: %w", err)
		}

		anotherThreadCategories := []models.ThreadCategory{
			{
				ID:         uuid.New().String(),
				ThreadID:   anotherThreadID,
				CategoryID: categories[2].CategoryID,
				CreatedAt:  time.Now(),
			},
			{
				ID:         uuid.New().String(),
				ThreadID:   anotherThreadID,
				CategoryID: categories[3].CategoryID,
				CreatedAt:  time.Now(),
			},
		}

		if err := db.Create(&anotherThreadCategories).Error; err != nil {
			return fmt.Errorf("failed to add categories to second thread: %w", err)
		}

		fmt.Println("Successfully seeded sample threads with multiple categories")
	} else {
		fmt.Println("Threads table already has data, skipping thread seeding")
	}

	fmt.Println("Database seeding completed successfully")
	return nil
}