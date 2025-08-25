package handlers

import (
	"context"
	"sort"

	pb "gitHub.com/Aldriczz/AY.com-backend/common/proto/community"
	pb_user "gitHub.com/Aldriczz/AY.com-backend/common/proto/user"
	"google.golang.org/grpc"
)

type GrpcCommunityHandler struct {
	pb.UnimplementedCommunityServiceServer
	communityHandler *CommunityHandler
	userClient      pb_user.UserServiceClient
	redisService    *RedisService
}

func NewGrpcCommunityHandler(communityHandler *CommunityHandler, userConn *grpc.ClientConn, redisService *RedisService) *GrpcCommunityHandler {
	return &GrpcCommunityHandler{
		communityHandler: communityHandler,
		userClient:     pb_user.NewUserServiceClient(userConn),
		redisService:    redisService,
	}
}

func (h *GrpcCommunityHandler) CreateCommunity(ctx context.Context, req *pb.CreateCommunityRequest) (*pb.CommunityResponse, error) {
	return h.communityHandler.CreateCommunity(ctx, req)
}

func (h *GrpcCommunityHandler) GetCommunity(ctx context.Context, req *pb.GetCommunityRequest) (*pb.CommunityResponse, error) {
	return h.communityHandler.GetCommunity(ctx, req)
}

func (h *GrpcCommunityHandler) GetAllCommunities(ctx context.Context, req *pb.GetAllCommunitiesRequest) (*pb.GetAllCommunitiesResponse, error) {
	return h.communityHandler.GetAllCommunities(ctx, req)
}

func (h *GrpcCommunityHandler) GetAllPendingCommunities(ctx context.Context, req *pb.GetAllCommunitiesRequest) (*pb.GetAllCommunitiesResponse, error) {
	return h.communityHandler.GetAllPendingCommunities(ctx, req)
}

func (h *GrpcCommunityHandler) LeaveCommunity(ctx context.Context, req *pb.LeaveCommunityRequest) (*pb.LeaveCommunityResponse, error) {
	return h.communityHandler.LeaveCommunity(ctx, req)
}

func (h *GrpcCommunityHandler) GetCommunityMemberById(ctx context.Context, req *pb.GetCommunityMembersRequest) (*pb.GetCommunityMembersResponse, error) {
	return h.communityHandler.GetCommunityMemberById(ctx, req)
}

func (h *GrpcCommunityHandler) GetAllCommunityMembers(ctx context.Context, req *pb.GetAllCommunityMembersRequest) (*pb.GetAllCommunityMembersResponse, error) {
	response, err := h.communityHandler.GetAllCommunityMembers(ctx, req)
	if err != nil {
		return nil, err
	}
	
	userIds := make([]string, 0, len(response.Members))
	for _, member := range response.Members {
		userIds = append(userIds, member.UserId)
	}
	
	userResponse, err := h.userClient.GetUsersByIds(ctx, &pb_user.GetUsersByIdsRequest{
		UserIds: userIds,
	})
	if err != nil {
		return response, nil
	}
	
	usersMap := make(map[string]*pb_user.User)
	for _, user := range userResponse.Users {
		usersMap[user.UserId] = user
	}
	
	for i, member := range response.Members {
		if user, exists := usersMap[member.UserId]; exists {
			response.Members[i].Username = user.Username
			response.Members[i].ProfilePictureUrl = user.ProfilePictureUrl
			response.Members[i].Name = user.Name
			response.Members[i].IsVerified = user.IsVerified
		}
	}
	
	return response, nil
}

func (h *GrpcCommunityHandler) UpdateMemberRole(ctx context.Context, req *pb.UpdateMemberRoleRequest) (*pb.CommunityMemberResponse, error) {
	return h.communityHandler.UpdateMemberRole(ctx, req)
}

func (h *GrpcCommunityHandler) CreateJoinRequest(ctx context.Context, req *pb.CreateJoinRequestRequest) (*pb.JoinRequestResponse, error) {
	return h.communityHandler.CreateJoinRequest(ctx, req)
}

func (h *GrpcCommunityHandler) ApproveJoinRequest(ctx context.Context, req *pb.ApproveJoinRequestRequest) (*pb.JoinRequestResponse, error) {
	return h.communityHandler.ApproveJoinRequest(ctx, req)
}

func (h *GrpcCommunityHandler) RejectJoinRequest(ctx context.Context, req *pb.RejectJoinRequestRequest) (*pb.JoinRequestResponse, error) {
	return h.communityHandler.RejectJoinRequest(ctx, req)
}

func (h *GrpcCommunityHandler) ApproveCommunityRequest(ctx context.Context, req *pb.ApproveCommunityRequestRequest) (*pb.BasicResponse, error) {
	return h.communityHandler.ApproveCommunityRequest(ctx, req)
}

func (h *GrpcCommunityHandler) RejectCommunityRequest(ctx context.Context, req *pb.RejectCommunityRequestRequest) (*pb.BasicResponse, error) {
	return h.communityHandler.RejectCommunityRequest(ctx, req)
}

func (h *GrpcCommunityHandler) GetAllJoinRequests(ctx context.Context, req *pb.GetAllJoinRequestsRequest) (*pb.GetAllJoinRequestsResponse, error) {
	response, err := h.communityHandler.GetAllJoinRequests(ctx, req)
	if err != nil {
		return nil, err
	}
	
	userIds := make([]string, 0, len(response.Requests))
	for _, request := range response.Requests {
		userIds = append(userIds, request.UserId)
	}
	
	userResponse, err := h.userClient.GetUsersByIds(ctx, &pb_user.GetUsersByIdsRequest{
		UserIds: userIds,
	})
	if err != nil {
		return response, nil
	}
	
	usersMap := make(map[string]*pb_user.User)
	for _, user := range userResponse.Users {
		usersMap[user.UserId] = user
	}
	
	for i, request := range response.Requests {
		if user, exists := usersMap[request.UserId]; exists {
			response.Requests[i].Username = user.Username
			response.Requests[i].ProfilePictureUrl = user.ProfilePictureUrl
			response.Requests[i].Name = user.Name
			response.Requests[i].IsVerified = user.IsVerified
			response.Requests[i].FollowerCount = user.FollowerCount
		}
	}
	
	return response, nil
}

func (h *GrpcCommunityHandler) GetUserJoinedCommunities(ctx context.Context, req *pb.GetUserJoinedCommunitiesRequest) (*pb.GetAllCommunitiesResponse, error) {
	return h.communityHandler.GetUserJoinedCommunities(ctx, req)
}

func (h *GrpcCommunityHandler) GetUserPendingRequests(ctx context.Context, req *pb.GetUserPendingRequestsRequest) (*pb.GetAllCommunitiesResponse, error) {
	return h.communityHandler.GetUserPendingRequests(ctx, req)
}

func (h *GrpcCommunityHandler) GetCommunityMemberCount(ctx context.Context, req *pb.GetCommunityMemberCountRequest) (*pb.GetCommunityMemberCountResponse, error) {
	return h.communityHandler.GetCommunityMemberCount(ctx, req)
}

func (h *GrpcCommunityHandler) GetCommunityMembersByRole(ctx context.Context, req *pb.GetCommunityMembersByRoleRequest) (*pb.GetCommunityMembersByRoleResponse, error) {
	response, err := h.communityHandler.GetCommunityMembersByRole(ctx, req)
	if err != nil {
		return nil, err
	}
	
	userIds := make([]string, 0, len(response.Members))
	for _, member := range response.Members {
		userIds = append(userIds, member.UserId)
	}
	
	userResponse, err := h.userClient.GetUsersByIds(ctx, &pb_user.GetUsersByIdsRequest{
		UserIds: userIds,
	})
	if err != nil {
		return response, nil
	}
	
	usersMap := make(map[string]*pb_user.User)
	for _, user := range userResponse.Users {
		usersMap[user.UserId] = user
	}
	
	enrichedMembers := make([]*pb.CommunityMember, 0, len(response.Members))
	for _, member := range response.Members {
		if user, exists := usersMap[member.UserId]; exists {
			member.Username = user.Username
			member.ProfilePictureUrl = user.ProfilePictureUrl
			member.Name = user.Name
			member.IsVerified = user.IsVerified
			member.FollowerCount = user.FollowerCount
			enrichedMembers = append(enrichedMembers, member)
		}
	}
	
	sort.Slice(enrichedMembers, func(i, j int) bool {
		return enrichedMembers[i].FollowerCount > enrichedMembers[j].FollowerCount
	})
	
	if len(enrichedMembers) > 3 {
		enrichedMembers = enrichedMembers[:3]
	}
	
	return &pb.GetCommunityMembersByRoleResponse{
		Members: enrichedMembers,
		Total:   int32(len(enrichedMembers)),
	}, nil
}

func (h *GrpcCommunityHandler) CheckMembershipStatus(ctx context.Context, req *pb.CheckMembershipStatusRequest) (*pb.CheckMembershipStatusResponse, error) {
	return h.communityHandler.CheckMembershipStatus(ctx, req)
}

func (h *GrpcCommunityHandler) CreateCategory(ctx context.Context, req *pb.CreateCategoryRequest) (*pb.CategoryResponse, error) {
	return h.communityHandler.CreateCategory(ctx, req)
}

func (h *GrpcCommunityHandler) GetCategory(ctx context.Context, req *pb.GetCategoryRequest) (*pb.CategoryResponse, error) {
	return h.communityHandler.GetCategory(ctx, req)
}

func (h *GrpcCommunityHandler) UpdateCategory(ctx context.Context, req *pb.UpdateCategoryRequest) (*pb.CategoryResponse, error) {
	return h.communityHandler.UpdateCategory(ctx, req)
}

func (h *GrpcCommunityHandler) DeleteCategory(ctx context.Context, req *pb.DeleteCategoryRequest) (*pb.DeleteCategoryResponse, error) {
	return h.communityHandler.DeleteCategory(ctx, req)
}

func (h *GrpcCommunityHandler) GetAllCategories(ctx context.Context, req *pb.GetAllCategoriesRequest) (*pb.GetAllCategoriesResponse, error) {
	return h.communityHandler.GetAllCategories(ctx, req)
}

func (h *GrpcCommunityHandler) GetTopCommunityMembers(ctx context.Context, req *pb.GetAllCommunityMembersRequest) (*pb.GetAllCommunityMembersResponse, error) {
	response, err := h.communityHandler.GetAllCommunityMembers(ctx, req)
	if err != nil {
		return nil, err
	}
	
	userIds := make([]string, 0, len(response.Members))
	for _, member := range response.Members {
		userIds = append(userIds, member.UserId)
	}
	
	userResponse, err := h.userClient.GetUsersByIds(ctx, &pb_user.GetUsersByIdsRequest{
		UserIds: userIds,
	})
	if err != nil {
		return response, nil
	}
	
	usersMap := make(map[string]*pb_user.User)
	for _, user := range userResponse.Users {
		usersMap[user.UserId] = user
	}
	
	enrichedMembers := make([]*pb.CommunityMember, 0, len(response.Members))
	for _, member := range response.Members {
		if user, exists := usersMap[member.UserId]; exists {
			member.Username = user.Username
			member.ProfilePictureUrl = user.ProfilePictureUrl
			member.Name = user.Name
			member.IsVerified = user.IsVerified
			member.FollowerCount = user.FollowerCount
			enrichedMembers = append(enrichedMembers, member)
		}
	}
	
	sort.Slice(enrichedMembers, func(i, j int) bool {
		return enrichedMembers[i].FollowerCount > enrichedMembers[j].FollowerCount
	})
	
	if len(enrichedMembers) > 3 {
		enrichedMembers = enrichedMembers[:3]
	}
	
	return &pb.GetAllCommunityMembersResponse{
		Members: enrichedMembers,
		Total:   int32(len(enrichedMembers)),
	}, nil
}

func (h *GrpcCommunityHandler) PromoteToModerator(ctx context.Context, req *pb.PromoteToModeratorRequest) (*pb.CommunityMemberResponse, error) {
	return h.communityHandler.PromoteToModerator(ctx, req)
}

func (h *GrpcCommunityHandler) DemoteFromModerator(ctx context.Context, req *pb.DemoteFromModeratorRequest) (*pb.CommunityMemberResponse, error) {
	return h.communityHandler.DemoteFromModerator(ctx, req)
}