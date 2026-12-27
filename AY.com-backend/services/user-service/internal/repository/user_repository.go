package repository

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"time"

	"gitHub.com/Aldriczz/AY.com-backend/common/models"
	pb_user "gitHub.com/Aldriczz/AY.com-backend/common/proto/user"
	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

var ErrUserNotFound = errors.New("user not found")

// lookupMessage tells a user who does not exist from a database that did not answer.
func lookupMessage(err error) string {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrUserNotFound.Error()
	}
	return "failed to look up the user"
}

type UserRepository struct {
	DB *gorm.DB
	logger utils.Logger
}

func NewUserRepository(db *gorm.DB, logger utils.Logger) *UserRepository {
	return &UserRepository{
		DB: db,
		logger : logger,
	}
}

func (r *UserRepository) GetAllUsers(ctx context.Context) utils.ResponseFormat {
	var users []models.User
	result := r.DB.WithContext(ctx).Find(&users)

	if result.Error != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to get all users",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully retrieved all users",
		Data:    users,
	}
}

func (r *UserRepository) GetTopThreeUsersByFollowers(ctx context.Context) utils.ResponseFormat {
	var users []models.User
	result := r.DB.WithContext(ctx).Order("followers_count DESC").Limit(3).Find(&users)

	if result.Error != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to get top three users",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully retrieved top three users",
		Data:    users,
	}
}

func (r *UserRepository) GetUsersByIds(ctx context.Context, userIds []string) utils.ResponseFormat {
	var users []models.User

	for _, userId := range userIds {
		var user models.User
		result := r.DB.WithContext(ctx).Where("id = ?", userId).First(&user)
		if result.Error != nil {
			return utils.ResponseFormat{
				Success: false,
				Message: "Failed to get user by id",
				Data:    nil,
			}
		} else {
			users = append(users, user)
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully retrieved all users by ids",
		Data:    users,
	}
}

func (r *UserRepository) GetUserByEmail(ctx context.Context, email string) utils.ResponseFormat {
	var user models.User
	result := r.DB.WithContext(ctx).Where("email = ?", email).First(&user)
	if result.Error != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: lookupMessage(result.Error),
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully retrieved user by email",
		Data:    user,
	}
}

func (r *UserRepository) GetUserById(ctx context.Context, id string) utils.ResponseFormat {
	var user models.User
	result := r.DB.WithContext(ctx).Where("id = ?", id).First(&user)
	fmt.Println("REPO user: ", user.ID)
	if result.Error != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: lookupMessage(result.Error),
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully retrieved user by email",
		Data:    user,
	}
}

func (r *UserRepository) GetUserByUsername(ctx context.Context, username string) utils.ResponseFormat {
	var user models.User
	result := r.DB.WithContext(ctx).Where("username = ?", username).First(&user)
	if result.Error != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to get user by username",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully retrieved user by username",
		Data:    user,
	}
}

func (r *UserRepository) CreateUser(ctx context.Context, user models.User) utils.ResponseFormat {
	result := r.DB.WithContext(ctx).Create(&user)
	fmt.Println("REPO user: ", result.Error)
	if result.Error != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to create user",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully created user",
		Data:    user,
	}
}

func (r *UserRepository) UpdateUser(ctx context.Context, user models.User) utils.ResponseFormat {
	result := r.DB.WithContext(ctx).Save(&user)
	if result.Error != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to update user",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully updated user",
		Data:    user,
	}
}

func (r *UserRepository) FollowUser(ctx context.Context, followReq models.FollowRelationship) utils.ResponseFormat {
	tx := r.DB.WithContext(ctx).Begin()

	var existingFollow models.FollowRelationship
	result := tx.Where("follower_id = ? AND following_id = ?", followReq.FollowerID, followReq.FollowingID).First(&existingFollow)

	if result.Error == nil {
		if err := tx.Delete(&existingFollow).Error; err != nil {
			tx.Rollback()
			return utils.ResponseFormat{
				Success: false,
				Message: "Failed to unfollow user",
				Data:    nil,
			}
		}

		if err := tx.Model(&models.User{}).Where("id = ?", followReq.FollowingID).
			UpdateColumn("followers_count", gorm.Expr("followers_count - 1")).Error; err != nil {
			tx.Rollback()
			return utils.ResponseFormat{
				Success: false,
				Message: "Failed to update followers count",
				Data:    nil,
			}
		}

		if err := tx.Model(&models.User{}).Where("id = ?", followReq.FollowerID).
			UpdateColumn("following_count", gorm.Expr("following_count - 1")).Error; err != nil {
			tx.Rollback()
			return utils.ResponseFormat{
				Success: false,
				Message: "Failed to update following count",
				Data:    nil,
			}
		}

		tx.Commit()
		return utils.ResponseFormat{
			Success: true,
			Message: "Successfully unfollowed user",
			Data:    nil,
		}
	}

	if err := tx.Create(&followReq).Error; err != nil {
		tx.Rollback()
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to follow user",
			Data:    nil,
		}
	}

	if err := tx.Model(&models.User{}).Where("id = ?", followReq.FollowingID).
		UpdateColumn("followers_count", gorm.Expr("followers_count + 1")).Error; err != nil {
		tx.Rollback()
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to update followers count",
			Data:    nil,
		}
	}

	if err := tx.Model(&models.User{}).Where("id = ?", followReq.FollowerID).
		UpdateColumn("following_count", gorm.Expr("following_count + 1")).Error; err != nil {
		tx.Rollback()
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to update following count",
			Data:    nil,
		}
	}

	tx.Commit()
	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully followed user",
		Data:    followReq,
	}
}

func (r *UserRepository) IsUserFollowing(ctx context.Context, followerID, followingID string) bool {
	var existingFollow models.FollowRelationship
	result := r.DB.WithContext(ctx).Where("follower_id = ? AND following_id = ?", followerID, followingID).First(&existingFollow)
	return result.Error == nil
}

func (r *UserRepository) GetFollowedUsers(ctx context.Context, userId string) utils.ResponseFormat {
	var followRelationships []models.FollowRelationship

	if err := r.DB.WithContext(ctx).Where("follower_id = ?", userId).Find(&followRelationships).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to fetch followed users",
			Data:    nil,
		}
	}

	if len(followRelationships) == 0 {
		return utils.ResponseFormat{
			Success: true,
			Message: "User is not following anyone",
			Data:    []string{},
		}
	}

	followingIDs := make([]string, len(followRelationships))
	for i, relation := range followRelationships {
		followingIDs[i] = relation.FollowingID
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully fetched followed users",
		Data:    followingIDs,
	}
}

func (r *UserRepository) BlockUser(ctx context.Context, blockReq models.BlockedUser) utils.ResponseFormat {
	var existingBlock models.BlockedUser
	result := r.DB.Where("blocker_user_id = ? AND blocked_user_id = ?", blockReq.BlockerUserID, blockReq.BlockedUserID).First(&existingBlock)
	if result.RowsAffected > 0 {
		return utils.ResponseFormat{
			Success: false,
			Message: "User is already blocked",
			Data:    nil,
		}
	}

	var blocker, blocked models.User
	if err := r.DB.First(&blocker, "id = ?", blockReq.BlockerUserID).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Blocker user not found",
			Data:    nil,
		}
	}

	if err := r.DB.First(&blocked, "id = ?", blockReq.BlockedUserID).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "User to block not found",
			Data:    nil,
		}
	}

	if err := r.DB.Create(&blockReq).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to block user: " + err.Error(),
			Data:    nil,
		}
	}

	r.DB.Where("follower_id = ? AND following_id = ?", blockReq.BlockerUserID, blockReq.BlockedUserID).Delete(&models.FollowRelationship{})
	r.DB.Where("follower_id = ? AND following_id = ?", blockReq.BlockedUserID, blockReq.BlockerUserID).Delete(&models.FollowRelationship{})

	return utils.ResponseFormat{
		Success: true,
		Message: "User blocked successfully",
		Data:    blockReq,
	}
}

func (r *UserRepository) GetBlockedUsers(ctx context.Context, userId string) utils.ResponseFormat {
	var blockedUsers []models.BlockedUser

	result := r.DB.WithContext(ctx).
		Preload("BlockedUser").
		Where("blocker_user_id = ?", userId).
		Find(&blockedUsers)

	if result.Error != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to get blocked users",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully retrieved blocked users",
		Data:    blockedUsers,
	}
}

func (r *UserRepository) GetReportedUsers(ctx context.Context) utils.ResponseFormat {
	var reportedUsers []models.UserReport

	result := r.DB.WithContext(ctx).
		Preload("ReportedUser").Where("status = ?", "pending").
		Find(&reportedUsers)

	if result.Error != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to get reported users",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully retrieved reported users",
		Data:    reportedUsers,
	}
}

func (r *UserRepository) UnblockUser(ctx context.Context, blockerUserId string, blockedUserId string) utils.ResponseFormat {
	result := r.DB.WithContext(ctx).
		Where("blocker_user_id = ? AND blocked_user_id = ?", blockerUserId, blockedUserId).
		Delete(&models.BlockedUser{})

	if result.Error != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to unblock user",
			Data:    nil,
		}
	}

	if result.RowsAffected == 0 {
		return utils.ResponseFormat{
			Success: false,
			Message: "Block relationship not found",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully unblocked user",
		Data:    nil,
	}
}

func (r *UserRepository) IsUserBlocked(ctx context.Context, blockerUserId string, blockedUserId string) bool {
	var block models.BlockedUser
	result := r.DB.WithContext(ctx).
		Where("blocker_user_id = ? AND blocked_user_id = ?", blockerUserId, blockedUserId).
		First(&block)

	return result.Error == nil
}

func (r *UserRepository) IsUserReported(ctx context.Context, reporterUserId string, reportedUserId string) bool {
	var report models.ReportUserRequest
	result := r.DB.WithContext(ctx).
		Where("reporter_id = ? AND reported_user_id = ?", reporterUserId, reportedUserId).
		First(&report)

	return result.Error == nil
}

func (r *UserRepository) ReportUser(ctx context.Context, reportReq models.UserReport) utils.ResponseFormat {
	tx := r.DB.WithContext(ctx).Begin()

	var reporterUser, reportedUser models.User
	if err := tx.Where("id = ?", reportReq.ReporterID).First(&reporterUser).Error; err != nil {
		tx.Rollback()
		return utils.ResponseFormat{
			Success: false,
			Message: "Reporter user not found",
			Data:    nil,
		}
	}

	if err := tx.Where("id = ?", reportReq.ReportedUserID).First(&reportedUser).Error; err != nil {
		tx.Rollback()
		return utils.ResponseFormat{
			Success: false,
			Message: "User to report not found",
			Data:    nil,
		}
	}

	if err := tx.Create(&reportReq).Error; err != nil {
		tx.Rollback()
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to report user: " + err.Error(),
			Data:    nil,
		}
	}

	tx.Commit()
	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully reported user",
		Data:    reportReq,
	}
}

func (r *UserRepository) GetUserReports(ctx context.Context, status string) utils.ResponseFormat {
	var reports []models.UserReport

	query := r.DB.WithContext(ctx)

	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Find(&reports).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to get user reports",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully retrieved user reports",
		Data:    reports,
	}
}

func (r *UserRepository) GetUserPremiumRequests(ctx context.Context, status string) utils.ResponseFormat {
	var reports []models.UserReport

	query := r.DB.WithContext(ctx).Preload("ReportedUser")

	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Find(&reports).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to get user reports",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully retrieved user reports",
		Data:    reports,
	}
}

func (r *UserRepository) UpdateReportStatus(ctx context.Context, reportId string, status string) utils.ResponseFormat {
	result := r.DB.WithContext(ctx).
		Model(&models.UserReport{}).
		Where("report_id = ?", reportId).
		Update("status", status)

	if result.Error != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to update report status: " + result.Error.Error(),
			Data:    nil,
		}
	}

	if result.RowsAffected == 0 {
		return utils.ResponseFormat{
			Success: false,
			Message: "Report not found",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Report status updated successfully",
		Data:    nil,
	}
}

func (r *UserRepository) BanUser(ctx context.Context, userId string, requesterID string) utils.ResponseFormat {
	var requester models.User
	if err := r.DB.WithContext(ctx).Where("id = ?", requesterID).First(&requester).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Requester not found",
			Data:    nil,
		}
	}

	if !requester.IsAdmin {
		return utils.ResponseFormat{
			Success: false,
			Message: "Only admins can ban users",
			Data:    nil,
		}
	}

	result := r.DB.WithContext(ctx).
		Model(&models.User{}).
		Where("id = ?", userId).
		Update("is_banned", true)

	if result.Error != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to ban user: " + result.Error.Error(),
			Data:    nil,
		}
	}

	if result.RowsAffected == 0 {
		return utils.ResponseFormat{
			Success: false,
			Message: "User not found",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "User banned successfully",
		Data:    nil,
	}
}

func (r *UserRepository) UnbanUser(ctx context.Context, userId string, requesterID string) utils.ResponseFormat {
	var requester models.User
	if err := r.DB.WithContext(ctx).Where("id = ?", requesterID).First(&requester).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Requester not found",
			Data:    nil,
		}
	}

	if !requester.IsAdmin {
		return utils.ResponseFormat{
			Success: false,
			Message: "Only admins can unban users",
			Data:    nil,
		}
	}

	result := r.DB.WithContext(ctx).
		Model(&models.User{}).
		Where("id = ?", userId).
		Update("is_banned", false)

	if result.Error != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to unban user: " + result.Error.Error(),
			Data:    nil,
		}
	}

	if result.RowsAffected == 0 {
		return utils.ResponseFormat{
			Success: false,
			Message: "User not found",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "User unbanned successfully",
		Data:    nil,
	}
}

func (r *UserRepository) GetUserPreferences(ctx context.Context, userId string) utils.ResponseFormat {
	var preferences models.UserPreference
	result := r.DB.WithContext(ctx).Where("user_id = ?", userId).First(&preferences)

	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			preferences = models.UserPreference{
				PreferenceID: uuid.New().String(),
				UserID:       userId,
				FontSize:     "medium",
				FontColor:    "default",
				CreatedAt:    time.Now(),
				UpdatedAt:    time.Now(),
			}

			createResult := r.DB.WithContext(ctx).Create(&preferences)
			if createResult.Error != nil {
				return utils.ResponseFormat{
					Success: false,
					Message: "Failed to create user preferences: " + createResult.Error.Error(),
					Data:    nil,
				}
			}

			return utils.ResponseFormat{
				Success: true,
				Message: "Default user preferences created",
				Data:    preferences,
			}
		}

		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to get user preferences: " + result.Error.Error(),
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "User preferences retrieved successfully",
		Data:    preferences,
	}
}

func (r *UserRepository) UpdateUserPreferences(ctx context.Context, preferences models.UserPreference) utils.ResponseFormat {
	var existingPreferences models.UserPreference
	result := r.DB.WithContext(ctx).Where("user_id = ?", preferences.UserID).First(&existingPreferences)

	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			createResult := r.DB.WithContext(ctx).Create(&preferences)
			if createResult.Error != nil {
				return utils.ResponseFormat{
					Success: false,
					Message: "Failed to create user preferences: " + createResult.Error.Error(),
					Data:    nil,
				}
			}

			return utils.ResponseFormat{
				Success: true,
				Message: "User preferences created successfully",
				Data:    preferences,
			}
		}

		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to get existing user preferences: " + result.Error.Error(),
			Data:    nil,
		}
	}

	existingPreferences.FontSize = preferences.FontSize
	existingPreferences.FontColor = preferences.FontColor
	existingPreferences.UpdatedAt = time.Now()

	updateResult := r.DB.WithContext(ctx).Save(&existingPreferences)
	if updateResult.Error != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to update user preferences: " + updateResult.Error.Error(),
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "User preferences updated successfully",
		Data:    existingPreferences,
	}
}

func (r *UserRepository) ListPremiumRequests(ctx context.Context) utils.ResponseFormat {
    var requests []models.PremiumRequest
    result := r.DB.WithContext(ctx).Preload("User").Find(&requests)

    if result.Error != nil {
        return utils.ResponseFormat{
            Success: false,
            Message: "Failed to get premium requests",
            Data:    nil,
        }
    }

    return utils.ResponseFormat{
        Success: true,
        Message: "Successfully retrieved premium requests",
        Data:    requests,
    }
}

func (r *UserRepository) UpdatePremiumRequestStatus(ctx context.Context, requestId string, status string) utils.ResponseFormat {
	tx := r.DB.WithContext(ctx).Begin()

	result := tx.Model(&models.PremiumRequest{}).
		Where("request_id = ?", requestId).
		Update("status", status)

	if result.Error != nil {
		tx.Rollback()
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to update premium request status: " + result.Error.Error(),
			Data:    nil,
		}
	}

	if result.RowsAffected == 0 {
		tx.Rollback()
		return utils.ResponseFormat{
			Success: false,
			Message: "Premium request not found",
			Data:    nil,
		}
	}

	if status == "approved" {
		var premiumRequest models.PremiumRequest
		if err := tx.Where("request_id = ?", requestId).First(&premiumRequest).Error; err != nil {
			tx.Rollback()
			return utils.ResponseFormat{
				Success: false,
				Message: "Failed to find premium request: " + err.Error(),
				Data:    nil,
			}
		}

		if err := tx.Model(&models.User{}).
			Where("id = ?", premiumRequest.UserID).
			Update("is_verified", true).Error; err != nil {
			tx.Rollback()
			return utils.ResponseFormat{
				Success: false,
				Message: "Failed to update user premium status: " + err.Error(),
				Data:    nil,
			}
		}
	}

	tx.Commit()

	return utils.ResponseFormat{
		Success: true,
		Message: fmt.Sprintf("Premium request %s successfully", status),
		Data:    nil,
	}
}

func (r *UserRepository) GetPremiumRequests(ctx context.Context, status string) utils.ResponseFormat {
	var premiumRequests []models.PremiumRequest
	query := r.DB.WithContext(ctx).Preload("User")

	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Find(&premiumRequests).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to get premium requests: " + err.Error(),
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully retrieved premium requests",
		Data:    premiumRequests,
	}
}

func (r *UserRepository) CreatePremiumRequest(ctx context.Context, req *models.PremiumRequest) utils.ResponseFormat {
	result := r.DB.WithContext(ctx).Create(&req)
	if result.Error != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to created premium request",
			Data:    nil,
		}
	}
	r.logger.Info("CreatePremiumRequest")
	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully created premium request",
		Data:    nil,
	}
}


func (r *UserRepository) GetPaginatedUsers(ctx context.Context, req *pb_user.GetPaginatedUsersRequest) utils.ResponseFormat {
	var users []models.User
	var totalCount int64

	query := r.DB.WithContext(ctx).Model(&models.User{})

	var initialPool []models.User
	const poolLimit = 100
	if err := query.Order("users.created_at DESC").Limit(poolLimit).Find(&initialPool).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to get user pool",
			Data:    nil,
		}
	}

	if req.Query != "" {
		type ScoredUser struct {
			User  models.User
			Score float64
		}

		var scoredUsers []ScoredUser
		for _, u := range initialPool {
			usernameScore := utils.NormalizedDamerauLevenshtein(req.Query, u.Username) * 1.5
			displayNameScore := utils.NormalizedDamerauLevenshtein(req.Query, u.Name)
			fuzzyUsername := utils.TokenizedFuzzySearch(req.Query, u.Username, 0.7)
			fuzzyDisplayName := utils.TokenizedFuzzySearch(req.Query, u.Name, 0.7)
			
			bestExactScore := math.Max(usernameScore, displayNameScore)
			
			if fuzzyUsername || fuzzyDisplayName {
				bestExactScore = math.Max(bestExactScore, 0.8)
			}
			
			if bestExactScore > 0.3 {
				scoredUsers = append(scoredUsers, ScoredUser{User: u, Score: bestExactScore})
			}
		}

		sort.Slice(scoredUsers, func(i, j int) bool {
			return scoredUsers[i].Score > scoredUsers[j].Score
		})

		start := (req.Page - 1) * req.PageSize
		end := start + req.PageSize
		if start > int32(len(scoredUsers)) {
			start = int32(len(scoredUsers))
		}
		if end > int32(len(scoredUsers)) {
			end = int32(len(scoredUsers))
		}

		users = make([]models.User, 0)
		for _, scored := range scoredUsers[start:end] {
			users = append(users, scored.User)
		}

		totalCount = int64(len(scoredUsers))
	} else {
		offset := (req.Page - 1) * req.PageSize
		if err := query.Offset(int(offset)).Limit(int(req.PageSize)).Order("users.created_at DESC").Find(&users).Error; err != nil {
			return utils.ResponseFormat{
				Success: false,
				Message: "Failed to get paginated users",
				Data:    nil,
			}
		}

		if err := query.Count(&totalCount).Error; err != nil {
			return utils.ResponseFormat{
				Success: false,
				Message: "Failed to count threads",
				Data:    nil,
			}
		}
	}

	hasMore := int64((req.Page-1)*req.PageSize+int32(len(users))) < totalCount

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully retrieved paginated users",
		Data: map[string]interface{}{
			"users":     users,
			"total_count": totalCount,
			"has_more":    hasMore,
		},
	}
}