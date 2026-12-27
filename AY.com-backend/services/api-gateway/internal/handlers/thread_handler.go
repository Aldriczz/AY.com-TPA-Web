package handlers

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"gitHub.com/Aldriczz/AY.com-backend/common/models"
	pb_thread "gitHub.com/Aldriczz/AY.com-backend/common/proto/thread"
	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type ThreadHandler struct {
	client pb_thread.ThreadServiceClient
	logger utils.Logger
}

func NewThreadServiceClient(addr string) (pb_thread.ThreadServiceClient, func()) {
	conn, err := grpc.Dial(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic(err)
	}

	return pb_thread.NewThreadServiceClient(conn), func() {
		conn.Close()
	}
}

func NewThreadHandler(client pb_thread.ThreadServiceClient, logger utils.Logger) *ThreadHandler {
		return &ThreadHandler{client, logger}
}

func ptrString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func ptrTime(t time.Time) *time.Time {
	return &t
}

// @Summary Get all threads
// @Description Retrieve all threads
// @Tags thread
// @Security BearerAuth
// @Produce json
// @Success 200 {object} utils.ResponseFormat{data=pb_thread.GetAllThreadsResponse}
// @Failure 500 {object} utils.ResponseFormat
// @Router /thread [get]
func (h *ThreadHandler) GetAllThreads(c *gin.Context) {

	userId := h.GetUserIdFromContext(c)

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.GetAllThreads(ctx, &pb_thread.GetAllThreadsRequest{UserId: userId})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
			Success: true,
			Message: "Successfully get all Threads",
			Data:    resp,
			})
}

// @Summary Get all thread replies
// @Description Retrieve all replies to all threads
// @Tags thread
// @Security BearerAuth
// @Produce json
// @Success 200 {object} utils.ResponseFormat{data=pb_thread.GetAllThreadsResponse}
// @Failure 500 {object} utils.ResponseFormat
// @Router /thread/allReplies [get]
func (h *ThreadHandler) GetAllThreadsReplies(c *gin.Context) {
	userId := c.Param("id")

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.GetAllThreadsReplies(ctx, &pb_thread.GetAllThreadsRequest{UserId: userId})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Successfully get all Threads replies",
		Data:    resp,
	})
}

func (h *ThreadHandler) GetUserIdFromContext(c *gin.Context) (string) {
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

// @Summary Get replies for a thread
// @Description Retrieve all replies for a specific thread
// @Tags thread
// @Security BearerAuth
// @Produce json
// @Param id path string true "Thread ID"
// @Success 200 {object} utils.ResponseFormat{data=pb_thread.GetAllThreadsRepliesResponse}
// @Failure 500 {object} utils.ResponseFormat
// @Router /thread/parent/{id} [get]
func (h *ThreadHandler) GetThreadsReplies(c *gin.Context) {
	id := c.Param("id")
	userId := h.GetUserIdFromContext(c)

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.GetThreadsReplies(ctx, &pb_thread.GetAllThreadsRepliesRequest{ParentThreadId: id, UserId: userId})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Successfully get all Threads replies",
		Data:    resp,
	})
}

// @Summary Get thread by ID
// @Description Retrieve a specific thread by its ID
// @Tags thread
// @Security BearerAuth
// @Produce json
// @Param id path string true "Thread ID"
// @Success 200 {object} utils.ResponseFormat{data=pb_thread.Thread}
// @Failure 404 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /thread/{id} [get]
func (h *ThreadHandler) GetThreadById(c *gin.Context) {
	id := c.Param("id")

	userId := h.GetUserIdFromContext(c)

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.GetThreadById(ctx, &pb_thread.GetThreadRequest{ThreadId: id, UserId: userId})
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
			Message: "Successfully get Thread",
			Data:    resp,
			})
}

// @Summary Get threads by user ID
// @Description Retrieve all threads created by a specific user
// @Tags thread
// @Security BearerAuth
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} utils.ResponseFormat{data=pb_thread.GetThreadsByUserIdResponse}
// @Failure 404 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /thread/usId/{id} [get]
func (h *ThreadHandler) GetThreadsByUserId(c *gin.Context) {
	id := c.Param("id")
	fmt.Println("User ID:", id)
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.GetThreadsByUserId(ctx, &pb_thread.GetThreadsByUserIdRequest{UserId: id})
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
			Message: "Successfully get Thread by user id",
			Data:    resp,
			})
}

// @Summary Create a new thread
// @Description Create a new thread with optional media attachments
// @Tags thread
// @Security BearerAuth
// @Accept multipart/form-data
// @Produce json
// @Param userId formData string true "User ID"
// @Param content formData string true "Thread content"
// @Param isScheduled formData boolean false "Is scheduled post"
// @Param scheduledAt formData string false "Scheduled datetime (ISO8601)"
// @Param replyPermission formData string false "Reply permission level"
// @Param parentThreadId formData string false "Parent thread ID for replies"
// @Param communityId formData string false "Community ID"
// @Param isAdvertisement formData boolean false "Is advertisement"
// @Param categoryIds formData []string false "Category IDs (multiple allowed)"
// @Param images formData file false "Image files (multiple allowed)"
// @Param videos formData file false "Video files (multiple allowed)"
// @Param gifs formData file false "GIF files (multiple allowed)"
// @Success 201 {object} utils.ResponseFormat
// @Failure 400 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /thread [post]
func (h *ThreadHandler) CreateThread(c *gin.Context) {
    var req models.CreateThreadRequest
    if err := c.ShouldBind(&req); err != nil {
        c.JSON(http.StatusBadRequest, utils.ResponseFormat{
            Success: false,
            Message: err.Error(),
            Data:    nil,
        })
        return
    }
	req.UserId = h.GetUserIdFromContext(c)
    
    if err := c.Request.ParseMultipartForm(32 << 20); err != nil {
        c.JSON(http.StatusBadRequest, utils.ResponseFormat{
            Success: false,
            Message: "Failed to parse form: " + err.Error(),
            Data:    nil,
        })
        return
    }
    
    var mediaFiles [][]byte
    var mediaTypes []string
    
    imageFiles := c.Request.MultipartForm.File["images"]
    fmt.Printf("Found %d image files\n", len(imageFiles))
    for _, file := range imageFiles {
        mediaBuffer, err := utils.PictureFormToBytes(file)
        if err != nil {
            c.JSON(http.StatusBadRequest, utils.ResponseFormat{
                Success: false,
                Message: "Failed to read image file: " + err.Error(),
                Data:    nil,
            })
            return
        }
        mediaFiles = append(mediaFiles, mediaBuffer.Bytes())
        mediaTypes = append(mediaTypes, "image")
    }
    
    videoFiles := c.Request.MultipartForm.File["videos"]
    fmt.Printf("Found %d video files\n", len(videoFiles))
    for _, file := range videoFiles {
        mediaBuffer, err := utils.PictureFormToBytes(file)
        if err != nil {
            c.JSON(http.StatusBadRequest, utils.ResponseFormat{
                Success: false,
                Message: "Failed to read video file: " + err.Error(),
                Data:    nil,
            })
            return
        }
        mediaFiles = append(mediaFiles, mediaBuffer.Bytes())
        mediaTypes = append(mediaTypes, "video")
    }
    
    gifFiles := c.Request.MultipartForm.File["gifs"]
    fmt.Printf("Found %d gif files\n", len(gifFiles))
    for _, file := range gifFiles {
        mediaBuffer, err := utils.PictureFormToBytes(file)
        if err != nil {
            c.JSON(http.StatusBadRequest, utils.ResponseFormat{
                Success: false,
                Message: "Failed to read GIF file: " + err.Error(),
                Data:    nil,
            })
            return
        }
        mediaFiles = append(mediaFiles, mediaBuffer.Bytes())
        mediaTypes = append(mediaTypes, "gif")
    }
    
    fmt.Printf("Total media files to upload: %d\n", len(mediaFiles))
    
    ctx, cancel := context.WithTimeout(c.Request.Context(), 60*time.Second)
    defer cancel()
    
    var categoryIds []string
    if c.Request.MultipartForm != nil && c.Request.MultipartForm.Value != nil {
        categoryIds = c.Request.MultipartForm.Value["categoryIds"]
        fmt.Printf("Received category IDs: %v\n", categoryIds)
    }
    
    _, err := h.client.CreateThread(ctx, &pb_thread.CreateThreadRequest{
        UserId:          req.UserId,
        Content:         req.Content,
        IsScheduled:     req.IsScheduled,
        ScheduledAt:     func(t *time.Time) *timestamppb.Timestamp {
            if t == nil {
                return nil
            }
            return timestamppb.New(*t)
        }(req.ScheduledAt),
        ReplyPermission: req.ReplyPermission,
        ParentThreadId:  req.ParentThreadId,
        CommunityId:     req.CommunityId,
        IsAdvertisement: req.IsAdvertisement,
        MediaFiles:      mediaFiles,
        MediaTypes:      mediaTypes,
        CategoryIds:     categoryIds,
    })
    
    if err != nil {
        c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
            Success: false,
            Message: "Thread creation error: " + err.Error(),
            Data:    nil,
        })
        return
    }
    
    c.JSON(http.StatusCreated, utils.ResponseFormat{
        Success: true,
        Message: "Successfully created Thread with media",
        Data:    nil,
    })
}

// @Summary Like or unlike a thread
// @Description Toggle like status on a thread
// @Tags thread
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body pb_thread.LikeThreadRequest true "Like thread request"
// @Success 200 {object} utils.ResponseFormat
// @Failure 400 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /thread/like [post]
func (h *ThreadHandler) LikeThread(c *gin.Context){
	var req pb_thread.LikeThreadRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, utils.ResponseFormat{
            Success: false,
            Message: err.Error(),
            Data:    nil,
        })
        return
    }
	req.UserId = h.GetUserIdFromContext(c)

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
    defer cancel()

	response, err := h.client.LikeThread(ctx, &req)
	
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
            Success: false,
            Message: err.Error(),
            Data:    nil,
        })
        return
	}
	
	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: response.Success,
		Message: "Successfully liked Thread",
		Data:    nil,
	})
}

// @Summary Retweet a thread
// @Description Share someone else's thread on your profile
// @Tags thread
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body pb_thread.RetweetThreadRequest true "Retweet thread request"
// @Success 200 {object} utils.ResponseFormat
// @Failure 400 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /thread/retweet [post]
func (h *ThreadHandler) RetweetThread(c *gin.Context){
	var req pb_thread.RetweetThreadRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, utils.ResponseFormat{
            Success: false,
            Message: err.Error(),
            Data:    nil,
        })
        return
    }
	req.UserId = h.GetUserIdFromContext(c)

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
    defer cancel()

	response, err := h.client.RetweetThread(ctx, &req)
	
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
            Success: false,
            Message: err.Error(),
            Data:    nil,
        })
        return
	}
	
	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: response.Success,
		Message: "Successfully retweeted Thread",
		Data:    nil,
	})
}

// @Summary Bookmark a thread
// @Description Save a thread to user's bookmarks
// @Tags thread
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body pb_thread.BookmarkThreadRequest true "Bookmark thread request"
// @Success 200 {object} utils.ResponseFormat
// @Failure 400 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /thread/bookmark [post]
func (h *ThreadHandler) BookmarkThread(c *gin.Context){
	var req pb_thread.BookmarkThreadRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, utils.ResponseFormat{
            Success: false,
            Message: err.Error(),
            Data:    nil,
        })
        return
    }
	req.UserId = h.GetUserIdFromContext(c)

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
    defer cancel()

	response, err := h.client.BookmarkThread(ctx, &req)
	
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
            Success: false,
            Message: err.Error(),
            Data:    nil,
        })
        return
	}
	
	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: response.Success,
		Message: "Successfully bookmark Thread",
		Data:    nil,
	})
}

// @Summary Get bookmarked threads
// @Description Retrieve all threads bookmarked by a user
// @Tags thread
// @Security BearerAuth
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} utils.ResponseFormat{data=[]pb_thread.Thread}
// @Failure 500 {object} utils.ResponseFormat
// @Router /thread/bookmark/{id} [get]
func (h *ThreadHandler) GetBookmarkThreads(c *gin.Context) {
	id := c.Param("id")

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
    defer cancel()

	response, err := h.client.GetBookmarkThreads(ctx, &pb_thread.BookmarkThreadRequest{UserId: id})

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
		Message: "Successfully get bookmark threads",
		Data:    response.Threads,
	})
}

// @Summary Get paginated threads
// @Description Retrieve threads with pagination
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
func (h *ThreadHandler) GetPaginatedThreads(c *gin.Context) {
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
	
	var parentThreadId *string
	if id := c.Query("parentThreadId"); id != "" {
		parentThreadId = &id
	}
	
	var communityId *string
	if id := c.Query("communityId"); id != "" {
		communityId = &id
	}

	var query string
	if quer := c.Query("q"); quer != "" {
		query = quer
	}
	
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	
	resp, err := h.client.GetPaginatedThreads(ctx, &pb_thread.GetPaginatedThreadsRequest{
		UserId: userId,
		Page: int32(page),
		PageSize: int32(pageSize),
		ParentThreadId: parentThreadId,
		CommunityId: communityId,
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
		Message: "Successfully retrieved paginated threads",
		Data: map[string]interface{}{
			"threads":     resp.Threads,
			"total_count": resp.TotalCount,
			"has_more":    resp.HasMore,
		},
	})
}

// @Summary Delete a thread
// @Description Remove a thread from the platform
// @Tags thread
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Thread ID"
// @Success 200 {object} utils.ResponseFormat
// @Failure 400 {object} utils.ResponseFormat
// @Failure 404 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /thread/{id} [delete]
func (h *ThreadHandler) DeleteThread(c *gin.Context) {
	var req pb_thread.DeleteThreadRequest;
	if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, utils.ResponseFormat{
            Success: false,
            Message: err.Error(),
            Data:    nil,
        })
        return
    }
	req.UserId = h.GetUserIdFromContext(c)

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.DeleteThread(ctx, &pb_thread.DeleteThreadRequest{ThreadId: req.ThreadId, UserId: req.UserId})
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	if resp.Success == false {
		c.JSON(http.StatusNotFound, utils.ResponseFormat{
			Success: false,
			Message: "Thread not found",
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
			Success: true,
			Message: "Successfully deleted Thread",
			Data:    resp,
					})
}

// @Summary Get threads from followed users
// @Description Retrieve threads from users that the current user follows
// @Tags thread
// @Security BearerAuth
// @Produce json
// @Param page query int false "Page number (default: 1)"
// @Param pageSize query int false "Page size (default: 5)"
// @Success 200 {object} gin.H
// @Failure 500 {object} gin.H
// @Router /thread/following [get]
func (h *ThreadHandler) GetFollowingThreads(c *gin.Context) {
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

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	res, err := h.client.GetThreadsFromFollowedUsers(ctx, &pb_thread.GetThreadsFromFollowedUsersRequest{
		UserId:   userId,
		Page:     int32(page),
		PageSize: int32(pageSize),
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to get threads from followed users",
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Successfully fetched threads from followed users",
		"data": gin.H{
			"threads":     res.Threads,
			"total_count": res.TotalCount,
			"has_more":    res.HasMore,
		},
	})
}

// @Summary Get threads by community ID
// @Description Retrieve all threads in a specific community
// @Tags thread
// @Security BearerAuth
// @Produce json
// @Param id path string true "Community ID"
// @Param orderBy query string false "Order results by field (e.g. created_at)"
// @Success 200 {object} utils.ResponseFormat{data=pb_thread.GetAllThreadsResponse}
// @Failure 500 {object} utils.ResponseFormat
// @Router /thread/community/{id} [get]
func (h *ThreadHandler) GetThreadsByCommunityId(c *gin.Context) {
	communityId := c.Param("id")
	orderBy := c.Query("orderBy")

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.GetThreadsByCommunityId(ctx, &pb_thread.GetThreadsByCommunityIdRequest{
		CommunityId: &communityId,
		OrderBy:    orderBy,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: "Failed to get threads by community ID: " + err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
			Success: true,
			Message: "Successfully get threads by community ID",
			Data:   resp,
	})
}

// @Summary Pin a thread to profile
// @Description Pin or unpin a thread to the user's profile
// @Tags thread
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body pb_thread.PinThreadRequest true "Pin thread request"
// @Success 200 {object} utils.ResponseFormat{data=pb_thread.Thread}
// @Failure 400 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /thread/pinThread [post]
func (h *ThreadHandler) PinThread(c *gin.Context) {
	userId := h.GetUserIdFromContext(c)
	var req pb_thread.PinThreadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	if req.ThreadId == "" {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Thread ID cannot be empty",
			Data:    nil,
		})
		return
	}
	
	if req.LastPin == "" {
		req.LastPin = "" 
	}
	req.UserId = userId

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	response, err := h.client.PinThread(ctx, &req)
	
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
		Message: "Successfully pinned Thread",
		Data:    response,
	})
}

// @Summary Get threads liked by a user
// @Description Retrieve all threads that a specific user has liked
// @Tags thread
// @Security BearerAuth
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} utils.ResponseFormat{data=[]pb_thread.Thread}
// @Failure 500 {object} utils.ResponseFormat
// @Router /thread/likedThreads/{id} [get]
func (h *ThreadHandler) GetUserLikedThreads(c *gin.Context) {
	userId := c.Param("id")
	
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	
	resp, err := h.client.GetLikedThreadsByUserId(ctx, &pb_thread.GetLikedThreadsRequest{UserId: userId})
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: "Error getting liked threads: " + err.Error(),
			Data:    nil,
		})
		return
	}
	
	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Successfully retrieved liked threads",
		Data:    resp.Threads,
	})
}