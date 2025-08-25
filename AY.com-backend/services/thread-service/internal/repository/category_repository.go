package repository

import (
	"context"
	"fmt"
	"time"

	"gitHub.com/Aldriczz/AY.com-backend/common/models"
	pb_thread "gitHub.com/Aldriczz/AY.com-backend/common/proto/thread"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
	"gorm.io/gorm"
)

type CategoryRepository struct {
	DB *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) *CategoryRepository {
	return &CategoryRepository{
		DB: db,
	}
}

func (r *CategoryRepository) CreateCategory(ctx context.Context, req *pb_thread.CreateCategoryRequest) (*pb_thread.Category, error) {
	category := models.Category{
		CategoryID: uuid.New().String(),
		Name:       req.Name,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if err := r.DB.WithContext(ctx).Create(&category).Error; err != nil {
		return nil, fmt.Errorf("failed to create category: %w", err)
	}

	return &pb_thread.Category{
		CategoryId: category.CategoryID,
		Name:       category.Name,
		CreatedAt:  timestamppb.New(category.CreatedAt),
		UpdatedAt:  timestamppb.New(category.UpdatedAt),
	}, nil
}

func (r *CategoryRepository) UpdateCategory(ctx context.Context, categoryID string, name string) (*pb_thread.Category, error) {
	var category models.Category
	if err := r.DB.WithContext(ctx).Where("category_id = ?", categoryID).First(&category).Error; err != nil {
		return nil, fmt.Errorf("failed to find category: %w", err)
	}

	if category.Name != name {
		category.Name = name
		category.UpdatedAt = time.Now()

		if err := r.DB.WithContext(ctx).Save(&category).Error; err != nil {
			return nil, fmt.Errorf("failed to update category: %w", err)
		}
	}

	return &pb_thread.Category{
		CategoryId: category.CategoryID,
		Name:       category.Name,
		CreatedAt:  timestamppb.New(category.CreatedAt),
		UpdatedAt:  timestamppb.New(category.UpdatedAt),
	}, nil
}

func (r *CategoryRepository) DeleteCategory(ctx context.Context, categoryID string) error {
	var category models.Category
	if err := r.DB.WithContext(ctx).Where("category_id = ?", categoryID).First(&category).Error; err != nil {
		return fmt.Errorf("failed to find category: %w", err)
	}

	if err := r.DB.WithContext(ctx).Delete(&category).Error; err != nil {
		return fmt.Errorf("failed to delete category: %w", err)
	}

	return nil
}

func (r *CategoryRepository) GetAllCategories(ctx context.Context) ([]*pb_thread.Category, error) {
	var categories []models.Category

	if err := r.DB.WithContext(ctx).Order("name ASC").Find(&categories).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch categories: %w", err)
	}

	pbCategories := make([]*pb_thread.Category, 0, len(categories))
	for _, category := range categories {
		pbCategories = append(pbCategories, &pb_thread.Category{
			CategoryId: category.CategoryID,
			Name:       category.Name,
			CreatedAt:  timestamppb.New(category.CreatedAt),
			UpdatedAt:  timestamppb.New(category.UpdatedAt),
		})
	}

	return pbCategories, nil
}


