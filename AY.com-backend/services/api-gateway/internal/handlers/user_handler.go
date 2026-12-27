package handlers

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"gitHub.com/Aldriczz/AY.com-backend/common/models"
	pb_user "gitHub.com/Aldriczz/AY.com-backend/common/proto/user"
	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// @Summary Health check endpoint
// @Description Returns a simple pong response to verify the API is running
// @Tags system
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /ping [get]
func Ping(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "pong",
		"time":    time.Now().Format(time.RFC3339),
	})
}

type UserHandler struct {
	client pb_user.UserServiceClient
	logger utils.Logger
}

func NewUserServiceClient(addr string) (pb_user.UserServiceClient, func()) {
	conn, err := grpc.Dial(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic(err)
	}

	return pb_user.NewUserServiceClient(conn), func() {
		conn.Close()
	}
}

func NewUserHandler(client pb_user.UserServiceClient, logger utils.Logger) *UserHandler {
	return &UserHandler{
		client: client, 
		logger: logger,
	}
}

// @Summary Get all users
// @Description Retrieve a list of all users
// @Tags user
// @Security BearerAuth
// @Produce json
// @Success 200 {object} utils.ResponseFormat{data=[]pb_user.User}
// @Failure 500 {object} utils.ResponseFormat
// @Router /user [get]
func (h *UserHandler) GetAllUsers(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	resp, err := h.client.GetAllUsers(ctx, &pb_user.GetAllUsersRequest{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Successfully get all users",
		Data:    resp.Users,
	})
}

// @Summary Get top three users by followers
// @Description Retrieve a list of top three users by followers
// @Tags user
// @Security BearerAuth
// @Produce json
// @Success 200 {object} utils.ResponseFormat{data=[]pb_user.User}
// @Failure 500 {object} utils.ResponseFormat
// @Router /topUsers [get]
func (h *UserHandler) GetTopThreeUsersByFollowers(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.GetTopThreeUsersByFollowers(ctx, &pb_user.GetAllUsersRequest{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Successfully get top three users by followers",
		Data:    resp.Users,
	})
}

// @Summary Get user by email
// @Description Retrieve a user by their email address
// @Tags user
// @Security BearerAuth
// @Produce json
// @Param email path string true "Email address"
// @Success 200 {object} utils.ResponseFormat{data=models.User}
// @Failure 404 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /user/email/{email} [get]
func (h *UserHandler) GetUserByEmail(c *gin.Context) {
	email := c.Param("email")
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.GetUserByEmail(ctx, &pb_user.GetUserRequest{Email: email})
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	if resp == nil {
		c.JSON(http.StatusNotFound, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	user := models.User{
		ID:                resp.UserId,
		Email:             resp.Email,
		Name:              resp.Name,
		Username:          resp.Username,
		ProfilePictureURL: resp.ProfilePictureUrl,
		BannerURL:         resp.BannerUrl,
		DateOfBirth:       resp.DateOfBirth.AsTime(),
		IsPrivate:         resp.IsPrivate,
		IsPremium:         resp.IsPremium,
		IsAdmin:           resp.IsAdmin,
		IsVerified:        resp.IsVerified,
		IsBanned:          resp.IsBanned,
		IsDeactivated:     resp.IsDeactivated,
		CreatedAt:         resp.CreatedAt.AsTime(),
		UpdatedAt:         resp.UpdatedAt.AsTime(),
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Successfully get user by email",
		Data:    user,
	})
}

func (h *UserHandler) GetUserIdFromContext(c *gin.Context) string {
	userId, isExists := c.Get("userId")

	if !isExists {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "User ID not found in context",
			Data:    nil,
		})
		return ""
	}
	return userId.(string)
}

// @Summary Get user by ID
// @Description Retrieve a user by their ID
// @Tags user
// @Security BearerAuth
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} utils.ResponseFormat{data=pb_user.User}
// @Failure 404 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /user/{id} [get]
func (h *UserHandler) GetUserById(c *gin.Context) {
	id := c.Param("id")
	requester_id := h.GetUserIdFromContext(c)
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.GetUserById(ctx, &pb_user.GetUserRequest{UserId: id, RequesterId: requester_id})
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	if resp == nil {
		c.JSON(http.StatusNotFound, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Successfully get user by id",
		Data:    resp,
	})
}

// @Summary Create a new user
// @Description Register a new user with profile details
// @Tags user
// @Accept multipart/form-data
// @Produce json
// @Param username formData string true "Username"
//@Param name formData string true "Full name"
//@Param email formData string true "Email address"
//@Param password formData string true "Password"
//@Param confirmPassword formData string true "Confirm password"
//@Param gender formData string true "Gender"
//@Param securityQuestion formData string true "Security question"
//@Param securityAnswer formData string true "Security answer"
//@Param profilePicture formData file true "Profile picture"
//@Param bannerPicture formData file true "Banner picture"
//@Success 201 {object} utils.ResponseFormat{data=pb_user.User}
//@Failure 400 {object} utils.ResponseFormat
//@Failure 500 {object} utils.ResponseFormat
//@Router /user [post]
func (h *UserHandler) CreateUser(c *gin.Context) {
	var userReq models.CreateUserRequest
	if err := c.ShouldBind(&userReq); err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}
	profilePicture, err := c.FormFile("profilePicture")
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Failed to read file: " + err.Error(),
			Data:    nil,
		})
		return
	}
	bannerPicture, err := c.FormFile("bannerPicture")
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Failed to read file: " + err.Error(),
			Data:    nil,
		})
		return
	}
	profilePictureBuffer, err := utils.PictureFormToBytes(profilePicture)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Failed to read file: " + err.Error(),
			Data:    nil,
		})
	}

	bannerBuffer, err := utils.PictureFormToBytes(bannerPicture)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Failed to read file: " + err.Error(),
			Data:    nil,
		})
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	req := pb_user.CreateUserRequest{
		Username:         userReq.Username,
		Name:             userReq.Name,
		Email:            userReq.Email,
		Password:         userReq.Password,
		ConfirmPassword:  userReq.ConfirmPassword,
		Gender:           userReq.Gender,
		SecurityQuestion: userReq.SecurityQuestion,
		SecurityAnswer:   userReq.SecurityAnswer,
		ProfilePicture:   profilePictureBuffer.Bytes(),
		Banner:           bannerBuffer.Bytes(),
		Dob:              timestamppb.New(userReq.Dob),
	}

	res, err := h.client.CreateUser(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: res.Message,
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusCreated, utils.ResponseFormat{
		Success: true,
		Message: res.Message,
	})
}

// @Summary Update user
// @Description Update an existing user's details
// @Tags user
// @Security BearerAuth
// @Accept multipart/form-data
// @Produce json
// @Param id path string true "User ID"
//@Param name formData string false "Full name"
//@Param username formData string false "Username"
//@Param email formData string false "Email"
//@Param password formData string false "Password"
//@Param gender formData string false "Gender"
//@Param dob formData string false "Date of birth (YYYY-MM-DD)"
//@Param profilePicture formData file false "Profile picture"
//@Param bannerPicture formData file false "Banner picture"
//@Success 200 {object} utils.ResponseFormat
//@Failure 400 {object} utils.ResponseFormat
//@Failure 500 {object} utils.ResponseFormat
//@Router /user/{id} [put]
func (h *UserHandler) UpdateUser(c *gin.Context) {
	id := c.Param("id")
	var userReq models.UpdateUserRequest

	if err := c.ShouldBind(&userReq); err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	req := pb_user.UpdateUserRequest{
		UserId:      id,
		Name:        &userReq.Name,
		Username:    &userReq.Username,
		Email:       &userReq.Email,
		Password:    &userReq.Password,
		Gender:      &userReq.Gender,
		DateOfBirth: timestamppb.New(userReq.Dob),
	}

	profilePicture, err := c.FormFile("profilePicture")
	if err == nil && profilePicture != nil {
		profilePictureBuffer, err := utils.PictureFormToBytes(profilePicture)
		if err != nil {
			c.JSON(http.StatusBadRequest, utils.ResponseFormat{
				Success: false,
				Message: "Failed to process profile picture: " + err.Error(),
				Data:    nil,
			})
			return
		}
		req.ProfilePicture = profilePictureBuffer.Bytes()
	}

	bannerPicture, err := c.FormFile("bannerPicture")
	if err == nil && bannerPicture != nil {
		bannerPictureBuffer, err := utils.PictureFormToBytes(bannerPicture)
		if err != nil {
			c.JSON(http.StatusBadRequest, utils.ResponseFormat{
				Success: false,
				Message: "Failed to process banner picture: " + err.Error(),
				Data:    nil,
			})
			return
		}
		req.Banner = bannerPictureBuffer.Bytes()
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.UpdateUser(ctx, &req)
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
		Message: "Successfully updated user",
		Data:    resp.UserId,
	})
}

// @Summary Get current user
// @Description Get the currently authenticated user's profile
// @Tags user
// @Security BearerAuth
// @Produce json
// @Success 200 {object} utils.ResponseFormat{data=pb_user.User}
//@Failure 401 {object} utils.ResponseFormat
//@Failure 500 {object} utils.ResponseFormat
//@Router /user/getCurrentUser [get]
func (h *UserHandler) GetCurrentUser(c *gin.Context) {
	userId, exists := c.Get("userId")
	if !exists {
		c.JSON(http.StatusUnauthorized, utils.ResponseFormat{
			Success: false,
			Message: "User is not authenticated",
			Data:    nil,
		})
		return
	}

	curUser, err := h.client.GetUserById(c.Request.Context(), &pb_user.GetUserRequest{
		UserId: userId.(string),
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "User is authenticated",
		Data:    curUser,
	})
}

// @Summary Follow or unfollow user
// @Description Follow or unfollow another user
// @Tags user
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body pb_user.FollowUserRequest true "Follow user request"
//@Success 200 {object} utils.ResponseFormat{data=map[string]bool}
//@Failure 400 {object} utils.ResponseFormat
//@Failure 500 {object} utils.ResponseFormat
//@Router /user/follow [post]
func (h *UserHandler) FollowUser(c *gin.Context) {

	var req pb_user.FollowUserRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}
	req.FollowerId = h.GetUserIdFromContext(c)

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.FollowUser(ctx, &req)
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
		Message: func() string {
			if resp.IsFollowing {
				return "Successfully followed user"
			}
			return "Successfully unfollowed user"
		}(),
		Data: map[string]bool{"isFollowing": resp.IsFollowing},
	})
}

// @Summary Block a user
// @Description Block a user by ID
// @Tags user
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body models.BlockUserRequest true "Block user request"
//@Success 200 {object} utils.ResponseFormat{data=pb_user.BlockedUser}
//@Failure 400 {object} utils.ResponseFormat
//@Failure 500 {object} utils.ResponseFormat
//@Router /users/block [post]
func (h *UserHandler) BlockUser(c *gin.Context) {
	var req models.BlockUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Invalid request body: " + err.Error(),
			Data:    nil,
		})
		return
	}
	req.UserID = h.GetUserIdFromContext(c)

	if req.UserID == req.BlockedUserID {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "You cannot block yourself",
			Data:    nil,
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	blockReq := &pb_user.BlockUserRequest{
		BlockerUserId: req.UserID,
		BlockedUserId: req.BlockedUserID,
	}

	response, err := h.client.BlockUser(ctx, blockReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: "Failed to block user: " + err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "User blocked successfully",
		Data:    response.Message,
	})
}

// @Summary Get blocked users
// @Description Get a list of users blocked by the current user
// @Tags user
// @Security BearerAuth
// @Produce json
// @Param userId path string true "User ID"
//@Success 200 {object} utils.ResponseFormat{data=[]pb_user.BlockedUser}
//@Failure 500 {object} utils.ResponseFormat
//@Router /users/blocked/{userId} [get]
func (h *UserHandler) GetBlockedUsers(c *gin.Context) {
	userId := c.Param("userId")
	if userId == "" {
		userId = h.GetUserIdFromContext(c)
		if userId == "" {
			return
		}
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	response, err := h.client.ListBlockedUsers(ctx, &pb_user.ListBlockedUsersRequest{
		UserId: userId,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: "Failed to get blocked users: " + err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Blocked users retrieved successfully",
		Data:    response.BlockedUsers,
	})
}

// @Summary Get reported users
// @Description Get a list of users reported
// @Tags user
// @Security BearerAuth
// @Produce json
// @Param userId path string true "User ID"
//@Success 200 {object} utils.ResponseFormat{data=[]pb_user.User}
//@Failure 500 {object} utils.ResponseFormat
//@Router /users/reported [get]
func (h *UserHandler) GetReportedUsers(c *gin.Context) {
	userId := c.Param("userId")
	if userId == "" {
		userId = h.GetUserIdFromContext(c)
		if userId == "" {
			return
		}
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	response, err := h.client.ListReportedUsers(ctx, &pb_user.ListReportedUsersRequest{
		UserId: userId,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: "Failed to get blocked users: " + err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Blocked users retrieved successfully",
		Data:    response.ReportedUsers,
	})
}

// @Summary Report a user
// @Description Report a user for inappropriate behavior
// @Tags user
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body models.ReportUserRequest true "Report user request"
//@Success 200 {object} utils.ResponseFormat
//@Failure 400 {object} utils.ResponseFormat
//@Failure 500 {object} utils.ResponseFormat
//@Router /users/report [post]
func (h *UserHandler) ReportUser(c *gin.Context) {
	var req models.ReportUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Invalid request body: " + err.Error(),
			Data:    nil,
		})
		return
	}
	req.ReporterID = h.GetUserIdFromContext(c)

	if req.ReporterID == req.ReportedUserID {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "You cannot report yourself",
			Data:    nil,
		})
		return
	}

	if req.Reason == "" {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Report reason is required",
			Data:    nil,
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	reportReq := &pb_user.ReportUserRequest{
		ReporterId:     req.ReporterID,
		ReportedUserId: req.ReportedUserID,
		Reason:         req.Reason,
		Details:        req.Details,
	}

	_, err := h.client.ReportUser(ctx, reportReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: "Failed to report user: " + err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "User reported successfully",
		Data:    nil,
	})
}

// @Summary Ban a user
// @Description Ban a user for inappropriate behavior
// @Tags user
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body models.BanUserRequest true "Ban user request"
//@Success 200 {object} utils.ResponseFormat
//@Failure 400 {object} utils.ResponseFormat
//@Failure 500 {object} utils.ResponseFormat
//@Router /users/ban [post]
func (h *UserHandler) BanUser(c *gin.Context) {
	var req models.BanUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Invalid request body: " + err.Error(),
			Data:    nil,
		})
		return
	}
	req.RequesterID = h.GetUserIdFromContext(c)

	if req.RequesterID == req.UserID {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "You cannot ban yourself",
			Data:    nil,
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	reportReq := &pb_user.BanUserRequest{
		RequesterId: req.RequesterID,
		UserId: 	req.UserID,
	}

	resp, err := h.client.BanUser(ctx, reportReq)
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

// @Summary Unban a user
// @Description Unban a user for inappropriate behavior
// @Tags user
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body models.UnbanUserRequest true "Unban user request"
//@Success 200 {object} utils.ResponseFormat
//@Failure 400 {object} utils.ResponseFormat
//@Failure 500 {object} utils.ResponseFormat
//@Router /users/unban [post]
func (h *UserHandler) UnbanUser(c *gin.Context) {
	var req models.UnbanUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Invalid request body: " + err.Error(),
			Data:    nil,
		})
		return
	}
	req.RequesterID = h.GetUserIdFromContext(c)

	if req.RequesterID == req.UserID {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "You cannot ban yourself",
			Data:    nil,
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	reportReq := &pb_user.UnbanUserRequest{
		RequesterId: req.RequesterID,
		UserId: 	req.UserID,
	}

	resp, err := h.client.UnbanUser(ctx, reportReq)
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

// @Summary Unblock a user
// @Description Unblock a previously blocked user
// @Tags user
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body models.BlockUserRequest true "Unblock user request"
// @Success 200 {object} utils.ResponseFormat
// @Failure 400 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /users/unblock [post]
func (h *UserHandler) UnblockUser(c *gin.Context) {
	var req models.BlockUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Invalid request body: " + err.Error(),
			Data:    nil,
		})
		return
	}
	req.UserID = h.GetUserIdFromContext(c)

	if req.UserID == "" || req.BlockedUserID == "" {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Both user_id and blocked_user_id are required",
			Data:    nil,
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	unblockReq := &pb_user.UnblockUserRequest{
		BlockerUserId: req.UserID,
		BlockedUserId: req.BlockedUserID,
	}

	response, err := h.client.UnblockUser(ctx, unblockReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: "Failed to unblock user: " + err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "User unblocked successfully",
		Data:    response,
	})
}

// @Summary Get user preferences
// @Description Get font preferences for a user
// @Tags user
// @Security BearerAuth
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} utils.ResponseFormat{data=models.UserPreference}
// @Failure 400 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /user/{id}/preferences [get]
func (h *UserHandler) GetUserPreferences(c *gin.Context) {
	userId := c.Param("id")
	if userId == "" {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "User ID is required",
			Data:    nil,
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.GetUserPreferences(ctx, &pb_user.GetUserPreferencesRequest{
		UserId: userId,
	})

	if err != nil {
		h.logger.Error("Failed to get user preferences", zap.Error(err))
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: "Failed to get user preferences: " + err.Error(),
			Data:    nil,
		})
		return
	}

	preferences := models.UserPreference{
		PreferenceID: resp.PreferenceId,
		UserID:      resp.UserId,
		FontSize:    resp.FontSize,
		FontColor:   resp.FontColor,
		CreatedAt:   resp.CreatedAt.AsTime(),
		UpdatedAt:   resp.UpdatedAt.AsTime(),
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "User preferences retrieved successfully",
		Data:    preferences,
	})
}

// @Summary Update user preferences
// @Description Update font preferences for a user
// @Tags user
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Param preferences body models.UpdateUserPreferenceRequest true "User preferences"
// @Success 200 {object} utils.ResponseFormat{data=models.UserPreference}
// @Failure 400 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /user/{id}/preferences [put]
func (h *UserHandler) UpdateUserPreferences(c *gin.Context) {
	userId := c.Param("id")
	if userId == "" {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "User ID is required",
			Data:    nil,
		})
		return
	}

	var req models.UpdateUserPreferenceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Invalid request: " + err.Error(),
			Data:    nil,
		})
		return
	}

	if req.FontSize == "" {
		req.FontSize = "medium"
	}

	if req.FontColor == "" {
		req.FontColor = "default"
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.UpdateUserPreferences(ctx, &pb_user.UpdateUserPreferencesRequest{
		UserId:    userId,
		FontSize:  req.FontSize,
		FontColor: req.FontColor,
	})

	if err != nil {
		h.logger.Error("Failed to update user preferences", zap.Error(err))
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: "Failed to update user preferences: " + err.Error(),
			Data:    nil,
		})
		return
	}

	preferences := models.UserPreference{
		PreferenceID: resp.PreferenceId,
		UserID:      resp.UserId,
		FontSize:    resp.FontSize,
		FontColor:   resp.FontColor,
		CreatedAt:   resp.CreatedAt.AsTime(),
		UpdatedAt:   resp.UpdatedAt.AsTime(),
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "User preferences updated successfully",
		Data:    preferences,
	})
}

// @Summary Accept reported user
// @Description Accept a user report and ban the user
// @Tags user
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body models.ReportStatusRequest true "Accept report request"
//@Success 200 {object} utils.ResponseFormat
//@Failure 400 {object} utils.ResponseFormat
//@Failure 500 {object} utils.ResponseFormat
//@Router /users/report/accept [post]
func (h *UserHandler) AcceptReportedUser(c *gin.Context) {
	userId := h.GetUserIdFromContext(c)
	var req models.ReportStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Invalid request body: " + err.Error(),
			Data:    nil,
		})
		return
	}
	
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	
	reportReq := &pb_user.ReportStatusRequest{
		ReportId: req.ReportID,
		RequesterId: userId,
	}
	
	resp, err := h.client.AcceptReportedUser(ctx, reportReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: "Failed to accept report: " + err.Error(),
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

// @Summary Reject reported user
// @Description Reject a user report
// @Tags user
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body models.ReportStatusRequest true "Reject report request"
//@Success 200 {object} utils.ResponseFormat
//@Failure 400 {object} utils.ResponseFormat
//@Failure 500 {object} utils.ResponseFormat
//@Router /users/report/reject [post]
func (h *UserHandler) RejectReportedUser(c *gin.Context) {
	userId := h.GetUserIdFromContext(c)
	var req models.ReportStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Invalid request body: " + err.Error(),
			Data:    nil,
		})
		return
	}
	
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	
	reportReq := &pb_user.ReportStatusRequest{
		ReportId: req.ReportID,
		RequesterId: userId,
	}
	
	resp, err := h.client.RejectReportedUser(ctx, reportReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: "Failed to reject report: " + err.Error(),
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

// @Summary Accept premium request
// @Description Accept a premium account request
// @Tags user
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body models.PremiumRequestStatusRequest true "Accept premium request"
//@Success 200 {object} utils.ResponseFormat
//@Failure 400 {object} utils.ResponseFormat
//@Failure 500 {object} utils.ResponseFormat
//@Router /users/premium/accept [post]
func (h *UserHandler) AcceptPremiumRequest(c *gin.Context) {
	var req models.PremiumRequestStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Invalid request body: " + err.Error(),
			Data:    nil,
		})
		return
	}
	
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	
	premiumReq := &pb_user.PremiumStatusRequest{
		RequestId: req.RequestID,
	}
	
	resp, err := h.client.AcceptPremiumRequest(ctx, premiumReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: "Failed to accept premium request: " + err.Error(),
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

// @Summary Reject premium request
// @Description Reject a premium account request
// @Tags user
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body models.PremiumRequestStatusRequest true "Reject premium request"
//@Success 200 {object} utils.ResponseFormat
//@Failure 400 {object} utils.ResponseFormat
//@Failure 500 {object} utils.ResponseFormat
//@Router /users/premium/reject [post]
func (h *UserHandler) RejectPremiumRequest(c *gin.Context) {
	var req models.PremiumRequestStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Invalid request body: " + err.Error(),
			Data:    nil,
		})
		return
	}
	
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	
	premiumReq := &pb_user.PremiumStatusRequest{
		RequestId: req.RequestID,
	}
	
	resp, err := h.client.RejectPremiumRequest(ctx, premiumReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: "Failed to reject premium request: " + err.Error(),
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

// @Summary Get all premium requests
// @Description Get a list of all premium account requests
// @Tags user
// @Security BearerAuth
// @Produce json
// @Param status query string false "Filter by status (pending, approved, rejected)"
//@Success 200 {object} utils.ResponseFormat
//@Failure 500 {object} utils.ResponseFormat
//@Router /users/premium/requests [get]
func (h *UserHandler) GetAllPremiumRequests(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	
	response, err := h.client.ListPremiumRequests(ctx, &pb_user.ListPremiumRequestsRequest{
		Status: "pending",
	})
	
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: "Failed to get premium requests: " + err.Error(),
			Data:    nil,
		})
		return
	}
	
	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Premium requests retrieved successfully",
		Data:    response.Requests,
	})
}

// @Summary Create all premium requests
// @Description Create a premium account requests
// @Tags user
// @Security BearerAuth
// @Produce json
//@Success 200 {object} utils.ResponseFormat
//@Failure 500 {object} utils.ResponseFormat
//@Router /users/premium/requests [post]
func (h *UserHandler) CreatePremiumrequest(c *gin.Context) {
	var req models.PremiumRequestRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Invalid request body: " + err.Error(),
			Data:    nil,
		})
		return
	}
	req.UserID = h.GetUserIdFromContext(c)

	facePicture, err := c.FormFile("facePicture")
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Failed to read file: " + err.Error(),
			Data:    nil,
		})
		return
	}
	facePictureBuffer, err := utils.PictureFormToBytes(facePicture)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Failed to read file: " + err.Error(),
			Data:    nil,
		})
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	
	response, err := h.client.CreatePremiumRequest(ctx, &pb_user.CreatePremiumRequestRequest{
		UserId: req.UserID,
		Reason: req.Reason,
		IdentityCardNumber: req.IdentityCardNumber,
		FacePicture: facePictureBuffer.Bytes(),
	})
	
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: "Failed to get premium requests: " + err.Error(),
			Data:    nil,
		})
		return
	}
	
	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Premium requests successfully created",
		Data:    response.Request,
	})
}

// @Summary Get paginated user
// @Description Retrieve user with pagination
// @Tags thread
// @Security BearerAuth
// @Produce json
// @Param page query int false "Page number (default: 1)"
// @Param pageSize query int false "Page size (default: 5)"
// @Param parentThreadId query string false "Parent thread ID for filtering replies"
// @Param communityId query string false "Community ID for filtering by community"
// @Success 200 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /thread/paginated [get]
func (h *UserHandler) GetPaginatedUsers(c *gin.Context) {
	userId := h.GetUserIdFromContext(c)
	
	page := 1
	pageSize := 5
	
	if pageStr := c.Query("page"); pageStr != "" {
		if pageInt, err := strconv.Atoi(pageStr); err == nil && pageInt > 0 {
			page = pageInt
		}
	}
	
	if pageSizeStr := c.Query("pageSize"); pageSizeStr != "" {
		if pageSizeInt, err := strconv.Atoi(pageSizeStr); err == nil && pageSizeInt > 0 {
			pageSize = pageSizeInt
		}
	}

	var query string
	if quer := c.Query("q"); quer != "" {
		query = quer
	}
	
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	
	resp, err := h.client.GetPaginatedUsers(ctx, &pb_user.GetPaginatedUsersRequest{
		UserId: userId,
		Page: int32(page),
		PageSize: int32(pageSize),
		Query: query,
	})
	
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
		Message: "Successfully retrieved paginated users",
		Data: map[string]interface{}{
			"users":     resp.Users,
			"total_count": resp.TotalCount,
			"has_more":    resp.HasMore,
		},
	})
}