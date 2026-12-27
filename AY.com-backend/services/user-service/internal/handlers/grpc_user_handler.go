package handlers

import (
	"context"
	"fmt"
	"strings"
	"time"

	"gitHub.com/Aldriczz/AY.com-backend/common/models"
	pb "gitHub.com/Aldriczz/AY.com-backend/common/proto/user"
	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"gitHub.com/Aldriczz/AY.com-backend/services/user-service/internal/repository"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type UserGrpcHandler struct {
	pb.UnimplementedUserServiceServer
	UserHandler *UserHandler
	redisService    *utils.RedisService
	logger utils.Logger
}

func NewGrpcUserHandler(userHandler *UserHandler, redis_service *utils.RedisService, logger utils.Logger) *UserGrpcHandler {
	return &UserGrpcHandler{
		UserHandler: userHandler,
		redisService: redis_service,
		logger: logger,
	}
}

func lookupError(message string) error {
	if message == repository.ErrUserNotFound.Error() {
		return status.Error(codes.NotFound, message)
	}
	return status.Error(codes.Unavailable, message)
}

func (h *UserGrpcHandler) GetUserByEmail(ctx context.Context, req *pb.GetUserRequest) (*pb.User, error) {
	response := h.UserHandler.GetUserByEmail(ctx, req.Email)
	
	if !response.Success {
		return nil, lookupError(response.Message)
	}
	
	user, ok := response.Data.(models.User)
	if !ok {
		return nil, status.Errorf(codes.Internal, "Failed to process user data")
	}
	
	return &pb.User{
		UserId:    user.ID,
		Name:  user.Name,
		Email: user.Email,
		Password: user.Password,
		IsAdmin:  user.IsAdmin,
		SecurityQuestion: user.SecurityQuestion,
		SecurityAnswer: user.SecurityAnswer,
	}, nil
}

func (h *UserGrpcHandler) GetUserById(ctx context.Context, req *pb.GetUserRequest) (*pb.User, error) {
	fmt.Println("GRPC user handler: ", req.UserId)
	response := h.UserHandler.GetUserById(ctx, req.UserId)
	
	if !response.Success {
		return nil, lookupError(response.Message)
	}
	
	user, ok := response.Data.(models.User)
	if !ok {
		return nil, status.Errorf(codes.Internal, "Failed to process user data")
	}
	
	isFollowing := false
	if req.RequesterId != "" && req.UserId != "" && req.RequesterId != req.UserId {
		isFollowing = h.UserHandler.UserRepo.IsUserFollowing(ctx, req.RequesterId, req.UserId)
	}
	isBlocked := false
	if req.RequesterId != "" && req.UserId != "" && req.RequesterId != req.UserId {
		isBlocked = h.UserHandler.UserRepo.IsUserBlocked(ctx, req.RequesterId, req.UserId)
	}
	isReported := false
	if req.RequesterId != "" && req.UserId != "" && req.RequesterId != req.UserId {
		isReported = h.UserHandler.UserRepo.IsUserReported(ctx, req.RequesterId, req.UserId)
	}
	
	return &pb.User{
		UserId:    user.ID,
		Name:  user.Name,
		Username: user.Username,
		Email: user.Email,
		Gender: user.Gender,
		ProfilePictureUrl: user.ProfilePictureURL,
		BannerUrl: user.BannerURL,
		IsPrivate: user.IsPrivate,
		IsPremium: user.IsPremium,
		IsAdmin:  user.IsAdmin,
		IsVerified: user.IsVerified,
		IsBanned: user.IsBanned,
		IsDeactivated: user.IsDeactivated,
		CreatedAt: timestamppb.New(user.CreatedAt),
		IsFollow: isFollowing,
		FollowerCount: int32(user.FollowersCount),
		FollowingCount: int32(user.FollowingCount),
		IsBlocked: isBlocked,
		IsReported: isReported,
		Bio: user.Bio,
	}, nil
}

func (h *UserGrpcHandler) GetAllUsers(ctx context.Context, req *pb.GetAllUsersRequest) (*pb.GetAllUsersResponse, error) {
	response := h.UserHandler.GetAllUsers(ctx)
	
	if !response.Success {
		return nil, status.Errorf(codes.Internal, "Failed to get users")
	}
	
	users, ok := response.Data.([]models.User)
	if !ok {
		return nil, status.Errorf(codes.Internal, "Failed to process users data")
	}
	
	var pbUsers []*pb.User
	for _, user := range users {
		pbUsers = append(pbUsers, &pb.User{
			UserId:    user.ID,
			Name:  user.Name,
			Username: user.Username,
			Email: user.Email,
			Gender: user.Gender,
			ProfilePictureUrl: user.ProfilePictureURL,
			BannerUrl: user.BannerURL,
			IsPrivate: user.IsPrivate,
			IsPremium: user.IsPremium,
			IsAdmin:  user.IsAdmin,
			IsVerified: user.IsVerified,
			IsBanned: user.IsBanned,
			IsDeactivated: user.IsDeactivated,
		})
	}
	
	return &pb.GetAllUsersResponse{
		Users: pbUsers,
	}, nil
}

func (h *UserGrpcHandler) GetTopThreeUsersByFollowers(ctx context.Context, req *pb.GetAllUsersRequest) (*pb.GetAllUsersResponse, error) {
	response := h.UserHandler.GetTopThreeUsersByFollowers(ctx)
	
	if !response.Success {
		return nil, status.Errorf(codes.Internal, "Failed to get users")
	}
	
	users, ok := response.Data.([]models.User)
	if !ok {
		return nil, status.Errorf(codes.Internal, "Failed to process users data")
	}
	
	var pbUsers []*pb.User
	for _, user := range users {
		pbUsers = append(pbUsers, &pb.User{
			UserId:    user.ID,
			Name:  user.Name,
			Username: user.Username,
			Email: user.Email,
			Gender: user.Gender,
			ProfilePictureUrl: user.ProfilePictureURL,
			BannerUrl: user.BannerURL,
			IsPrivate: user.IsPrivate,
			IsPremium: user.IsPremium,
			IsAdmin:  user.IsAdmin,
			IsVerified: user.IsVerified,
			IsBanned: user.IsBanned,
			IsDeactivated: user.IsDeactivated,
			FollowerCount: int32(user.FollowersCount),
			FollowingCount: int32(user.FollowingCount),
		})
	}
	
	return &pb.GetAllUsersResponse{
		Users: pbUsers,
	}, nil
}

func (h *UserGrpcHandler) GetFollowedUsers(ctx context.Context, req *pb.GetFollowedUsersRequest) (*pb.GetFollowedUsersResponse, error) {
	response := h.UserHandler.GetFollowedUsers(ctx, req.UserId)
	
	if !response.Success {
		return nil, status.Errorf(codes.Internal, "Failed to get followed users: %s", response.Message)
	}
	
	followingIDs, ok := response.Data.([]string)
	if !ok {
		return nil, status.Errorf(codes.Internal, "Failed to process following users data")
	}
	
	return &pb.GetFollowedUsersResponse{
		FollowingIds: followingIDs,
	}, nil
}

func (h *UserGrpcHandler) GetUsersByIds(ctx context.Context, req *pb.GetUsersByIdsRequest) (*pb.GetUsersByIdsResponse, error) {
	response := h.UserHandler.GetUsersByIds(ctx, req.UserIds)
	
	if !response.Success {
		return nil, status.Errorf(codes.Internal, "Failed to get users by ids")
	}
	
	users, ok := response.Data.([]models.User)
	if !ok {
		return nil, status.Errorf(codes.Internal, "Failed to process users data")
	}
	
	var pbUsers []*pb.User
	for _, user := range users {
		pbUsers = append(pbUsers, &pb.User{
			UserId:    user.ID,
			Name:  user.Name,
			Username: user.Username,
			Email: user.Email,
			Gender: user.Gender,
			ProfilePictureUrl: user.ProfilePictureURL,
			BannerUrl: user.BannerURL,
			IsPrivate: user.IsPrivate,
			IsPremium: user.IsPremium,
			IsAdmin:  user.IsAdmin,
			IsVerified: user.IsVerified,
			IsBanned: user.IsBanned,
			IsDeactivated: user.IsDeactivated,
			CreatedAt: timestamppb.New(user.CreatedAt),
			FollowerCount: int32(user.FollowersCount),
			FollowingCount: int32(user.FollowingCount),
			Bio: user.Bio,
		})
	}
	
	return &pb.GetUsersByIdsResponse{
		Users: pbUsers,
	}, nil
}

func (h *UserGrpcHandler) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.CreateUserResponse, error) {
	response := h.UserHandler.CreateUser(ctx, req)
	
	if !response.Success {
		return nil, status.Error(codes.Internal, response.Message)
	}
	
	return &pb.CreateUserResponse{
		Message: response.Message,
		Success: response.Success,
	}, nil
}

func (h *UserGrpcHandler) CreateUserByGoogleAccount(ctx context.Context, req *pb.CreateUserRequest) (*pb.CreateUserResponse, error) {
	response := h.UserHandler.CreateUserByGoogleAccount(ctx, req)
	
	if !response.Success {
		return nil, status.Error(codes.Internal, response.Message)
	}
	
	return &pb.CreateUserResponse{
		Message: response.Message,
		Success: response.Success,
	}, nil
}

func (h *UserGrpcHandler) UpdateUser(ctx context.Context, req *pb.UpdateUserRequest) (*pb.UserResponse, error) {
	response := h.UserHandler.UpdateUser(ctx, req)
	
	if !response.Success {
		return nil, status.Error(codes.Internal, response.Message)
	}
	
	updatedUser, ok := response.Data.(models.User)
	if !ok {
		return nil, status.Errorf(codes.Internal, "Failed to process updated user data")
	}
	
	h.redisService.Del("threads:" + updatedUser.ID)

	return &pb.UserResponse{
		UserId:    updatedUser.ID,
		Name:  updatedUser.Name,
		Username: updatedUser.Username,
		Email: updatedUser.Email,
		Gender: updatedUser.Gender,
		ProfilePictureUrl: updatedUser.ProfilePictureURL,
		BannerUrl: updatedUser.BannerURL,
		DateOfBirth: timestamppb.New(updatedUser.DateOfBirth),
	}, nil
}

func (h *UserGrpcHandler) FollowUser(ctx context.Context, req *pb.FollowUserRequest) (*pb.FollowResponse, error) {
	response := h.UserHandler.UserRepo.GetUserById(ctx, req.FollowingId)
	if response.Success == false {
		return nil, status.Errorf(codes.Internal, "Failed to get user data")
	}
	response = h.UserHandler.FollowUser(ctx, req, response.Data.(models.User))

	if !response.Success {
		return nil, status.Error(codes.Internal, response.Message)
	}

	return &pb.FollowResponse{
		Success: true,
		IsFollowing: h.UserHandler.UserRepo.IsUserFollowing(ctx, req.FollowerId, req.FollowingId),
	}, nil
}

func (h *UserGrpcHandler) BlockUser(ctx context.Context, req *pb.BlockUserRequest) (*pb.BlockedUserResponse, error) {
	blockRequest := &models.BlockUserRequest{
		UserID:       req.BlockerUserId,
		BlockedUserID: req.BlockedUserId,
	}
	
	response := h.UserHandler.BlockUser(ctx, blockRequest)
	
	if !response.Success {
		return nil, status.Error(codes.Internal, response.Message)
	}
	
	return &pb.BlockedUserResponse{
		Message: response.Message,
		Success: true,
		}, nil
	}

func (h *UserGrpcHandler) ListBlockedUsers(ctx context.Context, req *pb.ListBlockedUsersRequest) (*pb.ListBlockedUsersResponse, error) {
	response := h.UserHandler.GetBlockedUsers(ctx, req.UserId)
	
	if !response.Success {
		return nil, status.Error(codes.Internal, response.Message)
	}
	
	blockedUsers, ok := response.Data.([]models.BlockedUser)
	if !ok {
		return nil, status.Errorf(codes.Internal, "Failed to process blocked users data")
	}
	
	pbBlockedUsers := make([]*pb.BlockedUser, 0, len(blockedUsers))
	
	for _, blockedUser := range blockedUsers {
		pbUser := &pb.User{}
		response := h.UserHandler.GetUserById(ctx, blockedUser.BlockedUserID)
		user, ok := response.Data.(models.User)
		if !ok {
			return nil, status.Errorf(codes.Internal, "Failed to process blocked user data")
		}

			pbUser = &pb.User{
				UserId:            user.ID,
				Name:              user.Name,
				Username:          user.Username,
				Email:             user.Email,
				Gender:            user.Gender,
				ProfilePictureUrl: user.ProfilePictureURL,
				BannerUrl:         user.BannerURL,
				IsPrivate:         user.IsPrivate,
				IsPremium:         user.IsPremium,
				IsAdmin:           user.IsAdmin,
				IsVerified:        user.IsVerified,
				IsBanned:          user.IsBanned,
				IsDeactivated:     user.IsDeactivated,
				CreatedAt:         timestamppb.New(user.CreatedAt),
				FollowerCount:     int32(user.FollowersCount),
				FollowingCount:    int32(user.FollowingCount),
				Bio:               user.Bio,
		}
		
		pbBlockedUser := &pb.BlockedUser{
			BlockId:       blockedUser.BlockID,
			BlockerUserId: blockedUser.BlockerUserID,
			BlockedUserId: blockedUser.BlockedUserID,
			CreatedAt:     timestamppb.New(blockedUser.CreatedAt),
			BlockedUserDetails: pbUser,
		}
		
		pbBlockedUsers = append(pbBlockedUsers, pbBlockedUser)
	}
	
	return &pb.ListBlockedUsersResponse{
		BlockedUsers: pbBlockedUsers,
	}, nil
}

func (h *UserGrpcHandler) ListReportedUsers(ctx context.Context, req *pb.ListReportedUsersRequest) (*pb.ListReportedUsersResponse, error) {
	response := h.UserHandler.GetReportedUsers(ctx)
	
	if !response.Success {
		return nil, status.Error(codes.Internal, response.Message)
	}
	
	reportUserRequest, ok := response.Data.([]models.UserReport)
	if !ok {
		return nil, status.Errorf(codes.Internal, "Failed to process blocked users data")
	}
	
	pbReportedUsers := make([]*pb.ReportedUser, 0, len(reportUserRequest))
	
	for _, reportedUser := range reportUserRequest {
		pbReportedUser := &pb.ReportedUser{
			ReportId:       reportedUser.ReportID,
			ReporterUserId: reportedUser.ReporterID,
			ReportedUserId: reportedUser.ReportedUserID,
			Reason:         reportedUser.Reason,
			ReportedUserDetails: &pb.User{
				UserId:            reportedUser.ReportedUser.ID,
				Name:              reportedUser.ReportedUser.Name,
				Username:          reportedUser.ReportedUser.Username,
				Email:             reportedUser.ReportedUser.Email,
				IsVerified: 	  reportedUser.ReportedUser.IsVerified,
				IsBanned:          reportedUser.ReportedUser.IsBanned,
				IsDeactivated:     reportedUser.ReportedUser.IsDeactivated,
				ProfilePictureUrl: reportedUser.ReportedUser.ProfilePictureURL,
				BannerUrl:         reportedUser.ReportedUser.BannerURL,
				Gender: 		  reportedUser.ReportedUser.Gender,
				Bio: 			 reportedUser.ReportedUser.Bio,
			},
		}
		
		pbReportedUsers = append(pbReportedUsers, pbReportedUser)
	}
	
	return &pb.ListReportedUsersResponse{
		ReportedUsers: pbReportedUsers,
	}, nil
}

func (h *UserGrpcHandler) ReportUser(ctx context.Context, req *pb.ReportUserRequest) (*pb.ReportUserResponse, error) {
	reportRequest := &models.ReportUserRequest{
		ReporterID:     req.ReporterId,
		ReportedUserID: req.ReportedUserId,
		Reason:         req.Reason,
		Details:        req.Details,
	}
	
	response := h.UserHandler.ReportUser(ctx, reportRequest)
	
	if !response.Success {
		return nil, status.Error(codes.Internal, response.Message)
	}
	
	return &pb.ReportUserResponse{
		Success: true,
		Message: "User reported successfully",
	}, nil
}

func (h *UserGrpcHandler) BanUser(ctx context.Context, req *pb.BanUserRequest) (*pb.BanUserResponse, error) {
	banRequest := &models.BanUserRequest{
		UserID:      req.UserId,
		RequesterID: req.RequesterId,
	}
	
	response := h.UserHandler.BanUser(ctx, banRequest)
	
	if !response.Success {
		return &pb.BanUserResponse{
			Success: false,
			Message: response.Message,
		}, status.Error(codes.Internal, response.Message)
	}
	
	return &pb.BanUserResponse{
		Success: true,
		Message: "User banned successfully",
	}, nil
}

func (h *UserGrpcHandler) UnbanUser(ctx context.Context, req *pb.UnbanUserRequest) (*pb.UnbanUserResponse, error) {
	unbanRequest := &models.UnbanUserRequest{
		UserID:      req.UserId,
		RequesterID: req.RequesterId,
	}
	
	response := h.UserHandler.UnbanUser(ctx, unbanRequest)
	
	if !response.Success {
		return &pb.UnbanUserResponse{
			Success: false,
			Message: response.Message,
		}, status.Error(codes.Internal, response.Message)
	}
	
	return &pb.UnbanUserResponse{
		Success: true,
		Message: "User unbanned successfully",
	}, nil
}

func (h *UserGrpcHandler) UnblockUser(ctx context.Context, req *pb.UnblockUserRequest) (*pb.UnblockedUserResponse, error) {
	response := h.UserHandler.UnblockUser(ctx, req.BlockerUserId, req.BlockedUserId)
	
	if !response.Success {
		return &pb.UnblockedUserResponse{
			Success: false,
			Message: response.Message,
		}, status.Error(codes.Internal, response.Message)
	}
	
	return &pb.UnblockedUserResponse{
		Success: true,
		Message: "User unblocked successfully",
	}, nil
}

func (h *UserGrpcHandler) GetUserPreferences(ctx context.Context, req *pb.GetUserPreferencesRequest) (*pb.UserPreferencesResponse, error) {
	response := h.UserHandler.GetUserPreferences(ctx, req.UserId)
	
	if !response.Success {
		return nil, status.Error(codes.Internal, response.Message)
	}
	
	preferences, ok := response.Data.(models.UserPreference)
	if !ok {
		return nil, status.Errorf(codes.Internal, "Failed to process user preferences data")
	}
	
	return &pb.UserPreferencesResponse{
		PreferenceId: preferences.PreferenceID,
		UserId:       preferences.UserID,
		FontSize:     preferences.FontSize,
		FontColor:    preferences.FontColor,
		CreatedAt:    timestamppb.New(preferences.CreatedAt),
		UpdatedAt:    timestamppb.New(preferences.UpdatedAt),
	}, nil
}

func (h *UserGrpcHandler) UpdateUserPreferences(ctx context.Context, req *pb.UpdateUserPreferencesRequest) (*pb.UserPreferencesResponse, error) {
	preferences := models.UserPreference{
		PreferenceID: uuid.New().String(),
		UserID:       req.UserId,
		FontSize:     req.FontSize,
		FontColor:    req.FontColor,
		UpdatedAt:    time.Now(),
	}
	
	response := h.UserHandler.UpdateUserPreferences(ctx, preferences)
	
	if !response.Success {
		return nil, status.Error(codes.Internal, response.Message)
	}
	
	updatedPreferences, ok := response.Data.(models.UserPreference)
	if !ok {
		return nil, status.Errorf(codes.Internal, "Failed to process updated preferences data")
	}
	
	return &pb.UserPreferencesResponse{
		PreferenceId: updatedPreferences.PreferenceID,
		UserId:       updatedPreferences.UserID,
		FontSize:     updatedPreferences.FontSize,
		FontColor:    updatedPreferences.FontColor,
		CreatedAt:    timestamppb.New(updatedPreferences.CreatedAt),
		UpdatedAt:    timestamppb.New(updatedPreferences.UpdatedAt),
	}, nil
}

func (h *UserGrpcHandler) AcceptReportedUser(ctx context.Context, req *pb.ReportStatusRequest) (*pb.ReportStatusResponse, error) {
	response := h.UserHandler.AcceptReportedUser(ctx, req)
	h.logger.Info("Accepting reported user", zap.String("reportId", req.ReportId))

	if !response.Success {
		return &pb.ReportStatusResponse{
			Success: false,
			Message: response.Message,
		}, status.Error(codes.Internal, response.Message)
	}
	
	return &pb.ReportStatusResponse{
		Success: true,
		Message: "User report accepted and user banned successfully",
	}, nil
}

func (h *UserGrpcHandler) RejectReportedUser(ctx context.Context, req *pb.ReportStatusRequest) (*pb.ReportStatusResponse, error) {
	response := h.UserHandler.RejectReportedUser(ctx, req)
	
	if !response.Success {
		return &pb.ReportStatusResponse{
			Success: false,
			Message: response.Message,
		}, status.Error(codes.Internal, response.Message)
	}
	
	return &pb.ReportStatusResponse{
		Success: true,
		Message: "User report rejected successfully",
	}, nil
}

func (h *UserGrpcHandler) AcceptPremiumRequest(ctx context.Context, req *pb.PremiumStatusRequest) (*pb.PremiumStatusResponse, error) {
	response := h.UserHandler.AcceptPremiumRequest(ctx, req.RequestId)
	
	if !response.Success {
		return &pb.PremiumStatusResponse{
			Success: false,
			Message: response.Message,
		}, status.Error(codes.Internal, response.Message)
	}
	
	return &pb.PremiumStatusResponse{
		Success: true,
		Message: "Premium request approved successfully",
	}, nil
}

func (h *UserGrpcHandler) RejectPremiumRequest(ctx context.Context, req *pb.PremiumStatusRequest) (*pb.PremiumStatusResponse, error) {
	response := h.UserHandler.RejectPremiumRequest(ctx, req.RequestId)
	
	if !response.Success {
		return &pb.PremiumStatusResponse{
			Success: false,
			Message: response.Message,
		}, status.Error(codes.Internal, response.Message)
	}
	
	return &pb.PremiumStatusResponse{
		Success: true,
		Message: "Premium request rejected successfully",
	}, nil
}

func (h *UserGrpcHandler) ListPremiumRequests(ctx context.Context, req *pb.ListPremiumRequestsRequest) (*pb.ListPremiumRequestsResponse, error) {
	response := h.UserHandler.GetAllPremiumRequests(ctx, req.Status)
	
	if !response.Success {
		return nil, status.Error(codes.Internal, response.Message)
	}
	
	premiumRequests, ok := response.Data.([]models.PremiumRequest)
	if !ok {
		return nil, status.Errorf(codes.Internal, "Failed to process premium requests data")
	}
	
	pbPremiumRequests := make([]*pb.PremiumRequest, 0, len(premiumRequests))
	for _, pr := range premiumRequests {
		pbPremiumRequest := &pb.PremiumRequest{
			RequestId: pr.RequestID,
			UserId: pr.UserID,
			Reason: pr.Reason,
			FacePictureUrl: pr.FacePictureURL,
			Status: pr.Status,
			CreatedAt: timestamppb.New(pr.CreatedAt),
			UpdatedAt: timestamppb.New(pr.UpdatedAt),
			UserDetails: &pb.User{
				UserId: pr.User.ID,
				Name: pr.User.Name,
				Username: pr.User.Username,
				Email: pr.User.Email,
				IsVerified: pr.User.IsVerified,
				IsBanned: pr.User.IsBanned,
				IsDeactivated: pr.User.IsDeactivated,
				ProfilePictureUrl: pr.User.ProfilePictureURL,
				BannerUrl: pr.User.BannerURL,
				Gender: pr.User.Gender,
			},
		}
		pbPremiumRequests = append(pbPremiumRequests, pbPremiumRequest)
	}
	
	return &pb.ListPremiumRequestsResponse{
		Requests: pbPremiumRequests,
	}, nil
}

func (h *UserGrpcHandler) CreatePremiumRequest(ctx context.Context, req *pb.CreatePremiumRequestRequest) (*pb.PremiumRequestResponse, error) {
	response := h.UserHandler.CreatePremiumRequest(ctx, req)
	
	if !response.Success {
		return nil, status.Error(codes.Internal, response.Message)
	}

	return &pb.PremiumRequestResponse{}, nil
}

func (h *UserGrpcHandler) GetPaginatedUsers(ctx context.Context, req *pb.GetPaginatedUsersRequest) (*pb.GetPaginatedUsersResponse, error) {
	response := h.UserHandler.GetPaginatedUsers(ctx, req)

	if !response.Success {
		return nil, status.Errorf(codes.Internal, "Failed to get paginated threads: %s", response.Message)
	}

	data, ok := response.Data.(map[string]interface{})
	if !ok {
		return nil, status.Errorf(codes.Internal, "Failed to process paginated threads data")
	}

	users, ok := data["users"].([]models.User)
	if !ok {
		return nil, status.Errorf(codes.Internal, "Failed to process threads data")
	}

	totalCount, ok := data["total_count"].(int64)
	if !ok {
		totalCount = int64(len(users))
	}

	hasMore, ok := data["has_more"].(bool)
	if !ok {
		hasMore = false
	}

	pbUsers := make([]*pb.User, 0, len(users))
	for _, user := range users {
		pbUser := &pb.User{
			UserId:    user.ID,
			Name:  user.Name,
			Username: user.Username,
			Email: user.Email,
			Gender: user.Gender,
			ProfilePictureUrl: user.ProfilePictureURL,
			BannerUrl: user.BannerURL,
			IsPrivate: user.IsPrivate,
			IsPremium: user.IsPremium,
			IsAdmin:  user.IsAdmin,
			IsVerified: user.IsVerified,
			IsBanned: user.IsBanned,
			IsDeactivated: user.IsDeactivated,
			CreatedAt: timestamppb.New(user.CreatedAt),
			FollowerCount: int32(user.FollowersCount),
			FollowingCount: int32(user.FollowingCount),
		}
		pbUsers = append(pbUsers, pbUser)
	}

	return &pb.GetPaginatedUsersResponse{
		Users:    pbUsers,
		TotalCount: int32(totalCount),
		HasMore:    hasMore,
	}, nil
}

func (h *UserGrpcHandler) GetSecurityQuestion(ctx context.Context, req *pb.GetSecurityQuestionRequest) (*pb.GetSecurityQuestionResponse, error) {
	response := h.UserHandler.GetUserByEmail(ctx, req.Email)
	
	if !response.Success {
		return &pb.GetSecurityQuestionResponse{
			Success: false,
			Message: "User with this email not found",
		}, nil
	}
	
	user, ok := response.Data.(models.User)
	if !ok {
		return &pb.GetSecurityQuestionResponse{
			Success: false,
			Message: "Failed to process user data",
		}, nil
	}
	
	return &pb.GetSecurityQuestionResponse{
		Success:          true,
		Message:          "Security question retrieved successfully",
		SecurityQuestion: user.SecurityQuestion,
		UserId:           user.ID,
		Email:            user.Email,
	}, nil
}

func (h *UserGrpcHandler) ValidateSecurityAnswer(ctx context.Context, req *pb.ValidateSecurityAnswerRequest) (*pb.ValidateSecurityAnswerResponse, error) {
	response := h.UserHandler.GetUserById(ctx, req.UserId)
	
	if !response.Success {
		return &pb.ValidateSecurityAnswerResponse{
			Success: false,
			Message: "User not found",
		}, nil
	}
	
	user, ok := response.Data.(models.User)
	if !ok {
		return &pb.ValidateSecurityAnswerResponse{
			Success: false,
			Message: "Failed to process user data",
		}, nil
	}
	
	// Accounts without a stored answer (Google sign-in) must not match a blank one.
	stored := strings.TrimSpace(user.SecurityAnswer)
	if stored != "" && strings.EqualFold(stored, strings.TrimSpace(req.Answer)) {
		return &pb.ValidateSecurityAnswerResponse{
			Success: true,
			Message: "Security answer validated successfully",
		}, nil
	}
	
	return &pb.ValidateSecurityAnswerResponse{
		Success: false,
		Message: "Incorrect security answer",
	}, nil
}

func (h *UserGrpcHandler) ResetPassword(ctx context.Context, req *pb.ResetPasswordRequest) (*pb.ResetPasswordResponse, error) {
	if req.NewPassword != req.ConfirmPassword {
		return &pb.ResetPasswordResponse{
			Success: false,
			Message: "New password and confirmation do not match",
		}, nil
	}
	
	isValid, errMsg := utils.ValidatePassword(req.NewPassword)
	if !isValid {
		return &pb.ResetPasswordResponse{
			Success: false,
			Message: errMsg,
		}, nil
	}
	
	response := h.UserHandler.GetUserById(ctx, req.UserId)
	if !response.Success {
		return &pb.ResetPasswordResponse{
			Success: false,
			Message: "User not found",
		}, nil
	}
	
	user, ok := response.Data.(models.User)
	if !ok {
		return &pb.ResetPasswordResponse{
			Success: false,
			Message: "Failed to process user data",
		}, nil
	}
	
	hashedPassword, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		return &pb.ResetPasswordResponse{
			Success: false,
			Message: "Failed to hash password",
		}, nil
	}
	
	user.Password = hashedPassword
	user.UpdatedAt = time.Now()
	
	updateResponse := h.UserHandler.UserRepo.UpdateUser(ctx, user)
	if !updateResponse.Success {
		return &pb.ResetPasswordResponse{
			Success: false,
			Message: "Failed to update password",
		}, nil
	}
	
	return &pb.ResetPasswordResponse{
		Success: true,
		Message: "Password has been reset successfully",
	}, nil
}