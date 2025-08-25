package handlers

import (
	"context"

	pb_thread "gitHub.com/Aldriczz/AY.com-backend/common/proto/thread"
	"gitHub.com/Aldriczz/AY.com-backend/services/thread-service/internal/repository"
)

type CategoryHandler struct {
	CategoryRepo *repository.CategoryRepository
}

func NewCategoryHandler(categoryRepo *repository.CategoryRepository) *CategoryHandler {
	return &CategoryHandler{
		CategoryRepo: categoryRepo,
	}
}

func (h *CategoryHandler) CreateCategory(ctx context.Context, req *pb_thread.CreateCategoryRequest) (*pb_thread.Category, error) {
	return h.CategoryRepo.CreateCategory(ctx, req)
}

func (h *CategoryHandler) UpdateCategory(ctx context.Context, categoryID string, name string) (*pb_thread.Category, error) {
	return h.CategoryRepo.UpdateCategory(ctx, categoryID, name)
}

func (h *CategoryHandler) DeleteCategory(ctx context.Context, categoryID string) error {
	return h.CategoryRepo.DeleteCategory(ctx, categoryID)
}

func (h *CategoryHandler) GetAllCategories(ctx context.Context) ([]*pb_thread.Category, error) {
	return h.CategoryRepo.GetAllCategories(ctx)
}