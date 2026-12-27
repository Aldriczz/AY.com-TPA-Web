package repository

import (
	"context"
	"fmt"
	"math"
	"sort"
	"time"

	"gitHub.com/Aldriczz/AY.com-backend/common/models"
	pb_thread "gitHub.com/Aldriczz/AY.com-backend/common/proto/thread"
	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ThreadRepository struct {
	DB *gorm.DB
}

// ThreadNotFoundMessage lets the gRPC layer tell a missing or not-owned thread from a database failure.
const ThreadNotFoundMessage = "Thread not found"

func NewThreadRepository(db *gorm.DB) *ThreadRepository {
	return &ThreadRepository{
		DB: db,
	}
}

func (r *ThreadRepository) GetAllThreads(ctx context.Context) utils.ResponseFormat {
	var threads []models.Thread
	result := r.DB.WithContext(ctx).Preload("ThreadMedias").Where("parent_thread_id IS NULL").Find(&threads)
	
	if result.Error != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to get all threads",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully retrieved all threads",
		Data:    threads,
	}
}

func (r *ThreadRepository) GetAllThreadsReplies(ctx context.Context, req *pb_thread.GetAllThreadsRequest) utils.ResponseFormat {
	var threads []models.Thread
	result := r.DB.WithContext(ctx).Preload("ThreadMedias").Where("parent_thread_id IS NOT NULL AND user_id = ?", req.UserId).Find(&threads)
	
	if result.Error != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to get all thread replies",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully retrieved all thread replies",
		Data:    threads,
	}
}

func (r *ThreadRepository) GetThreadsByUserId(ctx context.Context, req *pb_thread.GetThreadsByUserIdRequest) utils.ResponseFormat {
	var threads []models.Thread
	result := r.DB.WithContext(ctx).Preload("ThreadMedias").Where("user_id = ?", req.UserId).Find(&threads)

	if result.Error != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to get all threads by user id",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully retrieved all threads by user id",
		Data:    threads,
	}
}

func (r *ThreadRepository) GetThreadsReplies(ctx context.Context, req *pb_thread.GetAllThreadsRepliesRequest) utils.ResponseFormat {
	var threads []models.Thread

	result := r.DB.WithContext(ctx).
		Where("parent_thread_id = ?", req.ParentThreadId).
		Preload("ThreadMedias").
		Find(&threads)
	
	if result.Error != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to get all threads by parent id",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully retrieved all threads by parent id",
		Data:    threads,
	}
}

func (r *ThreadRepository) GetThreadById(ctx context.Context, id string) utils.ResponseFormat {
	var thread models.Thread
	
	result := r.DB.WithContext(ctx).
		Where("thread_id = ?", id).
		First(&thread)

	if result.Error != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to get thread by id",
			Data:    nil,
		}
	}
	
	if err := r.DB.WithContext(ctx).
		Model(&models.ThreadMedia{}).
		Where("thread_id = ?", thread.ThreadID).
		Find(&thread.ThreadMedias).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to load thread media",
			Data:    nil,
		}
	}

	thread.ViewsCount++
	r.DB.Model(&thread).Update("views_count", thread.ViewsCount)

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully retrieved thread by id",
		Data:    thread,
	}
}

func (r *ThreadRepository) LikeThread(ctx context.Context, likeReq models.Like) utils.ResponseFormat {
	tx := r.DB.WithContext(ctx).Begin()

	var existingLike models.Like
	result := tx.Where("user_id = ? AND thread_id = ?", likeReq.UserID, likeReq.ThreadID).First(&existingLike)

	if result.Error == nil {
		if err := tx.Delete(&existingLike).Error; err != nil {
			tx.Rollback()
			return utils.ResponseFormat{
				Success: false,
				Message: "Failed to unlike thread",
				Data:    nil,
			}
		}

		if err := tx.Model(&models.Thread{}).Where("thread_id = ?", likeReq.ThreadID).
			UpdateColumn("likes_count", gorm.Expr("likes_count - 1")).Error; err != nil {
			tx.Rollback()
			return utils.ResponseFormat{
				Success: false,
				Message: "Failed to update thread likes count",
				Data:    nil,
			}
		}

		tx.Commit()
		return utils.ResponseFormat{
			Success: true,
			Message: "Successfully unliked thread",
			Data:    nil,
		}
	}

	if err := tx.Create(&likeReq).Error; err != nil {
		tx.Rollback()
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to like thread",
			Data:    nil,
		}
	}

	if err := tx.Model(&models.Thread{}).Where("thread_id = ?", likeReq.ThreadID).
		UpdateColumn("likes_count", gorm.Expr("likes_count + 1")).Error; err != nil {
		tx.Rollback()
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to update thread likes count",
			Data:    nil,
		}
	}

	tx.Commit()
	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully liked thread",
		Data:    likeReq,
	}
}

func (r *ThreadRepository) RetweetThread(ctx context.Context, retweetReq models.Retweet) utils.ResponseFormat {
	tx := r.DB.WithContext(ctx).Begin()

	var existingRetweet models.Retweet
	result := tx.Where("user_id = ? AND thread_id = ?", retweetReq.UserID, retweetReq.ThreadID).First(&existingRetweet)

	if result.Error == nil {
		if err := tx.Delete(&existingRetweet).Error; err != nil {
			tx.Rollback()
			return utils.ResponseFormat{
				Success: false,
				Message: "Failed to unretweet thread",
				Data:    nil,
			}
		}

		if err := tx.Model(&models.Thread{}).Where("thread_id = ?", retweetReq.ThreadID).
			UpdateColumn("retweets_count", gorm.Expr("retweets_count - 1")).Error; err != nil {
			tx.Rollback()
			return utils.ResponseFormat{
				Success: false,
				Message: "Failed to update thread retweets count",
				Data:    nil,
			}
		}

		tx.Commit()
		return utils.ResponseFormat{
			Success: true,
			Message: "Successfully unretweeted thread",
			Data:    nil,
		}
	}

	if err := tx.Create(&retweetReq).Error; err != nil {
		tx.Rollback()
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to retweet thread",
			Data:    nil,
		}
	}

	if err := tx.Model(&models.Thread{}).Where("thread_id = ?", retweetReq.ThreadID).
		UpdateColumn("retweets_count", gorm.Expr("retweets_count + 1")).Error; err != nil {
		tx.Rollback()
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to update thread retweets count",
			Data:    nil,
		}
	}

	tx.Commit()
	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully retweeted thread",
		Data:    retweetReq,
	}
}

func (r *ThreadRepository) BookmarkThread(ctx context.Context, req models.Bookmark) utils.ResponseFormat {
	tx := r.DB.WithContext(ctx).Begin()

	var existingBookmark models.Bookmark
	result := tx.Where("user_id = ? AND thread_id = ?", req.UserID, req.ThreadID).First(&existingBookmark)

	if result.Error == nil {
		if err := tx.Delete(&existingBookmark).Error; err != nil {
			tx.Rollback()
			return utils.ResponseFormat{
				Success: false,
				Message: "Failed to unbookmark thread",
				Data:    nil,
			}
		}

		tx.Commit()
		return utils.ResponseFormat{
			Success: true,
			Message: "Successfully unbookmark thread",
			Data:    nil,
		}
	}

	if err := tx.Create(&req).Error; err != nil {
		tx.Rollback()
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to bookmark thread",
			Data:    nil,
		}
	}

	tx.Commit()
	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully bookmark thread",
		Data:    req,
	}
}

func (r *ThreadRepository) CreateThread(ctx context.Context, thread models.Thread, categoryIDs []string) utils.ResponseFormat {
	tx := r.DB.WithContext(ctx).Begin()
	if tx.Error != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to start transaction",
			Data:    nil,
		}
	}

	if err := tx.Create(&thread).Error; err != nil {
		tx.Rollback()
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to create thread",
			Data:    nil,
		}
	}

	if thread.ParentThreadID != nil && *thread.ParentThreadID != "" {
		if err := tx.Model(&models.Thread{}).
			Where("thread_id = ?", *thread.ParentThreadID).
			UpdateColumn("replies_count", gorm.Expr("replies_count + 1")).Error; err != nil {
			tx.Rollback()
			return utils.ResponseFormat{
				Success: false,
				Message: "Failed to update parent thread's reply count",
				Data:    nil,
			}
		}
	}

	if len(categoryIDs) > 0 {
		threadCategories := make([]models.ThreadCategory, 0, len(categoryIDs))
		for _, categoryID := range categoryIDs {
			threadCategories = append(threadCategories, models.ThreadCategory{
				ID:         uuid.New().String(),
				ThreadID:   thread.ThreadID,
				CategoryID: categoryID,
				CreatedAt:  time.Now(),
			})
		}

		if err := tx.Create(&threadCategories).Error; err != nil {
			tx.Rollback()
			return utils.ResponseFormat{
				Success: false,
				Message: "Failed to add thread categories",
				Data:    nil,
			}
		}
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to commit transaction",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully created thread",
		Data:    thread,
	}
}

func (r *ThreadRepository) IsThreadLikedByUser(ctx context.Context, threadID, userID string) bool {
	var like models.Like
	result := r.DB.WithContext(ctx).Where("thread_id = ? AND user_id = ?", threadID, userID).First(&like)
	return result.Error == nil
}

func (r *ThreadRepository) IsThreadRetweetedByUser(ctx context.Context, threadID, userID string) bool {
	var retweet models.Retweet
	result := r.DB.WithContext(ctx).Where("thread_id = ? AND user_id = ?", threadID, userID).First(&retweet)
	return result.Error == nil
}

func (r *ThreadRepository) IsThreadBookmarkedByUser(ctx context.Context, threadID, userID string) bool {
	var bookmark models.Bookmark
	result := r.DB.WithContext(ctx).Where("thread_id = ? AND user_id = ?", threadID, userID).First(&bookmark)
	return result.Error == nil
}

func (r *ThreadRepository) GetRetweetThread(ctx context.Context, userId string) utils.ResponseFormat {
	var threads []models.Thread
	
	query := `
		SELECT t.* 
		FROM threads t
		INNER JOIN retweets r ON t.thread_id = r.thread_id
		WHERE r.user_id = ?
	`
	
	err := r.DB.WithContext(ctx).Raw(query, userId).Find(&threads).Error
	
	if err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: fmt.Sprintf("Failed to get retweet threads: %v", err),
			Data:    nil,
		}
	}
	
	for i := range threads {
		r.DB.WithContext(ctx).Model(&models.ThreadMedia{}).Where("thread_id = ?", threads[i].ThreadID).Find(&threads[i].ThreadMedias)
	}
	
	if len(threads) == 0 {
		return utils.ResponseFormat{
			Success: true,
			Message: "There are no retweeted threads",
			Data:    nil,
		}
	}
	
	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully retrieved retweeted threads",
		Data:    threads,
	}
}

func (r *ThreadRepository) GetBookmarkThreads(ctx context.Context, userId string) utils.ResponseFormat {
	var threads []models.Thread
	
		query := `
		SELECT t.* 
		FROM threads t
		INNER JOIN bookmarks b ON t.thread_id = b.thread_id
		WHERE b.user_id = ?
	`
	
	err := r.DB.WithContext(ctx).Raw(query, userId).Find(&threads).Error
	
	if err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: fmt.Sprintf("Failed to get bookmark threads: %v", err),
			Data:    nil,
		}
	}
	
	for i := range threads {
		r.DB.WithContext(ctx).Model(&models.ThreadMedia{}).Where("thread_id = ?", threads[i].ThreadID).Find(&threads[i].ThreadMedias)
	}
	
	if len(threads) == 0 {
		return utils.ResponseFormat{
			Success: true,
			Message: "There are no bookmarked threads",
			Data:    nil,
		}
	}
	
	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully retrieved bookmarked threads",
		Data:    threads,
	}
}

func (r *ThreadRepository) DeleteThread(ctx context.Context, req *pb_thread.DeleteThreadRequest) utils.ResponseFormat {
	// Media and replies are deleted by thread id alone, so ownership has to be settled first.
	var owned int64
	if err := r.DB.WithContext(ctx).Model(&models.Thread{}).
		Where("thread_id = ? AND user_id = ?", req.ThreadId, req.UserId).Count(&owned).Error; err != nil {
		return utils.ResponseFormat{Success: false, Message: fmt.Sprintf("Failed to look up thread: %v", err)}
	}
	if owned == 0 {
		return utils.ResponseFormat{Success: false, Message: ThreadNotFoundMessage}
	}

	tx := r.DB.WithContext(ctx).Begin()

	if err := tx.Where("thread_id = ?", req.ThreadId).Delete(&models.ThreadMedia{}).Error; err != nil {
		tx.Rollback()
		return utils.ResponseFormat{
			Success: false,
			Message: fmt.Sprintf("Failed to delete thread media: %v", err),
			Data:    nil,
		}
	}

	// Replies go first: deleting the parent sets their parent_thread_id to NULL.
	if err := tx.Where("parent_thread_id = ?", req.ThreadId).Delete(&models.Thread{}).Error; err != nil {
		tx.Rollback()
		return utils.ResponseFormat{
			Success: false,
			Message: fmt.Sprintf("Failed to delete replies: %v", err),
			Data:    nil,
		}
	}

	if err := tx.Where("thread_id = ? AND user_id = ?", req.ThreadId, req.UserId).Delete(&models.Thread{}).Error; err != nil {
		tx.Rollback()
		return utils.ResponseFormat{
			Success: false,
			Message: fmt.Sprintf("Failed to delete thread: %v", err),
			Data:    nil,
		}
	}

	tx.Commit()
	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully deleted thread",
		Data:    nil,
	}
}

func (r *ThreadRepository) GetPaginatedThreads(ctx context.Context, req *pb_thread.GetPaginatedThreadsRequest) utils.ResponseFormat {
	var threads []models.Thread
	var totalCount int64

	query := r.DB.WithContext(ctx).Model(&models.Thread{}).
		Where("is_advertisement = ?", false)

	if req.ParentThreadId != nil && *req.ParentThreadId != "" {
		query = query.Where("threads.parent_thread_id = ?", *req.ParentThreadId)
	} else {
		query = query.Where("threads.parent_thread_id IS NULL")
	}

	if req.CommunityId != nil && *req.CommunityId != "" {
		query = query.Where("threads.community_id = ?", *req.CommunityId)
	}

	var initialPool []models.Thread
	const poolLimit = 100
	if err := query.Order("threads.created_at DESC").Limit(poolLimit).Preload("ThreadMedias").Find(&initialPool).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to get thread pool",
			Data:    nil,
		}
	}

	if req.Query != "" {
		type ScoredThread struct {
			Thread models.Thread
			Score  float64
		}

		var scoredThreads []ScoredThread
		for _, t := range initialPool {
			normalizedScore := utils.NormalizedDamerauLevenshtein(req.Query, t.Content)
			
			fuzzyMatchScore := 0.0
			if utils.TokenizedFuzzySearch(req.Query, t.Content, 0.7) {
				fuzzyMatchScore = 0.8
			}
			
			finalScore := math.Max(normalizedScore, fuzzyMatchScore)
			
			if finalScore > 0.3 {
				scoredThreads = append(scoredThreads, ScoredThread{Thread: t, Score: finalScore})
			}
		}

		sort.Slice(scoredThreads, func(i, j int) bool {
			return scoredThreads[i].Score > scoredThreads[j].Score
		})

		start := (req.Page - 1) * req.PageSize
		end := start + req.PageSize
		if start > int32(len(scoredThreads)) {
			start = int32(len(scoredThreads))
		}
		if end > int32(len(scoredThreads)) {
			end = int32(len(scoredThreads))
		}

		threads = make([]models.Thread, 0)
		for _, scored := range scoredThreads[start:end] {
			threads = append(threads, scored.Thread)
		}
		
		totalCount = int64(len(scoredThreads))
	} else {
		offset := (req.Page - 1) * req.PageSize
		if err := query.Offset(int(offset)).Limit(int(req.PageSize)).Order("threads.created_at DESC").Preload("ThreadMedias").Find(&threads).Error; err != nil {
			return utils.ResponseFormat{
				Success: false,
				Message: "Failed to get paginated threads",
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
	var adThread models.Thread
	adResult := r.DB.WithContext(ctx).
		Where("is_advertisement = ?", true).
		Preload("ThreadMedias").
		Order("RANDOM()").
		Limit(1).
		Find(&adThread)

	if adResult.Error == nil && adResult.RowsAffected > 0 {
		r.DB.WithContext(ctx).
			Model(&models.ThreadMedia{}).
			Where("thread_id = ?", adThread.ThreadID).
			Find(&adThread.ThreadMedias)
			
		threads = append(threads, adThread)
	}

	hasMore := int64((req.Page-1)*req.PageSize+int32(len(threads))) < totalCount

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully retrieved paginated threads",
		Data: map[string]interface{}{
			"threads":     threads,
			"total_count": totalCount,
			"has_more":    hasMore,
		},
	}
}


func (r *ThreadRepository) GetThreadsByFollowedUsers(ctx context.Context, followingUserIds []string, page, pageSize int32) utils.ResponseFormat {
	var threads []models.Thread
	var totalCount int64

	if len(followingUserIds) == 0 {
		return utils.ResponseFormat{
			Success: true,
			Message: "No followed users found",
			Data: map[string]interface{}{
				"threads":     []models.Thread{},
				"total_count": 0,
				"has_more":    false,
			},
		}
	}

	fmt.Println("Following User IDs: ", followingUserIds)	
	
	query := r.DB.WithContext(ctx).Model(&models.Thread{})
	
	query = query.Where("user_id IN ?", followingUserIds)
	
	query = query.Where("parent_thread_id IS NULL").Preload("ThreadMedias")
	
	if err := query.Count(&totalCount).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to count threads from followed users",
			Data:    nil,
		}
	}
	
	offset := (page - 1) * pageSize
	limit := pageSize
	err := query.
		Offset(int(offset)).
		Limit(int(limit)).
		Order("threads.created_at DESC").
		Find(&threads).Error
	
	if err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to get threads from followed users",
			Data:    nil,
		}
	}

	hasMore := int64(offset) + int64(len(threads)) < totalCount

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully retrieved threads from followed users",
		Data: map[string]interface{}{
			"threads":     threads,
			"total_count": totalCount,
			"has_more":    hasMore,
		},
	}
}

func (r *ThreadRepository) GetThreadsByCommunityId(ctx context.Context, req *pb_thread.GetThreadsByCommunityIdRequest) utils.ResponseFormat{
	var threads []models.Thread
	result := r.DB.WithContext(ctx).Where("community_id = ?", req.CommunityId)
	
	if req.OrderBy == "likes"{
		result = result.Order("likes_count DESC")
	}else if req.OrderBy == "created_at"{
		result = result.Order("created_at DESC")
	}

	result = result.Find(&threads)
	if result.Error != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to get all threads",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully retrieved all threads",
		Data:    threads,
	}
}

func (r *ThreadRepository) PinThread(ctx context.Context, req *pb_thread.PinThreadRequest) utils.ResponseFormat {
	tx := r.DB.WithContext(ctx).Begin()

	if req.LastPin == "" {
		var thread models.Thread
		if err := tx.Where("thread_id = ? AND user_id = ?", req.ThreadId, req.UserId).First(&thread).Error; err != nil {
			tx.Rollback()
			return utils.ResponseFormat{
				Success: false,
				Message: ThreadNotFoundMessage,
				Data:    nil,
			}
		}

		newPinState := !thread.IsPinned
		if err := tx.Model(&models.Thread{}).
			Where("thread_id = ?", req.ThreadId).
			UpdateColumn("is_pinned", newPinState).Error; err != nil {
			tx.Rollback()
			return utils.ResponseFormat{
				Success: false,
				Message: "Failed to update pin state",
				Data:    nil,
			}
		}

		tx.Commit()
		return utils.ResponseFormat{
			Success: true,
			Message: fmt.Sprintf("Thread %s successfully %s", req.ThreadId, 
				map[bool]string{true: "pinned", false: "unpinned"}[newPinState]),
			Data: nil,
		}
	}

	var lastThread models.Thread
	if err := tx.Where("thread_id = ? AND user_id = ?", req.LastPin, req.UserId).First(&lastThread).Error; err == nil && lastThread.IsPinned {
		if err := tx.Model(&models.Thread{}).
			Where("thread_id = ?", req.LastPin).
			UpdateColumn("is_pinned", false).Error; err != nil {
			tx.Rollback()
			return utils.ResponseFormat{
				Success: false,
				Message: "Failed to unpin last pinned thread",
				Data:    nil,
			}
		}
	}

	pinned := tx.Model(&models.Thread{}).
		Where("thread_id = ? AND user_id = ?", req.ThreadId, req.UserId).
		UpdateColumn("is_pinned", true)
	if pinned.Error != nil {
		tx.Rollback()
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to pin new thread",
			Data:    nil,
		}
	}
	if pinned.RowsAffected == 0 {
		tx.Rollback()
		return utils.ResponseFormat{Success: false, Message: ThreadNotFoundMessage}
	}

	tx.Commit()
	return utils.ResponseFormat{
		Success: true,
		Message: "Pinning operation completed",
		Data:    nil,
	}
}

func (r *ThreadRepository) GetLikedThreadsByUserId(ctx context.Context, userId string) utils.ResponseFormat {
	var threads []models.Thread
	
	query := `
		SELECT t.* 
		FROM threads t
		INNER JOIN likes l ON t.thread_id = l.thread_id
		WHERE l.user_id = ?
	`
	
	err := r.DB.WithContext(ctx).Raw(query, userId).Find(&threads).Error
	
	if err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: fmt.Sprintf("Failed to get liked threads: %v", err),
			Data:    nil,
		}
	}
	
	for i := range threads {
		r.DB.WithContext(ctx).Model(&models.ThreadMedia{}).Where("thread_id = ?", threads[i].ThreadID).Find(&threads[i].ThreadMedias)
	}
	
	if len(threads) == 0 {
		return utils.ResponseFormat{
			Success: true,
			Message: "No liked threads found",
			Data:    threads,
		}
	}
	
	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully retrieved liked threads",
		Data:    threads,
	}
}

func (r *ThreadRepository) AddThreadCategory(ctx context.Context, threadCategory models.ThreadCategory) utils.ResponseFormat {
	result := r.DB.WithContext(ctx).Create(&threadCategory)
	if result.Error != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to add category to thread",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully added category to thread",
		Data:    threadCategory,
	}
}

func (r *ThreadRepository) GetThreadCategories(ctx context.Context, threadID string) utils.ResponseFormat {
	var categories []models.Category
	
	result := r.DB.WithContext(ctx).
		Table("categories").
		Joins("JOIN thread_categories ON categories.category_id = thread_categories.category_id").
		Where("thread_categories.thread_id = ?", threadID).
		Find(&categories)
	
	if result.Error != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to get thread categories",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully retrieved thread categories",
		Data:    categories,
	}
}

func (r *ThreadRepository) RemoveCategoryFromThread(ctx context.Context, threadID, categoryID string) utils.ResponseFormat {
	result := r.DB.WithContext(ctx).Where("thread_id = ? AND category_id = ?", threadID, categoryID).Delete(&models.ThreadCategory{})
	
	if result.Error != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to remove category from thread",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully removed category from thread",
		Data:    nil,
	}
}
