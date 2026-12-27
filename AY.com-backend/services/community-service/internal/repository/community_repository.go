package repository

import (
	"context"
	"errors"
	"math"

	"gitHub.com/Aldriczz/AY.com-backend/common/models"
	pb "gitHub.com/Aldriczz/AY.com-backend/common/proto/community"
	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// lookupMessage tells a record that does not exist from a database that did not answer.
func lookupMessage(err error, notFound string) string {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return notFound
	}
	return "Failed to load the request"
}

type CommunityRepository struct {
	DB *gorm.DB
}

func NewCommunityRepository(db *gorm.DB) *CommunityRepository {
	return &CommunityRepository{
		DB: db,
	}
}

func (r *CommunityRepository) GetAllCommunities(ctx context.Context, req *pb.GetAllCommunitiesRequest) utils.ResponseFormat {
	var communities []models.Community
	var totalCount int64

	query := r.DB.WithContext(ctx).Model(&models.Community{})
	
	if req.CategoryId != "" {
		query = query.Where("category_id = ?", req.CategoryId)
	}
	
	if req.SearchQuery != "" {
		searchPattern := "%" + req.SearchQuery + "%"
		query = query.Where("name ILIKE ? OR description ILIKE ?", searchPattern, searchPattern)
	}
	
	if err := query.Count(&totalCount).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to count communities",
			Data:    nil,
		}
	}

	limit := int(req.Limit)
	if limit <= 0 {
		limit = 10
	}

	offset := int(req.Page - 1) * limit
	if offset < 0 {
		offset = 0
	}

	query = query.Where("status = ?", "approved")
	
	if err := query.Preload("CategoryInfo").Offset(int(offset)).Limit(int(limit)).Order("created_at DESC").Find(&communities).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to get communities",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully retrieved communities",
		Data: map[string]interface{}{
			"communities": communities,
			"total_pages": int32(math.Ceil(float64(totalCount) / float64(req.Limit))),
		},
	}
}

func (r *CommunityRepository) GetAllPendingCommunities(ctx context.Context, req *pb.GetAllCommunitiesRequest) utils.ResponseFormat {
	var communities []models.Community
	var totalCount int64

	query := r.DB.WithContext(ctx).Model(&models.Community{})
	
	if err := query.Count(&totalCount).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to count pending communities",
			Data:    nil,
		}
	}

	query = query.Where("status = ?", "pending")
	
	if err := query.Preload("CategoryInfo").Order("created_at DESC").Find(&communities).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to get communities",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully retrieved communities",
		Data: communities,
	}
}

func (r *CommunityRepository) GetCommunityById(ctx context.Context, id string) utils.ResponseFormat {
	var community models.Community
	result := r.DB.WithContext(ctx).Preload("CategoryInfo").Where("community_id = ?", id).First(&community)

	if result.Error != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to get community by id",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully retrieved community by id",
		Data:    community,
	}
}

func (r *CommunityRepository) CreateCommunity(ctx context.Context, community models.Community) utils.ResponseFormat {
	if err := r.DB.WithContext(ctx).Create(&community).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to create community",
			Data:    nil,
		}
	}

	member := models.CommunityMember{
		ComunityMemberID:          uuid.New().String(),
		CommunityID: community.ID,
		UserID:      community.CreatorID,
		Role:        "owner",
	}
	
	if err := r.DB.WithContext(ctx).Create(&member).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to add creator as admin",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully created community",
		Data:    community,
	}
}

func (r *CommunityRepository) LeaveCommunity(ctx context.Context, req *pb.LeaveCommunityRequest) utils.ResponseFormat {
	var member models.CommunityMember
	if err := r.DB.WithContext(ctx).Where("community_id = ? AND user_id = ?", 
		req.CommunityId, req.UserId).First(&member).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "User is not a member of this community",
			Data:    nil,
		}
	}

	if err := r.DB.WithContext(ctx).Delete(&member).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to leave community",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully left community",
		Data:    nil,
	}
}

func (r *CommunityRepository) GetCommunityMemberById(ctx context.Context, communityId string, memberId string) utils.ResponseFormat {
	var member models.CommunityMember
	if err := r.DB.WithContext(ctx).Where("community_id = ? AND user_id = ?", communityId, memberId).First(&member).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Member not found",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully retrieved member",
		Data:    member,
	}
}

func (r *CommunityRepository) GetAllCommunityMembers(ctx context.Context, req *pb.GetAllCommunityMembersRequest) (utils.ResponseFormat) {
	var members []models.CommunityMember
	query := r.DB.WithContext(ctx).Where("community_id = ?", req.CommunityId)

	if err := query.Find(&members).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to get community members",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully retrieved community members",
		Data:    members,
	}
}

func (r *CommunityRepository) UpdateMemberRole(ctx context.Context, req *pb.UpdateMemberRoleRequest) utils.ResponseFormat {
	var member models.CommunityMember
	if err := r.DB.WithContext(ctx).Where("id = ?", req.MemberId).First(&member).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Member not found",
			Data:    nil,
		}
	}

	member.Role = req.NewRole
	if err := r.DB.WithContext(ctx).Save(&member).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to update member role",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully updated member role",
		Data:    member,
	}
}

func (r *CommunityRepository) CreateJoinRequest(ctx context.Context, req *pb.CreateJoinRequestRequest) utils.ResponseFormat {
	var community models.Community
	if err := r.DB.WithContext(ctx).Where("community_id = ?", req.CommunityId).First(&community).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Community not found",
			Data:    nil,
		}
	}

	var existingMember models.CommunityMember
	memberCheck := r.DB.WithContext(ctx).Where("member_id = ? AND user_id = ?", 
		req.CommunityId, req.UserId).First(&existingMember)
	if memberCheck.Error == nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "User is already a member of this community",
			Data:    nil,
		}
	}

	var existingRequest models.JoinRequest
	requestCheck := r.DB.WithContext(ctx).Where("request_id = ? AND user_id = ? AND status = ?", 
		req.CommunityId, req.UserId, "pending").First(&existingRequest)
	if requestCheck.Error == nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Join request already exists",
			Data:    nil,
		}
	}

	joinRequest := models.JoinRequest{
		JoinRequestID:          uuid.New().String(),
		CommunityID: req.CommunityId,
		UserID:      req.UserId,
		Status:      "pending",
	}

	if err := r.DB.WithContext(ctx).Create(&joinRequest).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to create join request",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully created join request",
		Data:    joinRequest,
	}
}

func (r *CommunityRepository) ApproveJoinRequest(ctx context.Context, req *pb.ApproveJoinRequestRequest) utils.ResponseFormat {
	var joinRequest models.JoinRequest
	if err := r.DB.WithContext(ctx).Where("request_id = ?", req.RequestId).First(&joinRequest).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: lookupMessage(err, "Join request not found"),
			Data:    nil,
		}
	}

	joinRequest.Status = "approved"
	if err := r.DB.WithContext(ctx).Save(&joinRequest).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to approve join request",
			Data:    nil,
		}
	}

	member := models.CommunityMember{
		ComunityMemberID:          uuid.New().String(),
		CommunityID: joinRequest.CommunityID,
		UserID:      joinRequest.UserID,
		Role:        "member",
	}

	if err := r.DB.WithContext(ctx).Create(&member).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to add user as member",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully approved join request",
		Data:    joinRequest,
	}
}

func (r *CommunityRepository) RejectJoinRequest(ctx context.Context, req *pb.RejectJoinRequestRequest) utils.ResponseFormat {
	var joinRequest models.JoinRequest
	if err := r.DB.WithContext(ctx).Where("request_id = ?", req.RequestId).First(&joinRequest).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: lookupMessage(err, "Join request not found"),
			Data:    nil,
		}
	}

	joinRequest.Status = "rejected"
	if err := r.DB.WithContext(ctx).Save(&joinRequest).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to reject join request",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully rejected join request",
		Data:    joinRequest,
	}
}

func (r *CommunityRepository) ApproveCommunityRequest(ctx context.Context, req *pb.ApproveCommunityRequestRequest) utils.ResponseFormat {
	var community models.Community
	if err := r.DB.WithContext(ctx).Where("community_id = ?", req.CommunityId).First(&community).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: lookupMessage(err, "Community not found"),
			Data:    nil,
		}
	}

	community.Status = "approved"
	if err := r.DB.WithContext(ctx).Save(&community).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to approve community request",
			Data:    nil,
		}
	}
	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully approved community request",
		Data:    nil,
	}
}

func (r *CommunityRepository) RejectCommunityRequest(ctx context.Context, req *pb.RejectCommunityRequestRequest) utils.ResponseFormat {
	var community models.Community
	if err := r.DB.WithContext(ctx).Where("community_id = ?", req.CommunityId).First(&community).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: lookupMessage(err, "Community not found"),
			Data:    nil,
		}
	}

	community.Status = "rejected"
	if err := r.DB.WithContext(ctx).Save(&community).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to reject community request",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully rejected community request",
		Data:    nil,
	}
}

func (r *CommunityRepository) GetAllJoinRequests(ctx context.Context, req *pb.GetAllJoinRequestsRequest) (utils.ResponseFormat, int32) {
	var requests []models.JoinRequest
	query := r.DB.WithContext(ctx).Where("community_id = ?", req.CommunityId)

	query = query.Where("status = ?", "pending")

	var total int64
	if err := query.Model(&models.JoinRequest{}).Count(&total).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to count join requests",
			Data:    nil,
		}, 0
	}

	limit := int(req.Limit)
	if limit <= 0 {
		limit = 10
	}

	offset := int(req.Page - 1) * limit
	if offset < 0 {
		offset = 0
	}

	query = query.Limit(limit).Offset(offset)

	if err := query.Find(&requests).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to get join requests",
			Data:    nil,
		}, 0
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully retrieved join requests",
		Data:    requests,
	}, int32(total)
}

func (r *CommunityRepository) GetUserJoinedCommunities(ctx context.Context, req *pb.GetUserJoinedCommunitiesRequest) (utils.ResponseFormat, int32) {
	var communities []models.Community
	query := r.DB.WithContext(ctx).
		Joins("JOIN community_members ON communities.community_id = community_members.community_id").
		Where("community_members.user_id = ?", req.UserId)

	var total int64
	if err := query.Model(&models.Community{}).Count(&total).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to count user communities",
			Data:    nil,
		}, 0
	}

	offset := int(req.Page - 1) * int(req.Limit)
	if offset < 0 {
		offset = 0
	}

	if req.CategoryId != "" {
		query = query.Where("category_id = ?", req.CategoryId)
	}
	
	if req.SearchQuery != "" {
		searchPattern := "%" + req.SearchQuery + "%"
		query = query.Where("name ILIKE ? OR description ILIKE ?", searchPattern, searchPattern)
	}

	query = query.Where("status = ?", "approved")

	if err := query.Preload("CategoryInfo").Limit(int(req.Limit)).Offset(offset).Find(&communities).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to get user communities",
			Data:    nil,
		}, 0
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully retrieved user communities",
		Data:    communities,
	}, int32(math.Ceil(float64(total) / float64(req.Limit)))
}

func (r *CommunityRepository) GetUserPendingRequests(ctx context.Context, req *pb.GetUserPendingRequestsRequest) (utils.ResponseFormat, int32) {
	var communities []models.Community
	query := r.DB.WithContext(ctx).
		Joins("JOIN join_requests ON communities.community_id = join_requests.community_id").
		Where("join_requests.user_id = ? AND join_requests.status = ?", req.UserId, "pending")

	var total int64
	if err := query.Model(&models.Community{}).Count(&total).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to count pending requests",
			Data:    nil,
		}, 0
	}

	offset := int(req.Page - 1) * int(req.Limit)
	if offset < 0 {
		offset = 0
	}

	if req.CategoryId != "" {
		query = query.Where("category_id = ?", req.CategoryId)
	}
	
	if req.SearchQuery != "" {
		searchPattern := "%" + req.SearchQuery + "%"
		query = query.Where("name ILIKE ? OR description ILIKE ?", searchPattern, searchPattern)
	}

	if err := query.Preload("CategoryInfo").Limit(int(req.Limit)).Offset(offset).Find(&communities).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to get communities with pending requests",
			Data:    nil,
		}, 0
	}

	return utils.ResponseFormat{
			Success: true,
			Message: "Successfully retrieved communities with pending requests",
			Data:    communities,
		}, int32(math.Ceil(float64(total) / float64(req.Limit)))
}

func (r *CommunityRepository) GetCommunityMemberCount(ctx context.Context, communityId string) utils.ResponseFormat {
	var count int64
	if err := r.DB.WithContext(ctx).Model(&models.CommunityMember{}).
		Where("community_id = ?", communityId).Count(&count).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to get community member count",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully retrieved community member count",
		Data:    count,
	}
}

func (r *CommunityRepository) GetCommunityMembersByRole(ctx context.Context, communityId string, role string, page, limit int32, searchQuery string) (utils.ResponseFormat, int32) {
	var members []models.CommunityMember
	query := r.DB.WithContext(ctx).Where("community_id = ?", communityId)
	
	if role != "" {
		query = query.Where("role = ?", role)
	}
	
	if searchQuery != "" {
		query = query.Joins("JOIN users ON users.id = community_members.user_id").
			Where("users.username ILIKE ? OR users.full_name ILIKE ?", 
				"%"+searchQuery+"%", "%"+searchQuery+"%")
	}

	var total int64
	if err := query.Model(&models.CommunityMember{}).Count(&total).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to count members by role",
			Data:    nil,
		}, 0
	}

	offset := int(page - 1) * int(limit)
	if offset < 0 {
		offset = 0
	}

	if err := query.Limit(int(limit)).Offset(offset).Find(&members).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to get members by role",
			Data:    nil,
		}, 0
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully retrieved members by role",
		Data:    members,
	}, int32(total)
}

func (r *CommunityRepository) CheckMemberStatus(ctx context.Context, communityId string, userId string) utils.ResponseFormat {
	var member models.CommunityMember
	
	if err := r.DB.WithContext(ctx).Where("community_id = ? AND user_id = ?", 
		communityId, userId).First(&member).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "User is not a member of this community",
			Data:    nil,
		}
	}
	
	return utils.ResponseFormat{
		Success: true,
		Message: "User is a community member",
		Data:    member,
	}
}

func (r *CommunityRepository) CheckJoinRequest(ctx context.Context, communityId string, userId string) utils.ResponseFormat {
	var request models.JoinRequest
	
	if err := r.DB.WithContext(ctx).Where("community_id = ? AND user_id = ?", 
		communityId, userId).Order("created_at DESC").First(&request).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "No join request found",
			Data:    nil,
		}
	}
	
	return utils.ResponseFormat{
		Success: true,
		Message: "Join request found",
		Data:    request,
	}
}

func (r *CommunityRepository) CreateCategory(ctx context.Context, req *pb.CreateCategoryRequest) utils.ResponseFormat {
	category := models.CommunityCategory{
		CommunityCategoryID:        uuid.New().String(),
		Name:      req.CategoryName,
	}

	if err := r.DB.WithContext(ctx).Create(&category).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to create category: " + err.Error(),
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully created category",
		Data:    category,
	}
}

func (r *CommunityRepository) GetCategoryById(ctx context.Context, id string) utils.ResponseFormat {
	var category models.CommunityCategory
	if err := r.DB.WithContext(ctx).Where("category_id = ?", id).First(&category).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to get category by id",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully retrieved category by id",
		Data:    category,
	}
}

func (r *CommunityRepository) UpdateCategory(ctx context.Context, req *pb.UpdateCategoryRequest) utils.ResponseFormat {
	var category models.CommunityCategory
	if err := r.DB.WithContext(ctx).Where("category_id = ?", req.CategoryId).First(&category).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Category not found",
			Data:    nil,
		}
	}

	if req.CategoryName != "" {
		category.Name = req.CategoryName
	}

	if err := r.DB.WithContext(ctx).Save(&category).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to update category",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully updated category",
		Data:    category,
	}
}

func (r *CommunityRepository) DeleteCategory(ctx context.Context, req *pb.DeleteCategoryRequest) utils.ResponseFormat {
	tx := r.DB.WithContext(ctx).Begin()

	// First check if there are communities using this category
	var count int64
	if err := tx.Model(&models.Community{}).Where("category_id = ?", req.CategoryId).Count(&count).Error; err != nil {
		tx.Rollback()
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to check if category has communities",
			Data:    nil,
		}
	}

	if count > 0 {
		tx.Rollback()
		return utils.ResponseFormat{
			Success: false,
			Message: "Cannot delete category that has communities. Remove communities first or reassign them.",
			Data:    nil,
		}
	}

	// Then delete the category
	if err := tx.Where("category_id = ?", req.CategoryId).Delete(&models.CommunityCategory{}).Error; err != nil {
		tx.Rollback()
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to delete category",
			Data:    nil,
		}
	}

	tx.Commit()
	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully deleted category",
		Data:    nil,
	}
}

func (r *CommunityRepository) GetAllCategories(ctx context.Context, req *pb.GetAllCategoriesRequest) utils.ResponseFormat {
	var categories []models.CommunityCategory
	var totalCount int64

	query := r.DB.WithContext(ctx).Model(&models.CommunityCategory{})
	
	if err := query.Count(&totalCount).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to count categories",
			Data:    nil,
		}
	}

	if err := query.Find(&categories).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to retrieve categories",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully retrieved categories",
		Data:    categories,
	}
}

func (r *CommunityRepository) IsUserJoinedCommunity(ctx context.Context, userId, communityId string) bool {
	var count int64
	if err := r.DB.WithContext(ctx).Model(&models.CommunityMember{}).
		Where("user_id = ? AND community_id = ?", userId, communityId).Count(&count).Error; err != nil {
		return false
	}
	return count > 0
}

func (r *CommunityRepository) IsUserRequestToJoinCommunity(ctx context.Context, userId, communityId string) bool {
	var count int64
	if err := r.DB.WithContext(ctx).Model(&models.JoinRequest{}).
		Where("user_id = ? AND community_id = ?", userId, communityId).Count(&count).Error; err != nil {
		return false
	}
	return count > 0
}

func (r *CommunityRepository) IsUserModerator(ctx context.Context, userId, communityId string) bool {
	var count int64
	if err := r.DB.WithContext(ctx).Model(&models.CommunityMember{}).
		Where("user_id = ? AND community_id = ? AND role = ?", userId, communityId, "moderator").Count(&count).Error; err != nil {
		return false
	}
	return count > 0
}

func (r *CommunityRepository) IsUserOwner(ctx context.Context, userId, communityId string) bool {
	var count int64
	if err := r.DB.WithContext(ctx).Model(&models.CommunityMember{}).
		Where("user_id = ? AND community_id = ? AND role = ?", userId, communityId, "owner").Count(&count).Error; err != nil {
		return false
	}
	return count > 0
}

func (r *CommunityRepository) CanModerateJoinRequest(ctx context.Context, requestId, userId string) bool {
	var joinRequest models.JoinRequest
	if err := r.DB.WithContext(ctx).Where("request_id = ?", requestId).First(&joinRequest).Error; err != nil {
		return false
	}
	return r.IsUserModerator(ctx, userId, joinRequest.CommunityID) || r.IsUserOwner(ctx, userId, joinRequest.CommunityID)
}

func (r *CommunityRepository) PromoteToModerator(ctx context.Context, communityId string, userId string) utils.ResponseFormat {
	var member models.CommunityMember
	
	if err := r.DB.WithContext(ctx).Where("community_id = ? AND user_id = ?", 
		communityId, userId).First(&member).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "User is not a member of this community",
			Data:    nil,
		}
	}
	
	if member.Role == "moderator" || member.Role == "owner" {
		return utils.ResponseFormat{
			Success: false,
			Message: "User is already a moderator or owner",
			Data:    nil,
		}
	}
	
	member.Role = "moderator"
	
	if err := r.DB.WithContext(ctx).Save(&member).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to promote member to moderator",
			Data:    nil,
		}
	}
	
	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully promoted member to moderator",
		Data:    member,
	}
}

func (r *CommunityRepository) DemoteFromModerator(ctx context.Context, communityId string, userId string) utils.ResponseFormat {
	var member models.CommunityMember
	
	if err := r.DB.WithContext(ctx).Where("community_id = ? AND user_id = ?", 
		communityId, userId).First(&member).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "User is not a member of this community",
			Data:    nil,
		}
	}
	
	if member.Role != "moderator" {
		return utils.ResponseFormat{
			Success: false,
			Message: "User is not a moderator",
			Data:    nil,
		}
	}
	
	if member.Role == "owner" {
		return utils.ResponseFormat{
			Success: false,
			Message: "Cannot demote the community owner",
			Data:    nil,
		}
	}
	
	member.Role = "member"
	
	if err := r.DB.WithContext(ctx).Save(&member).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to demote moderator to member",
			Data:    nil,
		}
	}
	
	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully demoted moderator to member",
		Data:    member,
	}
}