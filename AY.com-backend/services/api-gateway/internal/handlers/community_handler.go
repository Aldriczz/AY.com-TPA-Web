package handlers

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"gitHub.com/Aldriczz/AY.com-backend/common/models"
	pb_community "gitHub.com/Aldriczz/AY.com-backend/common/proto/community"
	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type CommunityHandler struct {
	client pb_community.CommunityServiceClient
	logger utils.Logger
}

func NewCommunityServiceClient(addr string) (pb_community.CommunityServiceClient, func()) {
	conn, err := grpc.Dial(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic(err)
	}

	return pb_community.NewCommunityServiceClient(conn), func() {
		conn.Close()
	}
}

func NewCommunityHandler(client pb_community.CommunityServiceClient, logger utils.Logger) *CommunityHandler {
	return &CommunityHandler{client, logger}
}

func (h *CommunityHandler) GetUserIdFromContext(c *gin.Context) string {
	userId, exists := c.Get("userId")
	if !exists {
		return ""
	}
	return userId.(string)
}

// @Summary Create a new community
// @Description Create a new community with the current user as the owner
// @Tags community
// @Security BearerAuth
// @Accept multipart/form-data
// @Produce json
// @Param name formData string true "Community name"
// @Param description formData string true "Community description"
// @Param categoryID formData string true "Category ID"
// @Param ruleDescription formData string true "Community rules"
// @Param communityLogo formData file true "Community logo image"
// @Param communityBanner formData file true "Community banner image"
// @Success 201 {object} utils.ResponseFormat{data=pb_community.Community}
// @Failure 400 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /community [post]
func (h *CommunityHandler) CreateCommunity(c *gin.Context) {
	userId := h.GetUserIdFromContext(c)

	h.logger.Debug("Creating community", zap.String("userId", userId))
	var req models.CreateCommunityRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	logoPict, err := c.FormFile("communityLogo")
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Failed to read file: " + err.Error(),
			Data:    nil,
		})
		return
	}
	bannerPict, err := c.FormFile("communityBanner")
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Failed to read file: " + err.Error(),
			Data:    nil,
		})
		return
	}
	logoBuffer, err := utils.PictureFormToBytes(logoPict)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Failed to read file: " + err.Error(),
			Data:    nil,
		})
	}

	bannerBuffer, err := utils.PictureFormToBytes(bannerPict)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Failed to read file: " + err.Error(),
			Data:    nil,
		})
	}

	reqProto := pb_community.CreateCommunityRequest{
		Name:           req.Name,
		Description:    req.Description,
		CategoryId:     req.CategoryID,
		UserId:         userId,
		RuleDescription: req.RuleDescription,
		CreatorId:      userId,
		LogoPicture:    logoBuffer.Bytes(),
		BannerPicture:  bannerBuffer.Bytes(),
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.CreateCommunity(ctx, &reqProto)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	h.logger.Info("Community created successfully")
	c.JSON(http.StatusCreated, utils.ResponseFormat{
		Success: true,
		Message: "Community created successfully",
		Data:    resp,
	})
}

// @Summary Get community details
// @Description Get detailed information about a specific community
// @Tags community
// @Security BearerAuth
// @Produce json
// @Param id path string true "Community ID"
// @Success 200 {object} utils.ResponseFormat{data=pb_community.Community}
// @Failure 400 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /community/{id} [get]
func (h *CommunityHandler) GetCommunity(c *gin.Context) {
	communityId := c.Param("id")
	userId := h.GetUserIdFromContext(c)
	if communityId == "" {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Community ID is required",
			Data:    nil,
		})
		return
	}

	req := pb_community.GetCommunityRequest{
		CommunityId: communityId,
		UserId:      userId,
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.GetCommunity(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Community retrieved successfully",
		Data:    resp,
	})
}

// @Summary Update category
// @Description Update category details
// @Tags community
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Category ID"
// @Param request body pb_community.UpdateCategoryRequest true "Category update data"
// @Success 200 {object} utils.ResponseFormat{data=pb_community.CategoryResponse}
// @Failure 400 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /community/category/{id} [put]
func (h *CommunityHandler) UpdateCategory(c *gin.Context) {
	categoryId := c.Param("id")
	if categoryId == "" {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Category ID is required",
			Data:    nil,
		})
		return
	}

	var req pb_community.UpdateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	req.CategoryId = categoryId

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.UpdateCategory(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Category updated successfully",
		Data:    resp,
	})
}

// @Summary Delete category
// @Description Delete a category
// @Tags community
// @Security BearerAuth
// @Produce json
// @Param id path string true "Category ID"
// @Success 200 {object} utils.ResponseFormat
// @Failure 400 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /community/category/{id} [delete]
func (h *CommunityHandler) DeleteCategory(c *gin.Context) {
	categoryId := c.Param("id")
	if categoryId == "" {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Category ID is required",
			Data:    nil,
		})
		return
	}

	req := pb_community.DeleteCategoryRequest{
		CategoryId: categoryId,
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.DeleteCategory(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: resp.Message,
		Data:    nil,
	})
}

// @Summary Create category
// @Description Create a new community category
// @Tags community
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body pb_community.CreateCategoryRequest true "Category creation data"
// @Success 201 {object} utils.ResponseFormat{data=pb_community.CategoryResponse}
// @Failure 400 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /community/category [post]
func (h *CommunityHandler) CreateCategory(c *gin.Context) {
	var req pb_community.CreateCategoryRequest

	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Invalid request body: " + err.Error(),
			Data:    nil,
		})
		return
	}

	if req.CategoryName == "" {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Category name is required",
			Data:    nil,
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.CreateCategory(ctx, &req)
	h.logger.Debug("Create category", zap.String("categoryName", req.CategoryName))
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: "Failed to create category: " + err.Error(),
			Data:    nil,
		})
		return
	}
	c.JSON(http.StatusCreated, utils.ResponseFormat{
		Success: true,
		Message: "Category created successfully",
		Data:    resp,
	})
}

// @Summary Get all communities
// @Description Get a paginated list of all communities
// @Tags community
// @Security BearerAuth
// @Produce json
// @Param page query int false "Page number (default: 1)"
// @Param limit query int false "Page size (default: 10)"
// @Param category_id query string false "Filter by category ID"
// @Param q query string false "Search query"
// @Success 200 {object} utils.ResponseFormat{data=pb_community.GetAllCommunitiesResponse}
// @Failure 500 {object} utils.ResponseFormat
// @Router /community [get]
func (h *CommunityHandler) GetAllCommunities(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	category := c.Query("category_id")
	searchQuery := c.Query("q")
	userId := h.GetUserIdFromContext(c)

	req := pb_community.GetAllCommunitiesRequest{
		Page:        int32(page),
		Limit:       int32(limit),
		CategoryId:  category,
		SearchQuery: searchQuery,
		UserId:      userId,
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.GetAllCommunities(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Communities retrieved successfully",
		Data:    resp,
	})
}

// @Summary Get all pending communities
// @Description Get a list of all pending communities
// @Tags community
// @Security BearerAuth
// @Produce json
// @Success 200 {object} utils.ResponseFormat{data=pb_community.GetAllCommunitiesResponse}
// @Failure 500 {object} utils.ResponseFormat
// @Router /community/pending [get]
func (h *CommunityHandler) GetAllPendingCommunities(c *gin.Context) {
	userId := h.GetUserIdFromContext(c)

	req := pb_community.GetAllCommunitiesRequest{
		UserId: userId,
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.GetAllPendingCommunities(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Pending Communities retrieved successfully",
		Data:    resp,
	})
}

// @Summary Leave community
// @Description Leave a community the user is currently a member of
// @Tags community
// @Security BearerAuth
// @Produce json
// @Param id path string true "Community ID"
// @Success 200 {object} utils.ResponseFormat
// @Failure 400 {object} utils.ResponseFormat
// @Failure 401 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /community/{id}/leave [post]
func (h *CommunityHandler) LeaveCommunity(c *gin.Context) {
	communityId := c.Param("id")
	if communityId == "" {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Community ID is required",
			Data:    nil,
		})
		return
	}

	userId := h.GetUserIdFromContext(c)
	if userId == "" {
		c.JSON(http.StatusUnauthorized, utils.ResponseFormat{
			Success: false,
			Message: "User is not authenticated",
			Data:    nil,
		})
		return
	}

	req := pb_community.LeaveCommunityRequest{
		CommunityId: communityId,
		UserId:      userId,
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.LeaveCommunity(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: resp.Message,
		Data:    nil,
	})
}

// @Summary Get community member by ID
// @Description Get details of a specific member in a community
// @Tags community
// @Security BearerAuth
// @Produce json
// @Param id path string true "Community ID"
// @Param member_id query string true "Member user ID"
// @Success 200 {object} utils.ResponseFormat{data=pb_community.CommunityMember}
// @Failure 400 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /community/{id}/member [get]
func (h *CommunityHandler) GetCommunityMemberById(c *gin.Context) {
	communityId := c.Param("id")
	memberId := c.Query("member_id")

	if communityId == "" {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Community ID is required",
			Data:    nil,
		})
		return
	}

	req := pb_community.GetCommunityMembersRequest{
		CommunityId: communityId,
		MemberId:    memberId,
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.GetCommunityMemberById(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Community member retrieved successfully",
		Data:    resp,
	})
}

// @Summary Get all community members
// @Description Get all members of a specific community
// @Tags community
// @Security BearerAuth
// @Produce json
// @Param id path string true "Community ID"
// @Success 200 {object} utils.ResponseFormat{data=pb_community.GetAllCommunityMembersResponse}
// @Failure 400 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /community/{id}/members [get]
func (h *CommunityHandler) GetAllCommunityMembers(c *gin.Context) {
	communityId := c.Param("id")
	if communityId == "" {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Community ID is required",
			Data:    nil,
		})
		return
	}

	req := pb_community.GetAllCommunityMembersRequest{
		CommunityId: communityId,
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.GetAllCommunityMembers(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Community members retrieved successfully",
		Data:    resp,
	})
}

// @Summary Update member role
// @Description Update a community member's role
// @Tags community
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Community ID"
// @Param request body pb_community.UpdateMemberRoleRequest true "Role update data"
// @Success 200 {object} utils.ResponseFormat{data=pb_community.CommunityMember}
// @Failure 400 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /community/{id}/members/byRole [post]
func (h *CommunityHandler) UpdateMemberRole(c *gin.Context) {
	var req pb_community.UpdateMemberRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.UpdateMemberRole(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Member role updated successfully",
		Data:    resp,
	})
}

// @Summary Request to join community
// @Description Create a request to join a community
// @Tags community
// @Security BearerAuth
// @Produce json
// @Param id path string true "Community ID"
// @Success 201 {object} utils.ResponseFormat{data=pb_community.JoinRequest}
// @Failure 400 {object} utils.ResponseFormat
// @Failure 401 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /community/{id}/join [post]
func (h *CommunityHandler) CreateJoinRequest(c *gin.Context) {
	communityId := c.Param("id")
	if communityId == "" {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Community ID is required",
			Data:    nil,
		})
		return
	}

	userId := h.GetUserIdFromContext(c)
	if userId == "" {
		c.JSON(http.StatusUnauthorized, utils.ResponseFormat{
			Success: false,
			Message: "User is not authenticated",
			Data:    nil,
		})
		return
	}

	req := pb_community.CreateJoinRequestRequest{
		CommunityId: communityId,
		UserId:      userId,
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.CreateJoinRequest(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusCreated, utils.ResponseFormat{
		Success: true,
		Message: "Join request created successfully",
		Data:    resp,
	})
}

// @Summary Approve join request
// @Description Approve a pending join request for a community
// @Tags community
// @Security BearerAuth
// @Produce json
// @Param request_id path string true "Join request ID"
// @Success 200 {object} utils.ResponseFormat{data=pb_community.JoinRequest}
// @Failure 400 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /community/requests/{request_id}/approve [post]
func (h *CommunityHandler) ApproveJoinRequest(c *gin.Context) {
	requestId := c.Param("request_id")
	if requestId == "" {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Request ID is required",
			Data:    nil,
		})
		return
	}

	req := pb_community.ApproveJoinRequestRequest{
		RequestId:   requestId,
		RequesterId: h.GetUserIdFromContext(c),
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.ApproveJoinRequest(ctx, &req)
	if err != nil {
		c.JSON(httpStatus(err), utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Join request approved successfully",
		Data:    resp,
	})
}

// @Summary Reject join request
// @Description Reject a pending join request for a community
// @Tags community
// @Security BearerAuth
// @Produce json
// @Param request_id path string true "Join request ID"
// @Success 200 {object} utils.ResponseFormat{data=pb_community.JoinRequest}
// @Failure 400 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /community/requests/{request_id}/reject [post]
func (h *CommunityHandler) RejectJoinRequest(c *gin.Context) {
	requestId := c.Param("request_id")
	if requestId == "" {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Request ID is required",
			Data:    nil,
		})
		return
	}

	req := pb_community.RejectJoinRequestRequest{
		RequestId:   requestId,
		RequesterId: h.GetUserIdFromContext(c),
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.RejectJoinRequest(ctx, &req)
	if err != nil {
		c.JSON(httpStatus(err), utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Join request rejected successfully",
		Data:    resp,
	})
}

// @Summary Approve community request
// @Description Approve a pending community request
// @Tags community
// @Security BearerAuth
// @Produce json
// @Param community_id path string true "Community request ID"
// @Success 200 {object} utils.ResponseFormat{data=pb_community.BasicResponse}
// @Failure 400 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /community/communityRequests/{community_id}/approve [post]
func (h *CommunityHandler) ApproveCommunityRequest(c *gin.Context) {
	communityId := c.Param("community_id")
	if communityId == "" {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Request ID is required",
			Data:    nil,
		})
		return
	}

	req := pb_community.ApproveCommunityRequestRequest{
		CommunityId: communityId,
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.ApproveCommunityRequest(ctx, &req)
	if err != nil {
		c.JSON(httpStatus(err), utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Community request approved successfully",
		Data:    resp,
	})
}

// @Summary Reject community request
// @Description Reject a pending community request
// @Tags community
// @Security BearerAuth
// @Produce json
// @Param community_id path string true "Community request ID"
// @Success 200 {object} utils.ResponseFormat{data=pb_community.BasicResponse}
// @Failure 400 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /community/communityRequests/{community_id}/reject [post]
func (h *CommunityHandler) RejectCommunityRequest(c *gin.Context) {
	communityId := c.Param("community_id")
	if communityId == "" {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Community ID is required",
			Data:    nil,
		})
		return
	}

	req := pb_community.RejectCommunityRequestRequest{
		CommunityId: communityId,
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.RejectCommunityRequest(ctx, &req)
	if err != nil {
		c.JSON(httpStatus(err), utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Community request rejected successfully",
		Data:    resp,
	})
}

// @Summary Get all join requests
// @Description Get all join requests for a community with optional filtering
// @Tags community
// @Security BearerAuth
// @Produce json
// @Param id path string true "Community ID"
// @Param status query string false "Filter by status (pending, approved, rejected)"
// @Param page query int false "Page number (default: 1)"
// @Param limit query int false "Page size (default: 10)"
// @Success 200 {object} utils.ResponseFormat{data=pb_community.GetAllJoinRequestsResponse}
// @Failure 400 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /community/{id}/requests [get]
func (h *CommunityHandler) GetAllJoinRequests(c *gin.Context) {
	communityId := c.Param("id")
	if communityId == "" {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Community ID is required",
			Data:    nil,
		})
		return
	}

	status := c.DefaultQuery("status", "")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	req := pb_community.GetAllJoinRequestsRequest{
		CommunityId: communityId,
		Status:      status,
		Page:        int32(page),
		Limit:       int32(limit),
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.GetAllJoinRequests(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Join requests retrieved successfully",
		Data:    resp,
	})
}

// @Summary Get user's joined communities
// @Description Get all communities the current user is a member of
// @Tags community
// @Security BearerAuth
// @Produce json
// @Param page query int false "Page number (default: 1)"
// @Param limit query int false "Page size (default: 10)"
// @Param category_id query string false "Filter by category ID"
// @Param q query string false "Search query"
// @Success 200 {object} utils.ResponseFormat{data=pb_community.GetAllCommunitiesResponse}
// @Failure 401 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /community/joined [get]
func (h *CommunityHandler) GetUserJoinedCommunities(c *gin.Context) {
	userId := h.GetUserIdFromContext(c)
	if userId == "" {
		c.JSON(http.StatusUnauthorized, utils.ResponseFormat{
			Success: false,
			Message: "User is not authenticated",
			Data:    nil,
		})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	category := c.Query("category_id")
	searchQuery := c.Query("q")

	req := pb_community.GetUserJoinedCommunitiesRequest{
		UserId:      userId,
		Page:        int32(page),
		Limit:       int32(limit),
		CategoryId:  category,
		SearchQuery: searchQuery,
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.GetUserJoinedCommunities(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "User joined communities retrieved successfully",
		Data:    resp,
	})
}

// @Summary Get user's pending join requests
// @Description Get all communities where the user has a pending join request
// @Tags community
// @Security BearerAuth
// @Produce json
// @Param page query int false "Page number (default: 1)"
// @Param limit query int false "Page size (default: 10)"
// @Param category_id query string false "Filter by category ID"
// @Param q query string false "Search query"
// @Success 200 {object} utils.ResponseFormat{data=pb_community.GetAllCommunitiesResponse}
// @Failure 401 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /community/pending [get]
func (h *CommunityHandler) GetUserPendingRequests(c *gin.Context) {
	userId := h.GetUserIdFromContext(c)
	if userId == "" {
		c.JSON(http.StatusUnauthorized, utils.ResponseFormat{
			Success: false,
			Message: "User is not authenticated",
			Data:    nil,
		})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	category := c.Query("category_id")
	searchQuery := c.Query("q")

	req := pb_community.GetUserPendingRequestsRequest{
		UserId:      userId,
		Page:        int32(page),
		Limit:       int32(limit),
		CategoryId:  category,
		SearchQuery: searchQuery,
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.GetUserPendingRequests(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "User pending requests retrieved successfully",
		Data:    resp,
	})
}

// @Summary Get community member count
// @Description Get the total number of members in a community
// @Tags community
// @Security BearerAuth
// @Produce json
// @Param id path string true "Community ID"
// @Success 200 {object} utils.ResponseFormat{data=pb_community.GetCommunityMemberCountResponse}
// @Failure 400 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /community/{id}/members/count [get]
func (h *CommunityHandler) GetCommunityMemberCount(c *gin.Context) {
	communityId := c.Param("id")
	if communityId == "" {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Community ID is required",
			Data:    nil,
		})
		return
	}

	req := pb_community.GetCommunityMemberCountRequest{
		CommunityId: communityId,
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.GetCommunityMemberCount(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Community member count retrieved successfully",
		Data:    resp,
	})
}

// @Summary Get community members by role
// @Description Get community members filtered by their role
// @Tags community
// @Security BearerAuth
// @Produce json
// @Param id path string true "Community ID"
// @Param role query string true "Role (owner, moderator, member)"
// @Param page query int false "Page number (default: 1)"
// @Param limit query int false "Page size (default: 10)"
// @Param q query string false "Search query"
// @Success 200 {object} utils.ResponseFormat{data=pb_community.GetCommunityMembersByRoleResponse}
// @Failure 400 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /community/{id}/members/byRole [get]
func (h *CommunityHandler) GetCommunityMembersByRole(c *gin.Context) {
	communityId := c.Param("id")
	if communityId == "" {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Community ID is required",
			Data:    nil,
		})
		return
	}

	role := c.Query("role")
	if role == "" {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Role is required",
			Data:    nil,
		})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	searchQuery := c.Query("q")

	req := pb_community.GetCommunityMembersByRoleRequest{
		CommunityId: communityId,
		Role:        role,
		Page:        int32(page),
		Limit:       int32(limit),
		SearchQuery: searchQuery,
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.GetCommunityMembersByRole(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Community members by role retrieved successfully",
		Data:    resp,
	})
}

// @Summary Check membership status
// @Description Check if the current user is a member of a community and their status
// @Tags community
// @Security BearerAuth
// @Produce json
// @Param id path string true "Community ID"
// @Success 200 {object} utils.ResponseFormat{data=pb_community.CheckMembershipStatusResponse}
// @Failure 400 {object} utils.ResponseFormat
// @Failure 401 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /community/{id}/membership [get]
func (h *CommunityHandler) CheckMembershipStatus(c *gin.Context) {
	communityId := c.Param("id")
	if communityId == "" {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Community ID is required",
			Data:    nil,
		})
		return
	}

	userId := h.GetUserIdFromContext(c)
	if userId == "" {
		c.JSON(http.StatusUnauthorized, utils.ResponseFormat{
			Success: false,
			Message: "User is not authenticated",
			Data:    nil,
		})
		return
	}

	req := pb_community.CheckMembershipStatusRequest{
		CommunityId: communityId,
		UserId:      userId,
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.CheckMembershipStatus(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Membership status checked successfully",
		Data:    resp,
	})
}

// @Summary Get all community categories
// @Description Get all available categories for communities
// @Tags community
// @Security BearerAuth
// @Produce json
// @Success 200 {object} utils.ResponseFormat{data=pb_community.GetAllCategoriesResponse}
// @Failure 500 {object} utils.ResponseFormat
// @Router /community/categories [get]
func (h *CommunityHandler) GetAllCategories(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.GetAllCategories(ctx, &pb_community.GetAllCategoriesRequest{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Categories retrieved successfully",
		Data:    resp,
	})
}

// @Summary Get top community members
// @Description Get the most active or important members of a community
// @Tags community
// @Security BearerAuth
// @Produce json
// @Param id path string true "Community ID"
// @Success 200 {object} utils.ResponseFormat{data=pb_community.GetAllCommunityMembersResponse}
// @Failure 400 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /community/{id}/top-members [get]
func (h *CommunityHandler) GetTopCommunityMembers(c *gin.Context) {
	communityId := c.Param("id")
	if communityId == "" {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Community ID is required",
			Data:    nil,
		})
		return
	}

	req := pb_community.GetAllCommunityMembersRequest{
		CommunityId: communityId,
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.GetTopCommunityMembers(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Top community members retrieved successfully",
		Data:    resp,
	})
}

// @Summary Promote user to moderator
// @Description Promote a regular community member to moderator role
// @Tags community
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Community ID"
// @Param request body object true "Promotion request" SchemaExample({"user_id":"string"})
// @Success 200 {object} utils.ResponseFormat{data=pb_community.CommunityMember}
// @Failure 400 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /community/{id}/members/promote [post]
func (h *CommunityHandler) PromoteToModerator(c *gin.Context) {
	communityId := c.Param("id")
	if communityId == "" {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Community ID is required",
			Data:    nil,
		})
		return
	}

	var reqBody struct {
		UserId string `json:"user_id"`
	}

	if err := c.ShouldBindJSON(&reqBody); err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Invalid request body: " + err.Error(),
			Data:    nil,
		})
		return
	}

	if reqBody.UserId == "" {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "User ID is required",
			Data:    nil,
		})
		return
	}

	req := pb_community.PromoteToModeratorRequest{
		CommunityId: communityId,
		UserId:      reqBody.UserId,
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.PromoteToModerator(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "User promoted to moderator successfully",
		Data:    resp,
	})
}

// @Summary Demote moderator to regular member
// @Description Demote a community moderator back to regular member role
// @Tags community
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Community ID"
// @Param request body object true "Demotion request" SchemaExample({"user_id":"string"})
// @Success 200 {object} utils.ResponseFormat{data=pb_community.CommunityMember}
// @Failure 400 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /community/{id}/moderators/demote [post]
func (h *CommunityHandler) DemoteFromModerator(c *gin.Context) {
	communityId := c.Param("id")
	if communityId == "" {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Community ID is required",
			Data:    nil,
		})
		return
	}

	var reqBody struct {
		UserId string `json:"user_id"`
	}

	if err := c.ShouldBindJSON(&reqBody); err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Invalid request body: " + err.Error(),
			Data:    nil,
		})
		return
	}

	if reqBody.UserId == "" {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "User ID is required",
			Data:    nil,
		})
		return
	}

	req := pb_community.DemoteFromModeratorRequest{
		CommunityId: communityId,
		UserId:      reqBody.UserId,
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.DemoteFromModerator(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "User demoted from moderator successfully",
		Data:    resp,
	})
}