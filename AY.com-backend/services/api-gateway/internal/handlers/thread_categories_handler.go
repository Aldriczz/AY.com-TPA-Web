package handlers

import (
	"net/http"

	pb_thread "gitHub.com/Aldriczz/AY.com-backend/common/proto/thread"
	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"github.com/gin-gonic/gin"
)

type ThreadCategoryHandler struct {
	client pb_thread.ThreadServiceClient
	logger utils.Logger
}

func NewThreadCategoryHandler(client pb_thread.ThreadServiceClient, logger utils.Logger) *ThreadCategoryHandler {
	return &ThreadCategoryHandler{
		client: client,
		logger: logger,
	}
}

// @Summary Create a thread category
// @Description Create a new category for classifying threads
// @Tags categories
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body pb_thread.CreateCategoryRequest true "Category details"
// @Success 201 {object} utils.ResponseFormat{data=pb_thread.Category}
// @Failure 400 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /categories [post]
func (h *ThreadCategoryHandler) CreateCategory(c *gin.Context) {
	var req pb_thread.CreateCategoryRequest
	
	h.logger.Info("CreateCategory request received in api-gateway")
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Invalid request: " + err.Error(),
			Data:    nil,
		})
		return
	}

	if req.Name == "" {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Category name is required",
			Data:    nil,
		})
		return
	}

	category, err := h.client.CreateCategory(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: "Failed to create category: " + err.Error(),
			Data:    nil,
		})
		return
	}

	h.logger.Info("Category created successfully in api-gateway")
	c.JSON(http.StatusCreated, utils.ResponseFormat{
		Success: true,
		Message: "Category created successfully",
		Data:    category,
	})
}

// @Summary Update a thread category
// @Description Update an existing thread category by ID
// @Tags categories
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Category ID" 
// @Param request body pb_thread.UpdateCategoryRequest true "Updated category details"
// @Success 200 {object} utils.ResponseFormat{data=pb_thread.Category}
// @Failure 400 {object} utils.ResponseFormat
// @Failure 404 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /categories/{id} [put]
func (h *ThreadCategoryHandler) UpdateCategory(c *gin.Context) {
	categoryID := c.Param("id")
	
	h.logger.Info("UpdateCategory request received in api-gateway")
	if categoryID == "" {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Category ID is required",
			Data:    nil,
		})
		return
	}

	var req pb_thread.UpdateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Invalid request body",
			Data:    nil,
		})
		return
	}

	req.CategoryId = categoryID

	if req.Name == "" {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Category name is required",
			Data:    nil,
		})
		return
	}

	category, err := h.client.UpdateCategory(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: "Failed to update category: " + err.Error(),
			Data:    nil,
		})
		return
	}

	h.logger.Info("Category updated successfully in api-gateway")
	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Category updated successfully",
		Data:    category,
	})
}

// @Summary Delete a thread category
// @Description Delete an existing thread category by ID
// @Tags categories
// @Security BearerAuth
// @Produce json
// @Param id path string true "Category ID"
// @Success 200 {object} utils.ResponseFormat
// @Failure 400 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /categories/{id} [delete]
func (h *ThreadCategoryHandler) DeleteCategory(c *gin.Context) {
	categoryID := c.Param("id")
	
	h.logger.Info("DeleteCategory request received in api-gateway")
	if categoryID == "" {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Category ID is required",
			Data:    nil,
		})
		return
	}

	_, err := h.client.DeleteCategory(c.Request.Context(), &pb_thread.DeleteCategoryRequest{
		CategoryId: categoryID,
	})
	
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: "Failed to delete category: " + err.Error(),
			Data:    nil,
		})
		return
	}
	
	h.logger.Info("DeleteCategory successfully in api-gateway")
	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Category deleted successfully",
		Data:    nil,
	})
}

// @Summary Get all thread categories
// @Description Get a list of all available thread categories
// @Tags categories
// @Security BearerAuth
// @Produce json
// @Success 200 {object} utils.ResponseFormat{data=[]pb_thread.Category}
// @Failure 500 {object} utils.ResponseFormat
// @Router /categories [get]
func (h *ThreadCategoryHandler) GetAllCategories(c *gin.Context) {
	h.logger.Info("GetAllCategories request received in api-gateway")
	response, err := h.client.GetAllCategories(c.Request.Context(), &pb_thread.GetAllCategoriesRequest{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: "Failed to get categories: " + err.Error(),
			Data:    nil,
		})
		return
	}

	h.logger.Info("GetAllCategories successfully in api-gateway")
	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Categories retrieved successfully",
		Data:    response.Categories,
	})
}