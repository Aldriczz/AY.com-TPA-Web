package handlers

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"gitHub.com/Aldriczz/AY.com-backend/common/models"
	pb_supabase "gitHub.com/Aldriczz/AY.com-backend/common/proto/supabase"
	pb_thread "gitHub.com/Aldriczz/AY.com-backend/common/proto/thread"
	pb_user "gitHub.com/Aldriczz/AY.com-backend/common/proto/user"
	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"gitHub.com/Aldriczz/AY.com-backend/services/thread-service/internal/repository"
	"github.com/google/uuid"
	"google.golang.org/grpc"
)

type ThreadHandler struct {
	ThreadRepo     *repository.ThreadRepository
	supabaseClient pb_supabase.SupabaseServiceClient
}

func NewThreadHandler(threadRepo *repository.ThreadRepository, conn *grpc.ClientConn) *ThreadHandler {
	return &ThreadHandler{
		ThreadRepo:     threadRepo,
		supabaseClient: pb_supabase.NewSupabaseServiceClient(conn),
	}
}

func (s *ThreadHandler) GetAllThreads(ctx context.Context) utils.ResponseFormat {
	return s.ThreadRepo.GetAllThreads(ctx)
}

func (s *ThreadHandler) GetAllThreadsReplies(ctx context.Context, req *pb_thread.GetAllThreadsRequest) utils.ResponseFormat {
	return s.ThreadRepo.GetAllThreadsReplies(ctx, req)
}

func (s *ThreadHandler) GetThreadsByUserId(ctx context.Context, req *pb_thread.GetThreadsByUserIdRequest) utils.ResponseFormat {
	return s.ThreadRepo.GetThreadsByUserId(ctx, req)
}

func (s *ThreadHandler) GetThreadsReplies(ctx context.Context, req *pb_thread.GetAllThreadsRepliesRequest) utils.ResponseFormat {
	return s.ThreadRepo.GetThreadsReplies(ctx, req)
}

func (s *ThreadHandler) GetThreadById(ctx context.Context, id string) utils.ResponseFormat {
	return s.ThreadRepo.GetThreadById(ctx, id)
}

func (s *ThreadHandler) CreateThread(ctx context.Context, req *pb_thread.CreateThreadRequest) utils.ResponseFormat {
	var threadId string = uuid.New().String()
	var threadMedias []models.ThreadMedia
	
	var counter int = 0
	for i, mediaFile := range req.MediaFiles {
		var mediaType string
		if req.MediaTypes[i] != "" {
			mediaType = req.MediaTypes[i]
			fmt.Printf("Using specified media type: %s\n", mediaType)
		} else {
			mimeType := http.DetectContentType(mediaFile)
			fmt.Printf("Detected MIME type: %s\n", mimeType)
			
			if mimeType == "image/gif" {
				mediaType = "gif"
			} else if strings.HasPrefix(mimeType, "image") {
				mediaType = "image"
			} else if strings.HasPrefix(mimeType, "video") {
				mediaType = "video"
			} else {
				mediaType = "unknown"
			}
			fmt.Printf("Auto-detected media type: %s\n", mediaType)
		}
		
		bucketName := "thread"
		fmt.Printf("Uploading to bucket: %s\n", bucketName)
		
		filePath := fmt.Sprintf("%s_%d", req.UserId, counter)
		fmt.Printf("File path for upload: %s\n", filePath)
		
		responSupabase, err := s.supabaseClient.UploadFile(ctx, &pb_supabase.UploadFileRequest{
			BucketName: utils.PtrString(bucketName),
			FilePath:   utils.PtrString(filePath),
			FileData:   mediaFile,
		})

		if err != nil {
			fmt.Printf("Error uploading file to Supabase: %v\n", err)
			return utils.ResponseFormat{
				Success: false,
				Message: fmt.Sprintf("Error uploading file to Supabase: %v", err),
				Data:    nil,
			}
		}
		
		if responSupabase == nil {
			fmt.Printf("Error: Supabase response is nil\n")
			return utils.ResponseFormat{
				Success: false,
				Message: "Error: Supabase response is nil",
				Data:    nil,
			}
		}
		
		fmt.Printf("File upload success: %v\n", *responSupabase.Success)
		fmt.Printf("File URL: %s\n", *responSupabase.FileUrl)
		
		finalMediaType := mediaType
		if responSupabase.MediaType != nil && *responSupabase.MediaType != "" {
			finalMediaType = *responSupabase.MediaType
			fmt.Printf("Using media type from Supabase response: %s\n", finalMediaType)
		}
		
		threadMedia := models.ThreadMedia{
			MediaID:   uuid.New().String(),
			ThreadID:  threadId,
			MediaURL:  *responSupabase.FileUrl,
			MediaType: finalMediaType,
			CreatedAt: time.Now(),	
		}
		fmt.Printf("Created ThreadMedia record: %+v\n", threadMedia)
		
		threadMedias = append(threadMedias, threadMedia)
		counter++	
	}

	fmt.Printf("Total thread media records created: %d\n", len(threadMedias))

	thread := models.Thread{
		ThreadID:        threadId,
		UserID:          req.UserId,
		Content:         req.Content,
		IsScheduled:     req.IsScheduled,
		ScheduledAt:     utils.PtrTime(req.ScheduledAt.AsTime()),
		ReplyPermission: req.ReplyPermission,
		ParentThreadID:  req.ParentThreadId,
		CommunityID:     req.CommunityId,
		IsAdvertisement: req.IsAdvertisement,
		LikesCount:      0,
		RetweetsCount:   0,
		RepliesCount:    0,
		ViewsCount:      0,
		ThreadMedias:    threadMedias,
	}

	fmt.Printf("Creating thread with ID: %s\n", threadId)
	fmt.Printf("Category IDs: %v\n", req.CategoryIds)
	
	response := s.ThreadRepo.CreateThread(ctx, thread, req.CategoryIds)
	
	fmt.Printf("Thread creation response: %v\n", response)
	return response
}

func (s *ThreadHandler) LikeThread(ctx context.Context, req *pb_thread.LikeThreadRequest, user *pb_user.User) utils.ResponseFormat {
	like := models.Like{
		LikeID:   uuid.New().String(),
		ThreadID: req.ThreadId,
		UserID:   req.UserId,
	}

	threadResponse := s.ThreadRepo.GetThreadById(ctx, req.ThreadId)
	if !threadResponse.Success {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to get thread information",
			Data:    nil,
		}
	}

	thread, ok := threadResponse.Data.(models.Thread)
	if !ok {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to parse thread data",
			Data:    nil,
		}
	}

	if thread.UserID != req.UserId {
		go s.publishThreadNotification(
			thread.UserID,
			req.UserId, 
			req.ThreadId, 
			utils.NotificationLikeThread,
			"liked your thread",
		)
		go s.publishEmail(
			thread.UserID,
			req.UserId,
			utils.SendEmail,
			user.Username + " liked your thread",
			user.Email,
			user.Name,
		)
	}

	return s.ThreadRepo.LikeThread(ctx, like)
}

func (s *ThreadHandler) RetweetThread(ctx context.Context, req *pb_thread.RetweetThreadRequest, user *pb_user.User) utils.ResponseFormat {
	retweet := models.Retweet{
		RetweetID: uuid.New().String(),
		ThreadID:  req.ThreadId,
		UserID:    req.UserId,
	}

	threadResponse := s.ThreadRepo.GetThreadById(ctx, req.ThreadId)
	if !threadResponse.Success {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to get thread information",
			Data:    nil,
		}
	}

	thread, ok := threadResponse.Data.(models.Thread)
	if !ok {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to parse thread data",
			Data:    nil,
		}
	}

	if thread.UserID != req.UserId {
		go s.publishThreadNotification(
			thread.UserID,
			req.UserId,
			req.ThreadId,
			utils.NotificationRetweetThread,
			"retweeted your thread",
		)
		go s.publishEmail(
			thread.UserID,
			req.UserId,
			utils.SendEmail,
			user.Username + " retweet your thread",
			user.Email,
			user.Name,
		)
	}

	return s.ThreadRepo.RetweetThread(ctx, retweet)
}

func (s *ThreadHandler) BookmarkThread(ctx context.Context, req *pb_thread.BookmarkThreadRequest) utils.ResponseFormat {
	bookmark := models.Bookmark{
		BookmarkID: uuid.New().String(),
		ThreadID:  req.ThreadId,
		UserID:    req.UserId,
	}

	return s.ThreadRepo.BookmarkThread(ctx, bookmark)
}

func (s *ThreadHandler) GetRetweetThread(ctx context.Context, userId string) utils.ResponseFormat {
	return s.ThreadRepo.GetRetweetThread(ctx, userId)
}

func (s *ThreadHandler) GetBookmarkThreads(ctx context.Context, userId string) utils.ResponseFormat {
	return s.ThreadRepo.GetBookmarkThreads(ctx, userId)
}

func (s *ThreadHandler) GetPaginatedThreads(ctx context.Context, req *pb_thread.GetPaginatedThreadsRequest) utils.ResponseFormat {
	return s.ThreadRepo.GetPaginatedThreads(ctx, req)
}

func (s *ThreadHandler) DeleteThread(ctx context.Context, req *pb_thread.DeleteThreadRequest) utils.ResponseFormat {
	return s.ThreadRepo.DeleteThread(ctx, req)
}

func (s *ThreadHandler) GetThreadsFromFollowedUsers(ctx context.Context, followingUserIds []string, page, pageSize int32) utils.ResponseFormat {
	return s.ThreadRepo.GetThreadsByFollowedUsers(ctx, followingUserIds, page, pageSize)
}

func (s *ThreadHandler) GetThreadsByCommunityId(ctx context.Context, req *pb_thread.GetThreadsByCommunityIdRequest) utils.ResponseFormat {
	return s.ThreadRepo.GetThreadsByCommunityId(ctx, req)
}

func (s *ThreadHandler) PinThread(ctx context.Context, req *pb_thread.PinThreadRequest) utils.ResponseFormat {
	return s.ThreadRepo.PinThread(ctx, req)
}

func (s *ThreadHandler) GetLikedThreadsByUserId(ctx context.Context, userId string) utils.ResponseFormat {
	return s.ThreadRepo.GetLikedThreadsByUserId(ctx, userId)
}

func (s *ThreadHandler) publishThreadNotification(
	recipientID string,
	actorID string,
	threadID string,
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
			ResourceID:   threadID,
			ResourceType: "thread",
			Message:      message,
			Timestamp:    time.Now(),
		}

		err = rabbit.PublishNotificationEvent(utils.DefaultExchangeName, event)
		if err != nil {
			log.Printf("Failed to publish notification: %v", err)
		}
	}()
}

func (s *ThreadHandler) publishEmail(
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

		err = rabbit.PublishEmailEvent(utils.EmailExchangeName, event)
		if err != nil {
			log.Printf("Failed to publish notification: %v", err)
		}
	}()
}