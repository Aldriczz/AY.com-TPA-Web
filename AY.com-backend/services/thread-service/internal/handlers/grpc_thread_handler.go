package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"gitHub.com/Aldriczz/AY.com-backend/common/models"
	pb_thread "gitHub.com/Aldriczz/AY.com-backend/common/proto/thread"
	pb_user "gitHub.com/Aldriczz/AY.com-backend/common/proto/user"
	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"gitHub.com/Aldriczz/AY.com-backend/services/thread-service/internal/repository"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type ThreadGrpcHandler struct {
	pb_thread.UnimplementedThreadServiceServer
	ThreadHandler   *ThreadHandler
	userClient      pb_user.UserServiceClient
	redisService    *utils.RedisService
	CategoryHandler *CategoryHandler
}

func NewGrpcThreadHandler(threadHandler *ThreadHandler, conn *grpc.ClientConn, redis_service *utils.RedisService) *ThreadGrpcHandler {
	return &ThreadGrpcHandler{
		ThreadHandler: threadHandler,
		userClient:    pb_user.NewUserServiceClient(conn),
		redisService:  redis_service,
	}
}

func (h *ThreadGrpcHandler) SetCategoryHandler(categoryHandler *CategoryHandler) {
	h.CategoryHandler = categoryHandler
}

func (h *ThreadGrpcHandler) GetThreadById(ctx context.Context, req *pb_thread.GetThreadRequest) (*pb_thread.Thread, error) {
	response := h.ThreadHandler.GetThreadById(ctx, req.ThreadId)

	if !response.Success {
		return nil, status.Errorf(codes.NotFound, "Thread not found")
	}

	thread, ok := response.Data.(models.Thread)
	if !ok {
		return nil, status.Errorf(codes.Internal, "Failed to process thread data")
	}

	userIds := []string{thread.UserID}
	userResponse, err := h.userClient.GetUsersByIds(ctx, &pb_user.GetUsersByIdsRequest{UserIds: userIds})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get user data")
	}

	user := userResponse.Users[0]
	userThread := convertToUserThread(user)

	pbMedias := convertToThreadMedia(thread.ThreadMedias)

	return &pb_thread.Thread{
		ThreadId:        thread.ThreadID,
		User:            &userThread,
		Content:         thread.Content,
		IsScheduled:     thread.IsScheduled,
		ScheduledAt:     timestampFromPtr(thread.ScheduledAt),
		ReplyPermission: thread.ReplyPermission,
		IsPinned:        thread.IsPinned,
		ParentThreadId:  thread.ParentThreadID,
		CommunityId:     thread.CommunityID,
		IsAdvertisement: thread.IsAdvertisement,
		CreatedAt:       timestamppb.New(thread.CreatedAt),
		UpdatedAt:       timestamppb.New(thread.UpdatedAt),
		LikesCount:      int32(thread.LikesCount),
		RetweetsCount:   int32(thread.RetweetsCount),
		RepliesCount:    int32(thread.RepliesCount),
		ViewsCount:      int32(thread.ViewsCount),
		IsLiked:         h.ThreadHandler.ThreadRepo.IsThreadLikedByUser(ctx, req.ThreadId, req.UserId),
		IsRetweeted:     h.ThreadHandler.ThreadRepo.IsThreadRetweetedByUser(ctx, req.ThreadId, req.UserId),
		IsBookmark:      h.ThreadHandler.ThreadRepo.IsThreadBookmarkedByUser(ctx, thread.ThreadID, req.UserId),
		Media:           pbMedias,
	}, nil
}

func (h *ThreadGrpcHandler) GetAllThreads(ctx context.Context, req *pb_thread.GetAllThreadsRequest) (*pb_thread.GetAllThreadsResponse, error) {
	cacheKey := "threads:all"

	if cachedThreads := h.getThreadsFromCache(cacheKey); cachedThreads != nil {
		return &pb_thread.GetAllThreadsResponse{Threads: cachedThreads}, nil
	}

	response := h.ThreadHandler.GetAllThreads(ctx)
	if !response.Success {
		return nil, status.Errorf(codes.Internal, "Failed to get threads")
	}

	threads, ok := response.Data.([]models.Thread)
	if !ok {
		return nil, status.Errorf(codes.Internal, "Failed to process threads data")
	}

	userIDs := extractUserIDs(threads)
	usersMap, err := h.getUsersMap(ctx, userIDs)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get user data")
	}

	pbThreads := h.convertModelsToProtoThreads(ctx, threads, usersMap, req.UserId)

	retweetThreads, _ := h.GetRetweetThread(ctx, req.UserId)
	if retweetThreads != nil {
		pbThreads = append(pbThreads, retweetThreads...)
	}

	h.setCache(cacheKey, pbThreads)

	return &pb_thread.GetAllThreadsResponse{
		Threads: pbThreads,
	}, nil
}

func (h *ThreadGrpcHandler) GetAllThreadsReplies(ctx context.Context, req *pb_thread.GetAllThreadsRequest) (*pb_thread.GetAllThreadsResponse, error) {
	response := h.ThreadHandler.GetAllThreadsReplies(ctx, req)
	if !response.Success {
		return nil, status.Errorf(codes.Internal, "Failed to get threads")
	}

	threads, ok := response.Data.([]models.Thread)
	if !ok {
		return nil, status.Errorf(codes.Internal, "Failed to process threads data")
	}

	userIDs := extractUserIDs(threads)
	usersMap, err := h.getUsersMap(ctx, userIDs)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get user data")
	}

	pbThreads := h.convertModelsToProtoThreads(ctx, threads, usersMap, req.UserId)

	return &pb_thread.GetAllThreadsResponse{
		Threads: pbThreads,
	}, nil
}

func (h *ThreadGrpcHandler) GetThreadsReplies(ctx context.Context, req *pb_thread.GetAllThreadsRepliesRequest) (*pb_thread.GetAllThreadsRepliesResponse, error) {
	response := h.ThreadHandler.GetThreadsReplies(ctx, &pb_thread.GetAllThreadsRepliesRequest{ParentThreadId: req.ParentThreadId})

	if !response.Success {
		return nil, status.Errorf(codes.Internal, "Failed to get thread replies")
	}

	threads, ok := response.Data.([]models.Thread)
	if !ok {
		return nil, status.Errorf(codes.Internal, "Failed to process thread replies data")
	}

	userIDs := extractUserIDs(threads)
	usersMap, err := h.getUsersMap(ctx, userIDs)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get user data")
	}

	pbThreads := h.convertModelsToProtoThreads(ctx, threads, usersMap, req.UserId)

	return &pb_thread.GetAllThreadsRepliesResponse{
		Threads: pbThreads,
	}, nil
}

func (h *ThreadGrpcHandler) GetThreadsByUserId(ctx context.Context, req *pb_thread.GetThreadsByUserIdRequest) (*pb_thread.GetThreadsByUserIdResponse, error) {
	response := h.ThreadHandler.GetThreadsByUserId(ctx, req)
	if !response.Success {
		return nil, status.Errorf(codes.Internal, "Failed to get threads")
	}

	threads, ok := response.Data.([]models.Thread)
	if !ok {
		return nil, status.Errorf(codes.Internal, "Failed to process threads data")
	}

	userResponse, err := h.userClient.GetUserById(ctx, &pb_user.GetUserRequest{UserId: req.UserId})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get user data")
	}

	usersMap := map[string]*pb_user.User{req.UserId: userResponse}

	pbThreads := h.convertModelsToProtoThreads(ctx, threads, usersMap, req.UserId)

	retweetThreads, _ := h.GetRetweetThread(ctx, req.UserId)
	if retweetThreads != nil {
		pbThreads = append(pbThreads, retweetThreads...)
	}

	return &pb_thread.GetThreadsByUserIdResponse{
		Threads: pbThreads,
	}, nil
}

func (h *ThreadGrpcHandler) CreateThread(ctx context.Context, req *pb_thread.CreateThreadRequest) (*pb_thread.Thread, error) {
	response := h.ThreadHandler.CreateThread(ctx, req)

	if !response.Success {
		return nil, status.Error(codes.Internal, response.Message)
	}

	createdThread, ok := response.Data.(models.Thread)
	if !ok {
		return nil, status.Errorf(codes.Internal, "Failed to process created thread data")
	}

	userIds := []string{req.UserId}
	userResponse, err := h.userClient.GetUsersByIds(ctx, &pb_user.GetUsersByIdsRequest{UserIds: userIds})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get user data")
	}

	user := userResponse.Users[0]
	userThread := convertToUserThread(user)

	h.DeleteRedisCache(ctx, req.UserId)

	return &pb_thread.Thread{
		User:            &userThread,
		Content:         createdThread.Content,
		IsScheduled:     createdThread.IsScheduled,
		ScheduledAt:     timestampFromPtr(createdThread.ScheduledAt),
		ParentThreadId:  createdThread.ParentThreadID,
		CommunityId:     createdThread.CommunityID,
		IsAdvertisement: createdThread.IsAdvertisement,
	}, nil
}

func (h *ThreadGrpcHandler) LikeThread(ctx context.Context, req *pb_thread.LikeThreadRequest) (*pb_thread.LikeResponse, error) {
	user, err := h.userClient.GetUserById(ctx, &pb_user.GetUserRequest{UserId: req.UserThreadId})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get user data")
	}

	response := h.ThreadHandler.LikeThread(ctx, req, user)

	if !response.Success {
		return nil, status.Error(codes.Internal, response.Message)
	}

	h.DeleteRedisCache(ctx, req.UserId)

	return &pb_thread.LikeResponse{
		Success: true,
	}, nil
}

func (h *ThreadGrpcHandler) RetweetThread(ctx context.Context, req *pb_thread.RetweetThreadRequest) (*pb_thread.RetweetResponse, error) {
	user, err := h.userClient.GetUserById(ctx, &pb_user.GetUserRequest{UserId: req.UserThreadId})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get user data")
	}
	response := h.ThreadHandler.RetweetThread(ctx, req, user)

	if !response.Success {
		return nil, status.Error(codes.Internal, response.Message)
	}

	h.DeleteRedisCache(ctx, req.UserId)

	return &pb_thread.RetweetResponse{
		Success: true,
	}, nil
}

func (h *ThreadGrpcHandler) BookmarkThread(ctx context.Context, req *pb_thread.BookmarkThreadRequest) (*pb_thread.BookmarkResponse, error) {
	response := h.ThreadHandler.BookmarkThread(ctx, req)

	h.DeleteRedisCache(ctx, req.UserId)

	return &pb_thread.BookmarkResponse{
		Success: response.Success,
	}, nil
}

func (h *ThreadGrpcHandler) DeleteRedisCache(ctx context.Context, userId string) {
	cacheKeyAll := "threads:all"

	isExists, err := h.redisService.Exists(cacheKeyAll)
	if err != nil {
		log.Println("Error checking cache:", err)
		return
	}

	if isExists {
		h.redisService.Del(cacheKeyAll)
	}

	if userId != "" {
		cacheKeyUser := "threads:" + userId
		isExists, err := h.redisService.Exists(cacheKeyUser)
		if err != nil {
			log.Println("Error checking cache:", err)
			return
		}

		if isExists {
			h.redisService.Del(cacheKeyUser)
		}
	}
}

func (h *ThreadGrpcHandler) DeleteRedisCacheByKey(ctx context.Context, cacheKey string) {
	isExists, err := h.redisService.Exists(cacheKey)
	if err != nil {
		log.Println("Error checking cache:", err)
		return
	}

	if isExists {
		h.redisService.Del(cacheKey)
	}
}


func (h *ThreadGrpcHandler) GetRetweetThread(ctx context.Context, userId string) ([]*pb_thread.Thread, error) {
	if userId == "" {
		return []*pb_thread.Thread{}, nil
	}
	
	retweetThreadsResponse := h.ThreadHandler.GetRetweetThread(ctx, userId)
	if retweetThreadsResponse.Data == nil {
		return []*pb_thread.Thread{}, nil
	}

	retweetThreads, ok := retweetThreadsResponse.Data.([]models.Thread)
	if !ok {
		return []*pb_thread.Thread{}, nil
	}

	userIDs := extractUserIDs(retweetThreads)
	usersMap, err := h.getUsersMap(ctx, userIDs)
	if err != nil {
		return []*pb_thread.Thread{}, nil
	}

	pbThreads := make([]*pb_thread.Thread, 0, len(retweetThreads))
	for _, thread := range retweetThreads {
		user, exists := usersMap[thread.UserID]
		if !exists {
			continue
		}
		
		pbThread := convertThreadToProto(
			ctx,
			thread,
			user,
			userId,
			h.ThreadHandler.ThreadRepo,
		)

		pbThread.IsReposted = true
		pbThreads = append(pbThreads, pbThread)
	}

	return pbThreads, nil
}

func (h *ThreadGrpcHandler) GetBookmarkThreads(ctx context.Context, req *pb_thread.BookmarkThreadRequest) (*pb_thread.GetAllThreadsResponse, error) {
	bookmarkThreadsResponse := h.ThreadHandler.GetBookmarkThreads(ctx, req.UserId)
	if bookmarkThreadsResponse.Data == nil {
		return &pb_thread.GetAllThreadsResponse{
			Threads: nil,
		}, nil
	}

	bookmarkThreads, ok := bookmarkThreadsResponse.Data.([]models.Thread)
	if !ok {
		return &pb_thread.GetAllThreadsResponse{
			Threads: nil,
		}, nil
	}

	userIDs := extractUserIDs(bookmarkThreads)
	usersMap, err := h.getUsersMap(ctx, userIDs)
	if err != nil {
		return &pb_thread.GetAllThreadsResponse{
			Threads: nil,
		}, nil
	}

	pbThreads := h.convertModelsToProtoThreads(ctx, bookmarkThreads, usersMap, req.UserId)

	return &pb_thread.GetAllThreadsResponse{
		Threads: pbThreads,
	}, nil
}

func (h *ThreadGrpcHandler) GetPaginatedThreads(ctx context.Context, req *pb_thread.GetPaginatedThreadsRequest) (*pb_thread.GetPaginatedThreadsResponse, error) {
	response := h.ThreadHandler.GetPaginatedThreads(ctx, req)

	if !response.Success {
		return nil, status.Errorf(codes.Internal, "Failed to get paginated threads: %s", response.Message)
	}

	data, ok := response.Data.(map[string]interface{})
	if !ok {
		return nil, status.Errorf(codes.Internal, "Failed to process paginated threads data")
	}

	threads, ok := data["threads"].([]models.Thread)
	if !ok {
		return nil, status.Errorf(codes.Internal, "Failed to process threads data")
	}

	totalCount, ok := data["total_count"].(int64)
	if !ok {
		totalCount = int64(len(threads))
	}

	hasMore, ok := data["has_more"].(bool)
	if !ok {
		hasMore = false
	}

	userIDs := extractUserIDs(threads)
	usersMap, err := h.getUsersMap(ctx, userIDs)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get user data")
	}

	pbThreads := h.convertModelsToProtoThreads(ctx, threads, usersMap, req.UserId)

	if req.Page == 1 && req.ParentThreadId == nil && req.UserId != "" {
		retweetThreads, err := h.GetRetweetThread(ctx, req.UserId)
		if err != nil {
			log.Printf("Error getting retweet threads: %v", err)
		} else if retweetThreads != nil {
			pbThreads = append(pbThreads, retweetThreads...)
		}
	}

	return &pb_thread.GetPaginatedThreadsResponse{
		Threads:    pbThreads,
		TotalCount: int32(totalCount),
		HasMore:    hasMore,
	}, nil
}

func (h *ThreadGrpcHandler) DeleteThread(ctx context.Context, req *pb_thread.DeleteThreadRequest) (*pb_thread.DeleteThreadResponse, error) {
	response := h.ThreadHandler.DeleteThread(ctx, req)
	if !response.Success {
		if response.Message == repository.ThreadNotFoundMessage {
			return &pb_thread.DeleteThreadResponse{Success: false, Message: response.Message}, nil
		}
		return nil, status.Error(codes.Internal, response.Message)
	}

	h.DeleteRedisCache(ctx, req.UserId)

	return &pb_thread.DeleteThreadResponse{
		Success: response.Success,
		Message: response.Message,
	}, nil
}

func (h *ThreadGrpcHandler) CreateCategory(ctx context.Context, req *pb_thread.CreateCategoryRequest) (*pb_thread.Category, error) {
	cacheKey := "categories:all"
	response, err := h.CategoryHandler.CreateCategory(ctx, req)

	if err == nil {
		h.DeleteRedisCacheByKey(ctx, cacheKey)
	}
	return response, err
}

func (h *ThreadGrpcHandler) UpdateCategory(ctx context.Context, req *pb_thread.UpdateCategoryRequest) (*pb_thread.Category, error) {
	cacheKey := "categories:all"
	response, err := h.CategoryHandler.UpdateCategory(ctx, req.CategoryId, req.Name)

	if err == nil {
		h.DeleteRedisCacheByKey(ctx, cacheKey)
	}
	return response, err
}

func (h *ThreadGrpcHandler) GetAllCategories(ctx context.Context, req *pb_thread.GetAllCategoriesRequest) (*pb_thread.GetAllCategoriesResponse, error) {
	cacheKey := "categories:all"
	if cachedThreadsCategories := h.getThreadsCategoriesFromCache(cacheKey); cachedThreadsCategories != nil {
		return &pb_thread.GetAllCategoriesResponse{Categories: cachedThreadsCategories}, nil
	}

	categories, err := h.CategoryHandler.GetAllCategories(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get categories: %v", err)
	}

	h.setCache(cacheKey, categories);

	return &pb_thread.GetAllCategoriesResponse{
		Categories: categories,
	}, nil
}

func (h *ThreadGrpcHandler) GetThreadsFromFollowedUsers(ctx context.Context, req *pb_thread.GetThreadsFromFollowedUsersRequest) (*pb_thread.GetPaginatedThreadsResponse, error) {

	followedUsersResponse, err := h.userClient.GetFollowedUsers(ctx, &pb_user.GetFollowedUsersRequest{
		UserId: req.UserId,
	})
	fmt.Println("Following User IDs: ", followedUsersResponse)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get followed users: %v", err)
	}

	response := h.ThreadHandler.GetThreadsFromFollowedUsers(ctx, followedUsersResponse.FollowingIds, req.Page, req.PageSize)
	
	if !response.Success {
		return nil, status.Errorf(codes.Internal, "Failed to get threads from followed users: %s", response.Message)
	}

	data, ok := response.Data.(map[string]interface{})
	if !ok {
		return nil, status.Errorf(codes.Internal, "Failed to process followed users threads data")
	}

	threads, ok := data["threads"].([]models.Thread)
	if !ok {
		return nil, status.Errorf(codes.Internal, "Failed to process threads data")
	}

	totalCount, ok := data["total_count"].(int64)
	if !ok {
		totalCount = int64(len(threads))
	}

	hasMore, ok := data["has_more"].(bool)
	if !ok {
		hasMore = false
	}

	userIDs := extractUserIDs(threads)
	usersMap, err := h.getUsersMap(ctx, userIDs)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get user data")
	}

	pbThreads := h.convertModelsToProtoThreads(ctx, threads, usersMap, req.UserId)
	
	return &pb_thread.GetPaginatedThreadsResponse{
		Threads:    pbThreads,
		TotalCount: int32(totalCount),
		HasMore:    hasMore,
	}, nil
}

func (h *ThreadGrpcHandler) GetThreadsByCommunityId(ctx context.Context, req *pb_thread.GetThreadsByCommunityIdRequest) (*pb_thread.GetAllThreadsResponse, error) {
	response := h.ThreadHandler.GetThreadsByCommunityId(ctx, req)

	if !response.Success {
		return nil, status.Errorf(codes.Internal, "Failed to get threads")
	}

	threads, ok := response.Data.([]models.Thread)
	if !ok {
		return nil, status.Errorf(codes.Internal, "Failed to process threads data")
	}

	userIDs := extractUserIDs(threads)
	usersMap, err := h.getUsersMap(ctx, userIDs)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get user data")
	}

	pbThreads := h.convertModelsToProtoThreads(ctx, threads, usersMap, req.UserId)

	return &pb_thread.GetAllThreadsResponse{
		Threads:    pbThreads,
	}, nil
}

func (h *ThreadGrpcHandler) PinThread(ctx context.Context, req *pb_thread.PinThreadRequest) (*pb_thread.Thread, error) {
	response := h.ThreadHandler.PinThread(ctx, req)

	if !response.Success {
		if response.Message == repository.ThreadNotFoundMessage {
			return nil, status.Error(codes.NotFound, response.Message)
		}
		return nil, status.Errorf(codes.Internal, "Failed to pin thread")
	}

	h.DeleteRedisCache(ctx, req.UserId)
	
	return &pb_thread.Thread{}, nil
}

func (h *ThreadGrpcHandler) GetLikedThreadsByUserId(ctx context.Context, req *pb_thread.GetLikedThreadsRequest) (*pb_thread.GetAllThreadsResponse, error) {
	likedThreadsResponse := h.ThreadHandler.GetLikedThreadsByUserId(ctx, req.UserId)
	if !likedThreadsResponse.Success {
		return nil, status.Errorf(codes.Internal, "Failed to get liked threads: %s", likedThreadsResponse.Message)
	}

	likedThreads, ok := likedThreadsResponse.Data.([]models.Thread)
	if !ok {
		return nil, status.Errorf(codes.Internal, "Failed to process liked threads data")
	}

	userIDs := extractUserIDs(likedThreads)
	usersMap, err := h.getUsersMap(ctx, userIDs)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get user data")
	}

	pbThreads := h.convertModelsToProtoThreads(ctx, likedThreads, usersMap, req.UserId)

	return &pb_thread.GetAllThreadsResponse{
		Threads: pbThreads,
	}, nil
}

func (h *ThreadGrpcHandler) DeleteCategory(ctx context.Context, req *pb_thread.DeleteCategoryRequest) (*pb_thread.Category, error) {
	cacheKey := "categories:all"
	if err := h.CategoryHandler.DeleteCategory(ctx, req.CategoryId); err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to delete category: %v", err)
	}
	
	h.DeleteRedisCacheByKey(ctx, cacheKey)
	
	return &pb_thread.Category{
		CategoryId: req.CategoryId,
	}, nil
}

func extractUserIDs(threads []models.Thread) []string {
	userIdsMap := make(map[string]bool)
	for _, thread := range threads {
		userIdsMap[thread.UserID] = true
	}

	userIDs := make([]string, 0, len(userIdsMap))
	for userID := range userIdsMap {
		userIDs = append(userIDs, userID)
	}

	return userIDs
}

func (h *ThreadGrpcHandler) getUsersMap(ctx context.Context, userIds []string) (map[string]*pb_user.User, error) {
	if len(userIds) == 0 {
		return map[string]*pb_user.User{}, nil
	}

	userResponse, err := h.userClient.GetUsersByIds(ctx, &pb_user.GetUsersByIdsRequest{UserIds: userIds})
	if err != nil {
		return nil, err
	}

	usersMap := make(map[string]*pb_user.User)
	for _, user := range userResponse.Users {
		usersMap[user.UserId] = user
	}

	return usersMap, nil
}

func (h *ThreadGrpcHandler) convertModelsToProtoThreads(
	ctx context.Context,
	threads []models.Thread,
	usersMap map[string]*pb_user.User,
	currentUserId string,
) []*pb_thread.Thread {
	pbThreads := make([]*pb_thread.Thread, 0, len(threads))

	for _, thread := range threads {

		pbThread := convertThreadToProto(
			ctx,
			thread,
			usersMap[thread.UserID],
			currentUserId,
			h.ThreadHandler.ThreadRepo,
		)

		pbThreads = append(pbThreads, pbThread)
	}

	return pbThreads
}

func convertThreadToProto(
	ctx context.Context,
	thread models.Thread,
	user *pb_user.User,
	currentUserId string,
	repo *repository.ThreadRepository,
) *pb_thread.Thread {
	userThread := convertToUserThread(user)
	pbMedias := convertToThreadMedia(thread.ThreadMedias)

	var categories []*pb_thread.Category
	categoriesResponse := repo.GetThreadCategories(ctx, thread.ThreadID)
	if categoriesResponse.Success {
		if cats, ok := categoriesResponse.Data.([]models.Category); ok {
			for _, cat := range cats {
				categories = append(categories, &pb_thread.Category{
					CategoryId: cat.CategoryID,
					Name:       cat.Name,
					CreatedAt:  timestamppb.New(cat.CreatedAt),
					UpdatedAt:  timestamppb.New(cat.UpdatedAt),
				})
			}
		}
	}

	return &pb_thread.Thread{
		ThreadId:        thread.ThreadID,
		User:            &userThread,
		Content:         thread.Content,
		IsScheduled:     thread.IsScheduled,
		ScheduledAt:     timestampFromPtr(thread.ScheduledAt),
		ReplyPermission: thread.ReplyPermission,
		IsPinned:        thread.IsPinned,
		ParentThreadId:  thread.ParentThreadID,
		CommunityId:     thread.CommunityID,
		IsAdvertisement: thread.IsAdvertisement,
		CreatedAt:       timestamppb.New(thread.CreatedAt),
		UpdatedAt:       timestamppb.New(thread.UpdatedAt),
		LikesCount:      int32(thread.LikesCount),
		RetweetsCount:   int32(thread.RetweetsCount),
		RepliesCount:    int32(thread.RepliesCount),
		ViewsCount:      int32(thread.ViewsCount),
		IsLiked:         repo.IsThreadLikedByUser(ctx, thread.ThreadID, currentUserId),
		IsRetweeted:     repo.IsThreadRetweetedByUser(ctx, thread.ThreadID, currentUserId),
		IsReposted:      false,
		IsBookmark:      repo.IsThreadBookmarkedByUser(ctx, thread.ThreadID, currentUserId),
		Media:           pbMedias,
		Categories:      categories,
	}
}

func convertToUserThread(user *pb_user.User) pb_thread.UserThread {
	if user == nil {
		return pb_thread.UserThread{
			UserId:           "",
			Name:             "Unknown User",
			Username:         "unknown",
			Email:            "",
			Gender:           "",
			ProfilePictureUrl: "",
			BannerUrl:        "",
			DateOfBirth:      nil,
			IsDeactivated:    false,
			IsVerified:       false,
		}
	}

	return pb_thread.UserThread{
		UserId:           user.UserId,
		Name:             user.Name,
		Username:         user.Username,
		Email:            user.Email,
		Gender:           user.Gender,
		ProfilePictureUrl: user.ProfilePictureUrl,
		BannerUrl:        user.BannerUrl,
		DateOfBirth:      user.DateOfBirth,
		IsDeactivated:    user.IsDeactivated,
		IsVerified: 	 user.IsVerified,
	}
}

func convertToThreadMedia(mediaList []models.ThreadMedia) []*pb_thread.ThreadMedia {
	result := make([]*pb_thread.ThreadMedia, 0, len(mediaList))

	for _, media := range mediaList {
		result = append(result, &pb_thread.ThreadMedia{
			MediaId:   media.MediaID,
			ThreadId:  media.ThreadID,
			MediaUrl:  media.MediaURL,
			MediaType: media.MediaType,
			CreatedAt: timestamppb.New(media.CreatedAt),
		})
	}

	return result
}

func timestampFromPtr(t *time.Time) *timestamppb.Timestamp {
	if t == nil {
		return nil
	}
	return timestamppb.New(*t)
}

func (h *ThreadGrpcHandler) getFromCache(cacheKey string, result interface{}) error {
	isCache, err := h.redisService.Exists(cacheKey)
	if err != nil {
		log.Println("Failed to check cache:", err)
		return err
	}

	if isCache {
		data, err := h.redisService.Get(cacheKey)
		if err == nil && data != "" {
			err = json.Unmarshal([]byte(data), result)
			if err == nil {
				return nil
			}
			log.Printf("Failed to unmarshal cached data: %v\n", err)
			return err
		}
	}

	return fmt.Errorf("cache miss or error")
}

func (h *ThreadGrpcHandler) getThreadsFromCache(cacheKey string) []*pb_thread.Thread {
	var threads []*pb_thread.Thread
	err := h.getFromCache(cacheKey, &threads)
	if err != nil {
		return nil
	}
	return threads
}

func (h *ThreadGrpcHandler) getThreadsCategoriesFromCache(cacheKey string) []*pb_thread.Category {
	var threadsCategories []*pb_thread.Category
	err := h.getFromCache(cacheKey, &threadsCategories)
	if err != nil {
		return nil
	}
	return threadsCategories
}

func (h *ThreadGrpcHandler) setCache(cacheKey string, data interface{}) {
	dataJSON, err := json.Marshal(data)
	if err != nil {
		log.Printf("Failed to marshal data for cache: %v", err)
		return
	}

	err = h.redisService.Set(cacheKey, string(dataJSON), 10*time.Minute)
	if err != nil {
		log.Printf("Failed to set cache: %v", err)
	}
}