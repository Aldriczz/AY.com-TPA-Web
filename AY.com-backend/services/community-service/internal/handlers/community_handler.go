package handlers

import (
	"context"
	"strings"

	"gitHub.com/Aldriczz/AY.com-backend/common/models"
	pb "gitHub.com/Aldriczz/AY.com-backend/common/proto/community"
	pb_supabase "gitHub.com/Aldriczz/AY.com-backend/common/proto/supabase"
	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"gitHub.com/Aldriczz/AY.com-backend/services/community-service/internal/repository"
	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type CommunityHandler struct {
	repo *repository.CommunityRepository
	supabaseClient pb_supabase.SupabaseServiceClient
}

func NewCommunityHandler(repo *repository.CommunityRepository, conn *grpc.ClientConn) *CommunityHandler {
	return &CommunityHandler{
		repo: repo,
		supabaseClient: pb_supabase.NewSupabaseServiceClient(conn),
	}
}

func decisionError(message string) error {
	if strings.HasSuffix(message, "not found") {
		return status.Error(codes.NotFound, message)
	}
	return status.Error(codes.Internal, message)
}

func (h *CommunityHandler) CreateCommunity(ctx context.Context, req *pb.CreateCommunityRequest) (*pb.CommunityResponse, error) {
	
	//validasi
	
	if utils.IsImageFromSignature(req.LogoPicture) == false {
		return &pb.CommunityResponse{}, nil
	} else if utils.IsImageFromSignature(req.BannerPicture) == false {
		return &pb.CommunityResponse{}, nil
	}

	responSupabaseLogo, err := h.supabaseClient.UploadFile(ctx, &pb_supabase.UploadFileRequest{
		BucketName: utils.PtrString("profile-pictures"),
		FilePath:   &req.Name,
		FileData:   req.LogoPicture,
	})

	if err != nil {
		return &pb.CommunityResponse{}, nil
	}

	responSupabaseBanner, err := h.supabaseClient.UploadFile(ctx, &pb_supabase.UploadFileRequest{
		BucketName: utils.PtrString("banner"),
		FilePath:   &req.Name,
		FileData:   req.BannerPicture,
	})

	if err != nil {
		return &pb.CommunityResponse{}, nil
	}
	
	
	community := models.Community{
		ID:              uuid.New().String(),
		Name:            req.Name,
		Description:     req.Description,
		LogoURL:         *responSupabaseLogo.FileUrl,
		BannerURL:       *responSupabaseBanner.FileUrl,
		CreatorID:       req.CreatorId,
		Status:          "pending",
		CategoryID:      req.CategoryId,
		RuleDescription: req.RuleDescription,
	}

	result := h.repo.CreateCommunity(ctx, community)

	if !result.Success {
		return &pb.CommunityResponse{}, nil
	}

	createdCommunity, ok := result.Data.(models.Community)
	if !ok {
		return &pb.CommunityResponse{}, nil
	}

	return &pb.CommunityResponse{
		Community: h.convertModelToPbCommunity(ctx, createdCommunity, req.UserId),
	}, nil
}

func (h *CommunityHandler) GetCommunity(ctx context.Context, req *pb.GetCommunityRequest) (*pb.CommunityResponse, error) {
	result := h.repo.GetCommunityById(ctx, req.CommunityId)

	if !result.Success {
		return &pb.CommunityResponse{}, nil
	}

	community, ok := result.Data.(models.Community)
	if !ok {
		return &pb.CommunityResponse{}, nil
	}

	return &pb.CommunityResponse{
		Community: h.convertModelToPbCommunity(ctx, community, req.UserId),
	}, nil
}

func (h *CommunityHandler) GetAllCommunityMembers(ctx context.Context, req *pb.GetAllCommunityMembersRequest) (*pb.GetAllCommunityMembersResponse, error) {
	result := h.repo.GetAllCommunityMembers(ctx, req)

	if !result.Success {
		return &pb.GetAllCommunityMembersResponse{}, nil
	}

	members, ok := result.Data.([]models.CommunityMember)
	if !ok {
		return &pb.GetAllCommunityMembersResponse{}, nil
	}

	pbMembers := make([]*pb.CommunityMember, 0, len(members))
	for _, m := range members {
		pbMembers = append(pbMembers, convertModelToPbMember(m))
	}

	return &pb.GetAllCommunityMembersResponse{
		Members: pbMembers,
	}, nil
}

func (h *CommunityHandler) LeaveCommunity(ctx context.Context, req *pb.LeaveCommunityRequest) (*pb.LeaveCommunityResponse, error) {
	result := h.repo.LeaveCommunity(ctx, req)

	return &pb.LeaveCommunityResponse{
		Success: result.Success,
		Message: result.Message,
	}, nil
}

func (h *CommunityHandler) GetCommunityMemberById(ctx context.Context, req *pb.GetCommunityMembersRequest) (*pb.GetCommunityMembersResponse, error) {
	result := h.repo.GetCommunityMemberById(ctx, req.CommunityId, req.MemberId)

	if !result.Success {
		return &pb.GetCommunityMembersResponse{}, nil
	}

	member, ok := result.Data.(models.CommunityMember)
	if !ok {
		return &pb.GetCommunityMembersResponse{}, nil
	}

	return &pb.GetCommunityMembersResponse{
		Member: convertModelToPbMember(member),
	}, nil
}

func (h *CommunityHandler) UpdateMemberRole(ctx context.Context, req *pb.UpdateMemberRoleRequest) (*pb.CommunityMemberResponse, error) {
	result := h.repo.UpdateMemberRole(ctx, req)

	if !result.Success {
		return &pb.CommunityMemberResponse{}, nil
	}

	member, ok := result.Data.(models.CommunityMember)
	if !ok {
		return &pb.CommunityMemberResponse{}, nil
	}

	return &pb.CommunityMemberResponse{
		Member: convertModelToPbMember(member),
	}, nil
}

func (h *CommunityHandler) CreateJoinRequest(ctx context.Context, req *pb.CreateJoinRequestRequest) (*pb.JoinRequestResponse, error) {
	result := h.repo.CreateJoinRequest(ctx, req)

	if !result.Success {
		return &pb.JoinRequestResponse{}, nil
	}

	joinRequest, ok := result.Data.(models.JoinRequest)
	if !ok {
		return &pb.JoinRequestResponse{}, nil
	}

	return &pb.JoinRequestResponse{
		Request: convertModelToPbJoinRequest(joinRequest),
	}, nil
}

func (h *CommunityHandler) ApproveJoinRequest(ctx context.Context, req *pb.ApproveJoinRequestRequest) (*pb.JoinRequestResponse, error) {
	if !h.repo.CanModerateJoinRequest(ctx, req.RequestId, req.RequesterId) {
		return nil, status.Error(codes.PermissionDenied, "Only community moderators can manage join requests")
	}

	result := h.repo.ApproveJoinRequest(ctx, req)

	if !result.Success {
		return nil, decisionError(result.Message)
	}

	joinRequest, ok := result.Data.(models.JoinRequest)
	if !ok {
		return &pb.JoinRequestResponse{}, nil
	}

	return &pb.JoinRequestResponse{
		Request: convertModelToPbJoinRequest(joinRequest),
	}, nil
}

func (h *CommunityHandler) RejectJoinRequest(ctx context.Context, req *pb.RejectJoinRequestRequest) (*pb.JoinRequestResponse, error) {
	if !h.repo.CanModerateJoinRequest(ctx, req.RequestId, req.RequesterId) {
		return nil, status.Error(codes.PermissionDenied, "Only community moderators can manage join requests")
	}

	result := h.repo.RejectJoinRequest(ctx, req)

	if !result.Success {
		return nil, decisionError(result.Message)
	}

	joinRequest, ok := result.Data.(models.JoinRequest)
	if !ok {
		return &pb.JoinRequestResponse{}, nil
	}

	return &pb.JoinRequestResponse{
		Request: convertModelToPbJoinRequest(joinRequest),
	}, nil
}

func (h *CommunityHandler) ApproveCommunityRequest(ctx context.Context, req *pb.ApproveCommunityRequestRequest) (*pb.BasicResponse, error) {
	result := h.repo.ApproveCommunityRequest(ctx, req)

	if !result.Success {
		return nil, decisionError(result.Message)
	}

	return &pb.BasicResponse{
		Success: true,
		Message: "Community request approved",
	}, nil
}

func (h *CommunityHandler) RejectCommunityRequest(ctx context.Context, req *pb.RejectCommunityRequestRequest) (*pb.BasicResponse, error) {
	result := h.repo.RejectCommunityRequest(ctx, req)

	if !result.Success {
		return nil, decisionError(result.Message)
	}

	return &pb.BasicResponse{
		Success: true,
		Message: "Community request rejected",
	}, nil
}

func (h *CommunityHandler) GetAllJoinRequests(ctx context.Context, req *pb.GetAllJoinRequestsRequest) (*pb.GetAllJoinRequestsResponse, error) {
	result, total := h.repo.GetAllJoinRequests(ctx, req)

	if !result.Success {
		return &pb.GetAllJoinRequestsResponse{}, nil
	}

	requests, ok := result.Data.([]models.JoinRequest)
	if !ok {
		return &pb.GetAllJoinRequestsResponse{}, nil
	}

	pbRequests := make([]*pb.JoinRequest, 0, len(requests))
	for _, r := range requests {
		pbRequests = append(pbRequests, convertModelToPbJoinRequest(r))
	}

	return &pb.GetAllJoinRequestsResponse{
		Requests: pbRequests,
		Total:    total,
	}, nil
}

func (h *CommunityHandler) GetAllCommunities(ctx context.Context, req *pb.GetAllCommunitiesRequest) (*pb.GetAllCommunitiesResponse, error) {
	result := h.repo.GetAllCommunities(ctx, req)

	if !result.Success {
		return &pb.GetAllCommunitiesResponse{}, nil
	}

	data, ok := result.Data.(map[string]interface{})
	if !ok {
		return &pb.GetAllCommunitiesResponse{}, nil
	}

	communities, ok := data["communities"].([]models.Community)
	if !ok {
		return &pb.GetAllCommunitiesResponse{}, nil
	}

	totalPages, ok := data["total_pages"].(int32)
	if !ok {
		return &pb.GetAllCommunitiesResponse{}, nil
	}

	pbCommunities := make([]*pb.Community, 0, len(communities))
	for _, c := range communities {
		pbCommunities = append(pbCommunities, h.convertModelToPbCommunity(ctx, c, req.UserId))
	}

	return &pb.GetAllCommunitiesResponse{
		Communities: pbCommunities,
		TotalPages: totalPages,
	}, nil
}

func (h *CommunityHandler) GetAllPendingCommunities(ctx context.Context, req *pb.GetAllCommunitiesRequest) (*pb.GetAllCommunitiesResponse, error) {
	result := h.repo.GetAllPendingCommunities(ctx, req)

	if !result.Success {
		return &pb.GetAllCommunitiesResponse{}, nil
	}

	communities, ok := result.Data.([]models.Community)
	if !ok {
		return &pb.GetAllCommunitiesResponse{}, nil
	}

	pbCommunities := make([]*pb.Community, 0, len(communities))
	for _, c := range communities {
		pbCommunities = append(pbCommunities, h.convertModelToPbCommunity(ctx, c, req.UserId))
	}

	return &pb.GetAllCommunitiesResponse{
		Communities: pbCommunities,
	}, nil
}

func (h *CommunityHandler) GetUserJoinedCommunities(ctx context.Context, req *pb.GetUserJoinedCommunitiesRequest) (*pb.GetAllCommunitiesResponse, error) {
	result, total := h.repo.GetUserJoinedCommunities(ctx, req)

	if !result.Success {
		return &pb.GetAllCommunitiesResponse{}, nil
	}

	communities, ok := result.Data.([]models.Community)
	if !ok {
		return &pb.GetAllCommunitiesResponse{}, nil
	}

	pbCommunities := make([]*pb.Community, 0, len(communities))
	for _, c := range communities {
		pbCommunities = append(pbCommunities, h.convertModelToPbCommunity(ctx, c, req.UserId))
	}

	return &pb.GetAllCommunitiesResponse{
		Communities: pbCommunities,
		TotalPages:      int32(total),
	}, nil
}

func (h *CommunityHandler) GetUserPendingRequests(ctx context.Context, req *pb.GetUserPendingRequestsRequest) (*pb.GetAllCommunitiesResponse, error) {
	result, total := h.repo.GetUserPendingRequests(ctx, req)

	if !result.Success {
		return &pb.GetAllCommunitiesResponse{}, nil
	}

	communities, ok := result.Data.([]models.Community)
	if !ok {
		return &pb.GetAllCommunitiesResponse{}, nil
	}

	pbCommunities := make([]*pb.Community, 0, len(communities))
	for _, c := range communities {
		pbCommunities = append(pbCommunities, h.convertModelToPbCommunity(ctx, c, req.UserId))
	}

	return &pb.GetAllCommunitiesResponse{
		Communities: pbCommunities,
		TotalPages:      int32(total),
	}, nil
}

func (h *CommunityHandler) GetCommunityMemberCount(ctx context.Context, req *pb.GetCommunityMemberCountRequest) (*pb.GetCommunityMemberCountResponse, error) {
	result := h.repo.GetCommunityMemberCount(ctx, req.CommunityId)

	if !result.Success {
		return &pb.GetCommunityMemberCountResponse{
			Count: 0,
		}, nil
	}

	count, ok := result.Data.(int64)
	if !ok {
		return &pb.GetCommunityMemberCountResponse{
			Count: 0,
		}, nil
	}

	return &pb.GetCommunityMemberCountResponse{
		Count: count,
	}, nil
}

func (h *CommunityHandler) GetCommunityMembersByRole(ctx context.Context, req *pb.GetCommunityMembersByRoleRequest) (*pb.GetCommunityMembersByRoleResponse, error) {
	result, total := h.repo.GetCommunityMembersByRole(ctx, req.CommunityId, req.Role, req.Page, req.Limit, req.SearchQuery)

	if !result.Success {
		return &pb.GetCommunityMembersByRoleResponse{}, nil
	}

	members, ok := result.Data.([]models.CommunityMember)
	if !ok {
		return &pb.GetCommunityMembersByRoleResponse{}, nil
	}

	pbMembers := make([]*pb.CommunityMember, 0, len(members))
	for _, m := range members {
		pbMembers = append(pbMembers, convertModelToPbMember(m))
	}

	return &pb.GetCommunityMembersByRoleResponse{
		Members: pbMembers,
		Total:   total,
	}, nil
}

func (h *CommunityHandler) CheckMembershipStatus(ctx context.Context, req *pb.CheckMembershipStatusRequest) (*pb.CheckMembershipStatusResponse, error) {
	memberResult := h.repo.CheckMemberStatus(ctx, req.CommunityId, req.UserId)
	
	if memberResult.Success {
		member, ok := memberResult.Data.(models.CommunityMember)
		if ok {
			return &pb.CheckMembershipStatusResponse{
				Status: "member",
				Role:   member.Role,
			}, nil
		}
	}
	
	requestResult := h.repo.CheckJoinRequest(ctx, req.CommunityId, req.UserId)
	
	if requestResult.Success {
		request, ok := requestResult.Data.(models.JoinRequest)
		if ok {
			return &pb.CheckMembershipStatusResponse{
				Status: request.Status,
				Role:   "",
			}, nil
		}
	}
	
	return &pb.CheckMembershipStatusResponse{
		Status: "none",
		Role:   "",
	}, nil
}

func (h *CommunityHandler) CreateCategory(ctx context.Context, req *pb.CreateCategoryRequest) (*pb.CategoryResponse, error) {
	result := h.repo.CreateCategory(ctx, req)

	if !result.Success {
		return &pb.CategoryResponse{}, nil
	}

	category, ok := result.Data.(models.CommunityCategory)
	if !ok {
		return &pb.CategoryResponse{}, nil
	}

	return &pb.CategoryResponse{
		Category: convertModelToPbCategory(category),
	}, nil
}

func (h *CommunityHandler) GetCategory(ctx context.Context, req *pb.GetCategoryRequest) (*pb.CategoryResponse, error) {
	result := h.repo.GetCategoryById(ctx, req.CategoryId)

	if !result.Success {
		return &pb.CategoryResponse{}, nil
	}

	category, ok := result.Data.(models.CommunityCategory)
	if !ok {
		return &pb.CategoryResponse{}, nil
	}

	return &pb.CategoryResponse{
		Category: convertModelToPbCategory(category),
	}, nil
}

func (h *CommunityHandler) UpdateCategory(ctx context.Context, req *pb.UpdateCategoryRequest) (*pb.CategoryResponse, error) {
	result := h.repo.UpdateCategory(ctx, req)

	if !result.Success {
		return &pb.CategoryResponse{}, nil
	}

	category, ok := result.Data.(models.CommunityCategory)
	if !ok {
		return &pb.CategoryResponse{}, nil
	}

	return &pb.CategoryResponse{
		Category: convertModelToPbCategory(category),
	}, nil
}

func (h *CommunityHandler) DeleteCategory(ctx context.Context, req *pb.DeleteCategoryRequest) (*pb.DeleteCategoryResponse, error) {
	result := h.repo.DeleteCategory(ctx, req)

	return &pb.DeleteCategoryResponse{
		Success: result.Success,
		Message: result.Message,
	}, nil
}

func (h *CommunityHandler) GetAllCategories(ctx context.Context, req *pb.GetAllCategoriesRequest) (*pb.GetAllCategoriesResponse, error) {
	response := h.repo.GetAllCategories(ctx, req)

	if !response.Success {
		return &pb.GetAllCategoriesResponse{}, nil
	}

	categories, ok := response.Data.([]models.CommunityCategory)
	if !ok {
		return &pb.GetAllCategoriesResponse{}, nil
	}

	pbCategories := make([]*pb.CommunityCategory, 0, len((response.Data.([]models.CommunityCategory))))
	for _, c := range categories {
		pbCategories = append(pbCategories, convertModelToPbCategory(c))
	}

	return &pb.GetAllCategoriesResponse{
		Categories: pbCategories,
	}, nil
}

func (h *CommunityHandler) convertModelToPbCommunity(ctx context.Context, c models.Community, userId string) *pb.Community {
	response := h.repo.GetCategoryById(ctx, c.CategoryID)
	var category *pb.CommunityCategory
	if response.Success{
		category = convertModelToPbCategory(response.Data.(models.CommunityCategory))
	}

	isJoined := h.repo.IsUserJoinedCommunity(ctx, userId , c.ID)
	IsRequested := h.repo.IsUserRequestToJoinCommunity(ctx, userId, c.ID)
	IsModerator := h.repo.IsUserModerator(ctx, userId, c.ID)
	IsOwner := h.repo.IsUserOwner(ctx, userId, c.ID) && c.CreatorID == userId

	return &pb.Community{
		CommunityId:     c.ID,
		Name:            c.Name,
		Description:     c.Description,
		LogoUrl:         c.LogoURL,
		BannerUrl:       c.BannerURL,
		CreatorId:       c.CreatorID,
		Status:          c.Status,
		CategoryId:      c.CategoryID, 
		Category:        category,
		RuleDescription: c.RuleDescription,
		IsRequested: 	 IsRequested,
		IsJoined: 	     isJoined,	
		IsModerator:    IsModerator,
		IsOwner:        IsOwner,
		CreatedAt:       timestamppb.New(c.CreatedAt),
		UpdatedAt:       timestamppb.New(c.UpdatedAt),
	}
}

func convertModelToPbMember(m models.CommunityMember) *pb.CommunityMember {
	return &pb.CommunityMember{
		MemberId:    m.ComunityMemberID,
		CommunityId: m.CommunityID,
		UserId:      m.UserID,
		Role:        m.Role,
		CreatedAt:   timestamppb.New(m.CreatedAt),
		UpdatedAt:   timestamppb.New(m.UpdatedAt),
	}
}

func convertModelToPbJoinRequest(r models.JoinRequest) *pb.JoinRequest {
	return &pb.JoinRequest{
		RequestId:   r.JoinRequestID,
		CommunityId: r.CommunityID,
		UserId:      r.UserID,
		Status:      r.Status,
		CreatedAt:   timestamppb.New(r.CreatedAt),
		UpdatedAt:   timestamppb.New(r.UpdatedAt),
	}
}

func convertModelToPbCategory(c models.CommunityCategory) *pb.CommunityCategory {
	return &pb.CommunityCategory{
		CategoryId:   c.CommunityCategoryID,
		CategoryName: c.Name,
		CreatedAt:    timestamppb.New(c.CreatedAt),
		UpdatedAt:    timestamppb.New(c.UpdatedAt),
	}
}

func (h *CommunityHandler) PromoteToModerator(ctx context.Context, req *pb.PromoteToModeratorRequest) (*pb.CommunityMemberResponse, error) {
	result := h.repo.PromoteToModerator(ctx, req.CommunityId, req.UserId)

	if !result.Success {
		return &pb.CommunityMemberResponse{}, nil
	}

	member, ok := result.Data.(models.CommunityMember)
	if !ok {
		return &pb.CommunityMemberResponse{}, nil
	}

	return &pb.CommunityMemberResponse{
		Member: convertModelToPbMember(member),
	}, nil
}

func (h *CommunityHandler) DemoteFromModerator(ctx context.Context, req *pb.DemoteFromModeratorRequest) (*pb.CommunityMemberResponse, error) {
	result := h.repo.DemoteFromModerator(ctx, req.CommunityId, req.UserId)

	if !result.Success {
		return &pb.CommunityMemberResponse{}, nil
	}

	member, ok := result.Data.(models.CommunityMember)
	if !ok {
		return &pb.CommunityMemberResponse{}, nil
	}

	return &pb.CommunityMemberResponse{
		Member: convertModelToPbMember(member),
	}, nil
}