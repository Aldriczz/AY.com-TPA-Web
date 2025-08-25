package handlers

import (
	"context"
	"encoding/base64"
	"fmt"
	"log"
	"os"
	"time"

	"gitHub.com/Aldriczz/AY.com-backend/common/models"
	pb_supabase "gitHub.com/Aldriczz/AY.com-backend/common/proto/supabase"
	pb_user "gitHub.com/Aldriczz/AY.com-backend/common/proto/user"
	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"gitHub.com/Aldriczz/AY.com-backend/services/user-service/internal/repository"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

type UserHandler struct {
	UserRepo       *repository.UserRepository
	supabaseClient pb_supabase.SupabaseServiceClient
	logger utils.Logger
}

func NewUserHandler(userRepo *repository.UserRepository, conn *grpc.ClientConn, logger utils.Logger) *UserHandler {
	return &UserHandler{
		UserRepo:       userRepo,
		supabaseClient: pb_supabase.NewSupabaseServiceClient(conn),
		logger: logger,
	}
}

func (s *UserHandler) GetAllUsers(ctx context.Context) utils.ResponseFormat {
	return s.UserRepo.GetAllUsers(ctx)
}

func (s *UserHandler) GetTopThreeUsersByFollowers(ctx context.Context) utils.ResponseFormat {
	return s.UserRepo.GetTopThreeUsersByFollowers(ctx)
}

func (s *UserHandler) GetUsersByIds(ctx context.Context, userIds []string) utils.ResponseFormat {
	return s.UserRepo.GetUsersByIds(ctx, userIds)
}

func (s *UserHandler) GetUserByEmail(ctx context.Context, email string) utils.ResponseFormat {
	return s.UserRepo.GetUserByEmail(ctx, email)
}

func (s *UserHandler) GetUserById(ctx context.Context, id string) utils.ResponseFormat {
	return s.UserRepo.GetUserById(ctx, id)
}

func (s *UserHandler) CreateUser(ctx context.Context, user *pb_user.CreateUserRequest) utils.ResponseFormat {

	if isValid, errMsg := utils.ValidateName(user.Name); !isValid {
		return utils.ResponseFormat{
			Success: false,
			Message: errMsg,
			Data:    nil,
		}
	}
	
	if isValid, errMsg := utils.ValidateUsername(user.Username); !isValid {
		return utils.ResponseFormat{
			Success: false,
			Message: errMsg,
			Data:    nil,
		}
	}
	
	if isValid, errMsg := utils.ValidateEmail(user.Email); !isValid {
		return utils.ResponseFormat{
			Success: false,
			Message: errMsg,
			Data:    nil,
		}
	}
	
	emailCheckResponse := s.UserRepo.GetUserByEmail(ctx, user.Email)
	if emailCheckResponse.Success {
		return utils.ResponseFormat{
			Success: false,
			Message: "Email already in use",
			Data:    nil,
		}
	}
	
	usernameCheckResponse := s.UserRepo.GetUserByUsername(ctx, user.Username)
	if usernameCheckResponse.Success {
		return utils.ResponseFormat{
			Success: false,
			Message: "Username already taken",
			Data:    nil,
		}
	}
	fmt.Println("Pass1")
	if isValid, errMsg := utils.ValidatePassword(user.Password); !isValid {
		return utils.ResponseFormat{
			Success: false,
			Message: errMsg,
			Data:    nil,
		}
	}
	fmt.Println("Pass2")
	if isValid, errMsg := utils.ValidatePasswords(user.Password, user.ConfirmPassword); !isValid {
		return utils.ResponseFormat{
			Success: false,
			Message: errMsg,
			Data:    nil,
		}
	}
	fmt.Println("Pass4")
	if isValid, errMsg := utils.ValidateGender(user.Gender); !isValid {
		return utils.ResponseFormat{
			Success: false,
			Message: errMsg,
			Data:    nil,
		}
	}
	fmt.Println("Pass5")
	if isValid, errMsg := utils.ValidateSecurityQuestion(user.SecurityQuestion, user.SecurityAnswer); !isValid {
		return utils.ResponseFormat{
			Success: false,
			Message: errMsg,
			Data:    nil,
		}
	}
	fmt.Println("Pass6")
	if utils.IsImageFromSignature(user.ProfilePicture) == false {
		return utils.ResponseFormat{
			Success: false,
			Message: "Invalid profile picture image format",
			Data:    nil,
		}
	} else if utils.IsImageFromSignature(user.Banner) == false {
		return utils.ResponseFormat{
			Success: false,
			Message: "Invalid banner image format",
			Data:    nil,
		}
	}
	fmt.Println("Uploading profile picture and banner")
	responSupabaseProfilePicture, err := s.supabaseClient.UploadFile(ctx, &pb_supabase.UploadFileRequest{
		BucketName: utils.PtrString("profile-pictures"),
		FilePath:   &user.Username,
		FileData:   user.ProfilePicture,
	})

	if err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		}
	}

	responSupabaseBanner, err := s.supabaseClient.UploadFile(ctx, &pb_supabase.UploadFileRequest{
		BucketName: utils.PtrString("banner"),
		FilePath:   &user.Username,
		FileData:   user.Banner,
	})

	if err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		}
	}

	hashedPassword, err := utils.HashPassword(user.Password)
	if err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to hash password",
			Data:    nil,
		}
	}
	userMod := &models.User{
		ID:                uuid.New().String(),
		Name:              user.Name,
		Email:             user.Email,
		Username:          user.Username,
		Password:          hashedPassword,
		Gender:            user.Gender,
		ProfilePictureURL: *responSupabaseProfilePicture.FileUrl,
		BannerURL:         *responSupabaseBanner.FileUrl,
		DateOfBirth:       user.Dob.AsTime(),
		IsAdmin:           false,
		SecurityQuestion:  user.SecurityQuestion,
		SecurityAnswer:    user.SecurityAnswer,
		IsVerified:        false,
		IsBanned:          false,
		IsDeactivated:     false,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	response := s.UserRepo.CreateUser(ctx, *userMod)

	return response
}

func (s *UserHandler) CreateUserByGoogleAccount(ctx context.Context, user *pb_user.CreateUserRequest) utils.ResponseFormat {

	userMod := &models.User{
		ID:                uuid.New().String(),
		Name:              user.Name,
		Email:             user.Email,
		Username:          user.Username,
		Password:          user.Password,
		Gender:            user.Gender,
		DateOfBirth:       user.Dob.AsTime(),
		IsAdmin:           false,
		SecurityQuestion:  user.SecurityQuestion,
		SecurityAnswer:    user.SecurityAnswer,
		IsVerified:        false,
		IsBanned:          false,
		IsDeactivated:     false,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	response := s.UserRepo.CreateUser(ctx, *userMod)

	return response
}

func (s *UserHandler) UpdateUser(ctx context.Context, user *pb_user.UpdateUserRequest) utils.ResponseFormat {
	currentUserResponse := s.UserRepo.GetUserById(ctx, user.UserId)
	if !currentUserResponse.Success {
		return utils.ResponseFormat{
			Success: false,
			Message: "User not found",
			Data:    nil,
		}
	}

	currentUser, ok := currentUserResponse.Data.(models.User)
	if !ok {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to get current user data",
			Data:    nil,
		}
	}

	updatedUser := currentUser

	var profilePicURL, bannerURL string

	if user.ProfilePicture != nil && len(user.ProfilePicture) > 0 {
		if !utils.IsImageFromSignature(user.ProfilePicture) {
			return utils.ResponseFormat{
				Success: false,
				Message: "Invalid profile picture image format",
				Data:    nil,
			}
		}

		responSupabaseProfilePicture, err := s.supabaseClient.UploadFile(ctx, &pb_supabase.UploadFileRequest{
			BucketName: utils.PtrString("profile-pictures"),
			FilePath:   &currentUser.Username,
			FileData:   user.ProfilePicture,
		})

		if err != nil {
			return utils.ResponseFormat{
				Success: false,
				Message: "Failed to upload profile picture: " + err.Error(),
				Data:    nil,
			}
		}

		if responSupabaseProfilePicture != nil && responSupabaseProfilePicture.FileUrl != nil {
			profilePicURL = *responSupabaseProfilePicture.FileUrl
			updatedUser.ProfilePictureURL = profilePicURL
		}
	}

	if user.Banner != nil && len(user.Banner) > 0 {
		if !utils.IsImageFromSignature(user.Banner) {
			return utils.ResponseFormat{
				Success: false,
				Message: "Invalid banner image format",
				Data:    nil,
			}
		}

		responSupabaseBanner, err := s.supabaseClient.UploadFile(ctx, &pb_supabase.UploadFileRequest{
			BucketName: utils.PtrString("banner"),
			FilePath:   &currentUser.Username,
			FileData:   user.Banner,
		})

		if err != nil {
			return utils.ResponseFormat{
				Success: false,
				Message: "Failed to upload banner: " + err.Error(),
				Data:    nil,
			}
		}

		if responSupabaseBanner != nil && responSupabaseBanner.FileUrl != nil {
			bannerURL = *responSupabaseBanner.FileUrl
			updatedUser.BannerURL = bannerURL
		}
	}

	if user.Name != nil {
		updatedUser.Name = *user.Name
	}

	if user.Username != nil {
		updatedUser.Username = *user.Username
	}

	if user.Email != nil {
		updatedUser.Email = *user.Email
	}

	if user.Gender != nil {
		updatedUser.Gender = *user.Gender
	}

	if user.Bio != nil {
		updatedUser.Bio = *user.Bio
	}

	if user.DateOfBirth != nil {
		updatedUser.DateOfBirth = user.DateOfBirth.AsTime()
	}

	updatedUser.UpdatedAt = time.Now()

	response := s.UserRepo.UpdateUser(ctx, updatedUser)

	return response
}

func (h *UserHandler) FollowUser(ctx context.Context, req *pb_user.FollowUserRequest, user models.User) utils.ResponseFormat {
	follow := models.FollowRelationship{
		RelationshipID: uuid.New().String(),
		FollowerID:     req.FollowerId,
		FollowingID:    req.FollowingId,
		CreatedAt:      time.Now(),
	}

	if req.FollowerId != req.FollowingId {
		isAlreadyFollowing := h.UserRepo.IsUserFollowing(ctx, req.FollowerId, req.FollowingId)
		
		if !isAlreadyFollowing {
			go h.publishUserNotification(
				req.FollowingId,  
				req.FollowerId,  
				utils.NotificationFollowUser,
				"started following you",
			)
			go h.publishEmail(
				req.FollowingId,
				req.FollowerId,
				utils.SendEmail,
				user.Username + " started following you",
				user.Email,
				user.Name,
			)
		}
	}

	return h.UserRepo.FollowUser(ctx, follow)
}

func (h *UserHandler) GetFollowedUsers(ctx context.Context, userID string) utils.ResponseFormat {
	return h.UserRepo.GetFollowedUsers(ctx, userID)
}

func (h *UserHandler) publishUserNotification(
	recipientID string,
	actorID string,
	eventType utils.NotificationEventType,
	message string,
) {
	go func() {
		rabbitmqURI := os.Getenv("RABBITMQ_URI")
		if rabbitmqURI == "" {
			rabbitmqURI = "amqp://guest:guest@rabbitmq:5672/"
		}

		rabbit, err := utils.NewRabbitMQ(rabbitmqURI)
		if err != nil {
			log.Printf("Failed to connect to RabbitMQ: %v", err)
			return
		}
		defer rabbit.Close()

		err = rabbit.DeclareExchange(utils.DefaultExchangeName, utils.DefaultExchangeType, true)
		if err != nil {
			log.Printf("Failed to declare exchange: %v", err)
			return
		}

		event := utils.NotificationEvent{
			EventType:    eventType,
			ActorID:      actorID,
			RecipientID:  recipientID,
			ResourceID:   "",
			ResourceType: "user",
			Message:      message,
			Timestamp:    time.Now(),
		}

		err = rabbit.PublishNotificationEvent(utils.DefaultExchangeName, event)
		if err != nil {
			log.Printf("Failed to publish notification: %v", err)
		}
	}()
}

func (h *UserHandler) BlockUser(ctx context.Context, req *models.BlockUserRequest) utils.ResponseFormat {
	if req.UserID == req.BlockedUserID {
		return utils.ResponseFormat{
			Success: false,
			Message: "You cannot block yourself",
			Data:    nil,
		}
	}

	block := models.BlockedUser{
		BlockID:       uuid.New().String(),
		BlockerUserID: req.UserID,
		BlockedUserID: req.BlockedUserID,
		CreatedAt:     time.Now(),
	}

	return h.UserRepo.BlockUser(ctx, block)
}

func (h *UserHandler) UnblockUser(ctx context.Context, blockerUserId string, blockedUserId string) utils.ResponseFormat {
	return h.UserRepo.UnblockUser(ctx, blockerUserId, blockedUserId)
}

func (h *UserHandler) GetBlockedUsers(ctx context.Context, userId string) utils.ResponseFormat {
	return h.UserRepo.GetBlockedUsers(ctx, userId)
}

func (h *UserHandler) GetReportedUsers(ctx context.Context) utils.ResponseFormat {
	return h.UserRepo.GetReportedUsers(ctx)
}

func (h *UserHandler) IsUserBlocked(ctx context.Context, blockerUserId string, blockedUserId string) bool {
	return h.UserRepo.IsUserBlocked(ctx, blockerUserId, blockedUserId)
}

func (h *UserHandler) IsUserReported(ctx context.Context, reporterUserId string, reportedUserId string) bool {
	return h.UserRepo.IsUserReported(ctx, reporterUserId, reportedUserId)
}

func (h *UserHandler) ReportUser(ctx context.Context, req *models.ReportUserRequest) utils.ResponseFormat {
	if req.ReporterID == req.ReportedUserID {
		return utils.ResponseFormat{
			Success: false,
			Message: "You cannot report yourself",
			Data:    nil,
		}
	}

	report := models.UserReport{
		ReportID:       uuid.New().String(),
		ReporterID:     req.ReporterID,
		ReportedUserID: req.ReportedUserID,
		Reason:         req.Reason,
		Status:         "pending",
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	return h.UserRepo.ReportUser(ctx, report)
}

func (h *UserHandler) GetUserReports(ctx context.Context, status string) utils.ResponseFormat {
	return h.UserRepo.GetUserReports(ctx, status)
}

func (h *UserHandler) UpdateReportStatus(ctx context.Context, reportId string, status string) utils.ResponseFormat {
	return h.UserRepo.UpdateReportStatus(ctx, reportId, status)
}

func (h *UserHandler) BanUser(ctx context.Context, req *models.BanUserRequest) utils.ResponseFormat {
	if req.UserID == req.RequesterID {
		return utils.ResponseFormat{
			Success: false,
			Message: "You cannot ban yourself",
			Data:    nil,
		}
	}

	return h.UserRepo.BanUser(ctx, req.UserID, req.RequesterID)
}

func (h *UserHandler) UnbanUser(ctx context.Context, req *models.UnbanUserRequest) utils.ResponseFormat {
	if req.UserID == req.RequesterID {
		return utils.ResponseFormat{
			Success: false,
			Message: "You cannot unban yourself",
			Data:    nil,
		}
	}
	
	return h.UserRepo.UnbanUser(ctx, req.UserID, req.RequesterID)
}

func (s *UserHandler) publishEmail(
	recipientID string,
	actorID string,
	eventType utils.EmailEventType,
	message string,
	recipientEmail string,
	recipientName string,
) {
	go func() {
		rabbitmqURI := os.Getenv("RABBITMQ_URI")
		if rabbitmqURI == "" {
			rabbitmqURI = "amqp://guest:guest@rabbitmq:5672/"
		}

		rabbit, err := utils.NewRabbitMQ(rabbitmqURI)
		if err != nil {
			log.Printf("Failed to connect to RabbitMQ: %v", err)
			return
		}
		defer rabbit.Close()

		err = rabbit.DeclareExchange(utils.EmailExchangeName, utils.EmailExchangeType, true)
		if err != nil {
			log.Printf("Failed to declare exchange: %v", err)
			return
		}

		event := utils.EmailEvent{
			EventType:    eventType,
			ActorID:      actorID,
			RecipientID:  recipientID,
			RecipientEmail: recipientEmail,
			RecipientName: recipientName,
			Subject:  "AY.com",
			Content:   message,
			Data: message,
			Timestamp:    time.Now(),
		}

		err = rabbit.PublishEmailEvent(utils.DefaultExchangeName, event)
		if err != nil {
			log.Printf("Failed to publish notification: %v", err)
		}
	}()
}

func (h *UserHandler) GetUserPreferences(ctx context.Context, userId string) utils.ResponseFormat {
	return h.UserRepo.GetUserPreferences(ctx, userId)
}

func (h *UserHandler) UpdateUserPreferences(ctx context.Context, preferences models.UserPreference) utils.ResponseFormat {
	response := h.UserRepo.UpdateUserPreferences(ctx, preferences)
	return response
}

func (h *UserHandler) AcceptReportedUser(ctx context.Context, req *pb_user.ReportStatusRequest) utils.ResponseFormat {
	reportResponse := h.UserRepo.GetUserReports(ctx, "pending")
	if !reportResponse.Success {
		return reportResponse
	}
	
	reports, ok := reportResponse.Data.([]models.UserReport)
	if !ok {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to parse user reports data",
			Data:    nil,
		}
	}
	
	var targetReport *models.UserReport
	for _, report := range reports {
		h.logger.Info("Looping reported user", zap.String("reportId", report.ReportID))
		if report.ReportID == req.ReportId {
			targetReport = &report
			break
		}
	}
	h.logger.Info("Accepting reported user", zap.String("reportId", req.ReportId))
	
	if targetReport == nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Report not found",
			Data:    nil,
		}
	}
	
	banResponse := h.UserRepo.BanUser(ctx, targetReport.ReportedUserID, req.RequesterId)
	if !banResponse.Success {
		return banResponse
	}

	userResp := h.UserRepo.GetUserById(ctx, targetReport.ReporterID)
	if !userResp.Success {
		return userResp
	}

	if targetReport != nil && targetReport.ReportedUser != nil {
		h.publishEmail(
			userResp.Data.(models.User).Name,
			"admin",
			utils.SendEmail,
			"Your report request has been accepted!",
			userResp.Data.(models.User).Email,
			userResp.Data.(models.User).Name,
		)
	}
	
	return h.UserRepo.UpdateReportStatus(ctx, req.ReportId, "accepted")
}

func (h *UserHandler) RejectReportedUser(ctx context.Context, req *pb_user.ReportStatusRequest) utils.ResponseFormat {
	return h.UserRepo.UpdateReportStatus(ctx, req.ReportId, "rejected")
}

func (h *UserHandler) AcceptPremiumRequest(ctx context.Context, requestId string) utils.ResponseFormat {
	response := h.UserRepo.UpdatePremiumRequestStatus(ctx, requestId, "approved")
	
	if !response.Success {
		return response
	}
	
	premRequestsResponse := h.UserRepo.GetPremiumRequests(ctx, "")
	if !premRequestsResponse.Success {
		return response
	}
	
	premRequests, ok := premRequestsResponse.Data.([]models.PremiumRequest)
	if !ok {
		return response
	}
	
	var targetRequest *models.PremiumRequest
	for _, req := range premRequests {
		if req.RequestID == requestId {
			targetRequest = &req
			break
		}
	}
	
	if targetRequest != nil && targetRequest.User != nil {
		h.publishEmail(
			targetRequest.UserID,
			"admin",
			utils.EmailPremiumApproved,
			"Your premium account request has been accepted!",
			targetRequest.User.Email,
			targetRequest.User.Name,
		)
	}
	
	return response
}

func (s *UserHandler) GetPaginatedUsers(ctx context.Context, req *pb_user.GetPaginatedUsersRequest) utils.ResponseFormat {
	return s.UserRepo.GetPaginatedUsers(ctx, req)
}

func (h *UserHandler) RejectPremiumRequest(ctx context.Context, requestId string) utils.ResponseFormat {
	response := h.UserRepo.UpdatePremiumRequestStatus(ctx, requestId, "rejected")
	
	if !response.Success {
		return response
	}
	
	premRequestsResponse := h.UserRepo.GetPremiumRequests(ctx, "")
	if !premRequestsResponse.Success {
		return response
	}
	
	premRequests, ok := premRequestsResponse.Data.([]models.PremiumRequest)
	if !ok {
		return response 
	}
	
	var targetRequest *models.PremiumRequest
	for _, req := range premRequests {
		if req.RequestID == requestId {
			targetRequest = &req
			break
		}
	}
	
	if targetRequest != nil && targetRequest.User != nil {
		h.publishEmail(
			targetRequest.UserID,
			"admin",
			utils.EmailPremiumRejected,
			"Your premium account request has been rejected.",
			targetRequest.User.Email,
			targetRequest.User.Name,
		)
	}
	
	return response
}

func (h *UserHandler) GetAllPremiumRequests(ctx context.Context, status string) utils.ResponseFormat {
	return h.UserRepo.GetPremiumRequests(ctx, status)
}

func (s *UserHandler) CreatePremiumRequest(ctx context.Context, req *pb_user.CreatePremiumRequestRequest) utils.ResponseFormat {

	if utils.IsImageFromSignature(req.FacePicture) == false {
		return utils.ResponseFormat{
			Success: false,
			Message: "Invalid profile picture image format",
			Data:    nil,
		}
	}
	s.logger.Info("Uploading face picture")
	responseFacePicture, err := s.supabaseClient.UploadFile(ctx, &pb_supabase.UploadFileRequest{
		BucketName: utils.PtrString("images"),
		FilePath:   &req.UserId,
		FileData:   req.FacePicture,
	})
	s.logger.Info("Face picture uploaded", zap.String("fileUrl", *responseFacePicture.FileUrl))
	if err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		}
	}
	encryptKey := os.Getenv("ENCRYPTION_KEY")
	cipherText, nonce, err := utils.Encrypt([]byte(req.IdentityCardNumber),[]byte(encryptKey))
	if err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to encrypt password",
			Data:    nil,
		}
	}
	encodedCipherText := base64.StdEncoding.EncodeToString(cipherText)
	encodedNonce := base64.StdEncoding.EncodeToString(nonce)
	
	s.logger.Info("Encrypting identity card number")
	premiumRequest := models.PremiumRequest{
		RequestID:          uuid.New().String(),
		UserID:            req.UserId,
		IdentityCardNumber: encodedCipherText,
		FacePictureURL:     *responseFacePicture.FileUrl,
		Reason: 		  req.Reason,
		Status: 		  "pending",
		Nonce: 		      encodedNonce,
	}

	response := s.UserRepo.CreatePremiumRequest(ctx, &premiumRequest)

	return response
}